package qsf

import (
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// parseQuestionSlab hands out QuestionSpec objects carved from backing
// arrays, turning hundreds of individual struct allocations into a handful
// of slab allocations. Objects are never freed individually, so sharing the
// backing array is safe.
type parseQuestionSlab struct {
	buf []QuestionSpec
	off int
}

func parseNewQuestionSlab() *parseQuestionSlab {
	return &parseQuestionSlab{}
}

func (sl *parseQuestionSlab) alloc() *QuestionSpec {
	if sl.off >= len(sl.buf) {
		sl.buf = make([]QuestionSpec, 32)
		sl.off = 0
	}
	q := &sl.buf[sl.off]
	sl.off++
	return q
}

// parseStrSlab carves zero-length string slices with capacity from shared
// backing arrays. Growth beyond the carved capacity reallocated by append
// is safe: it copies out of the slab.
type parseStrSlab struct {
	buf []string
	off int
}

func parseNewStrSlab() *parseStrSlab {
	return &parseStrSlab{}
}

func (sl *parseStrSlab) carve(capacity int) []string {
	if sl.off+capacity > len(sl.buf) {
		n := 1024
		if capacity > n {
			n = capacity
		}
		sl.buf = make([]string, n)
		sl.off = 0
	}
	out := sl.buf[sl.off : sl.off : sl.off+capacity]
	sl.off += capacity
	return out
}

func parseIsSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\f' || c == '\r'
}

func parseIsWord(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func parseIsDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func parseLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func parseTrimRightSpace(s string) string {
	end := len(s)
	for end > 0 && parseIsSpace(s[end-1]) {
		end--
	}
	return s[:end]
}

// parseScanRef scans s left-to-right for the first occurrence of
// @\w+ or QID\d+ (case-insensitive), mirroring reLoopFrom.
func parseScanRef(s string) (string, bool) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '@' {
			j := i + 1
			for j < len(s) && parseIsWord(s[j]) {
				j++
			}
			if j > i+1 {
				return s[i:j], true
			}
			continue
		}
		if (c == 'q' || c == 'Q') && i+3 < len(s) &&
			parseLower(s[i+1]) == 'i' && parseLower(s[i+2]) == 'd' && parseIsDigit(s[i+3]) {
			j := i + 3
			for j < len(s) && parseIsDigit(s[j]) {
				j++
			}
			return s[i:j], true
		}
	}
	return "", false
}

// parseScanLogicCondition mirrors reLogicCondition:
// (?i)(@\w+|QID\d+)/(\d+)\s+(\w+), first match anywhere in line.
func parseScanLogicCondition(line string) *LogicCondition {
	for i := 0; i < len(line); i++ {
		c := line[i]
		var refEnd int
		switch {
		case c == '@':
			j := i + 1
			for j < len(line) && parseIsWord(line[j]) {
				j++
			}
			if j == i+1 {
				continue
			}
			refEnd = j
		case (c == 'q' || c == 'Q') && i+3 < len(line) &&
			parseLower(line[i+1]) == 'i' && parseLower(line[i+2]) == 'd' && parseIsDigit(line[i+3]):
			j := i + 3
			for j < len(line) && parseIsDigit(line[j]) {
				j++
			}
			refEnd = j
		default:
			continue
		}
		if refEnd >= len(line) || line[refEnd] != '/' {
			continue
		}
		k := refEnd + 1
		numStart := k
		for k < len(line) && parseIsDigit(line[k]) {
			k++
		}
		if k == numStart {
			continue
		}
		choice, err := strconv.Atoi(line[numStart:k])
		if err != nil {
			continue
		}
		if k >= len(line) || !parseIsSpace(line[k]) {
			continue
		}
		for k < len(line) && parseIsSpace(line[k]) {
			k++
		}
		opStart := k
		for k < len(line) && parseIsWord(line[k]) {
			k++
		}
		if k == opStart {
			continue
		}
		raw := line[i:refEnd]
		qid := raw
		if raw[0] != '@' {
			qid = strings.ToUpper(raw)
		}
		return &LogicCondition{
			QID:      qid,
			Choice:   choice,
			Operator: line[opStart:k],
		}
	}
	return nil
}

