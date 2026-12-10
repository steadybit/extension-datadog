// Copyright 2025 steadybit GmbH. All rights reserved.

package extmonitor

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type datadogGetMonitorClientMock struct {
	mock.Mock
}

func (m *datadogGetMonitorClientMock) GetMonitor(ctx context.Context, monitorId int64, params datadogV1.GetMonitorOptionalParameters) (datadogV1.Monitor, *http.Response, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(datadogV1.Monitor), args.Get(1).(*http.Response), args.Error(2)
}

func TestPrepareExtractsState(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration":           1000 * 60,
			"expectedStatus":     datadogV1.MONITOROVERALLSTATES_OK,
			"expectedStatusList": []string{string(datadogV1.MONITOROVERALLSTATES_OK), string(datadogV1.MONITOROVERALLSTATES_NO_DATA)},
			"statusCheckMode":    statusCheckModeAtLeastOnce,
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"12349876"},
				"datadog.monitor.multi-alert": {"true"},
			},
		}),
	})
	attack := MonitorStatusCheckAction{}
	state := attack.NewEmptyState()

	// When
	result, err := attack.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Nil(t, err)
	require.Equal(t, int64(12349876), state.MonitorId)
	require.NotNil(t, state.Start)
	require.True(t, state.End.After(time.Now()))
	require.Equal(t, []string{"OK", "No Data"}, state.ExpectedStatus)
	require.Equal(t, statusCheckModeAtLeastOnce, state.StatusCheckMode)
	require.True(t, state.FailEarly) // defaults to true when not provided (non-breaking for old experiments)
}

func TestPrepareExtractsStateWithoutStatusCheck(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration": 1000 * 60,
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"12349876"},
				"datadog.monitor.multi-alert": {"true"},
			},
		}),
	})
	attack := MonitorStatusCheckAction{}
	state := attack.NewEmptyState()

	// When
	result, err := attack.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Nil(t, err)
	require.Equal(t, int64(12349876), state.MonitorId)
	require.NotNil(t, state.Start)
	require.True(t, state.End.After(time.Now()))
	require.Equal(t, []string{}, state.ExpectedStatus)
	require.Equal(t, state.StatusCheckMode, "")
}

func TestPrepareExtractsStateDeprecatedExpextedStatus(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration":        1000 * 60,
			"expectedStatus":  datadogV1.MONITOROVERALLSTATES_OK,
			"statusCheckMode": statusCheckModeAllTheTime,
			"failEarly":       false,
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"12349876"},
				"datadog.monitor.multi-alert": {"true"},
			},
		}),
	})
	attack := MonitorStatusCheckAction{}
	state := attack.NewEmptyState()

	// When
	result, err := attack.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Nil(t, err)
	require.Equal(t, int64(12349876), state.MonitorId)
	require.NotNil(t, state.Start)
	require.True(t, state.End.After(time.Now()))
	require.Equal(t, []string{"OK"}, state.ExpectedStatus)
	require.Equal(t, statusCheckModeAllTheTime, state.StatusCheckMode)
	require.False(t, state.FailEarly) // explicitly set to false in the config
}

func TestPrepareSupportsMissingExpectedStatus(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration": 1000 * 60,
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"12349876"},
				"datadog.monitor.multi-alert": {"true"},
			},
		}),
	})
	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()

	// When
	result, err := action.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Nil(t, err)
	require.Equal(t, int64(12349876), state.MonitorId)
	require.True(t, state.End.After(time.Now()))
	require.Empty(t, state.ExpectedStatus)
}

func TestPrepareReportsMonitorIdProblems(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration": 1000 * 60,
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"NOT AN INT"},
				"datadog.monitor.multi-alert": {"true"},
			},
		}),
	})
	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()

	// When
	result, err := action.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Equal(t, "Failed to parse monitor ID \"NOT AN INT\" as int64", err.Error())
}

func TestPrepareFailsWithMultiAlertFilterAndNoMultiAlertMonitor(t *testing.T) {
	// Given
	request := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Config: map[string]any{
			"duration": 1000 * 60,
			"multiAlertFilter": []any{
				map[string]any{"key": "deployment", "value": "foobar"},
			},
		},
		Target: new(action_kit_api.Target{
			Attributes: map[string][]string{
				"datadog.monitor.id":          {"12349876"},
				"datadog.monitor.multi-alert": {"false"},
			},
		}),
	})
	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()

	// When
	result, err := action.Prepare(context.TODO(), &state, request)

	// Then
	require.Nil(t, result)
	require.Equal(t, "Multi alert filter can only be used for monitors having a multi alert", err.Error())
}

