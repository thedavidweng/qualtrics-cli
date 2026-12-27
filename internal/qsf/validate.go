package qsf

import (
	"strconv"
	"strings"
)

// parseQuoteFast returns strconv.Quote(s), but for the common case of
// printable ASCII without quotes or backslashes it returns the wrapped
// string without a separate quoting pass, letting the caller fold it into a
// single concatenation allocation.
func parseQuoteFast(s string) (quoted string, trivial bool) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c > 0x7e || c == '"' || c == '\\' {
			return strconv.Quote(s), false
		}
	}
	return s, true
}

// parseQuoteConcat returns s quoted with double quotes, matching
// strconv.Quote exactly.
func parseQuoteConcat(s string) string {
	q, trivial := parseQuoteFast(s)
	if trivial {
		return "\"" + s + "\""
	}
	return q
}

// parseWriteQuote writes strconv.Quote(s) into b, fast-pathed for plain
// printable ASCII.
func parseWriteQuote(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c > 0x7e || c == '"' || c == '\\' {
			b.WriteString(strconv.Quote(s))
			return
		}
	}
	b.WriteByte('"')
	b.WriteString(s)
	b.WriteByte('"')
}

func shortText(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func validateSpec(spec *SurveySpec) {
	var seenLabels map[string]string
	for _, block := range spec.Blocks {
		for _, q := range block.Questions {
			if q.IsPageBreak {
				continue
			}
			name := shortText(q.Text, 60)
			if _, ok := questionTypes[strings.ToLower(q.Type)]; !ok && q.Type != "likert" {
				msg := "unknown question type [" + q.Type + "] on " + parseQuoteConcat(name) + ", falling back to [text]"
				if len(q.Choices) > 0 {
					msg += "; " + emitItoa(len(q.Choices)) + " choice(s) will be ignored"
				}
				spec.Warnings = append(spec.Warnings, msg)
				continue
			}
			switch {
			case q.Type == "mc" || q.Type == "mc-multi" || q.Type == "mc-dropdown" || q.Type == "rank":
				if len(q.Choices) == 0 && q.CarryFrom == "" {
					spec.Warnings = append(spec.Warnings, "question has no choices: "+parseQuoteConcat(name))
				}
			case strings.HasPrefix(q.Type, "matrix") || q.Type == "likert":
				if len(q.Rows) == 0 {
					spec.Warnings = append(spec.Warnings, "matrix question has no rows: "+parseQuoteConcat(name))
				}
				if len(q.Scale) == 0 {
					spec.Warnings = append(spec.Warnings, "matrix question has no scale: "+parseQuoteConcat(name))
				}
				if q.Type == "likert" {
					if len(q.ExclusiveChoices) > 0 {
						spec.Warnings = append(spec.Warnings, "[exclusive] on [likert] "+parseQuoteConcat(name)+" has no effect; each item becomes its own question")
					}
					if len(q.TextEntryChoices) > 0 {
						spec.Warnings = append(spec.Warnings, "[+text] on [likert] rows of "+parseQuoteConcat(name)+" has no effect; ignoring")
					}
					if len(q.RecodeValues) > 0 {
						spec.Warnings = append(spec.Warnings, "recode values on [likert] rows of "+parseQuoteConcat(name)+" have no effect; use [VARNAME] for export tags")
					}
					if q.MinAnswers > 0 || q.MaxAnswers > 0 {
						spec.Warnings = append(spec.Warnings, "min/max-answers on [likert] "+parseQuoteConcat(name)+" has no effect; each item is single-answer")
					}
					if q.CarryFrom != "" {
						spec.Warnings = append(spec.Warnings, "carry-from on [likert] "+parseQuoteConcat(name)+" has no effect; items come from rows")
					}
				}
			case q.Type == "description":
				if strings.TrimSpace(q.Text) == "" && strings.TrimSpace(joinBody(q.BodyLines)) == "" {
					spec.Warnings = append(spec.Warnings, "description question has neither heading nor body text; it will import blank")
				}
			}
			if q.Label != "" {
				if prev, dup := seenLabels[q.Label]; dup {
					var b strings.Builder
					b.Grow(len(q.Label) + len(name) + len(prev) + 80)
					b.WriteString("duplicate label @")
					b.WriteString(q.Label)
					b.WriteString(" on ")
					parseWriteQuote(&b, name)
					b.WriteString(" (first used on ")
					parseWriteQuote(&b, prev)
					b.WriteString("); export tags must be unique")
					spec.Warnings = append(spec.Warnings, b.String())
				} else {
					if seenLabels == nil {
						seenLabels = make(map[string]string)
					}
					seenLabels[q.Label] = name
				}
			}
			if q.MinAnswers > 0 || q.MaxAnswers > 0 {
				if q.Type != "mc-multi" && q.Type != "likert" {
					spec.Warnings = append(spec.Warnings, "min/max-answers on "+parseQuoteConcat(name)+" only applies to [mc-multi]; ignoring")
				} else {
					if q.MinAnswers > 0 && q.MaxAnswers > 0 && q.MinAnswers > q.MaxAnswers {
						spec.Warnings = append(spec.Warnings, "min-answers "+emitItoa(q.MinAnswers)+" exceeds max-answers "+emitItoa(q.MaxAnswers)+" on "+parseQuoteConcat(name)+"; ignoring both")
					} else {
						if q.MaxAnswers > len(q.Choices) && q.CarryFrom == "" {
							spec.Warnings = append(spec.Warnings, "max-answers "+emitItoa(q.MaxAnswers)+" exceeds "+emitItoa(len(q.Choices))+" choices on "+parseQuoteConcat(name)+"; ignoring")
						} else {
							limit := "at most " + emitItoa(q.MaxAnswers)
							if q.MinAnswers > 0 && q.MaxAnswers > 0 && q.MinAnswers == q.MaxAnswers {
								limit = "exactly " + emitItoa(q.MaxAnswers)
							} else if q.MinAnswers > 0 && q.MaxAnswers == 0 {
								limit = "at least " + emitItoa(q.MinAnswers)
							}
							spec.Warnings = append(spec.Warnings, "answer-count limit ("+limit+") on "+parseQuoteConcat(name)+" has no verified QSF representation and is not enforced; keep the limit in the question text and set Response Requirements manually after import")
						}
					}
				}
			}
			if len(q.ExclusiveChoices) > 0 && (q.Type == "text" || q.Type == "text-essay" || q.Type == "description") {
				spec.Warnings = append(spec.Warnings, "[exclusive] on "+parseQuoteConcat(name)+" has no choices to apply to; ignoring")
			}
		}
	}

	var likertLabels map[string]int
	for _, block := range spec.Blocks {
		for _, q := range block.Questions {
			if !q.IsPageBreak && q.Type == "likert" && q.Label != "" {
				if likertLabels == nil {
					likertLabels = make(map[string]int)
				}
				likertLabels["@"+q.Label] = len(q.Rows)
			}
		}
	}
	if len(likertLabels) > 0 {
		refHits := func(ref, kind string) {
			if n, ok := likertLabels[ref]; ok {
				spec.Warnings = append(spec.Warnings, kind+" references @"+ref[1:]+" which expands to "+emitItoa(n)+" questions; only the first is targeted")
			}
		}
		for _, block := range spec.Blocks {
			if block.BranchLogic != nil {
				refHits(block.BranchLogic.QID, "branch-if")
			}
			if block.LoopFrom != "" {
				refHits(block.LoopFrom, "loop-from")
			}
			if block.DisplayLogic != nil {
				refHits(block.DisplayLogic.QID, "show-if")
			}
			for _, q := range block.Questions {
				if q.IsPageBreak {
					continue
				}
				name := shortText(q.Text, 60)
				if q.DisplayLogic != nil {
					refHits(q.DisplayLogic.QID, "show-if on "+name)
				}
				if q.CarryFrom != "" {
					refHits(q.CarryFrom, "carry-from on "+name)
				}
				for _, sl := range q.SkipLogic {
					refHits(sl.Destination, "skip-if on "+name)
				}
			}
		}
	}
}
