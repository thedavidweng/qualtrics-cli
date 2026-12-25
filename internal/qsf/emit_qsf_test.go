package qsf

import (
	"encoding/json"
	"strings"
	"testing"
)

func emitCountLikertRows(spec *SurveySpec) int {
	n := 0
	for _, b := range spec.Blocks {
		for _, q := range b.Questions {
			if q.Type == "likert" {
				n += len(q.Rows)
			}
		}
	}
	return n
}

func marshalSurveySpec(t *testing.T, spec *SurveySpec) string {
	t.Helper()
	// Warnings are the intended output channel of BuildQSF (pinned by
	// TestUnresolvedLabelWarning); structural idempotency covers everything else.
	shadow := *spec
	shadow.Warnings = nil
	data, err := json.Marshal(&shadow)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBuildQSFIdempotent(t *testing.T) {
	src := `---
title: T
---

# B

## How important is this? [likert]* @imp
scale: Low, High
- Speed [SPEED]
- Quality

## Second? [mc]
show-if: @imp/1 Selected
skip-if: 1 Selected → ENDOFSURVEY
- Z

# C
loop-from: @imp
branch-if: @ghost/1 Selected

## Third? [mc]
carry-from: @imp
- A
`
	spec, err := ParseSurvey(src)
	if err != nil {
		t.Fatal(err)
	}

	before := marshalSurveySpec(t, spec)
	warningsBefore := len(spec.Warnings)
	likertRows := emitCountLikertRows(spec)

	first, err := BuildQSF(spec)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildQSF(spec)
	if err != nil {
		t.Fatal(err)
	}

	// Structural input must not change: no likert expansion in place, no
	// reference rewriting on the caller's spec.
	after := marshalSurveySpec(t, spec)
	if before != after {
		t.Fatalf("spec mutated by BuildQSF\nbefore: %s\nafter:  %s", before, after)
	}
	if emitCountLikertRows(spec) != likertRows {
		t.Fatal("likert rows changed in caller spec")
	}
	q := spec.Blocks[0].Questions[1]
	if q.DisplayLogic == nil || !strings.HasPrefix(q.DisplayLogic.QID, "@") {
		t.Fatalf("caller display logic rewritten: %+v", q.DisplayLogic)
	}
	if spec.Blocks[1].LoopFrom != "@imp" {
		t.Fatalf("caller loop-from rewritten: %s", spec.Blocks[1].LoopFrom)
	}

	// No duplicated warnings across the two builds.
	if len(spec.Warnings) != warningsBefore+1 {
		t.Fatalf("warnings = %v (before %d)", spec.Warnings, warningsBefore)
	}

	// Both outputs must carry the expanded likert questions.
	for i, doc := range []map[string]any{first, second} {
		count := 0
		elements, ok := doc["SurveyElements"].([]any)
		if !ok {
			t.Fatal("missing SurveyElements")
		}
		for _, el := range elements {
			m, ok := el.(map[string]any)
			if !ok {
				t.Fatal("bad element shape")
			}
			if m["Element"] == "SQ" {
				count++
			}
		}
		if count != 4 {
			t.Fatalf("build %d: SQ count = %d, want 4 (2 likert rows + 2 questions)", i+1, count)
		}
	}

	// Resolved output uses QID references, not labels.
	p := sqPayload(t, first, "QID3")
	dl, ok := p["DisplayLogic"].(map[string]any)
	if !ok {
		t.Fatal("missing display logic on QID3")
	}
	outer, ok := dl["0"].(map[string]any)
	if !ok {
		t.Fatal("bad display logic shape")
	}
	inner, ok := outer["0"].(map[string]any)
	if !ok {
		t.Fatal("bad display logic inner shape")
	}
	if inner["QuestionID"] != "QID1" {
		t.Fatalf("display logic QuestionID = %v, want QID1 (first likert row)", inner["QuestionID"])
	}
}

func TestBuildQSFDoubleCallSameShape(t *testing.T) {
	spec, err := ParseSurvey(sampleSurvey)
	if err != nil {
		t.Fatal(err)
	}
	first, err := BuildQSF(spec)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildQSF(spec)
	if err != nil {
		t.Fatal(err)
	}
	norm := func(doc map[string]any) int {
		elements, ok := doc["SurveyElements"].([]any)
		if !ok {
			t.Fatal("missing SurveyElements")
		}
		return len(elements)
	}
	if norm(first) != norm(second) {
		t.Fatalf("element counts differ: %d vs %d", norm(first), norm(second))
	}
}
