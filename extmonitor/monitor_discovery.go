// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package extmonitor

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/discovery-kit/go/discovery_kit_api"
	"github.com/steadybit/discovery-kit/go/discovery_kit_commons"
	"github.com/steadybit/discovery-kit/go/discovery_kit_sdk"
	"github.com/steadybit/extension-datadog/config"
	"github.com/steadybit/extension-kit/extbuild"
)

// discoveryRefreshTimeout bounds a whole discovery run (which pages through all monitors) so a
// hanging Datadog API cannot stall the refresh loop and leave the cache stale forever. It stays
// below the refresh interval so a timed out run does not overlap with the next one.
const discoveryRefreshTimeout = 50 * time.Second

type monitorDiscovery struct {
}

var (
	_ discovery_kit_sdk.TargetDescriber    = (*monitorDiscovery)(nil)
	_ discovery_kit_sdk.AttributeDescriber = (*monitorDiscovery)(nil)
)

func NewMonitorDiscovery() discovery_kit_sdk.TargetDiscovery {
	discovery := &monitorDiscovery{}
	return discovery_kit_sdk.NewCachedTargetDiscovery(discovery,
		// Must come first: it decorates the supplier, whereas WithRefreshTargetsNow already starts
		// a refresh while the options are still being applied.
		discovery_kit_sdk.WithTargetsRefreshTimeout(discoveryRefreshTimeout),
		discovery_kit_sdk.WithRefreshTargetsNow(),
		discovery_kit_sdk.WithRefreshTargetsInterval(context.Background(), 1*time.Minute),
	)
}
func (d *monitorDiscovery) Describe() discovery_kit_api.DiscoveryDescription {
	return discovery_kit_api.DiscoveryDescription{
		Id: monitorTargetId,
		Discover: discovery_kit_api.DescribingEndpointReferenceWithCallInterval{
			CallInterval: new("1m"),
		},
	}
}

func (d *monitorDiscovery) DescribeTarget() discovery_kit_api.TargetDescription {
	return discovery_kit_api.TargetDescription{
		Id:       monitorTargetId,
		Label:    discovery_kit_api.PluralLabel{One: "Datadog Monitor", Other: "Datadog Monitors"},
		Category: new("monitoring"),
		Version:  extbuild.GetSemverVersionStringOrUnknown(),
		Icon:     new(monitorIcon),
		Table: discovery_kit_api.Table{
			Columns: []discovery_kit_api.Column{
				{Attribute: "datadog.monitor.name"},
				{Attribute: "datadog.monitor.tags"},
			},
			OrderBy: []discovery_kit_api.OrderBy{
				{
					Attribute: "datadog.monitor.name",
					Direction: "ASC",
				},
			},
		},
	}
}

func (d *monitorDiscovery) DescribeAttributes() []discovery_kit_api.AttributeDescription {
	return []discovery_kit_api.AttributeDescription{
		{
			Attribute: "datadog.monitor.name",
			Label: discovery_kit_api.PluralLabel{
				One:   "Datadog monitor name",
				Other: "Datadog monitor names",
			},
		}, {
			Attribute: "datadog.monitor.id",
			Label: discovery_kit_api.PluralLabel{
				One:   "Datadog monitor ID",
				Other: "Datadog monitor IDs",
			},
		}, {
			Attribute: "datadog.monitor.tags",
			Label: discovery_kit_api.PluralLabel{
				One:   "Datadog monitor tags",
				Other: "Datadog monitor tags",
			},
		},
	}
}

func (d *monitorDiscovery) DiscoverTargets(ctx context.Context) ([]discovery_kit_api.Target, error) {
	return getAllMonitors(ctx, &config.Config, config.Config.SiteUrl)
}

type ListMonitorsApi interface {
	ListMonitors(ctx context.Context, params datadogV1.ListMonitorsOptionalParameters) ([]datadogV1.Monitor, *http.Response, error)
}

// getAllMonitors returns an error if any page fails: the pages are one list, and a truncated list would be
// published as complete, deleting the missing monitors at once. A failed discovery instead keeps the last
// targets in the agent for its retention period, and discovery-kit logs the failure without repeating it.
func getAllMonitors(ctx context.Context, api ListMonitorsApi, siteUrl string) ([]discovery_kit_api.Target, error) {
	result := make([]discovery_kit_api.Target, 0, 500)

	parameters := datadogV1.NewListMonitorsOptionalParameters()
	parameters.PageSize = new(int32(200))
	parameters.Page = new(int64(0))

	start := time.Now()
	for {
		log.Debug().Int64("page", *parameters.Page).Msg("Fetch monitors from Datadog")
		monitors, r, err := api.ListMonitors(ctx, *parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve monitors from Datadog (page %d): %w%s", *parameters.Page, err, errorBody(err))
		}

		if r.StatusCode != 200 {
			return nil, fmt.Errorf("datadog API responded with unexpected status code %d while retrieving monitors (page %d)", r.StatusCode, *parameters.Page)
		}

		if len(monitors) == 0 {
			// end of list reached
			break
		}

		for _, monitor := range monitors {
			result = append(result, toTarget(monitor, siteUrl))
		}

		parameters.Page = new(*parameters.Page + 1)
	}
	log.Debug().Msgf("Discovery took %s, returning %d monitors.", time.Since(start), len(result))
	return discovery_kit_commons.ApplyAttributeExcludes(result, config.Config.DiscoveryAttributesExcludesMonitor), nil
}

// errorBody returns the (trimmed) response body of a Datadog API error, if there is one.
// maxErrorBody caps the response body in an error: a decode failure carries the whole page of monitors, and a
// proxy in front of the API may answer with a full HTML page.
const maxErrorBody = 1024

func errorBody(err error) string {
	var apiErr datadog.GenericOpenAPIError
	if errors.As(err, &apiErr) && len(apiErr.Body()) > 0 {
		body := strings.TrimSpace(string(apiErr.Body()))
		if len(body) > maxErrorBody {
			body = body[:maxErrorBody] + "…(truncated)"
		}
		return ": " + body
	}
	return ""
}

func toTarget(monitor datadogV1.Monitor, siteUrl string) discovery_kit_api.Target {
	id := strconv.FormatInt(*monitor.Id, 10)
	name := *monitor.Name

	attributes := make(map[string][]string)
	attributes["steadybit.url"] = []string{fmt.Sprintf("%s/monitors/%s", siteUrl, id)}
	attributes["datadog.monitor.name"] = []string{name}
	attributes["datadog.monitor.id"] = []string{id}
	attributes["datadog.monitor.tags"] = monitor.Tags
	if monitor.Multi != nil {
		attributes["datadog.monitor.multi-alert"] = []string{fmt.Sprintf("%t", *monitor.Multi)}
	} else {
		attributes["datadog.monitor.multi-alert"] = []string{"false"}
	}

	return discovery_kit_api.Target{
		Id:         id,
		Label:      name,
		TargetType: monitorTargetId,
		Attributes: attributes,
	}
}
