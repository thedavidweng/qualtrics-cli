package qualtrics

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/thedavidweng/qualtrics-cli/internal/testutil"
)

func buildLargeEnvelope(elements int) string {
	var sb strings.Builder
	sb.WriteString(`{"result":{"elements":[`)
	for i := 0; i < elements; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `{"SurveyID":"SV_%06d","SurveyName":"Benchmark survey number %06d with a reasonably long name","OwnerID":"UR_owner","BrandID":"brand","DivisionID":"DV_0","SurveyStatus":"Active","CreationDate":"2026-01-01T00:00:00Z","LastModified":"2026-06-01T00:00:00Z","LastAccessed":"2026-06-02T00:00:00Z"}`, i, i)
	}
	sb.WriteString(`]},"meta":{"httpStatus":"200 - OK","requestId":"req-bench"}}`)
	return sb.String()
}

// BenchmarkDoDecodeLargeEnvelope measures decode cost of a multi-megabyte
// list envelope through Client.Do.
func BenchmarkDoDecodeLargeEnvelope(b *testing.B) {
	body := buildLargeEnvelope(4000)
	b.Logf("envelope bytes: %d", len(body))
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		return testutil.JSONResponse(200, body), nil
	})
	client := NewClient("https://pdx1.qualtrics.com/API/v3", "tok", 30*time.Second)
	client.HTTP.Transport = transport

	type surveyList struct {
		Elements []Survey `json:"elements"`
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var out surveyList
		if err := client.Do(context.Background(), "GET", "/surveys", nil, &out); err != nil {
			b.Fatal(err)
		}
		if len(out.Elements) != 4000 {
			b.Fatalf("elements = %d", len(out.Elements))
		}
	}
}