// parseScanSkipRule mirrors reSkipRule:
// (?i)(\d+)\s+(\w+)\s+[→>]\s+(\S+), first match anywhere in line.
func parseScanSkipRule(line string) *SkipRule {
	for p := 0; p < len(line); p++ {
		if !parseIsDigit(line[p]) {
			continue
		}
		i := p
		for i < len(line) && parseIsDigit(line[i]) {
			i++
		}
		choice, err := strconv.Atoi(line[p:i])
		if err != nil {
			continue
		}
		if i >= len(line) || !parseIsSpace(line[i]) {
			continue
		}
		for i < len(line) && parseIsSpace(line[i]) {
			i++
		}
		condStart := i
		for i < len(line) && parseIsWord(line[i]) {
			i++
		}
		if i == condStart {
			continue
		}
		cond := line[condStart:i]
		if i >= len(line) || !parseIsSpace(line[i]) {
			continue
		}
		for i < len(line) && parseIsSpace(line[i]) {
			i++
		}
		if i >= len(line) {
			continue
		}
		switch {
		case line[i] == '>':
			i++
		case strings.HasPrefix(line[i:], "→"):
			i += len("→")
		default:
			continue
		}
		if i >= len(line) || !parseIsSpace(line[i]) {
			continue
		}
		for i < len(line) && parseIsSpace(line[i]) {
			i++
		}
		destStart := i
		for i < len(line) && !parseIsSpace(line[i]) {
			i++
		}
		if i == destStart {
			continue
		}
		return &SkipRule{
			Choice:      choice,
			Condition:   cond,
			Destination: line[destStart:i],
		}
	}
	return nil
}

// parseQuestionHeader parses "## Text [type] * @label" headers,
// mirroring reQuestion. ok=false when the line is not a question header.
func parseQuestionHeader(line string) (text, qtype string, required bool, label string, ok bool) {
	if len(line) < 3 || line[0] != '#' || line[1] != '#' {
		return "", "", false, "", false
	}
	if !parseIsSpace(line[2]) {
		return "", "", false, "", false
	}
	i := 2
	for i < len(line) && parseIsSpace(line[i]) {
		i++
	}
	s := parseTrimRightSpace(line[i:])

	// optional trailing @\w+ label
	j := len(s)
	for j > 0 && parseIsWord(s[j-1]) {
		j--
	}
	if j < len(s) && j > 0 && s[j-1] == '@' {
		label = s[j:]
		s = parseTrimRightSpace(s[:j-1])
	}

	// optional trailing required marker
	if s != "" && s[len(s)-1] == '*' {
		required = true
		s = parseTrimRightSpace(s[:len(s)-1])
	}

	// trailing [type]
	if s == "" || s[len(s)-1] != ']' {
		return "", "", false, "", false
	}
	open := strings.LastIndexByte(s, '[')
	if open < 0 {
		return "", "", false, "", false
	}
	qtype = strings.TrimSpace(s[open+1 : len(s)-1])
	if qtype == "" {
		return "", "", false, "", false
	}
	before := s[:open]
	if before == "" || !parseIsSpace(before[len(before)-1]) {
		return "", "", false, "", false
	}
	text = strings.TrimSpace(before)
	if text == "" {
		return "", "", false, "", false
	}
	return text, qtype, required, label, true
}

