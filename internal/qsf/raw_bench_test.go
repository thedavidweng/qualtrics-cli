package qsf

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func benchQSFData(b *testing.B) []byte {
	b.Helper()

	const questions = 200

	filler := strings.Repeat("x", 512)
	elements := make([]any, 0, questions+4)

	blocks := []any{
		map[string]any{
			"ID":          "BL_1",
			"Type":        "Standard",
			"Description": "Bench block",
			"BlockElements": []any{
				map[string]any{"Type": "Question", "QuestionID": "QID1"},
			},
		},
		map[string]any{
			"ID":   "BL_TRASH",
			"Type": "Trash",
		},
	}
	elements = append(elements,
		map[string]any{
			"Element": "BL",
			"Payload": blocks,
		},
		map[string]any{
			"Element": "FL",
			"Payload": map[string]any{"Type": "Root", "FlowID": "FL_1", "Flow": []any{}},
		},
		map[string]any{
			"Element": "SO",
			"Payload": map[string]any{"BackButton": "false", "SurveyTermination": "DefaultMessage"},
		},
	)

	for i := 0; i < questions; i++ {
		qid := fmt.Sprintf("QID%d", i+1)
		elements = append(elements, map[string]any{
			"Element":          "SQ",
			"PrimaryAttribute": qid,
			"Payload": map[string]any{
				"QuestionID":           qid,
				"QuestionText":         filler,
				"QuestionType":         "MC",
				"Selector":             "SAVR",
				"DataExportTag":        qid,
				"Validation":           map[string]any{"Settings": map[string]any{"ForceResponse": "ON", "Type": "None"}},
				"GradingData":          []any{},
				"Language":             []any{},
				"Answers":              map[string]any{"1": map[string]any{"Display": filler}},
				"ChoiceDataExportTags": false,
			},
		})
	}

	doc := map[string]any{
		"SurveyEntry": map[string]any{
			"SurveyID":       "SV_bench",
			"SurveyName":     "Benchmark Survey",
			"SurveyLanguage": "EN",
		},
		"SurveyElements": elements,
	}

	data, err := json.Marshal(doc)
	if err != nil {
		b.Fatal(err)
	}
	return data
}

func BenchmarkSummarizeQSF(b *testing.B) {
	data := benchQSFData(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := SummarizeQSF(data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkConvertQSFToDefinition(b *testing.B) {
	data := benchQSFData(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ConvertQSFToDefinition(data); err != nil {
			b.Fatal(err)
		}
	}
}
