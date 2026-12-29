package clistats

import (
	"context"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
)

// The /metrics handler reads the field maps while the tools behind it add fields
// and counters. The maps are plain maps, so a request that lands while a field is
// added is a concurrent map read and write - a fatal error in Go, not a race the
// scheduler can shrug off.
func TestMetricsHandlerSurvivesFieldsAddedConcurrently(t *testing.T) {
	client, err := NewWithOptions(context.Background(), &DefaultOptions)
	if err != nil {
		t.Fatalf("NewWithOptions: %s", err)
	}
	client.AddCounter("requests", 1)
	client.AddStatic("startedAt", "now")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			rec := httptest.NewRecorder()
			client.metricsHandler(rec, httptest.NewRequest("GET", "/metrics", nil))
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			client.AddCounter(fmt.Sprintf("counter-%d", i%8), uint64(i))
			client.AddStatic(fmt.Sprintf("static-%d", i%8), i)
			client.AddDynamic(fmt.Sprintf("dynamic-%d", i%8), func(StatisticsClient) interface{} { return i })
			client.IncrementCounter("requests", 1)
		}
	}()

	wg.Wait()
}

// A dynamic callback is called by the handler, and it reads the client's own
// fields. Copying the callbacks out before running them keeps that read from
// deadlocking against the lock the handler holds.
func TestMetricsHandlerCallsCallbacksThatReadTheClient(t *testing.T) {
	client, err := NewWithOptions(context.Background(), &DefaultOptions)
	if err != nil {
		t.Fatalf("NewWithOptions: %s", err)
	}
	client.AddStatic("startedAt", "now")
	client.AddCounter("requests", 0)
	client.AddDynamic("elapsed", func(c StatisticsClient) interface{} {
		if _, ok := c.GetStatic("startedAt"); !ok {
			return "missing"
		}
		if _, ok := c.GetCounter("requests"); !ok {
			return "missing"
		}
		return "ok"
	})

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		client.metricsHandler(rec, httptest.NewRequest("GET", "/metrics", nil))
	}()
	select {
	case <-done:
	case <-timeAfter(t):
		t.Fatal("the metrics handler deadlocked on a callback that reads the client")
	}
	if body := rec.Body.String(); !contains(body, `"elapsed":"ok"`) {
		t.Fatalf("the callback did not run or could not read the client: %s", body)
	}
}