func TestStatusReportsIssuesOnMissingMonitor(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{}, new(http.Response{
		StatusCode: 200,
	}), fmt.Errorf("intentional error"))

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute)
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, result)
	require.Contains(t, err.Error(), "Failed to retrieve monitor 1234 from Datadog")
}

func TestAllTheTimeSuccess(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1)
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_WARN)}
	state.StatusCheckMode = statusCheckModeAllTheTime

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "https://example.com")

	// Then
	require.Nil(t, result.State)
	require.Nil(t, err)
	require.True(t, result.Completed)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)
}

func TestAllTheTimeSuccessWithMultiAlertFilter(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_ALERT),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_ALERT),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1)
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_WARN)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.MultiAlertFilter = map[string]string{"namespace": "default"}

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "https://example.com")

	// Then
	require.Nil(t, result.State)
	require.Nil(t, err)
	require.True(t, result.Completed)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)
}

func TestAllTheTimeExpectationMismatch(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) // time not yet up - early exit
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.FailEarly = true

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) has status \"Warn\" whereas \"OK\" is expected", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)
}

func TestAllTheTimeExpectationMismatchWithMultiAlertFilter(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name: new("gateway pods ready"),
		Id:   new(int64(1234)),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) // time not yet up - early exit
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.MultiAlertFilter = map[string]string{"namespace": "default"}
	state.FailEarly = true

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) has status \"Warn\" whereas \"OK\" is expected", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234namespace:default;", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready with filter namespace:default", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)
}

func TestAllTheTimeFailAtEnd(t *testing.T) {
	// ----------------------------------------
	// First Call: Status deviates but time is not up - no error yet, deviation is remembered
	// ----------------------------------------
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) // time not yet up
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.FailEarly = false

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.False(t, result.Completed)
	require.Nil(t, result.Error) // does not fail early
	require.True(t, state.DeviationSeen)

	// ----------------------------------------
	// Second Call: Status recovered but a deviation was seen earlier and time is up - fails at the end
	// ----------------------------------------
	// Given
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()
	state.End = time.Now().Add(time.Minute * -1) // time is up

	// When
	result, err = monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.True(t, result.Completed)
	require.NotNil(t, result.Error)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) had status \"Warn\" whereas \"OK\" is expected", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
}

func TestAllTheTimeFailAtEndSucceedsWhenNeverDeviated(t *testing.T) {
	// Given - status is always as expected, time is up
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1) // time is up
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.FailEarly = false

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.True(t, result.Completed)
	require.Nil(t, result.Error)
	require.False(t, state.DeviationSeen)
}

func TestAtLeastOnceFailsOnUnknownStatus(t *testing.T) {
	// Given - the monitor never reports a determinable status (overall state is unknown -> no states)
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name: new("gateway pods ready"),
		Id:   new(int64(1234)),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1) // time is up
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then - an unknown status must not count as success, so the check fails at the end
	require.Nil(t, err)
	require.True(t, result.Completed)
	require.False(t, state.StatusCheckSuccess)
	require.NotNil(t, result.Error)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) didn't have status \"[OK]\" at least once", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
}

func TestAllTheTimeFailsOnUnknownStatus(t *testing.T) {
	// Given - the monitor never reports a determinable status (overall state is unknown -> no states)
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name: new("gateway pods ready"),
		Id:   new(int64(1234)),
	}, new(http.Response{
		StatusCode: 200,
	}), nil)

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) // time not yet up
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime
	state.FailEarly = true

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then - an unknown status deviates from the expected status
	require.Nil(t, err)
	require.NotNil(t, result.Error)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) has status \"Unknown\" whereas \"OK\" is expected", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
}

func TestAtLeastOnceSuccess(t *testing.T) {
	// ----------------------------------------
	// First Call: Status is not ok - StatusCheckSuccess in State is still false - no exit (End not yet reached)
	// ----------------------------------------
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) //time not yet up - no early exit if status is ok at least once
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.False(t, state.StatusCheckSuccess)
	require.Nil(t, result.Error)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)

	// ----------------------------------------
	// Second Call: Status is ok - StatusCheckSuccess in State is true - no exit (End not yet reached)
	// ----------------------------------------
	// Given
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	// When
	result, err = monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.True(t, state.StatusCheckSuccess)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)

	// ----------------------------------------
	// Thirds Call: Status is not ok - but StatusCheckSuccess in State was true (call 2) - successfully exit (End reached)
	// ----------------------------------------
	//Given
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()
	state.End = time.Now().Add(time.Minute * -1) //Simulate that the time has passed

	// When
	result, err = monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.True(t, result.Completed)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)
}

