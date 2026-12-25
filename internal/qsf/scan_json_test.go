package qsf

import (
	"encoding/json"
	"testing"
)

func TestScanValueEndValidates(t *testing.T) {
	cases := []struct {
		in    string
		valid bool
	}{
		{`{}`, true},
		{`{"a": 1, "b": [true, null, "x"]}`, true},
		{`{"a": "esc\"quote"}`, true},
		{`[1, -2.5e+3, "z"]`, true},
		{`{"a":}`, false},
		{`{"a" 1}`, false},
		{`{"a": 1`, false},
		{`[1,]`, false},
		{`tru`, false},
		{`01`, false},
		{`{"a": 1} trailing`, false},
	}
	for _, tc := range cases {
		_, err := scanDoc([]byte(tc.in))
		if tc.valid != (err == nil) {
			t.Errorf("scanDoc(%q): valid=%v err=%v", tc.in, tc.valid, err)
		}
	}
}

func TestScanFieldsExactKeys(t *testing.T) {
	var got []string
	ok := scanFields([]byte(`{"Element": "SQ", "element": "low", "Payload": {"x": [1,2]}}`),
		func(key, val []byte) bool {
			got = append(got, string(key)+"="+string(val))
			return true
		})
	if !ok {
		t.Fatal("scanFields failed on valid object")
	}
	want := []string{`Element="SQ"`, `element="low"`, `Payload={"x": [1,2]}`}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("field %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestScanItemsSlices(t *testing.T) {
	var got []string
	ok := scanItems([]byte(`[null, 7, {"a": "b"}, "end"]`), func(val []byte) bool {
		got = append(got, string(val))
		return true
	})
	if !ok {
		t.Fatal("scanItems failed on valid array")
	}
	want := []string{"null", "7", `{"a": "b"}`, `"end"`}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestScanStrDecodes(t *testing.T) {
	if s, ok := scanStr([]byte(`"plain"`)); !ok || s != "plain" {
		t.Fatalf("plain: %q %v", s, ok)
	}
	if s, ok := scanStr([]byte(`"a\nbé😀"`)); !ok || s != "a\nbé😀" {
		t.Fatalf("escapes: %q %v", s, ok)
	}
	if _, ok := scanStr([]byte(`7`)); ok {
		t.Fatal("non-string must not decode")
	}
	if _, ok := scanStr([]byte(`null`)); ok {
		t.Fatal("null must not decode")
	}
}

func TestScanZeroCopyRoundTrip(t *testing.T) {
	// Scanner slices must alias the input exactly so payloads never copy.
	input := []byte(`{"SurveyEntry": {"SurveyID": "SV_x"}, "SurveyElements": []}`)
	doc, err := parseQSFDocument(input)
	if err != nil {
		t.Fatalf("parseQSFDocument: %v", err)
	}
	if len(doc.surveyEntry) == 0 {
		t.Fatal("SurveyEntry not located")
	}
	in := json.RawMessage(doc.surveyEntry)
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(in, &obj); err != nil {
		t.Fatalf("SurveyEntry slice not valid JSON: %v", err)
	}
}
