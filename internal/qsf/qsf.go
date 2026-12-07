package qsf

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
)

const alphaNum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randID(prefix string) string {
	const length = 15
	b := make([]byte, len(prefix)+length)
	copy(b, prefix)
	for i := len(prefix); i < len(b); i++ {
		b[i] = alphaNum[rand.IntN(len(alphaNum))]
	}
	return string(b)
}

type questionTriple struct {
	qidNum            int
	question          *QuestionSpec
	blockDisplayLogic *LogicCondition
}

type blockData struct {
	id          string
	name        string
	blockType   string
	elements    []map[string]any
	branchLogic *LogicCondition
	loopFrom    string
}

func expandLikert(survey *SurveySpec) {
	for _, block := range survey.Blocks {
		var expanded []*QuestionSpec
		for _, q := range block.Questions {
			if q.IsPageBreak || q.Type != "likert" {
				expanded = append(expanded, q)
				continue
			}
			for i, row := range q.Rows {
				nq := newEmptyQuestion(q.Text+" "+row, "mc", q.Required)
				nq.DisplayLogic = q.DisplayLogic
				nq.SkipLogic = q.SkipLogic
				nq.Choices = append([]string{}, q.Scale...)
				nq.TextTranslations = map[string]string{}
				nq.ChoiceTranslations = map[string]map[int]string{}
				nq.RowTranslations = map[string]map[int]string{}
				nq.ScaleTranslations = map[string][]string{}
				maps.Copy(nq.TextTranslations, q.TextTranslations)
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
					m := make(map[int]string)
					for j, s := range sc {
						m[j+1] = s
					}
					nq.ChoiceTranslations[lang] = m
				}
				if name, ok := q.VariableNames[i+1]; ok {
					nq.Label = name
				} else if q.Label != "" {
					nq.Label = fmt.Sprintf("%s_%d", q.Label, i+1)
				}
				nq.LikertBase = q.Label
				expanded = append(expanded, nq)
			}
		}
		block.Questions = expanded
	}
}

