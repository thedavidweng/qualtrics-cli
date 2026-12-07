package qsf

import (
	"fmt"
	"strconv"
	"strings"
)

type typeInfo struct {
	qt  string
	sel string
	sub string
}

var questionTypes = map[string]typeInfo{
	"mc":           {"MC", "SAVR", "TX"},
	"mc-multi":     {"MC", "MAVR", "TX"},
	"mc-dropdown":  {"MC", "DL", "TX"},
	"rank":         {"RO", "DND", "TX"},
	"text":         {"TE", "SL", ""},
	"text-essay":   {"TE", "ESTB", ""},
	"matrix":       {"Matrix", "Likert", "SingleAnswer"},
	"matrix-multi": {"Matrix", "Likert", "MultipleAnswer"},
	"description":  {"DB", "TB", ""},
}

func joinBody(lines []string) string {
	var paragraphs []string
	var current []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			current = append(current, trimmed)
		} else if len(current) > 0 {
			paragraphs = append(paragraphs, strings.Join(current, " "))
			current = nil
		}
	}
	if len(current) > 0 {
		paragraphs = append(paragraphs, strings.Join(current, " "))
	}
	return strings.Join(paragraphs, "<br><br>")
}

func buildLanguageDict(q *QuestionSpec) map[string]any {
	allLangs := make(map[string]bool, len(q.TextTranslations)+len(q.ScaleTranslations)+len(q.ChoiceTranslations)+len(q.RowTranslations))
	for l := range q.TextTranslations {
		allLangs[l] = true
	}
	for l := range q.ScaleTranslations {
		allLangs[l] = true
	}
	for l := range q.ChoiceTranslations {
		allLangs[l] = true
	}
	for l := range q.RowTranslations {
		allLangs[l] = true
	}

	result := make(map[string]any, len(allLangs))
	for lang := range allLangs {
		entry := make(map[string]any, 3)
		if t, ok := q.TextTranslations[lang]; ok {
			entry["QuestionText"] = t
		}
		if strings.HasPrefix(q.Type, "matrix") {
			if rowTrans, ok := q.RowTranslations[lang]; ok && len(rowTrans) > 0 {
				choicesMap := make(map[string]any, len(q.Rows))
				for i := 0; i < len(q.Rows); i++ {
					if t, ok := rowTrans[i+1]; ok {
						choicesMap[strconv.Itoa(i+1)] = map[string]any{"Display": t}
					}
				}
				entry["Choices"] = choicesMap
			}
			if scaleTrans, ok := q.ScaleTranslations[lang]; ok && len(scaleTrans) > 0 {
				answersMap := make(map[string]any, len(scaleTrans))
				for i, s := range scaleTrans {
					answersMap[strconv.Itoa(i+1)] = map[string]any{"Display": s}
				}
				entry["Answers"] = answersMap
			}
		} else {
			if choiceTrans, ok := q.ChoiceTranslations[lang]; ok && len(choiceTrans) > 0 {
				choicesMap := make(map[string]any, len(q.Choices))
				for i := 0; i < len(q.Choices); i++ {
					if t, ok := choiceTrans[i+1]; ok {
						choicesMap[strconv.Itoa(i+1)] = map[string]any{"Display": t}
					}
				}
				entry["Choices"] = choicesMap
			}
		}
		if len(entry) > 0 {
			result[lang] = entry
		}
	}
	return result
}

func buildValidation(q *QuestionSpec, qt string) map[string]any {
	if qt == "DB" {
		return map[string]any{"Settings": map[string]any{"Type": "None"}}
	}
	force := "OFF"
	if q.Required {
		force = "ON"
	}
	return map[string]any{"Settings": map[string]any{
		"ForceResponse":     force,
		"ForceResponseType": "ON",
		"Type":              "None",
	}}
}

