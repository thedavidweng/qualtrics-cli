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
		elementCounts[string(el.Element)]++

		switch el.Element {
		case "BL":
			var blPayload []json.RawMessage
			if err := json.Unmarshal(el.Payload, &blPayload); err != nil {
				continue
			}
			for _, rawBlock := range blPayload {
				var bm *struct {
					ID            looseString     `json:"ID"`
					Description   looseString     `json:"Description"`
					Type          looseString     `json:"Type"`
					BlockElements json.RawMessage `json:"BlockElements"`
				}
				if err := json.Unmarshal(rawBlock, &bm); err != nil || bm == nil {
					continue
				}
				if bm.Type == "Trash" {
					continue
				}
				qCount := 0
				for _, item := range decodeObjects[struct {
					Type looseString `json:"Type"`
				}](bm.BlockElements) {
					if item.Type == "Question" {
						qCount++
					}
				}
				blocks = append(blocks, BlockSummary{
					ID:          string(bm.ID),
					Description: string(bm.Description),
					Type:        string(bm.Type),
					Questions:   qCount,
				})
			}
		case "SQ":
			totalQ++
		}
	}

	return &SummaryInfo{
		SurveyID:    string(entry.SurveyID),
		SurveyName:  string(entry.SurveyName),
		Language:    string(entry.SurveyLanguage),
		BlockCount:  len(blocks),
		TotalQCount: totalQ,
		Blocks:      blocks,
		Elements:    elementCounts,
	}, nil
}