func TestAtLeastOnceSuccessWithMultiAlertFilter(t *testing.T) {
	// ----------------------------------------
	// First Call: Status is not ok - StatusCheckSuccess in State is still false - no exit (End not yet reached)
	// ----------------------------------------
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * 1) //time not yet up - no early exit if status is ok at least once
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce
	state.MultiAlertFilter = map[string]string{"namespace": "default"}

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.False(t, state.StatusCheckSuccess)
	require.Nil(t, result.Error)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234namespace:default;", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready with filter namespace:default", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)

	// ----------------------------------------
	// Second Call: Status is ok - StatusCheckSuccess in State is true - no exit (End not yet reached)
	// ----------------------------------------
	// Given
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	// When
	result, err = monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.False(t, result.Completed)
	require.True(t, state.StatusCheckSuccess)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)

	// ----------------------------------------
	// Thirds Call: Status is not ok - but StatusCheckSuccess in State was true (call 2) - successfully exit (End reached)
	// ----------------------------------------
	//Given
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()
	state.End = time.Now().Add(time.Minute * -1) //Simulate that the time has passed

	// When
	result, err = monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.True(t, result.Completed)
	require.Nil(t, result.Error)
	require.Len(t, *result.Metrics, 1)
}

func TestAtLeastOnceExpectationMismatch(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name:         new("gateway pods ready"),
		Id:           new(int64(1234)),
		OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1) //Simulate that the time has passed
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.True(t, result.Completed)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) didn't have status \"[OK]\" at least once", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)
}

func TestAtLeastOnceExpectationMismatchWithMultiAlertFilter(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).Return(datadogV1.Monitor{
		Name: new("gateway pods ready"),
		Id:   new(int64(1234)),
		State: new(datadogV1.MonitorState{
			Groups: map[string]datadogV1.MonitorStateGroup{
				"deployment:foo,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
				"deployment:bar,namespace:default": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_OK),
				},
				"deployment:foo,namespace:ignored": {
					Status: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
				},
			},
		}),
	}, new(http.Response{
		StatusCode: 200,
	}), nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1) //Simulate that the time has passed
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce
	state.MultiAlertFilter = map[string]string{"namespace": "default"}

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.True(t, result.Completed)
	require.Equal(t, "Monitor \"gateway pods ready\" (ID 1234, tags: <none>) didn't have status \"[OK]\" at least once", result.Error.Title)
	require.Contains(t, *result.Error.Status, action_kit_api.Failed)
	metric := (*result.Metrics)[0]
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, "1234namespace:default;", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway pods ready with filter namespace:default", metric.Metric["datadog.monitor.name"])
	require.NotNil(t, metric.Timestamp)
	require.Equal(t, float64(0), metric.Value)
}

func Test_Should_Retry_On_Error(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).
		Return(datadogV1.Monitor{}, new(http.Response{StatusCode: 500}), errors.New("500 Internal Server Error")).Once().
		Return(datadogV1.Monitor{}, new(http.Response{StatusCode: 500}), errors.New("500 Internal Server Error")).Once().
		Return(datadogV1.Monitor{
			Name:         new("gateway pods ready"),
			Id:           new(int64(1234)),
			OverallState: extutil.Ptr(datadogV1.MONITOROVERALLSTATES_WARN),
		},
			new(http.Response{StatusCode: 200}),
			nil).Once()

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute * -1) //Simulate that the time has passed
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAtLeastOnce

	// When
	result, err := monitorStatusCheckStatus(context.Background(), &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, err)
	require.Nil(t, result.State)
	require.True(t, result.Completed)
}

func Test_Should_Stop_Retrying_When_Context_Is_Done(t *testing.T) {
	// Given
	mockedApi := new(datadogGetMonitorClientMock)
	mockedApi.On("GetMonitor", mock.Anything, mock.Anything, mock.Anything).
		Return(datadogV1.Monitor{}, new(http.Response{StatusCode: 500}), errors.New("500 Internal Server Error"))

	action := MonitorStatusCheckAction{}
	state := action.NewEmptyState()
	state.MonitorId = 1234
	state.End = time.Now().Add(time.Minute)
	state.ExpectedStatus = []string{string(datadogV1.MONITOROVERALLSTATES_OK)}
	state.StatusCheckMode = statusCheckModeAllTheTime

	// The deadline expires before the first backoff elapses, mimicking the agent's Request-Timeout
	// running out mid-request.
	ctx, cancel := context.WithTimeout(context.Background(), getMonitorRetryBackoff/10)
	defer cancel()

	// When
	result, err := monitorStatusCheckStatus(ctx, &state, mockedApi, "http://example.com")

	// Then
	require.Nil(t, result)
	require.Error(t, err)
	// Only the first attempt is made - the loop gives up instead of burning the remaining budget.
	mockedApi.AssertNumberOfCalls(t, "GetMonitor", 1)
}

