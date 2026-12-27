package qualtrics

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thedavidweng/qualtrics-cli/internal/testutil"
)

// Regression: mailing-list contacts paginate via nextPage URLs carrying a
// continuation cursor. The client must propagate that cursor verbatim or the
// walk repeats page one forever / terminates early.
func TestListContactsPropagatesContinuationCursor(t *testing.T) {
	var mu sync.Mutex
	seen := []string{}
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		seen = append(seen, r.URL.RawQuery)
		mu.Unlock()
		switch r.URL.Query().Get("skipToken") {
		case "":
			return testutil.JSONResponse(200, `{"result":{"elements":[{"contactId":"C_1"}],"nextPage":"https://pdx1.qualtrics.com/API/v3/directories/d/mailinglists/ml/contacts?skipToken=abc123"}}`), nil
		case "abc123":
			return testutil.JSONResponse(200, `{"result":{"elements":[{"contactId":"C_2"}],"nextPage":"https://pdx1.qualtrics.com/API/v3/directories/d/mailinglists/ml/contacts?skipToken=def456"}}`), nil
		default:
			return testutil.JSONResponse(200, `{"result":{"elements":[{"contactId":"C_3"}]}}`), nil
		}
	})

	items, err := CollectAll(context.Background(), func(ctx context.Context, opts ListOptions) (Page[Contact], error) {
		return client.ListContacts(ctx, "d", "ml", opts)
	}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("collected %d contacts, want 3", len(items))
	}
	ids := []string{items[0].ContactID, items[1].ContactID, items[2].ContactID}
	if ids[0] != "C_1" || ids[1] != "C_2" || ids[2] != "C_3" {
		t.Fatalf("order = %v", ids)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 3 {
		t.Fatalf("requests = %d, want 3: %v", len(seen), seen)
	}
	if !strings.Contains(seen[1], "skipToken=abc123") {
		t.Fatalf("second request missing propagated cursor: %q", seen[1])
	}
	if !strings.Contains(seen[2], "skipToken=def456") {
		t.Fatalf("third request missing propagated cursor: %q", seen[2])
	}
}

func TestContinuationTokenFieldIsPropagated(t *testing.T) {
	var mu sync.Mutex
	seen := []string{}
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		seen = append(seen, r.URL.RawQuery)
		mu.Unlock()
		switch r.URL.Query().Get("continuationToken") {
		case "":
			return testutil.JSONResponse(200, `{"result":{"elements":[{"SurveyID":"SV_1"}],"continuationToken":"tok1"}}`), nil
		case "tok1":
			return testutil.JSONResponse(200, `{"result":{"elements":[{"SurveyID":"SV_2"}]}}`), nil
		default:
			return testutil.JSONResponse(200, `{"result":{"elements":[]}}`), nil
		}
	})

	items, err := CollectAll(context.Background(), client.ListSurveys, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("collected %d", len(items))
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || !strings.Contains(seen[1], "continuationToken=tok1") {
		t.Fatalf("requests = %v", seen)
	}
}

func TestNonAdvancingCursorStops(t *testing.T) {
	var calls int32
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return testutil.JSONResponse(200, `{"result":{"elements":[{"SurveyID":"SV_1"}],"nextPage":"https://pdx1.qualtrics.com/API/v3/surveys?limit=100"}}`), nil
	})

	items, err := CollectAll(context.Background(), client.ListSurveys, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("collected %d", len(items))
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls = %d, want 1 (non-advancing cursor must stop the walk)", calls)
	}
}

func TestMalformedCursorStops(t *testing.T) {
	var calls int32
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return testutil.JSONResponse(200, `{"result":{"elements":[{"SurveyID":"SV_1"}],"nextPage":"https://evil.example.com/unrelated?offset=100"}}`), nil
	})

	items, err := CollectAll(context.Background(), client.ListSurveys, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("collected %d", len(items))
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls = %d, want 1 (off-base cursor must not be followed)", calls)
	}
}

