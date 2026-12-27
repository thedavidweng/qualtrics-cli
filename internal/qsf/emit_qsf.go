package qsf

import (
	"maps"
	"strconv"
	"strings"
	"time"
)

// emitNumStr and the keyed tables cache small integer strings to avoid
// repeated concatenation allocations in hot emission loops.
var (
	emitNumStr    [1024]string
	emitQIDStr    [1024]string
	emitQTagStr   [1024]string
	emitFlowIDStr [1024]string
)

func init() {
	for i := range emitNumStr {
		num := strconv.Itoa(i)
		emitNumStr[i] = num
		emitQIDStr[i] = "QID" + num
		emitQTagStr[i] = "Q" + num
		emitFlowIDStr[i] = "FL_" + num
	}
}

func emitItoa(n int) string {
	if n >= 0 && n < len(emitNumStr) {
		return emitNumStr[n]
	}
	return strconv.Itoa(n)
}

func emitQID(n int) string {
	if n >= 0 && n < len(emitQIDStr) {
		return emitQIDStr[n]
	}
	return "QID" + emitItoa(n)
}

func emitQTag(n int) string {
	if n >= 0 && n < len(emitQTagStr) {
		return emitQTagStr[n]
	}
	return "Q" + emitItoa(n)
}

func emitFlowID(n int) string {
	if n >= 0 && n < len(emitFlowIDStr) {
		return emitFlowIDStr[n]
	}
	return "FL_" + emitItoa(n)
}

// emitShared holds immutable payload fragments shared across questions in a
// single build. They are never mutated after creation.
type emitShared struct {
	boxes            map[string]any
	dataVisibility   map[string]any
	configUseText    map[string]any
	validationOn     map[string]any
	validationOff    map[string]any
	validationDB     map[string]any
	searchSource     map[string]any
	matrixConfig     map[string]any
	skin             map[string]any
	pageBreakElement map[string]any
	emptyList        []any
	emptyListAny     any
}

func emitNewShared() *emitShared {
	shared := &emitShared{
		dataVisibility: map[string]any{"Private": false, "Hidden": false},
		configUseText:  map[string]any{"QuestionDescriptionOption": "UseText"},
		validationOn: map[string]any{"Settings": map[string]any{
			"ForceResponse":     "ON",
			"ForceResponseType": "ON",
			"Type":              "None",
		}},
		validationOff: map[string]any{"Settings": map[string]any{
			"ForceResponse":     "OFF",
			"ForceResponseType": "ON",
			"Type":              "None",
		}},
		validationDB: map[string]any{"Settings": map[string]any{"Type": "None"}},
		searchSource: map[string]any{"AllowFreeResponse": "false"},
		matrixConfig: map[string]any{
			"QuestionDescriptionOption": "UseText",
			"TextPosition":              "inline",
			"ChoiceColumnWidth":         40,
			"RepeatHeaders":             "none",
			"WhiteSpace":                "OFF",
			"MobileFirst":               true,
		},
		skin:             map[string]any{"brandingId": nil, "templateId": "*base", "overrides": nil},
		pageBreakElement: map[string]any{"Type": "Page Break"},
		emptyList:        []any{},
	}
	shared.emptyListAny = shared.emptyList
	return shared
}

// emitBox interns a string as a pre-boxed interface value once per build;
// inserting an already-boxed value into a map[string]any does not allocate,
// while inserting a string variable does.
func emitBox(shared *emitShared, str string) any {
	if v, ok := shared.boxes[str]; ok {
		return v
	}
	v := any(str)
	if shared.boxes == nil {
		shared.boxes = make(map[string]any)
	}
	shared.boxes[str] = v
	return v
}

// emitCloneQuestion copies a question deeply enough that resolution-time
// mutation of references never touches the caller's spec. Questions without
// any resolvable references are never mutated during emission, so the
// original can be shared read-only.
func emitCloneQuestion(q *QuestionSpec) *QuestionSpec {
	if q.CarryFrom == "" && q.DisplayLogic == nil && len(q.SkipLogic) == 0 {
		return q
	}
	c := *q
	if q.DisplayLogic != nil {
		dl := *q.DisplayLogic
		c.DisplayLogic = &dl
	}
	if q.SkipLogic != nil {
		sls := make([]*SkipRule, len(q.SkipLogic))
		for i, sl := range q.SkipLogic {
			s := *sl
			sls[i] = &s
		}
		c.SkipLogic = sls
	}
	return &c
}

