package qualtrics

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func BenchmarkPathWithQuery(b *testing.B) {
	opts := ListOptions{Offset: 123456, Limit: 100}
	var sink string
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = pathWithQuery("/directories/d/mailinglists/ml/contacts", opts)
	}
	if sink == "" {
		b.Fatal("empty path")
	}
}

// BenchmarkCollectAllOffsetLatency measures end-to-end latency of walking 64
// numeric-offset pages when each page fetch takes 25ms.
func BenchmarkCollectAllOffsetLatency(b *testing.B) {
	const (
		pages    = 64
		pageSize = 10
		latency  = 25 * time.Millisecond
	)
	fetch := func(ctx context.Context, opts ListOptions) (Page[int], error) {
		select {
		case <-ctx.Done():
			return Page[int]{}, ctx.Err()
		case <-time.After(latency):
		}
		start := opts.Offset
		if start >= pages*pageSize {
			return NewPage([]int{}, 0, -1), nil
		}
		items := make([]int, 0, pageSize)
		for i := 0; i < pageSize; i++ {
			items = append(items, start+i)
		}
		next := -1
		if start+pageSize < pages*pageSize {
			next = start + pageSize
		}
		return NewPage(items, pages*pageSize, next), nil
	}
	var sink atomic.Int64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := CollectAll(context.Background(), fetch, pageSize)
		if err != nil {
			b.Fatal(err)
		}
		sink.Store(int64(len(items)))
	}
	if sink.Load() != pages*pageSize {
		b.Fatalf("collected %d items, want %d", sink.Load(), pages*pageSize)
	}
}
