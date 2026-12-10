// Copyright 2025 steadybit GmbH. All rights reserved.

package extmonitor

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-datadog/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"golang.org/x/exp/slices"
)

const (
	getMonitorAttempts     = 3
	getMonitorRetryBackoff = 200 * time.Millisecond
)

type MonitorStatusCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[MonitorStatusCheckState]           = (*MonitorStatusCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[MonitorStatusCheckState] = (*MonitorStatusCheckAction)(nil)
)

type MonitorStatusCheckState struct {
	MonitorId          int64
	Start              time.Time
	End                time.Time
	ExpectedStatus     []string
	StatusCheckMode    string
	StatusCheckSuccess bool
	MultiAlertFilter   map[string]string `json:"multiAlertFilter"`
	FailEarly          bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating status was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
}

func NewMonitorStatusCheckAction() action_kit_sdk.Action[MonitorStatusCheckState] {
	return &MonitorStatusCheckAction{}
}

func (m *MonitorStatusCheckAction) NewEmptyState() MonitorStatusCheckState {
	return MonitorStatusCheckState{}
}

const groupMultiAlert = "Multi alert"

func (m *MonitorStatusCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.status_check", monitorTargetId),
		Label:       "Monitor status",
		Description: "Collects the monitor status and optionally verifies that it matches the expected status.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(monitorIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          monitorTargetId,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label: "Monitor name",
					Query: "datadog.monitor.name=\"\"",
				},
			}),
		}),
		Technology: new("Datadog"),

		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		ParameterGroups: new([]action_kit_api.ParameterGroup{
			{Name: groupMultiAlert, Description: "Only for monitors with multi alert aggregation. Leave unchanged to consider all groups."},
		}),
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Order:        new(1),
				Required:     new(true),
			},
			{
				Name:        "expectedStatus",
				Label:       "Expected status",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeString,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "OK",
						Value: string(datadogV1.MONITOROVERALLSTATES_OK),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Alert",
						Value: string(datadogV1.MONITOROVERALLSTATES_ALERT),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Warn",
						Value: string(datadogV1.MONITOROVERALLSTATES_WARN),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "No data",
						Value: string(datadogV1.MONITOROVERALLSTATES_NO_DATA),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Unknown",
						Value: string(datadogV1.MONITOROVERALLSTATES_UNKNOWN),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Skipped",
						Value: string(datadogV1.MONITOROVERALLSTATES_SKIPPED),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Ignored",
						Value: string(datadogV1.MONITOROVERALLSTATES_IGNORED),
					},
				}),
				Deprecated:         new(true),
				DeprecationMessage: new("Use \"Expected status list\" instead."),
				Required:           new(false),
				Order:              new(2),
			},
			{
				Name:        "expectedStatusList",
				Label:       "Expected status list",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeStringArray,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "OK",
						Value: string(datadogV1.MONITOROVERALLSTATES_OK),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Alert",
						Value: string(datadogV1.MONITOROVERALLSTATES_ALERT),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Warn",
						Value: string(datadogV1.MONITOROVERALLSTATES_WARN),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "No data",
						Value: string(datadogV1.MONITOROVERALLSTATES_NO_DATA),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Unknown",
						Value: string(datadogV1.MONITOROVERALLSTATES_UNKNOWN),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Skipped",
						Value: string(datadogV1.MONITOROVERALLSTATES_SKIPPED),
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Ignored",
						Value: string(datadogV1.MONITOROVERALLSTATES_IGNORED),
					},
				}),
				Required: new(false),
				Order:    new(3),
			},
			{
				Name:         "statusCheckMode",
				Label:        "Check mode",
				Description:  new("Should the step succeed if the expected status is observed at least once or all the time?"),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(statusCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: statusCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: statusCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
				Order:    new(4),
			},
			{
				Name:        "multiAlertFilter",
				Label:       "Multi alert filter",
				Description: new("Filter to only consider alerts for specific groups of a multi alert."),
				Type:        action_kit_api.ActionParameterTypeKeyValue,
				Required:    new(false),
				Advanced:    new(true),
				Group:       new(groupMultiAlert),
				Order:       new(6),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating status is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
				Order:        new(5),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "Datadog monitor status",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "datadog.monitor.id",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "datadog.monitor.name",
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: "state",
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: "tooltip",
				},
				Url: new(action_kit_api.StateOverTimeWidgetUrlConfig{
					From: new("url"),
				}),
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Prepare: action_kit_api.MutatingEndpointReference{},
		Start:   action_kit_api.MutatingEndpointReference{},
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("5s"),
		}),
	}
}

