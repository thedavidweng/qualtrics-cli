package qsf

import (
	"strconv"
	"strings"
)

var destLabels = map[string]string{
	"ENDOFSURVEY": "End of Survey",
	"ENDOFBLOCK":  "End of Block",
}

var condLabels = map[string]string{
	"Selected":    "Is Selected",
	"NotSelected": "Is Not Selected",
	"Empty":       "Is Empty",
	"NotEmpty":    "Is Not Empty",
}

func logicConditionBlock(dl *LogicCondition) map[string]any {
	choiceStr := emitItoa(dl.Choice)
	locator := "q://" + dl.QID + "/SelectableChoice/" + choiceStr
	opText := "Is " + dl.Operator
	if dl.Operator == "Selected" {
		opText = "Is Selected"
	}

	var desc strings.Builder
	desc.Grow(len(dl.QID) + len(choiceStr) + len(opText) + 160)
	desc.WriteString(`<span class="ConjDesc">If</span> <span class="QuestionDesc">`)
	desc.WriteString(dl.QID)
	desc.WriteString(`</span> <span class="LeftOpDesc">Choice `)
	desc.WriteString(choiceStr)
	desc.WriteString(`</span> <span class="OpDesc">`)
	desc.WriteString(opText)
	desc.WriteString(`</span> `)

	return map[string]any{
		"0": map[string]any{
			"0": map[string]any{
				"LogicType":             "Question",
				"QuestionID":            dl.QID,
				"QuestionIsInLoop":      "no",
				"ChoiceLocator":         locator,
				"Operator":              dl.Operator,
				"QuestionIDFromLocator": dl.QID,
				"LeftOperand":           locator,
				"Type":                  "Expression",
				"Description":           desc.String(),
			},
			"Type": "If",
		},
		"Type": "BooleanExpression",
	}
}

func buildDisplayLogic(dl *LogicCondition) map[string]any {
	block := logicConditionBlock(dl)
	block["inPage"] = false
	return block
}

func buildBranchLogic(dl *LogicCondition) map[string]any {
	return logicConditionBlock(dl)
}

func buildSkipLogicEntry(sl *SkipRule, qid string, q *QuestionSpec, skipID int) map[string]any {
	var locator string
	var choiceDisplay string
	if q.Type == "text" || q.Type == "text-essay" {
		locator = "q://" + qid + "/ChoiceTextEntryValue"
		choiceDisplay = q.Text
		if len(choiceDisplay) > 40 {
			choiceDisplay = choiceDisplay[:40]
		}
	} else {
		locator = "q://" + qid + "/SelectableChoice/" + emitItoa(sl.Choice)
		if sl.Choice > 0 && sl.Choice <= len(q.Choices) {
			choiceDisplay = q.Choices[sl.Choice-1]
		} else {
			choiceDisplay = "Choice " + emitItoa(sl.Choice)
		}
	}

	destDesc := sl.Destination
	if d, ok := destLabels[sl.Destination]; ok {
		destDesc = d
	}

	condDesc := sl.Condition
	if c, ok := condLabels[sl.Condition]; ok {
		condDesc = c
	}

	qTextShort := q.Text
	if len(qTextShort) > 40 {
		qTextShort = qTextShort[:40]
	}

	var skipToDesc strings.Builder
	skipToDesc.Grow(len(qTextShort) + len(choiceDisplay) + len(condDesc) + 40)
	skipToDesc.WriteString(qTextShort)
	skipToDesc.WriteString(" <strong>")
	skipToDesc.WriteString(choiceDisplay)
	skipToDesc.WriteString("</strong>  <strong>")
	skipToDesc.WriteString(condDesc)
	skipToDesc.WriteString("</strong>")

	var desc strings.Builder
	desc.Grow(len(choiceDisplay)*2 + len(condDesc) + len(destDesc) + 80)
	desc.WriteString(`Condition: <strong title=`)
	desc.WriteString(strconv.Quote(choiceDisplay))
	desc.WriteString(`>`)
	desc.WriteString(choiceDisplay)
	desc.WriteString(`</strong> <strong>`)
	desc.WriteString(condDesc)
	desc.WriteString(`</strong>. Skip To: <strong>`)
	desc.WriteString(destDesc)
	desc.WriteString(`</strong>.`)

	return map[string]any{
		"SkipLogicID":       skipID,
		"ChoiceLocator":     locator,
		"Condition":         sl.Condition,
		"SkipToDestination": sl.Destination,
		"Locator":           locator,
		"SkipToDescription": skipToDesc.String(),
		"Description":       desc.String(),
		"QuestionID":        qid,
	}
}
