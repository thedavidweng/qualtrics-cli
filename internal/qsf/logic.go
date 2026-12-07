package qsf

import "fmt"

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
	locator := fmt.Sprintf("q://%s/SelectableChoice/%d", dl.QID, dl.Choice)
	opText := "Is " + dl.Operator
	if dl.Operator == "Selected" {
		opText = "Is Selected"
	}
	desc := fmt.Sprintf(`<span class="ConjDesc">If</span> <span class="QuestionDesc">%s</span> <span class="LeftOpDesc">Choice %d</span> <span class="OpDesc">%s</span> `, dl.QID, dl.Choice, opText)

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
				"Description":           desc,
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
		locator = fmt.Sprintf("q://%s/ChoiceTextEntryValue", qid)
		choiceDisplay = q.Text
		if len(choiceDisplay) > 40 {
			choiceDisplay = choiceDisplay[:40]
		}
	} else {
		locator = fmt.Sprintf("q://%s/SelectableChoice/%d", qid, sl.Choice)
		if sl.Choice > 0 && sl.Choice <= len(q.Choices) {
			choiceDisplay = q.Choices[sl.Choice-1]
		} else {
			choiceDisplay = fmt.Sprintf("Choice %d", sl.Choice)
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

	return map[string]any{
		"SkipLogicID":       skipID,
		"ChoiceLocator":     locator,
		"Condition":         sl.Condition,
		"SkipToDestination": sl.Destination,
		"Locator":           locator,
		"SkipToDescription": fmt.Sprintf("%s <strong>%s</strong>  <strong>%s</strong>", qTextShort, choiceDisplay, condDesc),
		"Description":       fmt.Sprintf(`Condition: <strong title=%q>%s</strong> <strong>%s</strong>. Skip To: <strong>%s</strong>.`, choiceDisplay, choiceDisplay, condDesc, destDesc),
		"QuestionID":        qid,
	}
}
