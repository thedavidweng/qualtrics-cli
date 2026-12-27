package qualtrics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/thedavidweng/qualtrics-cli/internal/testutil"
)

func TestGetDefinitionParsesBlocks(t *testing.T) {
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		return testutil.JSONResponse(200, fixture(t, "definition.json")), nil
	})

	def, err := client.GetDefinition(context.Background(), "SV_1")
	if err != nil {
		t.Fatal(err)
	}
	summary := def.Summary()
	if summary["blocks"] != 2 {
		t.Fatalf("blocks = %v", summary["blocks"])
	}
	if summary["questions"] != 3 {
		t.Fatalf("questions = %v", summary["questions"])
	}
	perBlock, _ := summary["per_block"].([]map[string]any)
	if len(perBlock) != 2 {
		t.Fatalf("per_block = %+v", perBlock)
	}
}

func TestListQuestionsAcceptsArrayAndMap(t *testing.T) {
	bodies := []string{
		fixture(t, "questions_array.json"),
		fixture(t, "questions_map.json"),
	}
	for _, body := range bodies {
		client := stub(t, func(r *http.Request) (*http.Response, error) {
			return testutil.JSONResponse(200, body), nil
		})
		questions, err := client.ListQuestions(context.Background(), "SV_1")
		if err != nil {
			t.Fatal(err)
		}
		if len(questions) != 1 || questions[0].QuestionID != "QID1" {
			t.Fatalf("questions = %+v", questions)
		}
	}
}

func TestCreateQuestionEscapesBlockID(t *testing.T) {
	var rawQuery string
	client := stub(t, func(r *http.Request) (*http.Response, error) {
		rawQuery = r.URL.RawQuery
		return testutil.JSONResponse(200, `{"result":{"QuestionID":"QID1"}}`), nil
	})

	_, err := client.CreateQuestion(context.Background(), "SV_1", "block id/?", json.RawMessage(`{"QuestionText":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	if rawQuery != "blockId=block+id%2F%3F" {
		t.Fatalf("raw query = %q", rawQuery)
	}
}

func BenchmarkDecodeQuestionsMap(b *testing.B) {
	var sb strings.Builder
	sb.WriteByte('{')
	for i := 0; i < 500; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `"QID%04d":{"QuestionText":"Benchmark question %04d","QuestionType":"MC","Selector":"SAVR","DataExportTag":"q%d"}`, i, i, i)
	}
	sb.WriteByte('}')
	raw := []byte(sb.String())
	b.ReportAllocs()
	b.SetBytes(int64(len(raw)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		questions, err := decodeQuestions(raw)
		if err != nil {
			b.Fatal(err)
		}
		if len(questions) != 500 {
			b.Fatalf("questions = %d", len(questions))
		}
	}
}