func emitCloneLogicCondition(dl *LogicCondition) *LogicCondition {
	if dl == nil {
		return nil
	}
	c := *dl
	return &c
}

func emitCloneSkipRules(rules []*SkipRule) []*SkipRule {
	if rules == nil {
		return nil
	}
	out := make([]*SkipRule, len(rules))
	for i, sl := range rules {
		s := *sl
		out[i] = &s
	}
	return out
}

// emitNormalize clones the survey spec and expands likert rows on the clone,
// leaving the caller's spec structurally untouched.
func emitNormalize(survey *SurveySpec) *SurveySpec {
	clone := &SurveySpec{
		Title:          survey.Title,
		Language:       survey.Language,
		Description:    survey.Description,
		ExtraLanguages: survey.ExtraLanguages,
		Blocks:         make([]*BlockSpec, len(survey.Blocks)),
	}
	for bi, block := range survey.Blocks {
		nb := &BlockSpec{
			Name:         block.Name,
			BranchLogic:  emitCloneLogicCondition(block.BranchLogic),
			DisplayLogic: emitCloneLogicCondition(block.DisplayLogic),
			LoopFrom:     block.LoopFrom,
		}
		expanded := make([]*QuestionSpec, 0, len(block.Questions))
		for _, q := range block.Questions {
			if q.IsPageBreak || q.Type != "likert" {
				expanded = append(expanded, emitCloneQuestion(q))
				continue
			}
			for i, row := range q.Rows {
				nq := newEmptyQuestion(q.Text+" "+row, "mc", q.Required)
				nq.DisplayLogic = emitCloneLogicCondition(q.DisplayLogic)
				nq.SkipLogic = emitCloneSkipRules(q.SkipLogic)
				nq.Choices = append([]string{}, q.Scale...)
				if len(q.TextTranslations) > 0 || len(q.RowTranslations) > 0 {
					nq.TextTranslations = make(map[string]string, len(q.TextTranslations)+len(q.RowTranslations))
					maps.Copy(nq.TextTranslations, q.TextTranslations)
				}
				if len(q.ScaleTranslations) > 0 {
					nq.ChoiceTranslations = make(map[string]map[int]string, len(q.ScaleTranslations))
				}
				for lang, rows := range q.RowTranslations {
					if rt, ok := rows[i+1]; ok {
						stem := q.TextTranslations[lang]
						if stem == "" {
							stem = q.Text
						}
						nq.TextTranslations[lang] = stem + " " + rt
					}
				}
				for lang, sc := range q.ScaleTranslations {
					m := make(map[int]string, len(sc))
					for j, s := range sc {
						m[j+1] = s
					}
					nq.ChoiceTranslations[lang] = m
				}
				if name, ok := q.VariableNames[i+1]; ok {
					nq.Label = name
				} else if q.Label != "" {
					nq.Label = q.Label + "_" + emitItoa(i+1)
				}
				nq.LikertBase = q.Label
				expanded = append(expanded, nq)
			}
		}
		nb.Questions = expanded
		clone.Blocks[bi] = nb
	}
	return clone
}

// emitAssignIDs walks the normalized spec, assigning question IDs and
// collecting block/question metadata.
func emitAssignIDs(spec *SurveySpec, shared *emitShared) ([]questionTriple, []*blockData) {
	qidCounter := 1
	skipIDCounter := 1
	blocksData := make([]*blockData, 0, len(spec.Blocks))
	nQuestions := 0
	for _, block := range spec.Blocks {
		nQuestions += len(block.Questions)
	}
	allTriples := make([]questionTriple, 0, nQuestions)

	for i, block := range spec.Blocks {
		blockID := randID("BL_")
		var blockElements []map[string]any
		if len(block.Questions) > 0 {
			blockElements = make([]map[string]any, 0, len(block.Questions))
		}
		blockDL := block.DisplayLogic

		for _, q := range block.Questions {
			if q.IsPageBreak {
				blockElements = append(blockElements, shared.pageBreakElement)
			} else {
				qid := emitQID(qidCounter)
				elem := make(map[string]any, 3)
				elem["Type"] = "Question"
				elem["QuestionID"] = emitBox(shared, qid)
				if len(q.SkipLogic) > 0 {
					skipEntries := make([]map[string]any, 0, len(q.SkipLogic))
					for k, sl := range q.SkipLogic {
						skipEntries = append(skipEntries, buildSkipLogicEntry(sl, qid, q, skipIDCounter+k))
					}
					skipIDCounter += len(q.SkipLogic)
					elem["SkipLogic"] = skipEntries
				}
				blockElements = append(blockElements, elem)
				allTriples = append(allTriples, questionTriple{
					qidNum:            qidCounter,
					qid:               qid,
					question:          q,
					blockDisplayLogic: blockDL,
				})
				qidCounter++
			}
		}

		bType := "Standard"
		if i == 0 {
			bType = "Default"
		}

		blocksData = append(blocksData, &blockData{
			id:          blockID,
			name:        block.Name,
			blockType:   bType,
			elements:    blockElements,
			branchLogic: block.BranchLogic,
			loopFrom:    block.LoopFrom,
		})
	}
	return allTriples, blocksData
}

