package streams

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/AlexxIT/go2rtc/pkg/core"
)

func TestPreloadRetriesUntilSourceIsOnline(t *testing.T) {
	resetTestStreams(t)

	synctest.Test(t, func(t *testing.T) {
		s := newPreloadTestStream("retry", nil)
		dial := handlers["preloadtest-retry"]
		dials := 0
		HandleFunc("preloadtest-retry", func(source string) (core.Producer, error) {
			if dials++; dials <= 2 {
				return nil, errors.New("source offline")
			}
			return dial(source)
		})
		defer func() { _ = DelPreload("retry") }()

		addPreloadRetry("retry", "video", []time.Duration{time.Second})

		if dials != 3 {
			t.Fatalf("dials = %d, want 3", dials)
		}
		if GetPreloads()["retry"] == nil || len(s.consumers) != 1 {
			t.Fatal("preload missing after the source came online")
		}
	})
}

func TestPreloadRetryStopsForMissingStream(t *testing.T) {
	resetTestStreams(t)

	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		addPreloadRetry("missing", "video", []time.Duration{time.Second})
		if waited := time.Since(start); waited != 0 {
			t.Fatalf("preload retried a missing stream for %v", waited)
		}
	})
}
