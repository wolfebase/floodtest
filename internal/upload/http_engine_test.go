package upload

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

type countingStats struct{ n atomic.Int64 }

func (c *countingStats) AddUploadBytes(n int64) { c.n.Add(n) }

// TestUploadToSucceedsWhenRateLimitBelowWriteBuffer guards against a
// rate-limiter misconfiguration that silently breaks every upload.
//
// uploadTo sizes the token bucket's burst from the per-stream byte budget but
// writes in fixed 256 KB blocks. rate.Limiter.WaitN fails immediately whenever
// n exceeds the burst, so any per-stream budget under 256 KB/s made the writer
// goroutine abort before writing a single byte. The pipe then closed cleanly at
// zero bytes while the request still advertised Content-Length: chunkSize,
// producing an endless "ContentLength=N with Body length 0" retry loop.
func TestUploadToSucceedsWhenRateLimitBelowWriteBuffer(t *testing.T) {
	var received atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		received.Add(n)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	const chunkSize = 256 << 10 // one full write buffer
	// 200 KB/s across a single stream => per-stream burst < the 256 KB block.
	const rateLimitBps = 200 * 1000

	list := NewUploadServerList([]string{srv.URL})
	e := NewHTTPEngine(list, 1, chunkSize, rateLimitBps)
	stats := &countingStats{}
	e.SetStatsCollector(stats)
	e.client = e.httpClient()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buf := make([]byte, 256*1024)
	if err := e.uploadTo(ctx, e.client, srv.URL, buf); err != nil {
		t.Fatalf("uploadTo returned error at a sub-buffer rate limit: %v", err)
	}

	if got := received.Load(); got != chunkSize {
		t.Errorf("server received %d bytes, want %d", got, chunkSize)
	}
	if got := stats.n.Load(); got != chunkSize {
		t.Errorf("stats recorded %d bytes, want %d", got, chunkSize)
	}
}

// TestUploadToRespectsRateLimit verifies the limiter still throttles after the
// burst fix, so the repair does not simply disable rate limiting.
func TestUploadToRespectsRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	const chunkSize = 512 << 10
	const rateLimitBps = 512 * 1024 // one chunk per second

	list := NewUploadServerList([]string{srv.URL})
	e := NewHTTPEngine(list, 1, chunkSize, rateLimitBps)
	e.SetStatsCollector(&countingStats{})
	e.client = e.httpClient()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buf := make([]byte, 256*1024)
	start := time.Now()
	if err := e.uploadTo(ctx, e.client, srv.URL, buf); err != nil {
		t.Fatalf("uploadTo: %v", err)
	}
	// The limiter starts with a full bucket, so only the bytes beyond the
	// initial burst are delayed. Anything under ~250ms means no throttling ran.
	if elapsed := time.Since(start); elapsed < 250*time.Millisecond {
		t.Errorf("upload finished in %v, expected the rate limiter to slow it down", elapsed)
	}
}

func TestLimitedChunk(t *testing.T) {
	tests := []struct {
		name  string
		burst int
		want  int64
		out   int64
	}{
		{"nil limiter passes through", 0, 262144, 262144},
		{"burst smaller than request clamps", 200000, 262144, 200000},
		{"burst larger than request unchanged", 1 << 20, 262144, 262144},
		{"burst equal to request unchanged", 262144, 262144, 262144},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var lim *rate.Limiter
			if tc.burst > 0 {
				lim = rate.NewLimiter(rate.Limit(tc.burst), tc.burst)
			}
			if got := limitedChunk(lim, tc.want); got != tc.out {
				t.Errorf("limitedChunk(burst=%d, want=%d) = %d, want %d", tc.burst, tc.want, got, tc.out)
			}
		})
	}
}