// emitResolveLabels resolves @label references on the normalized clone in
// place, returning warnings for unresolved references.
func emitResolveLabels(allTriples []questionTriple, blocksData []*blockData) []string {
	labelToQID := make(map[string]string, len(allTriples))
	seenBase := make(map[string]bool)
	for _, t := range allTriples {
		if t.question.Label != "" {
			labelToQID[t.question.Label] = t.qid
		}
		if base := t.question.LikertBase; base != "" && !seenBase[base] {
			seenBase[base] = true
			labelToQID[base] = t.qid
		}
	}

	var warnings []string
	resolve := func(ref string) string {
		if strings.HasPrefix(ref, "@") {
			label := ref[1:]
			if r, ok := labelToQID[label]; ok {
				return r
			}
			warnings = append(warnings, "unresolved label @"+label+"; reference left as-is and Qualtrics will not resolve it")
		}
		return ref
	}

	for _, t := range allTriples {
		q := t.question
		if q.CarryFrom != "" {
			q.CarryFrom = resolve(q.CarryFrom)
		}
		if q.DisplayLogic != nil {
			q.DisplayLogic.QID = resolve(q.DisplayLogic.QID)
		}
		for _, sl := range q.SkipLogic {
			sl.Destination = resolve(sl.Destination)
		}
	}

	for _, bd := range blocksData {
		if bd.loopFrom != "" {
			bd.loopFrom = resolve(bd.loopFrom)
		}
		if bd.branchLogic != nil {
			bd.branchLogic.QID = resolve(bd.branchLogic.QID)
		}
	}
	return warnings
}

func emitBlocksPayload(blocksData []*blockData, qidToQuestion map[string]*QuestionSpec) []any {
	blPayload := make([]any, 0, len(blocksData)+1)
	for _, bd := range blocksData {
		entry := make(map[string]any, 6)
		entry["Type"] = bd.blockType
		entry["Description"] = bd.name
		entry["ID"] = bd.id
		entry["BlockElements"] = bd.elements
		if bd.loopFrom != "" {
			srcQ := qidToQuestion[bd.loopFrom]
			nChoices := 0
			if srcQ != nil {
				nChoices = len(srcQ.Choices)
			}
			locator := "q://" + bd.loopFrom + "/ChoiceGroup/SelectedChoices"
			staticMap := make(map[string]any, nChoices)
			for j := 0; j < nChoices; j++ {
				staticMap[emitItoa(j+1)] = map[string]any{"2": ""}
			}
			entry["SubType"] = ""
			entry["Options"] = map[string]any{
				"BlockLocking":       "false",
				"RandomizeQuestions": "false",
				"Looping":            "Question",
				"LoopingOptions": map[string]any{
					"Locator":            locator,
					"QID":                bd.loopFrom,
					"ChoiceGroupLocator": locator,
					"Static":             staticMap,
					"Randomization":      "None",
				},
			}
		}
		blPayload = append(blPayload, entry)
	}

	blPayload = append(blPayload, map[string]any{
		"Type":        "Trash",
		"Description": "Trash / Unused Questions",
		"ID":          randID("BL_"),
	})

	return blPayload
}