// parseIndexFold returns the index of the first case-insensitive
// occurrence of sub in s, or -1.
func parseIndexFold(s, sub string) int {
	if sub == "" || len(s) < len(sub) {
		return -1
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for k := 0; k < len(sub); k++ {
			if parseLower(s[i+k]) != parseLower(sub[k]) {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// parseStripTag removes all case-insensitive occurrences of tag along with
// surrounding whitespace, mirroring `\s*TAG\s*` regex replacement.
func parseStripTag(val, tag string) (string, bool) {
	found := false
	for {
		idx := parseIndexFold(val, tag)
		if idx < 0 {
			break
		}
		found = true
		start := idx
		for start > 0 && parseIsSpace(val[start-1]) {
			start--
		}
		end := idx + len(tag)
		for end < len(val) && parseIsSpace(val[end]) {
			end++
		}
		switch {
		case end >= len(val):
			val = val[:start]
		case start == 0:
			val = val[end:]
		default:
			val = val[:start] + val[end:]
		}
	}
	return val, found
}

// parseChoiceAnnotation mirrors reChoiceAnnotation on a trailing
// [VARNAME] or [VARNAME=n] group.
func parseChoiceAnnotation(val string) (base, varname, recode string, matched bool) {
	s := parseTrimRightSpace(val)
	if s == "" || s[len(s)-1] != ']' {
		return val, "", "", false
	}
	open := strings.LastIndexByte(s, '[')
	if open < 0 {
		return val, "", "", false
	}
	content := s[open+1 : len(s)-1]
	if content == "" {
		return val, "", "", false
	}
	name := content
	if eq := strings.IndexByte(content, '='); eq >= 0 {
		name = content[:eq]
		rec := content[eq+1:]
		if rec == "" {
			return val, "", "", false
		}
		for k := 0; k < len(rec); k++ {
			if !parseIsDigit(rec[k]) {
				return val, "", "", false
			}
		}
		recode = rec
	}
	if name == "" {
		return val, "", "", false
	}
	c0 := name[0]
	if c0 != '_' && (c0 < 'A' || c0 > 'Z') {
		return val, "", "", false
	}
	for k := 1; k < len(name); k++ {
		c := name[k]
		if c != '_' && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return val, "", "", false
		}
	}
	base = parseTrimRightSpace(s[:open])
	return base, name, recode, true
}

// parseAnswersCountLine mirrors reAnswersCount: ^(min|max)-answers:\s*(\d+)\s*$
func parseAnswersCountLine(stripped string) (kind string, n int, ok bool) {
	rest := stripped
	switch {
	case hasPrefixFold(rest, "min-answers:"):
		kind = "min"
		rest = rest[len("min-answers:"):]
	case hasPrefixFold(rest, "max-answers:"):
		kind = "max"
		rest = rest[len("max-answers:"):]
	default:
		return "", 0, false
	}
	rest = strings.TrimLeft(rest, " \t\f\r")
	end := len(rest)
	for end > 0 && parseIsSpace(rest[end-1]) {
		end--
	}
	num := rest[:end]
	if num == "" {
		return "", 0, false
	}
	for i := 0; i < len(num); i++ {
		if !parseIsDigit(num[i]) {
			return "", 0, false
		}
	}
	n, err := strconv.Atoi(num)
	if err != nil {
		return "", 0, false
	}
	return kind, n, true
}

// parseLangLine mirrors reLangLine: ^lang-([a-z]{2})(?:-(scale))?:\s*(.+)$
func parseLangLine(stripped string) (langCode string, isScale bool, text string, ok bool) {
	if !hasPrefixFold(stripped, "lang-") {
		return "", false, "", false
	}
	rest := stripped[len("lang-"):]
	if len(rest) < 2 {
		return "", false, "", false
	}
	a, b := parseLower(rest[0]), parseLower(rest[1])
	if a < 'a' || a > 'z' || b < 'a' || b > 'z' {
		return "", false, "", false
	}
	langCode = strings.ToUpper(rest[:2])
	rest = rest[2:]
	if hasPrefixFold(rest, "-scale") {
		isScale = true
		rest = rest[len("-scale"):]
	}
	if rest == "" || rest[0] != ':' {
		return "", false, "", false
	}
	rest = rest[1:]
	rest = strings.TrimLeft(rest, " \t\f\r")
	if rest == "" {
		return "", false, "", false
	}
	return langCode, isScale, rest, true
}

// ParseSurvey lexes the Markdown survey specification in a single pass.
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

	qslab := parseNewQuestionSlab()
	sslab := parseNewStrSlab()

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

		// "# Block" heading: ^#\s+ on the raw line, but not ##
		if len(line) >= 2 && line[0] == '#' && parseIsSpace(line[1]) && !strings.HasPrefix(line, "##") {
			flushBlock()
			currentBlock = &BlockSpec{
				Name:      strings.TrimSpace(strings.TrimPrefix(line, "#")),
				Questions: []*QuestionSpec{},
			}
			continue
		}

		if hasPrefixFold(stripped, "branch-if:") {
			cond := parseScanLogicCondition(stripped)
			if cond != nil && currentBlock != nil && currentQuestion == nil {
				currentBlock.BranchLogic = cond
			}
			continue
		}

		if hasPrefixFold(stripped, "loop-from:") {
			if raw, found := parseScanRef(stripped); found && currentBlock != nil && currentQuestion == nil {
				if raw[0] != '@' {
					raw = strings.ToUpper(raw)
				}
				currentBlock.LoopFrom = raw
			}
			continue
		}

		if hasPrefixFold(stripped, "carry-from:") {
			if raw, found := parseScanRef(stripped); found && currentQuestion != nil {
				if raw[0] != '@' {
					raw = strings.ToUpper(raw)
				}
				currentQuestion.CarryFrom = raw
			}
			continue
		}

		if hasPrefixFold(stripped, "show-if:") {
			cond := parseScanLogicCondition(stripped)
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
			rule := parseScanSkipRule(stripped)
			if rule != nil && currentQuestion != nil {
				currentQuestion.SkipLogic = append(currentQuestion.SkipLogic, rule)
			}
			continue
		}

		if text, qtype, required, label, ok := parseQuestionHeader(line); ok {
			flushQuestion()
			ensureBlock()
			currentQuestion = qslab.alloc()
			fillEmptyQuestion(currentQuestion, text, qtype, required)
			if label != "" {
				currentQuestion.Label = label
			}
			lastItem = trackedItem{kind: kindQuestionText}
			continue
		}

		if stripped == "---" {
			flushQuestion()
			ensureBlock()
			pb := qslab.alloc()
			*pb = QuestionSpec{IsPageBreak: true}
			currentBlock.Questions = append(currentBlock.Questions, pb)
			continue
		}

		if currentQuestion == nil {
			continue
		}

		if hasPrefixFold(stripped, "scale:") {
			raw := strings.TrimSpace(stripped[6:])
			scale := sslab.carve(strings.Count(raw, ",") + 1)
			for p := range strings.SplitSeq(raw, ",") {
				ps := strings.TrimSpace(p)
				if ps != "" {
					scale = append(scale, ps)
				}
			}
			currentQuestion.Scale = scale
			lastItem = trackedItem{kind: kindScale}
			continue
		}

		if kind, n, ok := parseAnswersCountLine(stripped); ok {
			if kind == "min" {
				currentQuestion.MinAnswers = n
			} else {
				currentQuestion.MaxAnswers = n
			}
			continue
		}

		if langCode, isScale, tText, ok := parseLangLine(stripped); ok {
			tText = strings.TrimSpace(tText)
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
				val, hasTextEntry = parseStripTag(val, "[+text]")
				val = strings.TrimSpace(val)
				var excl bool
				val, excl = parseStripTag(val, "[exclusive]")
				exclusive = excl
				val = strings.TrimSpace(val)
				if base, vn, rc, matched := parseChoiceAnnotation(val); matched {
					val = strings.TrimSpace(base)
					varname = vn
					recode = rc
				}
			}

			if strings.HasPrefix(currentQuestion.Type, "matrix") || currentQuestion.Type == "likert" {
				if currentQuestion.Rows == nil {
					currentQuestion.Rows = sslab.carve(8)
				}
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
				if currentQuestion.Choices == nil {
					currentQuestion.Choices = sslab.carve(8)
				}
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
