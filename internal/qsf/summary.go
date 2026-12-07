package qsf

import (
	"encoding/json"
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

	for _, el := range doc.elements() {
		elementCounts[el.Element]++

		switch el.Element {
		case "BL":
			var blPayload []json.RawMessage
			if err := json.Unmarshal(el.Payload, &blPayload); err != nil {
				continue
			}
			for _, rawBlock := range blPayload {
				block := decodeObject(rawBlock)
				if block == nil {
					continue
				}
				blockType := block.str("Type")
				if blockType == "Trash" {
					continue
				}
				qCount := 0
				for _, item := range decodeObjects(block["BlockElements"]) {
					if item.str("Type") == "Question" {
						qCount++
					}
				}
				blocks = append(blocks, BlockSummary{
					ID:          block.str("ID"),
					Description: block.str("Description"),
					Type:        blockType,
					Questions:   qCount,
				})
			}
		case "SQ":
			totalQ++
		}
	}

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