func emitFlowPayload(blocksData []*blockData) map[string]any {
	flowCounter := 2
	var flowItems []any
	if len(blocksData) > 0 {
		flowItems = make([]any, 0, len(blocksData))
	}
	for _, bd := range blocksData {
		switch {
		case bd.loopFrom != "":
			flowItems = append(flowItems, map[string]any{
				"ID":     bd.id,
				"Type":   "Standard",
				"FlowID": emitFlowID(flowCounter),
			})
			flowCounter++
		case bd.branchLogic != nil:
			branchFlowID := emitFlowID(flowCounter)
			flowCounter++
			nestedFlowID := emitFlowID(flowCounter)
			flowCounter++
			flowItems = append(flowItems, map[string]any{
				"Type":        "Branch",
				"FlowID":      branchFlowID,
				"Description": "New Branch",
				"BranchLogic": buildBranchLogic(bd.branchLogic),
				"Flow": []any{
					map[string]any{
						"Type":     "Block",
						"ID":       bd.id,
						"FlowID":   nestedFlowID,
						"Autofill": []any{},
					},
				},
			})
		default:
			flowItems = append(flowItems, map[string]any{
				"ID":       bd.id,
				"Type":     "Block",
				"FlowID":   emitFlowID(flowCounter),
				"Autofill": []any{},
			})
			flowCounter++
		}
	}
	return map[string]any{
		"Flow":       flowItems,
		"Properties": map[string]any{"Count": flowCounter - 1},
		"FlowID":     "FL_1",
		"Type":       "Root",
	}
}

// emitElementBoxed is emitElement with interned string boxing: the same
// strings recur across hundreds of elements per build.
func emitElementBoxed(shared *emitShared, surveyID, element, primary string, secondary, tertiary, payload any) map[string]any {
	return map[string]any{
		"SurveyID":           emitBox(shared, surveyID),
		"Element":            emitBox(shared, element),
		"PrimaryAttribute":   emitBox(shared, primary),
		"SecondaryAttribute": secondary,
		"TertiaryAttribute":  tertiary,
		"Payload":            payload,
	}
}

// emitElementSQ emits an SQ element using caller-supplied boxed values.
func emitElementSQ(shared *emitShared, surveyID, primary string, secondary, payload any) map[string]any {
	return map[string]any{
		"SurveyID":           emitBox(shared, surveyID),
		"Element":            emitBox(shared, "SQ"),
		"PrimaryAttribute":   emitBox(shared, primary),
		"SecondaryAttribute": secondary,
		"TertiaryAttribute":  nil,
		"Payload":            payload,
	}
}