func resolveReferences(survey *SurveySpec, allTriples []questionTriple, blocksData []*blockData) {
	labelToQID := make(map[string]string, len(allTriples))
	seenBase := make(map[string]bool)
	for _, t := range allTriples {
		if t.question.Label != "" {
			labelToQID[t.question.Label] = fmt.Sprintf("QID%d", t.qidNum)
		}
		if base := t.question.LikertBase; base != "" && !seenBase[base] {
			seenBase[base] = true
			labelToQID[base] = fmt.Sprintf("QID%d", t.qidNum)
		}
	}

	resolve := func(ref string) string {
		if strings.HasPrefix(ref, "@") {
			label := ref[1:]
			if r, ok := labelToQID[label]; ok {
				return r
			}
			survey.Warnings = append(survey.Warnings, "unresolved label @"+label+"; reference left as-is and Qualtrics will not resolve it")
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
}

func BuildQSF(survey *SurveySpec) (map[string]any, error) {
	expandLikert(survey)
	surveyID := randID("SV_")
	userID := randID("UR_")
	rsID := randID("RS_")
	now := time.Now().UTC().Format("2006-01-02 15:04:05")

	qidCounter := 1
	skipIDCounter := 1
	blocksData := make([]*blockData, 0, len(survey.Blocks))
	nQuestions := 0
	for _, block := range survey.Blocks {
		nQuestions += len(block.Questions)
	}
	allTriples := make([]questionTriple, 0, nQuestions)

	for i, block := range survey.Blocks {
		blockID := randID("BL_")
		var blockElements []map[string]any
		if len(block.Questions) > 0 {
			blockElements = make([]map[string]any, 0, len(block.Questions))
		}
		blockDL := block.DisplayLogic

		for _, q := range block.Questions {
			if q.IsPageBreak {
				blockElements = append(blockElements, map[string]any{"Type": "Page Break"})
			} else {
				qid := fmt.Sprintf("QID%d", qidCounter)
				elem := map[string]any{"Type": "Question", "QuestionID": qid}
				if len(q.SkipLogic) > 0 {
					var skipEntries []map[string]any
					for k, sl := range q.SkipLogic {
						skipEntries = append(skipEntries, buildSkipLogicEntry(sl, qid, q, skipIDCounter+k))
					}
					skipIDCounter += len(q.SkipLogic)
					elem["SkipLogic"] = skipEntries
				}
				blockElements = append(blockElements, elem)
				allTriples = append(allTriples, questionTriple{
					qidNum:            qidCounter,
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

	resolveReferences(survey, allTriples, blocksData)

	qidToQuestion := make(map[string]*QuestionSpec, len(allTriples))
	for _, t := range allTriples {
		qidToQuestion[fmt.Sprintf("QID%d", t.qidNum)] = t.question
	}

	blPayload := make([]any, 0, len(blocksData)+1)
	for _, bd := range blocksData {
		entry := map[string]any{
			"Type":          bd.blockType,
			"Description":   bd.name,
			"ID":            bd.id,
			"BlockElements": bd.elements,
		}
		if bd.loopFrom != "" {
			srcQ := qidToQuestion[bd.loopFrom]
			nChoices := 0
			if srcQ != nil {
				nChoices = len(srcQ.Choices)
			}
			locator := fmt.Sprintf("q://%s/ChoiceGroup/SelectedChoices", bd.loopFrom)
			staticMap := make(map[string]any)
			for j := 0; j < nChoices; j++ {
				staticMap[strconv.Itoa(j+1)] = map[string]any{"2": ""}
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

	blElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "BL",
		"PrimaryAttribute":   "Survey Blocks",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  nil,
		"Payload":            blPayload,
	}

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
				"FlowID": fmt.Sprintf("FL_%d", flowCounter),
			})
			flowCounter++
		case bd.branchLogic != nil:
			branchFlowID := fmt.Sprintf("FL_%d", flowCounter)
			flowCounter++
			nestedFlowID := fmt.Sprintf("FL_%d", flowCounter)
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
				"FlowID":   fmt.Sprintf("FL_%d", flowCounter),
				"Autofill": []any{},
			})
			flowCounter++
		}
	}

	flElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "FL",
		"PrimaryAttribute":   "Survey Flow",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  nil,
		"Payload": map[string]any{
			"Flow":       flowItems,
			"Properties": map[string]any{"Count": flowCounter - 1},
			"FlowID":     "FL_1",
			"Type":       "Root",
		},
	}

	projElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "PROJ",
		"PrimaryAttribute":   "CORE",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  "1.1.0",
		"Payload":            map[string]any{"ProjectCategory": "CORE", "SchemaVersion": "1.1.0"},
	}

	qcElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "QC",
		"PrimaryAttribute":   "Survey Question Count",
		"SecondaryAttribute": strconv.Itoa(len(allTriples)),
		"TertiaryAttribute":  nil,
		"Payload":            nil,
	}

	rsElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "RS",
		"PrimaryAttribute":   rsID,
		"SecondaryAttribute": "Default Response Set",
		"TertiaryAttribute":  nil,
		"Payload":            nil,
	}

	scoElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "SCO",
		"PrimaryAttribute":   "Scoring",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  nil,
		"Payload": map[string]any{
			"ScoringCategories":            []any{},
			"ScoringCategoryGroups":        []any{},
			"ScoringSummaryCategory":       nil,
			"ScoringSummaryAfterQuestions": 0,
			"ScoringSummaryAfterSurvey":    0,
			"DefaultScoringCategory":       nil,
			"AutoScoringCategory":          nil,
		},
	}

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
		"Skin":                        map[string]any{"brandingId": nil, "templateId": "*base", "overrides": nil},
		"NewScoring":                  1,
		"SurveyMetaDescription":       "",
	}

	if len(survey.ExtraLanguages) > 0 {
		avail := map[string]any{survey.Language: []any{}}
		for _, el := range survey.ExtraLanguages {
			avail[el] = []any{}
		}
		soPayload["AvailableLanguages"] = avail
		soPayload["HiddenLanguages"] = []any{}
		soPayload["CustomLanguages"] = []any{}
		soPayload["MetaDataTranslations"] = map[string]any{}
	}

	soElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "SO",
		"PrimaryAttribute":   "Survey Options",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  nil,
		"Payload":            soPayload,
	}

	sqElements := make([]any, 0, len(allTriples))
	for _, t := range allTriples {
		qDesc := t.question.Text
		if len(qDesc) > 99 {
			qDesc = qDesc[:99]
		}
		sqElements = append(sqElements, map[string]any{
			"SurveyID":           surveyID,
			"Element":            "SQ",
			"PrimaryAttribute":   fmt.Sprintf("QID%d", t.qidNum),
			"SecondaryAttribute": qDesc,
			"TertiaryAttribute":  nil,
			"Payload":            buildQuestionPayload(t.question, t.qidNum, t.blockDisplayLogic),
		})
	}

	statElement := map[string]any{
		"SurveyID":           surveyID,
		"Element":            "STAT",
		"PrimaryAttribute":   "Survey Statistics",
		"SecondaryAttribute": nil,
		"TertiaryAttribute":  nil,
		"Payload":            map[string]any{"MobileCompatible": true, "ID": "Survey Statistics"},
	}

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
