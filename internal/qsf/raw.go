package qsf

import "encoding/json"

// qsfDocument is the typed, zero-copy view of a QSF file: element payloads
// stay as raw JSON slices of the input and are decoded only when needed.
type qsfDocument struct {
	SurveyEntry    json.RawMessage `json:"SurveyEntry"`
	SurveyElements []qsfElement    `json:"SurveyElements"`
}

type qsfElement struct {
	Element          string          `json:"Element"`
	PrimaryAttribute string          `json:"PrimaryAttribute"`
	Payload          json.RawMessage `json:"Payload"`
}

type qsfSurveyEntry struct {
	SurveyID       string `json:"SurveyID"`
	SurveyName     string `json:"SurveyName"`
	SurveyLanguage string `json:"SurveyLanguage"`
}

type qsfBlockHeader struct {
	ID   string `json:"ID"`
	Type string `json:"Type"`
}

func parseQSFDocument(data []byte) (*qsfDocument, error) {
	var doc qsfDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func (doc *qsfDocument) entry() qsfSurveyEntry {
	var entry qsfSurveyEntry
	_ = json.Unmarshal(doc.SurveyEntry, &entry)
	return entry
}
