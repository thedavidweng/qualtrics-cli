package qsf

import (
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	reQuestion         = regexp.MustCompile(`^##\s+(.+?)\s+\[([^\]]+)\]\s*(\*)?\s*(?:@(\w+))?\s*$`)
	reLogicCondition   = regexp.MustCompile(`(?i)(@\w+|QID\d+)/(\d+)\s+(\w+)`)
	reSkipRule         = regexp.MustCompile(`(?i)(\d+)\s+(\w+)\s+[→>]\s+(\S+)`)
	reLoopFrom         = regexp.MustCompile(`(?i)(@\w+|QID\d+)`)
	reChoiceAnnotation = regexp.MustCompile(`^(.*?)\s*\[([A-Z_][A-Z0-9_]*)(?:=(\d+))?\]\s*$`)
	reTextEntry        = regexp.MustCompile(`(?i)\s*\[\+text\]\s*`)
	reExclusive        = regexp.MustCompile(`(?i)\s*\[exclusive\]\s*`)
	reAnswersCount     = regexp.MustCompile(`(?i)^(min|max)-answers:\s*(\d+)\s*$`)
	reLangLine         = regexp.MustCompile(`(?i)^lang-([a-z]{2})(?:-(scale))?:\s*(.+)$`)
	reBlock            = regexp.MustCompile(`^#\s+`)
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

func parseLogicCondition(line string) *LogicCondition {
	m := reLogicCondition.FindStringSubmatch(line)
	if len(m) < 4 {
		return nil
	}
	raw := m[1]
	qid := raw
	if !strings.HasPrefix(raw, "@") {
		qid = strings.ToUpper(raw)
	}
	choice, _ := strconv.Atoi(m[2])
	return &LogicCondition{
		QID:      qid,
		Choice:   choice,
		Operator: m[3],
	}
}

func parseSkipRule(line string) *SkipRule {
	m := reSkipRule.FindStringSubmatch(line)
	if len(m) < 4 {
		return nil
	}
	choice, _ := strconv.Atoi(m[1])
	return &SkipRule{
		Choice:      choice,
		Condition:   m[2],
		Destination: m[3],
	}
}

func newEmptyQuestion(text, qtype string, required bool) *QuestionSpec {
	return &QuestionSpec{
		Text:     text,
		Type:     strings.ToLower(qtype),
		Required: required,
	}
}

func ParseSurvey(text string) (*SurveySpec, error) {
	idx := 0
	lines := make([]string, 0, strings.Count(text, "\n")+1)
	for l := range strings.SplitSeq(text, "\n") {
		lines = append(lines, strings.TrimSuffix(l, "\r"))
	}

	meta := make(map[string]any)
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		idx = 1
		var fm []string
		for idx < len(lines) && strings.TrimSpace(lines[idx]) != "---" {
			fm = append(fm, lines[idx])
			idx++
		}
		if idx < len(lines) {
			idx++
		}
		_ = yaml.Unmarshal([]byte(strings.Join(fm, "\n")), &meta)
	}

	title := "Untitled Survey"
	if t, ok := meta["title"].(string); ok && t != "" {
		title = t
	}
	lang := "EN"
	if l, ok := meta["language"].(string); ok && l != "" {
		lang = strings.ToUpper(l)
	}
	desc := ""
	if d, ok := meta["description"].(string); ok {
		desc = d
	}
	var extraLangs []string
	if rawLangs, ok := meta["languages"]; ok {
		switch v := rawLangs.(type) {
		case string:
			for _, p := range parseCommaList(v) {
				extraLangs = append(extraLangs, strings.ToUpper(p))
			}
		case []any:
			for _, item := range v {
				if s, ok := item.(string); ok && s != "" {
					extraLangs = append(extraLangs, strings.ToUpper(s))
				}
			}
		}
	}

	spec := &SurveySpec{
		Title:          title,
		Language:       lang,
		Description:    desc,
		ExtraLanguages: extraLangs,
		Blocks:         []*BlockSpec{},
	}

	var currentBlock *BlockSpec
	var currentQuestion *QuestionSpec

	flushQuestion := func() {
		if currentQuestion != nil {
			if currentBlock == nil {
				currentBlock = &BlockSpec{Name: "Default Question Block", Questions: []*QuestionSpec{}}
			}
			currentBlock.Questions = append(currentBlock.Questions, currentQuestion)
			currentQuestion = nil
		}
	}

	flushBlock := func() {
		flushQuestion()
		if currentBlock != nil {
			spec.Blocks = append(spec.Blocks, currentBlock)
			currentBlock = nil
		}
	}

	ensureBlock := func() {
		if currentBlock == nil {
			currentBlock = &BlockSpec{Name: "Default Question Block", Questions: []*QuestionSpec{}}
		}
	}

	var lastItem trackedItem

	for idx < len(lines) {
		line := lines[idx]
		idx++
		stripped := strings.TrimSpace(line)

		if strings.HasPrefix(stripped, "<!--") {
			continue
		}

		if reBlock.MatchString(line) && !strings.HasPrefix(line, "##") {
			flushBlock()
			currentBlock = &BlockSpec{
				Name:      strings.TrimSpace(strings.TrimPrefix(line, "#")),
				Questions: []*QuestionSpec{},
			}
			continue
		}

		if hasPrefixFold(stripped, "branch-if:") {
			cond := parseLogicCondition(stripped)
			if cond != nil && currentBlock != nil && currentQuestion == nil {
				currentBlock.BranchLogic = cond
			}
			continue
		}

		if hasPrefixFold(stripped, "loop-from:") {
			m := reLoopFrom.FindStringSubmatch(stripped)
			if len(m) >= 2 && currentBlock != nil && currentQuestion == nil {
				raw := m[1]
				if !strings.HasPrefix(raw, "@") {
					raw = strings.ToUpper(raw)
				}
				currentBlock.LoopFrom = raw
			}
			continue
		}

		if hasPrefixFold(stripped, "carry-from:") {
			m := reLoopFrom.FindStringSubmatch(stripped)
			if len(m) >= 2 && currentQuestion != nil {
				raw := m[1]
				if !strings.HasPrefix(raw, "@") {
					raw = strings.ToUpper(raw)
				}
				currentQuestion.CarryFrom = raw
			}
			continue
		}

		if hasPrefixFold(stripped, "show-if:") {
			cond := parseLogicCondition(stripped)
			if cond != nil {
				if currentQuestion != nil {
					currentQuestion.DisplayLogic = cond
				} else if currentBlock != nil {
					currentBlock.DisplayLogic = cond
				}
			}
			continue
		}

		if hasPrefixFold(stripped, "skip-if:") {
			rule := parseSkipRule(stripped)
			if rule != nil && currentQuestion != nil {
				currentQuestion.SkipLogic = append(currentQuestion.SkipLogic, rule)
			}
			continue
		}

		m := reQuestion.FindStringSubmatch(line)
		if len(m) >= 3 {
			flushQuestion()
			ensureBlock()
			required := len(m) > 3 && m[3] == "*"
			currentQuestion = newEmptyQuestion(strings.TrimSpace(m[1]), strings.TrimSpace(m[2]), required)
			if len(m) > 4 && m[4] != "" {
				currentQuestion.Label = m[4]
			}
			lastItem = trackedItem{kind: kindQuestionText}
			continue
		}

		if stripped == "---" {
			flushQuestion()
			ensureBlock()
			currentBlock.Questions = append(currentBlock.Questions, &QuestionSpec{IsPageBreak: true})
			continue
		}

		if currentQuestion == nil {
			continue
		}

		if hasPrefixFold(stripped, "scale:") {
			raw := strings.TrimSpace(stripped[6:])
			parts := strings.Split(raw, ",")
			var scale []string
			for _, p := range parts {
				ps := strings.TrimSpace(p)
				if ps != "" {
					scale = append(scale, ps)
				}
			}
			currentQuestion.Scale = scale
			lastItem = trackedItem{kind: kindScale}
			continue
		}

		if mCount := reAnswersCount.FindStringSubmatch(stripped); len(mCount) >= 3 {
			n, _ := strconv.Atoi(mCount[2])
			if strings.EqualFold(mCount[1], "min") {
				currentQuestion.MinAnswers = n
			} else {
				currentQuestion.MaxAnswers = n
			}
			continue
		}

		mLang := reLangLine.FindStringSubmatch(stripped)
		if len(mLang) >= 4 {
			langCode := strings.ToUpper(mLang[1])
			isScale := mLang[2] != ""
			tText := strings.TrimSpace(mLang[3])
			if isScale {
				setScaleTranslation(currentQuestion, langCode, parseCommaList(tText))
			} else {
				switch lastItem.kind {
				case kindQuestionText:
					setTextTranslation(currentQuestion, langCode, tText)
				case kindScale:
					setScaleTranslation(currentQuestion, langCode, parseCommaList(tText))
				case kindChoice:
					setChoiceTranslation(currentQuestion, langCode, lastItem.index, tText)
				case kindRow:
					setRowTranslation(currentQuestion, langCode, lastItem.index, tText)
				}
			}
			continue
		}

		if strings.HasPrefix(stripped, "- ") {
			val := strings.TrimSpace(stripped[2:])
			var varname string
			var recode string
			var hasTextEntry, exclusive bool
			if strings.Contains(val, "[") {
				hasTextEntry = reTextEntry.MatchString(val)
				if hasTextEntry {
					val = strings.TrimSpace(reTextEntry.ReplaceAllString(val, ""))
				}
				exclusive = reExclusive.MatchString(val)
				if exclusive {
					val = strings.TrimSpace(reExclusive.ReplaceAllString(val, ""))
				}
				ann := reChoiceAnnotation.FindStringSubmatch(val)
				if len(ann) >= 3 {
					val = strings.TrimSpace(ann[1])
					varname = ann[2]
					if len(ann) > 3 {
						recode = ann[3]
					}
				}
			}

			if strings.HasPrefix(currentQuestion.Type, "matrix") || currentQuestion.Type == "likert" {
				currentQuestion.Rows = append(currentQuestion.Rows, val)
				itemIdx := len(currentQuestion.Rows)
				lastItem = trackedItem{kind: kindRow, index: itemIdx}
				if varname != "" {
					setVariableName(currentQuestion, itemIdx, varname)
				}
				if recode != "" {
					setRecodeValue(currentQuestion, itemIdx, recode)
				}
				if exclusive {
					setExclusiveChoice(currentQuestion, itemIdx)
				}
			} else {
				currentQuestion.Choices = append(currentQuestion.Choices, val)
				itemIdx := len(currentQuestion.Choices)
				lastItem = trackedItem{kind: kindChoice, index: itemIdx}
				if varname != "" {
					setVariableName(currentQuestion, itemIdx, varname)
				}
				if recode != "" {
					setRecodeValue(currentQuestion, itemIdx, recode)
				}
				if hasTextEntry {
					setTextEntryChoice(currentQuestion, itemIdx)
				}
				if exclusive {
					setExclusiveChoice(currentQuestion, itemIdx)
				}
			}
			continue
		}

		if currentQuestion.Type == "description" {
			currentQuestion.BodyLines = append(currentQuestion.BodyLines, line)
			continue
		}
	}

	flushBlock()
	validateSpec(spec)
	return spec, nil
}