// BuildQSF compiles a parsed survey spec into a QSF document. The input spec
// is not structurally mutated: likert expansion and label resolution operate
// on an internal clone, so calling BuildQSF repeatedly on the same spec is
// idempotent.
func BuildQSF(survey *SurveySpec) (map[string]any, error) {
	shared := emitNewShared()

	// Phase 1: normalize (clone + expand likert rows).
	spec := emitNormalize(survey)

	// Phase 2: assign question/block IDs.
	allTriples, blocksData := emitAssignIDs(spec, shared)

	// Phase 3: resolve @label references, collecting warnings.
	warnings := emitResolveLabels(allTriples, blocksData)
	for _, w := range warnings {
		seen := false
		for _, existing := range survey.Warnings {
			if existing == w {
				seen = true
				break
			}
		}
		if !seen {
			survey.Warnings = append(survey.Warnings, w)
		}
	}

	// Phase 4: emit blocks, flow and question elements.
	surveyID := randID("SV_")
	emitBox(shared, surveyID)
	userID := randID("UR_")
	rsID := randID("RS_")
	now := time.Now().UTC().Format("2006-01-02 15:04:05")

	qidToQuestion := make(map[string]*QuestionSpec, len(allTriples))
	for _, t := range allTriples {
		qidToQuestion[t.qid] = t.question
	}

	blElement := emitElementBoxed(shared, surveyID, "BL", "Survey Blocks", nil, nil,
		emitBlocksPayload(blocksData, qidToQuestion))
	flElement := emitElementBoxed(shared, surveyID, "FL", "Survey Flow", nil, nil,
		emitFlowPayload(blocksData))
	projElement := emitElementBoxed(shared, surveyID, "PROJ", "CORE", nil, "1.1.0",
		map[string]any{"ProjectCategory": "CORE", "SchemaVersion": "1.1.0"})
	qcElement := emitElementBoxed(shared, surveyID, "QC", "Survey Question Count",
		emitItoa(len(allTriples)), nil, nil)
	rsElement := emitElementBoxed(shared, surveyID, "RS", rsID, "Default Response Set", nil, nil)
	scoElement := emitElementBoxed(shared, surveyID, "SCO", "Scoring", nil, nil, map[string]any{
		"ScoringCategories":            shared.emptyListAny,
		"ScoringCategoryGroups":        shared.emptyListAny,
		"ScoringSummaryCategory":       nil,
		"ScoringSummaryAfterQuestions": 0,
		"ScoringSummaryAfterSurvey":    0,
		"DefaultScoringCategory":       nil,
		"AutoScoringCategory":          nil,
	})

	soPayload := map[string]any{
		"BackButton":                  "false",
		"SaveAndContinue":             "true",
		"SurveyProtection":            "PublicSurvey",
		"BallotBoxStuffingPrevention": "false",
		"NoIndex":                     "Yes",
		"SecureResponseFiles":         "true",
		"SurveyExpiration":            "None",
		"SurveyTermination":           "DefaultMessage",
		"Header":                      "",
		"Footer":                      "",
		"ProgressBarDisplay":          "None",
		"PartialData":                 "+1 week",
		"ValidationMessage":           "",
		"PreviousButton":              "",
		"NextButton":                  "",
		"SurveyTitle":                 survey.Title,
		"SkinLibrary":                 "qualtrics",
		"SkinType":                    "templated",
		"Skin":                        shared.skin,
		"NewScoring":                  1,
		"SurveyMetaDescription":       "",
	}

	if len(survey.ExtraLanguages) > 0 {
		avail := make(map[string]any, len(survey.ExtraLanguages)+1)
		avail[survey.Language] = shared.emptyListAny
		for _, el := range survey.ExtraLanguages {
			avail[el] = shared.emptyListAny
		}
		soPayload["AvailableLanguages"] = avail
		soPayload["HiddenLanguages"] = shared.emptyListAny
		soPayload["CustomLanguages"] = shared.emptyListAny
		soPayload["MetaDataTranslations"] = map[string]any{}
	}

	soElement := emitElementBoxed(shared, surveyID, "SO", "Survey Options", nil, nil, soPayload)

	sqElements := make([]any, 0, len(allTriples))
	for _, t := range allTriples {
		qDesc := t.question.Text
		if len(qDesc) > 99 {
			qDesc = qDesc[:99]
		}
		qDescBox := any(qDesc)
		sqElements = append(sqElements, emitElementSQ(shared, surveyID,
			t.qid, qDescBox,
			emitQuestionPayload(t.question, t, t.blockDisplayLogic, shared, qDesc, qDescBox)))
	}

	statElement := emitElementBoxed(shared, surveyID, "STAT", "Survey Statistics", nil, nil,
		map[string]any{"MobileCompatible": true, "ID": "Survey Statistics"})

	// Phase 5: assemble the document.
	var surveyDesc any = survey.Description
	if survey.Description == "" {
		surveyDesc = nil
	}

	elements := make([]any, 0, 8+len(sqElements))
	elements = append(elements,
		blElement,
		flElement,
		projElement,
		qcElement,
		rsElement,
		scoElement,
		soElement,
	)
	elements = append(elements, sqElements...)
	elements = append(elements, statElement)

	return map[string]any{
		"SurveyEntry": map[string]any{
			"SurveyID":                surveyID,
			"SurveyName":              survey.Title,
			"SurveyDescription":       surveyDesc,
			"SurveyOwnerID":           userID,
			"SurveyBrandID":           "qualtrics",
			"DivisionID":              nil,
			"SurveyLanguage":          survey.Language,
			"SurveyActiveResponseSet": rsID,
			"SurveyStatus":            "Inactive",
			"SurveyStartDate":         "0000-00-00 00:00:00",
			"SurveyExpirationDate":    "0000-00-00 00:00:00",
			"SurveyCreationDate":      now,
			"CreatorID":               userID,
			"LastModified":            now,
			"LastAccessed":            "0000-00-00 00:00:00",
			"LastActivated":           "0000-00-00 00:00:00",
			"Deleted":                 nil,
		},
		"SurveyElements": elements,
	}, nil
}
