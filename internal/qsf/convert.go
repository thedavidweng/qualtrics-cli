package qsf

import (
	"encoding/json"
	"fmt"
	"sort"
)

type DefinitionOutput struct {
	SurveyID     string                     `json:"SurveyID"`
	SurveyName   string                     `json:"SurveyName"`
	Blocks       map[string]json.RawMessage `json:"Blocks"`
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

	blocksMap := make(map[string]json.RawMessage)
	questionsMap := make(map[string]json.RawMessage)
	var flowRaw json.RawMessage
	var optionsRaw json.RawMessage

	doc.eachElement(func(el qsfElement) bool {
		switch el.element {
		case "BL":
			scanItems(el.payload, func(rawBlock []byte) bool {
				var id, blockType string
				gotID, gotType := false, false
				isObj := scanFields(rawBlock, func(key, val []byte) bool {
					switch {
					case scanKeyEqual(key, "ID"):
						id, _ = scanStr(val)
						gotID = true
					case scanKeyEqual(key, "Type"):
						blockType, _ = scanStr(val)
						gotType = true
					}
					return !gotID || !gotType
				})
				if !isObj || blockType == "Trash" || id == "" {
					return true
				}
				blocksMap[id] = json.RawMessage(rawBlock)
				return true
			})
		case "FL":
			flowRaw = json.RawMessage(el.payload)
		case "SO":
			optionsRaw = json.RawMessage(el.payload)
		case "SQ":
			if el.hasPrimaryAttr {
				if pa := el.primaryAttribute(); pa != "" {
					questionsMap[pa] = json.RawMessage(el.payload)
				}
			}
		}
		return true
	})

	return scanFormatDefinition(entry, blocksMap, questionsMap, flowRaw, optionsRaw), nil
}

// scanFormatDefinition emits the definition document in a single pass,
// copying raw block and question payload bytes instead of round-tripping them
// through decoded maps. The shape matches the earlier json.MarshalIndent
// output: two-space indents and alphabetically sorted map keys.
func scanFormatDefinition(entry qsfSurveyEntry, blocks, questions map[string]json.RawMessage, flow, options json.RawMessage) []byte {
	size := 256
	for _, raw := range blocks {
		size += len(raw)
	}
	for _, raw := range questions {
		size += len(raw)
	}
	size += len(flow) + len(options) + size/4
	buf := make([]byte, 0, size)
	writeQuoted := func(s string) {
		q, _ := json.Marshal(s)
		buf = append(buf, q...)
	}
	writeRaw := func(raw json.RawMessage, depth int) {
		if len(raw) == 0 {
			buf = append(buf, "null"...)
			return
		}
		buf, _ = scanFormatValue(buf, raw, 0, depth)
	}
	writeMap := func(m map[string]json.RawMessage, depth int) {
		if len(m) == 0 {
			buf = append(buf, '{', '}')
			return
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf = append(buf, '{', '\n')
		for idx, k := range keys {
			buf = appendIndentN(buf, depth+1)
			writeQuoted(k)
			buf = append(buf, ':', ' ')
			writeRaw(m[k], depth+1)
			if idx < len(keys)-1 {
				buf = append(buf, ',')
			}
			buf = append(buf, '\n')
		}
		buf = appendIndentN(buf, depth)
		buf = append(buf, '}')
	}

	buf = append(buf, '{', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"SurveyID": `...)
	writeQuoted(entry.SurveyID)
	buf = append(buf, ',', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"SurveyName": `...)
	writeQuoted(entry.SurveyName)
	buf = append(buf, ',', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"Blocks": `...)
	writeMap(blocks, 1)
	buf = append(buf, ',', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"Questions": `...)
	writeMap(questions, 1)
	buf = append(buf, ',', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"Flow": `...)
	writeRaw(flow, 1)
	buf = append(buf, ',', '\n')
	buf = appendIndentN(buf, 1)
	buf = append(buf, `"SurveyOption": `...)
	writeRaw(options, 1)
	buf = append(buf, '\n', '}')
	return buf
}
