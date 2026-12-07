package qsf

import "encoding/json"

// qsfDocument is the typed, zero-copy view of a QSF file: element payloads
// stay as raw JSON slices of the input and are decoded only when needed.
// Decoding is tolerant and exact-key, matching the earlier map-based parser:
// fields are read only by their exact key, non-string values read as "", and
// null or non-object entries are skipped instead of rejecting the document.
type qsfDocument struct {
	SurveyEntry    json.RawMessage
	SurveyElements json.RawMessage
}

type qsfElement struct {
	Element          string
	PrimaryAttribute string
	Payload          json.RawMessage
}

type qsfSurveyEntry struct {
	SurveyID       string
	SurveyName     string
	SurveyLanguage string
}

// rawObject is a JSON object with its values left undecoded. Lookups use the
// exact key, unlike encoding/json struct matching, which also accepts
// case-insensitive variants.
type rawObject map[string]json.RawMessage

// decodeObject returns the object in data, or nil when data is not an object.
func decodeObject(data json.RawMessage) rawObject {
	var obj rawObject
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil
	}
	return obj
}

// str returns the string at key, or "" when it is missing or not a string.
func (o rawObject) str(key string) string {
	var v string
	if json.Unmarshal(o[key], &v) != nil {
		return ""
	}
	return v
}

func parseQSFDocument(data []byte) (*qsfDocument, error) {
	var root rawObject
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	return &qsfDocument{SurveyEntry: root["SurveyEntry"], SurveyElements: root["SurveyElements"]}, nil
}

func (doc *qsfDocument) entry() qsfSurveyEntry {
	obj := decodeObject(doc.SurveyEntry)
	return qsfSurveyEntry{
		SurveyID:       obj.str("SurveyID"),
		SurveyName:     obj.str("SurveyName"),
		SurveyLanguage: obj.str("SurveyLanguage"),
	}
}

// elements returns the survey elements that are JSON objects, skipping null
// and non-object entries.
func (doc *qsfDocument) elements() []qsfElement {
	objs := decodeObjects(doc.SurveyElements)
	out := make([]qsfElement, 0, len(objs))
	for _, obj := range objs {
		out = append(out, qsfElement{
			Element:          obj.str("Element"),
			PrimaryAttribute: obj.str("PrimaryAttribute"),
			Payload:          obj["Payload"],
		})
	}
	return out
}

// decodeObjects decodes a JSON array and returns its object entries, skipping
// null and non-object entries. A non-array input yields no entries.
func decodeObjects(data json.RawMessage) []rawObject {
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	out := make([]rawObject, 0, len(items))
	for _, item := range items {
		if obj := decodeObject(item); obj != nil {
			out = append(out, obj)
		}
	}
	return out
}
