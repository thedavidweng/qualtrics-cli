package qsf

import (
	"bytes"
	"encoding/json"
	"math/rand"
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
		err := scanDoc([]byte(tc.in))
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

func TestAppendJSONStringMatchesEncodingJSON(t *testing.T) {
	cases := []string{
		"",
		"plain ASCII key",
		"quote\"backslash\\slash/",
		"html<&>chars",
		"line\ntab\tnul\x00del\x7f",
		"unicode é😀\u2028\u2029",
		string([]byte{'a', 0xff, 'b', 0x80}),
	}
	for _, s := range cases {
		want, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if got := appendJSONString(nil, s); !bytes.Equal(got, want) {
			t.Fatalf("appendJSONString(%q) = %q, want %q", s, got, want)
		}
	}

	r := rand.New(rand.NewSource(2))
	for iter := 0; iter < 10000; iter++ {
		buf := make([]byte, r.Intn(24))
		for i := range buf {
			buf[i] = byte(r.Intn(256))
		}
		s := string(buf)
		want, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if got := appendJSONString(nil, s); !bytes.Equal(got, want) {
			t.Fatalf("appendJSONString random %q = %q, want %q", s, got, want)
		}
	}
}

func TestScanZeroCopyRoundTrip(t *testing.T) {
	input := []byte(`{"SurveyEntry": {"SurveyID": "SV_x"}, "SurveyElements": [{"Element": "SQ", "Payload": {"QuestionID": "QID1"}}]}`)
	var payloads [][]byte
	entry, err := scanQSFDocument(input, func(el qsfElement) bool {
		payloads = append(payloads, el.payload)
		return true
	})
	if err != nil {
		t.Fatalf("scanQSFDocument: %v", err)
	}
	if entry.SurveyID != "SV_x" {
		t.Fatalf("entry: %+v", entry)
	}
	if len(payloads) != 1 || string(payloads[0]) != `{"QuestionID": "QID1"}` {
		t.Fatalf("payloads: %q", payloads)
	}
	// Payload slices must alias the input exactly so payloads never copy.
	if len(payloads) == 1 && &payloads[0][0] != &input[bytes.Index(input, payloads[0])] {
		t.Fatal("payload slice does not alias input")
	}
}

func TestScanDocMatchesJSONValid(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	alphabet := []byte(`{}[]",:\0123456789truefalsn` + " \t\n")
	for iter := 0; iter < 100000; iter++ {
		n := r.Intn(14) + 1
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = alphabet[r.Intn(len(alphabet))]
		}
		err := scanDoc(buf)
		if (err == nil) != json.Valid(buf) {
			t.Fatalf("mismatch on %q: scan=%v json.Valid=%v", buf, err == nil, json.Valid(buf))
		}
	}
}

func TestScanQSFDocumentAcceptsNullRoot(t *testing.T) {
	for _, in := range []string{"null", "  null\n", "\tnull"} {
		called := false
		_, err := scanQSFDocument([]byte(in), func(el qsfElement) bool {
			called = true
			return true
		})
		if err != nil {
			t.Fatalf("null root %q should scan as empty document: %v", in, err)
		}
		if called {
			t.Fatalf("null root %q yielded elements", in)
		}
	}
	for _, in := range []string{"true", "5", "[]", `""`} {
		if _, err := scanQSFDocument([]byte(in), func(el qsfElement) bool { return true }); err == nil {
			t.Fatalf("non-object root %q must be rejected", in)
		}
	}
}