func TestCreateMetric(t *testing.T) {
	// Given
	now := time.Now()
	siteUrl := "https://app.datadoghq.eu"

	// When
	start := time.Date(2023, 7, 4, 13, 0, 0, 0, time.UTC)
	end := time.Date(2023, 7, 4, 13, 10, 0, 0, time.UTC)
	metric := toMetric(new(int64(42)), new("gateway readiness"), []string{string(datadogV1.MONITOROVERALLSTATES_ALERT)}, now, start, end, siteUrl, nil)

	// Then
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, float64(0), metric.Value)
	require.Equal(t, now, metric.Timestamp)
	require.Equal(t, "42", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway readiness", metric.Metric["datadog.monitor.name"])
	require.Equal(t, "danger", metric.Metric["state"])
	require.Equal(t, "Monitor status is: Alert", metric.Metric["tooltip"])
	require.Equal(t, "https://app.datadoghq.eu/monitors/42?from_ts=1688475600000&to_ts=1688476200000", metric.Metric["url"])
}

func TestCreateMetricOk(t *testing.T) {
	// Given
	now := time.Now()
	siteUrl := "https://app.datadoghq.eu"

	// When
	start := time.Date(2023, 7, 4, 13, 0, 0, 0, time.UTC)
	end := time.Date(2023, 7, 4, 13, 10, 0, 0, time.UTC)
	metric := toMetric(new(int64(42)), new("gateway readiness"), []string{string(datadogV1.MONITOROVERALLSTATES_OK)}, now, start, end, siteUrl, nil)

	// Then
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, float64(0), metric.Value)
	require.Equal(t, now, metric.Timestamp)
	require.Equal(t, "42", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway readiness", metric.Metric["datadog.monitor.name"])
	require.Equal(t, "success", metric.Metric["state"])
	require.Equal(t, "Monitor status is: OK", metric.Metric["tooltip"])
	require.Equal(t, "https://app.datadoghq.eu/monitors/42?from_ts=1688475600000&to_ts=1688476200000", metric.Metric["url"])
}

func TestCreateMetricForUnknownState(t *testing.T) {
	// Given
	now := time.Now()
	siteUrl := "https://app.datadoghq.eu"

	// When
	start := time.Date(2023, 7, 4, 13, 0, 0, 0, time.UTC)
	end := time.Date(2023, 7, 4, 13, 10, 0, 0, time.UTC)
	metric := toMetric(new(int64(42)), new("gateway readiness"), []string{}, now, start, end, siteUrl, nil)

	// Then
	require.Equal(t, "datadog_monitor_status", *metric.Name)
	require.Equal(t, float64(0), metric.Value)
	require.Equal(t, now, metric.Timestamp)
	require.Equal(t, "42", metric.Metric["datadog.monitor.id"])
	require.Equal(t, "gateway readiness", metric.Metric["datadog.monitor.name"])
	require.Equal(t, "warn", metric.Metric["state"])
	require.Equal(t, "Monitor status is: Unknown", metric.Metric["tooltip"])
	require.Equal(t, "https://app.datadoghq.eu/monitors/42?from_ts=1688475600000&to_ts=1688476200000", metric.Metric["url"])
}

func TestCreateMetricWithFilter(t *testing.T) {
	// Given
	now := time.Now()
	siteUrl := "https://app.datadoghq.eu"

	// When
	start := time.Date(2023, 7, 4, 13, 0, 0, 0, time.UTC)
	end := time.Date(2023, 7, 4, 13, 10, 0, 0, time.UTC)
	metric := toMetric(new(int64(42)), new("gateway readiness"), []string{string(datadogV1.MONITOROVERALLSTATES_ALERT)}, now, start, end, siteUrl, map[string]string{"deployment": "foo", "namespace": "bar"})

	// Then
	require.Equal(t, "https://app.datadoghq.eu/monitors/42?from_ts=1688475600000&to_ts=1688476200000&q=deployment%3Afoo%20AND%20namespace%3Abar", metric.Metric["url"])
}