func TestPathWithQueryFormatsOffsetAndLimit(t *testing.T) {
	if got := pathWithQuery("/surveys", ListOptions{Offset: 20, Limit: 100}); got != "/surveys?limit=100&offset=20" {
		t.Fatalf("pathWithQuery both = %q", got)
	}
	if got := pathWithQuery("/surveys", ListOptions{Offset: 20}); got != "/surveys?offset=20" {
		t.Fatalf("pathWithQuery offset = %q", got)
	}
	if got := pathWithQuery("/surveys", ListOptions{Limit: 100}); got != "/surveys?limit=100" {
		t.Fatalf("pathWithQuery limit = %q", got)
	}
}

func TestInterpretNextPageFallsBackWhenBaseURLMutated(t *testing.T) {
	client := NewClient("https://pdx1.qualtrics.com/API/v3", "tok", time.Second)
	client.BaseURL = "https://pdx1.qualtrics.com/API/v4"
	follow, numeric, offset := interpretNextPage(client, "https://pdx1.qualtrics.com/API/v4/surveys?offset=20")
	if follow != "/surveys?offset=20" || !numeric || offset != 20 {
		t.Fatalf("follow=%q numeric=%v offset=%d", follow, numeric, offset)
	}
}

func TestParallelCollectPreservesOrder(t *testing.T) {
	const (
		pages    = 23
		pageSize = 5
	)
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		offset := 0
		if raw := r.URL.Query().Get("offset"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil {
				offset = n
			}
		}
		if offset >= pages*pageSize {
			return testutil.JSONResponse(200, `{"result":{"elements":[]}}`), nil
		}
		var sb strings.Builder
		sb.WriteString(`{"result":{"elements":[`)
		for i := 0; i < pageSize && offset+i < pages*pageSize; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			fmt.Fprintf(&sb, `{"SurveyID":"SV_%04d"}`, offset+i)
		}
		sb.WriteString(`]`)
		if offset+pageSize < pages*pageSize {
			fmt.Fprintf(&sb, `,"nextPage":"https://pdx1.qualtrics.com/API/v3/surveys?offset=%d"`, offset+pageSize)
		}
		sb.WriteString(`}}`)
		return testutil.JSONResponse(200, sb.String()), nil
	})

	items, err := CollectAll(context.Background(), client.ListSurveys, pageSize)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != pages*pageSize {
		t.Fatalf("collected %d, want %d", len(items), pages*pageSize)
	}
	for i, s := range items {
		want := fmt.Sprintf("SV_%04d", i)
		if s.SurveyID != want {
			t.Fatalf("position %d: got %s, want %s (order not preserved)", i, s.SurveyID, want)
		}
	}
}

func TestParallelCollectFirstErrorCancels(t *testing.T) {
	boom := fmt.Errorf("boom")
	fetch := func(ctx context.Context, opts ListOptions) (Page[int], error) {
		if opts.Offset == 0 {
			return NewPage([]int{0}, 100, 10), nil
		}
		if opts.Offset == 30 {
			return Page[int]{}, boom
		}
		select {
		case <-ctx.Done():
			return Page[int]{}, ctx.Err()
		case <-time.After(200 * time.Millisecond):
			return NewPage([]int{opts.Offset}, 100, opts.Offset+10), nil
		}
	}
	start := time.Now()
	_, err := CollectAll(context.Background(), fetch, 10)
	if err == nil {
		t.Fatal("expected error")
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("walk did not cancel promptly: %v", elapsed)
	}
}

func TestCollectAllNoGoroutineLeaks(t *testing.T) {
	fetch := func(ctx context.Context, opts ListOptions) (Page[int], error) {
		if opts.Offset >= 50 {
			return NewPage([]int{}, 0, -1), nil
		}
		return NewPage([]int{opts.Offset}, 0, opts.Offset+10), nil
	}
	before := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		if _, err := CollectAll(context.Background(), fetch, 10); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("goroutine leak: before=%d after=%d", before, after)
	}
}
