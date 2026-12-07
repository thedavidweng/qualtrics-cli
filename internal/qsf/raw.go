package qsf

import "encoding/json"

// qsfDocument is the typed, zero-copy view of a QSF file: element payloads
// stay as raw JSON slices of the input and are decoded only when needed.
// Decoding is tolerant: entries or fields with an unexpected JSON shape are
// skipped or read as empty, matching the earlier map-based parser.
type qsfDocument struct {
	SurveyEntry    json.RawMessage `json:"SurveyEntry"`
	SurveyElements json.RawMessage `json:"SurveyElements"`
}

type qsfElement struct {
	Element          looseString     `json:"Element"`
	PrimaryAttribute looseString     `json:"PrimaryAttribute"`
	Payload          json.RawMessage `json:"Payload"`
}

type qsfSurveyEntry struct {
	SurveyID       looseString `json:"SurveyID"`
	SurveyName     looseString `json:"SurveyName"`
	SurveyLanguage looseString `json:"SurveyLanguage"`
}

type qsfBlockHeader struct {
	ID   looseString `json:"ID"`
	Type looseString `json:"Type"`
}

// looseString decodes a JSON string and treats any other JSON value as "".
type looseString string

func (s *looseString) UnmarshalJSON(b []byte) error {
	var v string
	if json.Unmarshal(b, &v) == nil {
		*s = looseString(v)
	} else {
		*s = ""
	}
	return nil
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

// elements returns the survey elements that are JSON objects, skipping null
// and non-object entries.
func (doc *qsfDocument) elements() []qsfElement {
	return decodeObjects[qsfElement](doc.SurveyElements)
}

// decodeObjects decodes a JSON array into T values, skipping entries that are
// null or not objects. A non-array input yields no entries.
func decodeObjects[T any](data json.RawMessage) []T {
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		var v *T
		if err := json.Unmarshal(item, &v); err != nil || v == nil {
			continue
		}
		out = append(out, *v)
	}
	return out
}
