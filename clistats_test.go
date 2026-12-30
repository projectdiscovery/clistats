package clistats

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExampleDynamicCallbackRps(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	client.AddCounter("requests", 1000)
	client.AddStatic("startTime", time.Now())

	requests, ok := client.GetCounter("requests")
	require.True(t, ok)
	start, ok := client.GetStatic("startTime")
	require.True(t, ok)
	startTime := start.(time.Time)
	rps := float64(requests) / time.Since(startTime).Seconds()
	require.True(t, rps > 0)
}

func TestDynamicCallback_Elapsedtime(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	client.AddStatic("startTime", time.Now())

	time.Sleep(time.Second)

	start, ok := client.GetStatic("startTime")
	require.True(t, ok)
	startTime := start.(time.Time)

	elapsed := time.Since(startTime).Seconds()
	require.True(t, elapsed > 0)
}

func TestStartMultipleTimes(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	for i := 1; i <= 2; i++ {
		err = client.Start()
		require.Nil(t, err)

		err = client.Stop()
		require.Nil(t, err)
	}
}

func TestStartMultipleTimesWithoutStopping(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	for i := 1; i <= 2; i++ {
		err = client.Start()

		if i == 1 {
			require.Nil(t, err)
		} else {
			require.NotNil(t, err)
		}
	}

	err = client.Stop()
	require.Nil(t, err)
}

func TestMetricsHandlerPercentWithZeroTotal(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	client.AddCounter("requests", 100)
	client.AddCounter("total", 0)
	client.AddStatic("startedAt", time.Now())

	recorder := httptest.NewRecorder()
	client.metricsHandler(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	require.Equal(t, http.StatusOK, recorder.Code)

	items := make(map[string]interface{})
	require.Nil(t, json.Unmarshal(recorder.Body.Bytes(), &items))
	require.Equal(t, "0", items["percent"])
}

func TestMetricsHandlerKeepsCallerFields(t *testing.T) {
	client, err := New()
	require.Nil(t, err)

	client.AddCounter("requests", 100)
	client.AddCounter("total", 400)
	client.AddStatic("startedAt", time.Now().Add(-10*time.Second))
	client.AddDynamic("percent", func(StatisticsClient) interface{} { return "50" })
	client.AddDynamic("rps", func(StatisticsClient) interface{} { return "7" })
	client.AddDynamic("duration", func(StatisticsClient) interface{} { return "0:01:00" })

	recorder := httptest.NewRecorder()
	client.metricsHandler(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	require.Equal(t, http.StatusOK, recorder.Code)

	items := make(map[string]interface{})
	require.Nil(t, json.Unmarshal(recorder.Body.Bytes(), &items))
	require.Equal(t, "50", items["percent"])
	require.Equal(t, "7", items["rps"])
	require.Equal(t, "0:01:00", items["duration"])
}

func TestStartAndGetStatResponseWithIPv6ListenHost(t *testing.T) {
	for _, listenHost := range []string{"::1", "[::1]"} {
		t.Run(listenHost, func(t *testing.T) {
			ln, err := net.Listen("tcp", "[::1]:0")
			if err != nil {
				t.Skipf("IPv6 loopback not available: %v", err)
			}
			port := ln.Addr().(*net.TCPAddr).Port
			require.Nil(t, ln.Close())

			client, err := NewWithOptions(context.Background(), &Options{ListenHost: listenHost, ListenPort: port, Web: true})
			require.Nil(t, err)
			client.AddCounter("requests", 7)

			require.Nil(t, client.Start())
			defer func() {
				require.Nil(t, client.Stop())
			}()

			type result struct {
				response string
				err      error
			}
			results := make(chan result, 1)
			client.GetStatResponse(10*time.Millisecond, func(response string, err error) error {
				results <- result{response: response, err: err}
				return errors.New("done")
			})

			select {
			case res := <-results:
				require.Nil(t, res.err)
				items := make(map[string]interface{})
				require.Nil(t, json.Unmarshal([]byte(res.response), &items))
				require.Equal(t, float64(7), items["requests"])
			case <-time.After(5 * time.Second):
				t.Fatal("no /metrics response")
			}
		})
	}
}