func buildQuestionPayload(q *QuestionSpec, qidNum int, blockDisplayLogic *LogicCondition) map[string]any {
	qid := fmt.Sprintf("QID%d", qidNum)
	tag := q.Label
	if tag == "" {
		tag = fmt.Sprintf("Q%d", qidNum)
	}

	ti, ok := questionTypes[q.Type]
	if !ok {
		ti = questionTypes["text"]
	}

	qText := q.Text
	if ti.qt == "DB" && len(q.BodyLines) > 0 {
		if body := joinBody(q.BodyLines); body != "" {
			qText = body
		}
	}

	qDesc := q.Text
	if len(qDesc) > 99 {
		qDesc = qDesc[:99]
	}

	langDict := buildLanguageDict(q)
	var langVal any = langDict
	if len(langDict) == 0 {
		langVal = []any{}
	}

	payload := make(map[string]any, 20)
	payload["QuestionText"] = qText
	payload["DataExportTag"] = tag
	payload["QuestionType"] = ti.qt
	payload["Selector"] = ti.sel
	payload["DataVisibility"] = map[string]any{"Private": false, "Hidden": false}
	payload["Configuration"] = map[string]any{"QuestionDescriptionOption": "UseText"}
	payload["QuestionDescription"] = qDesc
	payload["Validation"] = buildValidation(q, ti.qt)
	payload["Language"] = langVal
	payload["NextChoiceId"] = 1
	payload["NextAnswerId"] = 1

	if ti.sub != "" {
		payload["SubSelector"] = ti.sub
	}

	if ti.qt == "MC" || ti.qt == "RO" {
		if q.CarryFrom != "" {
			payload["Choices"] = []any{}
			payload["ChoiceOrder"] = []any{}
			payload["NextChoiceId"] = 1
			payload["DynamicChoices"] = map[string]any{
				"DynamicType": "ChoiceGroup",
				"Locator":     fmt.Sprintf("q://%s/ChoiceGroup/SelectedChoices", q.CarryFrom),
				"Type":        "Dynamic",
			}
			payload["DynamicChoicesData"] = []any{}
		} else {
			choiceDict := make(map[string]any, len(q.Choices))
			choiceOrder := make([]string, len(q.Choices))
			for i, c := range q.Choices {
				key := strconv.Itoa(i + 1)
				entry := map[string]any{"Display": c}
				if q.TextEntryChoices[i+1] {
					entry["TextEntry"] = "true"
				}
				if q.ExclusiveChoices[i+1] {
					entry["ExclusiveAnswer"] = true
				}
				choiceDict[key] = entry
				choiceOrder[i] = key
			}
			payload["Choices"] = choiceDict
			payload["ChoiceOrder"] = choiceOrder
			payload["NextChoiceId"] = len(q.Choices) + 1
			payload["DynamicChoicesData"] = []any{}
		}
	}

	if ti.qt == "TE" {
		payload["SearchSource"] = map[string]any{"AllowFreeResponse": "false"}
	}

	if ti.qt == "Matrix" {
		choices := make(map[string]any, len(q.Rows))
		choiceOrder := make([]string, len(q.Rows))
		for i, r := range q.Rows {
			key := strconv.Itoa(i + 1)
			entry := map[string]any{"Display": r, "ExclusiveAnswer": false}
			if q.ExclusiveChoices[i+1] {
				entry["ExclusiveAnswer"] = true
			}
			choices[key] = entry
			choiceOrder[i] = key
		}

		answers := make(map[string]any, len(q.Scale))
		answerOrder := make([]string, len(q.Scale))
		for i, s := range q.Scale {
			key := strconv.Itoa(i + 1)
			answers[key] = map[string]any{"Display": s}
			answerOrder[i] = key
		}

		payload["DefaultChoices"] = false
		payload["Choices"] = choices
		payload["ChoiceOrder"] = choiceOrder
		payload["Answers"] = answers
		payload["AnswerOrder"] = answerOrder
		payload["NextChoiceId"] = len(q.Rows) + 1
		payload["NextAnswerId"] = len(q.Scale) + 1
		payload["GradingData"] = []any{}
		payload["ChoiceDataExportTags"] = false
		payload["Configuration"] = map[string]any{
			"QuestionDescriptionOption": "UseText",
			"TextPosition":              "inline",
			"ChoiceColumnWidth":         40,
			"RepeatHeaders":             "none",
			"WhiteSpace":                "OFF",
			"MobileFirst":               true,
		}
	}

	effectiveDL := q.DisplayLogic
	if effectiveDL == nil {
		effectiveDL = blockDisplayLogic
	}
	if effectiveDL != nil {
		payload["DisplayLogic"] = buildDisplayLogic(effectiveDL)
	}

	payload["QuestionID"] = qid

	if len(q.RecodeValues) > 0 {
		recodes := make(map[string]string, len(q.RecodeValues))
		for k, v := range q.RecodeValues {
			recodes[strconv.Itoa(k)] = v
		}
		payload["RecodeValues"] = recodes
	}
	if len(q.VariableNames) > 0 {
		varnames := make(map[string]string, len(q.VariableNames))
		for k, v := range q.VariableNames {
			varnames[strconv.Itoa(k)] = v
		}
		payload["VariableNaming"] = varnames
	}

	return payload
}
