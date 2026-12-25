package qsf

import (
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
	if len(q.TextTranslations) == 0 && len(q.ScaleTranslations) == 0 &&
		len(q.ChoiceTranslations) == 0 && len(q.RowTranslations) == 0 {
		return nil
	}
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
						choicesMap[emitItoa(i+1)] = map[string]any{"Display": t}
					}
				}
				entry["Choices"] = choicesMap
			}
			if scaleTrans, ok := q.ScaleTranslations[lang]; ok && len(scaleTrans) > 0 {
				answersMap := make(map[string]any, len(scaleTrans))
				for i, s := range scaleTrans {
					answersMap[emitItoa(i+1)] = map[string]any{"Display": s}
				}
				entry["Answers"] = answersMap
			}
		} else {
			if choiceTrans, ok := q.ChoiceTranslations[lang]; ok && len(choiceTrans) > 0 {
				choicesMap := make(map[string]any, len(q.Choices))
				for i := 0; i < len(q.Choices); i++ {
					if t, ok := choiceTrans[i+1]; ok {
						choicesMap[emitItoa(i+1)] = map[string]any{"Display": t}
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

func emitValidation(q *QuestionSpec, qt string, shared *emitShared) map[string]any {
	if qt == "DB" {
		return shared.validationDB
	}
	if q.Required {
		return shared.validationOn
	}
	return shared.validationOff
}

func emitQuestionPayload(q *QuestionSpec, t questionTriple, blockDisplayLogic *LogicCondition, shared *emitShared) map[string]any {
	qidNum := t.qidNum
	qid := t.qid
	tag := q.Label
	if tag == "" {
		tag = "Q" + emitItoa(qidNum)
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
		langVal = shared.emptyList
	}

	payload := make(map[string]any, 20)
	payload["QuestionText"] = emitBox(shared, qText)
	payload["DataExportTag"] = emitBox(shared, tag)
	payload["QuestionType"] = emitBox(shared, ti.qt)
	payload["Selector"] = emitBox(shared, ti.sel)
	payload["DataVisibility"] = shared.dataVisibility
	payload["Configuration"] = shared.configUseText
	payload["QuestionDescription"] = emitBox(shared, qDesc)
	payload["Validation"] = emitValidation(q, ti.qt, shared)
	payload["Language"] = langVal
	payload["NextChoiceId"] = 1
	payload["NextAnswerId"] = 1

	if ti.sub != "" {
		payload["SubSelector"] = emitBox(shared, ti.sub)
	}

	if ti.qt == "MC" || ti.qt == "RO" {
		if q.CarryFrom != "" {
			payload["Choices"] = shared.emptyList
			payload["ChoiceOrder"] = shared.emptyList
			payload["NextChoiceId"] = 1
			payload["DynamicChoices"] = map[string]any{
				"DynamicType": "ChoiceGroup",
				"Locator":     "q://" + q.CarryFrom + "/ChoiceGroup/SelectedChoices",
				"Type":        "Dynamic",
			}
			payload["DynamicChoicesData"] = shared.emptyList
		} else {
			choiceDict := make(map[string]any, len(q.Choices))
			choiceOrder := make([]string, len(q.Choices))
			for i, c := range q.Choices {
				key := emitItoa(i + 1)
				var entry map[string]any
				textEntry := q.TextEntryChoices[i+1]
				exclusive := q.ExclusiveChoices[i+1]
				switch {
				case textEntry && exclusive:
					entry = map[string]any{"Display": emitBox(shared, c), "TextEntry": "true", "ExclusiveAnswer": true}
				case textEntry:
					entry = map[string]any{"Display": emitBox(shared, c), "TextEntry": "true"}
				case exclusive:
					entry = map[string]any{"Display": emitBox(shared, c), "ExclusiveAnswer": true}
				default:
					entry = map[string]any{"Display": emitBox(shared, c)}
				}
				choiceDict[key] = entry
				choiceOrder[i] = key
			}
			payload["Choices"] = choiceDict
			payload["ChoiceOrder"] = choiceOrder
			payload["NextChoiceId"] = len(q.Choices) + 1
			payload["DynamicChoicesData"] = shared.emptyList
		}
	}

	if ti.qt == "TE" {
		payload["SearchSource"] = shared.searchSource
	}

	if ti.qt == "Matrix" {
		choices := make(map[string]any, len(q.Rows))
		choiceOrder := make([]string, len(q.Rows))
		for i, r := range q.Rows {
			key := emitItoa(i + 1)
			var entry map[string]any
			if q.ExclusiveChoices[i+1] {
				entry = map[string]any{"Display": emitBox(shared, r), "ExclusiveAnswer": true}
			} else {
				entry = map[string]any{"Display": emitBox(shared, r), "ExclusiveAnswer": false}
			}
			choices[key] = entry
			choiceOrder[i] = key
		}

		answers := make(map[string]any, len(q.Scale))
		answerOrder := make([]string, len(q.Scale))
		for i, s := range q.Scale {
			key := emitItoa(i + 1)
			answers[key] = map[string]any{"Display": emitBox(shared, s)}
			answerOrder[i] = key
		}

		payload["DefaultChoices"] = false
		payload["Choices"] = choices
		payload["ChoiceOrder"] = choiceOrder
		payload["Answers"] = answers
		payload["AnswerOrder"] = answerOrder
		payload["NextChoiceId"] = len(q.Rows) + 1
		payload["NextAnswerId"] = len(q.Scale) + 1
		payload["GradingData"] = shared.emptyList
		payload["ChoiceDataExportTags"] = false
		payload["Configuration"] = shared.matrixConfig
	}

	effectiveDL := q.DisplayLogic
	if effectiveDL == nil {
		effectiveDL = blockDisplayLogic
	}
	if effectiveDL != nil {
		payload["DisplayLogic"] = buildDisplayLogic(effectiveDL)
	}

	payload["QuestionID"] = emitBox(shared, qid)

	if len(q.RecodeValues) > 0 {
		recodes := make(map[string]string, len(q.RecodeValues))
		for k, v := range q.RecodeValues {
			recodes[emitItoa(k)] = v
		}
		payload["RecodeValues"] = recodes
	}
	if len(q.VariableNames) > 0 {
		varnames := make(map[string]string, len(q.VariableNames))
		for k, v := range q.VariableNames {
			varnames[emitItoa(k)] = v
		}
		payload["VariableNaming"] = varnames
	}

	return payload
}
