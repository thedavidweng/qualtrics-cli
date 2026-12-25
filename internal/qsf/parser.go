package qsf

import (
	"strings"
)

func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		c := s[i]
		p := prefix[i]
		if c != p {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if p >= 'A' && p <= 'Z' {
				p += 'a' - 'A'
			}
			if c != p {
				return false
			}
		}
	}
	return true
}

func parseCommaList(raw string) []string {
	var out []string
	for p := range strings.SplitSeq(raw, ",") {
		ps := strings.TrimSpace(p)
		if ps != "" {
			out = append(out, ps)
		}
	}
	return out
}

func setScaleTranslation(q *QuestionSpec, langCode string, list []string) {
	if q.ScaleTranslations == nil {
		q.ScaleTranslations = make(map[string][]string)
	}
	q.ScaleTranslations[langCode] = list
}

func setTextTranslation(q *QuestionSpec, langCode, text string) {
	if q.TextTranslations == nil {
		q.TextTranslations = make(map[string]string)
	}
	q.TextTranslations[langCode] = text
}

func setChoiceTranslation(q *QuestionSpec, langCode string, index int, text string) {
	if q.ChoiceTranslations == nil {
		q.ChoiceTranslations = make(map[string]map[int]string)
	}
	if q.ChoiceTranslations[langCode] == nil {
		q.ChoiceTranslations[langCode] = make(map[int]string)
	}
	q.ChoiceTranslations[langCode][index] = text
}

func setRowTranslation(q *QuestionSpec, langCode string, index int, text string) {
	if q.RowTranslations == nil {
		q.RowTranslations = make(map[string]map[int]string)
	}
	if q.RowTranslations[langCode] == nil {
		q.RowTranslations[langCode] = make(map[int]string)
	}
	q.RowTranslations[langCode][index] = text
}

func setVariableName(q *QuestionSpec, index int, name string) {
	if q.VariableNames == nil {
		q.VariableNames = make(map[int]string)
	}
	q.VariableNames[index] = name
}

func setRecodeValue(q *QuestionSpec, index int, recode string) {
	if q.RecodeValues == nil {
		q.RecodeValues = make(map[int]string)
	}
	q.RecodeValues[index] = recode
}

func setTextEntryChoice(q *QuestionSpec, index int) {
	if q.TextEntryChoices == nil {
		q.TextEntryChoices = make(map[int]bool)
	}
	q.TextEntryChoices[index] = true
}

func setExclusiveChoice(q *QuestionSpec, index int) {
	if q.ExclusiveChoices == nil {
		q.ExclusiveChoices = make(map[int]bool)
	}
	q.ExclusiveChoices[index] = true
}

type itemKind int

const (
	kindNone itemKind = iota
	kindQuestionText
	kindScale
	kindChoice
	kindRow
)

type trackedItem struct {
	kind  itemKind
	index int
}

func fillEmptyQuestion(q *QuestionSpec, text, qtype string, required bool) {
	lower := true
	for i := 0; i < len(qtype); i++ {
		if c := qtype[i]; c >= 'A' && c <= 'Z' {
			lower = false
			break
		}
	}
	if !lower {
		qtype = strings.ToLower(qtype)
	}
	q.Text = text
	q.Type = qtype
	q.Required = required
}

func newEmptyQuestion(text, qtype string, required bool) *QuestionSpec {
	lower := true
	for i := 0; i < len(qtype); i++ {
		if c := qtype[i]; c >= 'A' && c <= 'Z' {
			lower = false
			break
		}
	}
	if !lower {
		qtype = strings.ToLower(qtype)
	}
	return &QuestionSpec{
		Text:     text,
		Type:     qtype,
		Required: required,
	}
}
