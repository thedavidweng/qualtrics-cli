package qsf

import (
	"testing"
)

func TestParseQuestionHeader(t *testing.T) {
	cases := []struct {
		line     string
		text     string
		qtype    string
		required bool
		label    string
		ok       bool
	}{
		{"## What is your age? [mc]", "What is your age?", "mc", false, "", true},
		{"## What is your age? [mc]*", "What is your age?", "mc", true, "", true},
		{"## What is your age? [mc] * @age", "What is your age?", "mc", true, "age", true},
		{"## What is your age? [mc] @age", "What is your age?", "mc", false, "age", true},
		{"## Rate [matrix-multi]*", "Rate", "matrix-multi", true, "", true},
		{"## Bracket in [note] text [mc]", "Bracket in [note] text", "mc", false, "", true},
		{"## No type here", "", "", false, "", false},
		{"##nospace [mc]", "", "", false, "", false},
		{"# single hash [mc]", "", "", false, "", false},
		{"## q[mc]", "", "", false, "", false},
		{"##  [mc]", "", "", false, "", false},
		{"", "", "", false, "", false},
	}
	for _, c := range cases {
		text, qtype, required, label, ok := parseQuestionHeader(c.line)
		if ok != c.ok {
			t.Errorf("%q: ok = %v, want %v", c.line, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		if text != c.text || qtype != c.qtype || required != c.required || label != c.label {
			t.Errorf("%q: got (%q, %q, %v, %q), want (%q, %q, %v, %q)",
				c.line, text, qtype, required, label, c.text, c.qtype, c.required, c.label)
		}
	}
}

func TestParseScanLogicCondition(t *testing.T) {
	cond := parseScanLogicCondition("branch-if: @age/2 Selected")
	if cond == nil || cond.QID != "@age" || cond.Choice != 2 || cond.Operator != "Selected" {
		t.Fatalf("cond = %+v", cond)
	}
	cond = parseScanLogicCondition("show-if: qid12/3 NotSelected")
	if cond == nil || cond.QID != "QID12" || cond.Choice != 3 || cond.Operator != "NotSelected" {
		t.Fatalf("cond = %+v", cond)
	}
	if parseScanLogicCondition("no condition here") != nil {
		t.Fatal("expected nil")
	}
	if parseScanLogicCondition("@/1 x") != nil {
		t.Fatal("expected nil for empty label")
	}
	if parseScanLogicCondition("@q1/x Selected") != nil {
		t.Fatal("expected nil for non-digit choice")
	}
}

func TestParseScanSkipRule(t *testing.T) {
	rule := parseScanSkipRule("skip-if: 1 Selected → ENDOFSURVEY")
	if rule == nil || rule.Choice != 1 || rule.Condition != "Selected" || rule.Destination != "ENDOFSURVEY" {
		t.Fatalf("rule = %+v", rule)
	}
	rule = parseScanSkipRule("skip-if: 2 NotEmpty > @end")
	if rule == nil || rule.Choice != 2 || rule.Destination != "@end" {
		t.Fatalf("rule = %+v", rule)
	}
	if parseScanSkipRule("no rule") != nil {
		t.Fatal("expected nil")
	}
}

func TestParseScanRef(t *testing.T) {
	if ref, ok := parseScanRef("loop-from: @tools"); !ok || ref != "@tools" {
		t.Fatalf("ref = %q ok=%v", ref, ok)
	}
	if ref, ok := parseScanRef("loop-from: qid9"); !ok || ref != "qid9" {
		t.Fatalf("ref = %q ok=%v", ref, ok)
	}
	if _, ok := parseScanRef("nothing"); ok {
		t.Fatal("expected no ref")
	}
}

func TestParseChoiceAnnotation(t *testing.T) {
	base, vn, rc, ok := parseChoiceAnnotation("Agree [VAR_A=1]")
	if !ok || base != "Agree" || vn != "VAR_A" || rc != "1" {
		t.Fatalf("got (%q %q %q %v)", base, vn, rc, ok)
	}
	base, vn, rc, ok = parseChoiceAnnotation("Speed [SPEED]")
	if !ok || base != "Speed" || vn != "SPEED" || rc != "" {
		t.Fatalf("got (%q %q %q %v)", base, vn, rc, ok)
	}
	if _, _, _, ok := parseChoiceAnnotation("plain choice"); ok {
		t.Fatal("expected no match")
	}
	if _, _, _, ok := parseChoiceAnnotation("lower [var]"); ok {
		t.Fatal("lowercase annotation must not match")
	}
}

func TestParseStripTag(t *testing.T) {
	val, found := parseStripTag("Other [+text]", "[+text]")
	if !found || val != "Other" {
		t.Fatalf("got %q found=%v", val, found)
	}
	val, found = parseStripTag("None [EXCLUSIVE]", "[exclusive]")
	if !found || val != "None" {
		t.Fatalf("got %q found=%v", val, found)
	}
	if _, found := parseStripTag("plain", "[+text]"); found {
		t.Fatal("unexpected match")
	}
}

func TestParseLangLine(t *testing.T) {
	lang, scale, text, ok := parseLangLine("lang-es: Describa sus antecedentes")
	if !ok || lang != "ES" || scale || text != "Describa sus antecedentes" {
		t.Fatalf("got (%q %v %q %v)", lang, scale, text, ok)
	}
	lang, scale, text, ok = parseLangLine("lang-fr-scale: Malo, Bueno")
	if !ok || lang != "FR" || !scale || text != "Malo, Bueno" {
		t.Fatalf("got (%q %v %q %v)", lang, scale, text, ok)
	}
	if _, _, _, ok := parseLangLine("language: en"); ok {
		t.Fatal("language: must not match lang line")
	}
}

func TestParseAnswersCountLine(t *testing.T) {
	kind, n, ok := parseAnswersCountLine("max-answers: 2")
	if !ok || kind != "max" || n != 2 {
		t.Fatalf("got (%q %d %v)", kind, n, ok)
	}
	kind, n, ok = parseAnswersCountLine("MIN-answers: 3")
	if !ok || kind != "min" || n != 3 {
		t.Fatalf("got (%q %d %v)", kind, n, ok)
	}
	if _, _, ok := parseAnswersCountLine("max-answers: x"); ok {
		t.Fatal("expected no match")
	}
}

func TestParseEquivalenceWithDirectives(t *testing.T) {
	spec, err := ParseSurvey(sampleSurvey)
	if err != nil {
		t.Fatal(err)
	}
	b2 := spec.Blocks[1]
	if b2.BranchLogic == nil || b2.BranchLogic.QID != "@age" || b2.BranchLogic.Choice != 2 || b2.BranchLogic.Operator != "Selected" {
		t.Fatalf("b2 branch = %+v", b2.BranchLogic)
	}
	q1 := spec.Blocks[0].Questions[0]
	if q1.SkipLogic[0].Condition != "Selected" || q1.SkipLogic[0].Destination != "ENDOFSURVEY" {
		t.Fatalf("q1 skip = %+v", q1.SkipLogic[0])
	}
}
