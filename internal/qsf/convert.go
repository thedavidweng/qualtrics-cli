package qsf

import (
	"encoding/json"
	"fmt"
)

type DefinitionOutput struct {
	SurveyID     string                     `json:"SurveyID"`
	SurveyName   string                     `json:"SurveyName"`
	Blocks       map[string]any             `json:"Blocks"`
	Questions    map[string]json.RawMessage `json:"Questions"`
	Flow         json.RawMessage            `json:"Flow"`
	SurveyOption json.RawMessage            `json:"SurveyOption"`
}

func ConvertQSFToDefinition(data []byte) ([]byte, error) {
	doc, err := parseQSFDocument(data)
	if err != nil {
		return nil, fmt.Errorf("parse QSF JSON: %w", err)
	}

	entry := doc.entry()

	blocksMap := make(map[string]any)
	questionsMap := make(map[string]json.RawMessage)
	var flowRaw json.RawMessage
	var optionsRaw json.RawMessage

	for _, el := range doc.elements() {
		switch el.Element {
		case "BL":
			var blPayload []json.RawMessage
			if err := json.Unmarshal(el.Payload, &blPayload); err != nil {
				continue
			}
			for _, rawBlock := range blPayload {
				var header *qsfBlockHeader
				if err := json.Unmarshal(rawBlock, &header); err != nil || header == nil {
					continue
				}
				if header.Type == "Trash" || header.ID == "" {
					continue
				}
				blocksMap[string(header.ID)] = rawBlock
			}
		case "FL":
			flowRaw = el.Payload
		case "SO":
			optionsRaw = el.Payload
		case "SQ":
			if el.PrimaryAttribute != "" {
				questionsMap[string(el.PrimaryAttribute)] = el.Payload
			}
		}
	}

	def := DefinitionOutput{
		SurveyID:     string(entry.SurveyID),
		SurveyName:   string(entry.SurveyName),
		Blocks:       blocksMap,
		Questions:    questionsMap,
		Flow:         flowRaw,
		SurveyOption: optionsRaw,
	}

	return json.MarshalIndent(def, "", "  ")
}
