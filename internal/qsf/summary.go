package qsf

import (
	"fmt"
)

type SummaryInfo struct {
	SurveyID    string         `json:"survey_id"`
	SurveyName  string         `json:"survey_name"`
	Language    string         `json:"language"`
	BlockCount  int            `json:"block_count"`
	TotalQCount int            `json:"total_question_count"`
	Blocks      []BlockSummary `json:"blocks"`
	Elements    map[string]int `json:"element_counts"`
}

type BlockSummary struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Questions   int    `json:"questions"`
}

func SummarizeQSF(data []byte) (*SummaryInfo, error) {
	doc, err := parseQSFDocument(data)
	if err != nil {
		return nil, fmt.Errorf("parse QSF JSON: %w", err)
	}

	entry := doc.entry()
	elementCounts := make(map[string]int)

	var blocks []BlockSummary
	totalQ := 0

	doc.eachElement(func(el qsfElement) bool {
		elementCounts[el.element]++

		switch el.element {
		case "BL":
			scanItems(el.payload, func(rawBlock []byte) bool {
				var id, desc, blockType string
				var blockElements []byte
				isObj := scanFields(rawBlock, func(key, val []byte) bool {
					switch {
					case scanKeyEqual(key, "ID"):
						id, _ = scanStr(val)
					case scanKeyEqual(key, "Description"):
						desc, _ = scanStr(val)
					case scanKeyEqual(key, "Type"):
						blockType, _ = scanStr(val)
					case scanKeyEqual(key, "BlockElements"):
						blockElements = val
					}
					return true
				})
				if !isObj {
					return true
				}
				if blockType == "Trash" {
					return true
				}
				qCount := 0
				scanItems(blockElements, func(item []byte) bool {
					scanFields(item, func(key, val []byte) bool {
						if scanKeyEqual(key, "Type") {
							if s, ok := scanStr(val); ok && s == "Question" {
								qCount++
							}
							return false
						}
						return true
					})
					return true
				})
				blocks = append(blocks, BlockSummary{
					ID:          id,
					Description: desc,
					Type:        blockType,
					Questions:   qCount,
				})
				return true
			})
		case "SQ":
			totalQ++
		}
		return true
	})

	return &SummaryInfo{
		SurveyID:    entry.SurveyID,
		SurveyName:  entry.SurveyName,
		Language:    entry.SurveyLanguage,
		BlockCount:  len(blocks),
		TotalQCount: totalQ,
		Blocks:      blocks,
		Elements:    elementCounts,
	}, nil
}