func (m *MonitorStatusCheckAction) Prepare(_ context.Context, state *MonitorStatusCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	monitorId := request.Target.Attributes["datadog.monitor.id"]
	if len(monitorId) == 0 {
		return nil, extension_kit.ToError("Target is missing the \"datadog.monitor.id\" tag", nil)
	}

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	expectedStatus := extutil.ToStringArray(request.Config["expectedStatusList"])
	if len(expectedStatus) == 0 {
		expectedStatus = make([]string, 0)
		if request.Config["expectedStatus"] != nil {
			expectedStatus = append(expectedStatus, fmt.Sprintf("%v", request.Config["expectedStatus"]))
		}
	}
	var statusCheckMode string
	if request.Config["statusCheckMode"] != nil {
		statusCheckMode = fmt.Sprintf("%v", request.Config["statusCheckMode"])
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	failEarly := true
	if request.Config["failEarly"] != nil {
		failEarly = extutil.ToBool(request.Config["failEarly"])
	}
	if (request.Config["multiAlertFilter"]) != nil {
		multiAlertFilter, err := extutil.ToKeyValue(request.Config, "multiAlertFilter")
		if err != nil {
			return nil, err
		}
		state.MultiAlertFilter = multiAlertFilter
	}
	isMultiAlert := extutil.ToBool(extutil.MustHaveValue(request.Target.Attributes, "datadog.monitor.multi-alert")[0])
	if len(state.MultiAlertFilter) > 0 && !isMultiAlert {
		return nil, extension_kit.ToError("Multi alert filter can only be used for monitors having a multi alert", nil)
	}

	parsedMonitorId, err := strconv.ParseInt(monitorId[0], 10, 64)
	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to parse monitor ID \"%s\" as int64", monitorId[0]), nil)
	}

	state.MonitorId = parsedMonitorId
	state.Start = time.Now()
	state.End = end
	state.ExpectedStatus = expectedStatus
	state.StatusCheckMode = statusCheckMode
	state.FailEarly = failEarly

	return nil, nil
}

func (m *MonitorStatusCheckAction) Start(ctx context.Context, state *MonitorStatusCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := monitorStatusCheckStatus(ctx, state, &config.Config, config.Config.SiteUrl)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (m *MonitorStatusCheckAction) Status(ctx context.Context, state *MonitorStatusCheckState) (*action_kit_api.StatusResult, error) {
	return monitorStatusCheckStatus(ctx, state, &config.Config, config.Config.SiteUrl)
}

type GetMonitorApi interface {
	GetMonitor(ctx context.Context, monitorId int64, params datadogV1.GetMonitorOptionalParameters) (datadogV1.Monitor, *http.Response, error)
}

func monitorStatusCheckStatus(ctx context.Context, state *MonitorStatusCheckState, api GetMonitorApi, siteUrl string) (*action_kit_api.StatusResult, error) {
	now := time.Now()

	useMultiAlertFilter := len(state.MultiAlertFilter) > 0

	var monitor datadogV1.Monitor
	var resp *http.Response
	var err error
	for attempt := range getMonitorAttempts {
		if attempt > 0 {
			// Back off between attempts instead of hammering an API that is already slow or rate
			// limiting us, and give up as soon as the caller's deadline (the agent's
			// Request-Timeout) has passed - further attempts would only burn the remaining budget
			// and still end in a 503 "Timeout".
			backoff := getMonitorRetryBackoff * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return nil, extension_kit.ToError(fmt.Sprintf("Failed to retrieve monitor %d from Datadog: gave up after %d of %d attempts", state.MonitorId, attempt, getMonitorAttempts), ctx.Err())
			case <-time.After(backoff):
			}
		}
		if useMultiAlertFilter {
			monitor, resp, err = api.GetMonitor(ctx, state.MonitorId, *datadogV1.NewGetMonitorOptionalParameters().WithGroupStates("all"))
		} else {
			monitor, resp, err = api.GetMonitor(ctx, state.MonitorId, *datadogV1.NewGetMonitorOptionalParameters())
		}
		if err == nil {
			break
		}
		log.Debug().Err(err).Int("attempt", attempt+1).Int64("monitorId", state.MonitorId).Msg("Failed to retrieve monitor from Datadog")
	}
	if err != nil {
		return nil, extension_kit.ExtensionError{Title: fmt.Sprintf("Failed to retrieve monitor %d from Datadog after %d attempts", state.MonitorId, getMonitorAttempts), Detail: new(fmt.Sprintf("%v. Full response: %v", err, resp))}
	}

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError
	monitorStates := getMonitorStates(&monitor, state)
	if len(state.ExpectedStatus) > 0 {
		log.Debug().Str("monitor", *monitor.Name).Strs("status", monitorStates).Strs("expected", state.ExpectedStatus).Msg("Monitor status")
		// An empty monitorStates means the status could not be determined (e.g. the monitor reports
		// an unknown/no-data state, or a multi alert filter matched no group). Treat that as a
		// non-match so the check does not silently pass when the expected status was never observed.
		statusMatches := len(monitorStates) > 0 && containsOnly(monitorStates, state.ExpectedStatus)
		observedStatus := "Unknown"
		if len(monitorStates) > 0 {
			observedStatus = strings.Join(monitorStates, ", ")
		}
		if state.StatusCheckMode == statusCheckModeAllTheTime {
			if !statusMatches {
				tags := strings.Join(monitor.Tags, ", ")
				if len(tags) == 0 {
					tags = "<none>"
				}
				expectedStatus := strings.Join(state.ExpectedStatus, ", ")
				if state.FailEarly {
					// Fail as soon as a deviating status is observed (present tense - it is deviating now).
					checkError = new(action_kit_api.ActionKitError{
						Title: fmt.Sprintf("Monitor \"%s\" (ID %d, tags: %s) has status \"%s\" whereas \"%s\" is expected",
							*monitor.Name, state.MonitorId, tags, observedStatus, expectedStatus),
						Status: extutil.Ptr(action_kit_api.Failed),
					})
				} else {
					// Keep collecting events and remember the deviation to report it at the end of the
					// step (past tense - the status may have recovered by the time this is reported).
					state.DeviationSeen = true
					state.DeviationTitle = fmt.Sprintf("Monitor \"%s\" (ID %d, tags: %s) had status \"%s\" whereas \"%s\" is expected",
						*monitor.Name, state.MonitorId, tags, observedStatus, expectedStatus)
				}
			}
			if !state.FailEarly && completed && state.DeviationSeen {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StatusCheckMode == statusCheckModeAtLeastOnce {
			if statusMatches {
				state.StatusCheckSuccess = true
			}
			if completed && !state.StatusCheckSuccess {
				tags := strings.Join(monitor.Tags, ", ")
				if len(tags) == 0 {
					tags = "<none>"
				}
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("Monitor \"%s\" (ID %d, tags: %s) didn't have status \"%s\" at least once",
						*monitor.Name,
						state.MonitorId,
						tags,
						state.ExpectedStatus),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		}
	}

	metrics := []action_kit_api.Metric{
		*toMetric(monitor.Id, monitor.Name, monitorStates, now, state.Start, state.End, siteUrl, state.MultiAlertFilter),
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func containsOnly(states []string, expectedStates []string) bool {
	for _, state := range states {
		if !slices.Contains(expectedStates, state) {
			return false
		}
	}
	return true
}

func getMonitorStates(monitor *datadogV1.Monitor, state *MonitorStatusCheckState) []string {
	useMultiAlertFilter := len(state.MultiAlertFilter) > 0
	if useMultiAlertFilter {
		//multi alert filter - return states of matching groups
		states := map[datadogV1.MonitorOverallStates]bool{}
		if monitor.State != nil && monitor.State.HasGroups() {
			for groupName, groupState := range monitor.State.Groups {
				matchesFilter := true
				for key, value := range state.MultiAlertFilter {
					tagToMatch := fmt.Sprintf("%s:%s", key, value)
					if !strings.Contains(groupName, tagToMatch) {
						matchesFilter = false
						break
					}
				}
				if matchesFilter {
					states[*groupState.Status] = true
				}
			}
			//return distinct states
			keys := make([]string, 0, len(states))
			for singleState := range states {
				keys = append(keys, string(singleState))
			}
			return keys
		}
	} else {
		//no multi alert filter - return overall state
		if monitor.OverallState != nil {
			return []string{string(*monitor.OverallState)}
		}
	}
	return []string{}
}

func toMetric(monitorId *int64, monitorName *string, states []string, now time.Time, start time.Time, end time.Time, siteUrl string, filter map[string]string) *action_kit_api.Metric {
	var tooltip string
	var state string

	if len(states) == 0 {
		state = "warn"
		tooltip = "Monitor status is: Unknown"
	} else {
		if len(states) == 1 {
			tooltip = fmt.Sprintf("Monitor status is: %s", states[0])
		} else {
			tooltip = fmt.Sprintf("Monitor multi alert group status are: %s", strings.Join(states, ", "))
		}
		state = "success"
		if slices.Contains(states, string(datadogV1.MONITOROVERALLSTATES_ALERT)) {
			state = "danger"
		} else if slices.Contains(states, string(datadogV1.MONITOROVERALLSTATES_WARN)) {
			state = "warn"
		} else if slices.Contains(states, string(datadogV1.MONITOROVERALLSTATES_IGNORED)) {
			state = "warn"
		} else if slices.Contains(states, string(datadogV1.MONITOROVERALLSTATES_NO_DATA)) {
			state = "info"
		} else if slices.Contains(states, string(datadogV1.MONITOROVERALLSTATES_SKIPPED)) {
			state = "info"
		}
	}

	filterQuery := ""
	filterName := ""
	filterId := ""
	if len(filter) > 0 {
		filterQuery = filterQuery + "&q="
		filterName = filterName + " with filter "
		isFirst := true
		filterKeys := make([]string, 0, len(filter))
		for key := range filter {
			filterKeys = append(filterKeys, key)
		}
		// sort the slice by keys
		sort.Strings(filterKeys)

		// iterate by sorted keys
		for _, filterKey := range filterKeys {
			if !isFirst {
				filterQuery = filterQuery + "%20AND%20"
				filterName = filterName + ", "
			}
			filterQuery = filterQuery + filterKey + "%3A" + filter[filterKey]
			filterName = filterName + filterKey + ":" + filter[filterKey]
			filterId = filterId + filterKey + ":" + filter[filterKey] + ";"
			isFirst = false
		}
	}

	monitorIdString := strconv.FormatInt(*monitorId, 10)
	return new(action_kit_api.Metric{
		Name: new("datadog_monitor_status"),
		Metric: map[string]string{
			"datadog.monitor.id":   monitorIdString + filterId,
			"datadog.monitor.name": *monitorName + filterName,
			"state":                state,
			"tooltip":              tooltip,
			"url":                  fmt.Sprintf("%s/monitors/%s?from_ts=%d&to_ts=%d%s", siteUrl, monitorIdString, start.UnixMilli(), end.UnixMilli(), filterQuery),
		},
		Timestamp: now,
		Value:     0,
	})
}
