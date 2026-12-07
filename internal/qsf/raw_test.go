package qsf

import (
	"encoding/json"
	"testing"
)

// Real QSF exports carry metadata of mixed JSON types. The typed decoder must
// skip malformed entries the way the earlier map-based parser did instead of
// rejecting the whole document.
const looseQSF = `{
  "SurveyEntry": {"SurveyID": "SV_1", "SurveyName": "Loose", "SurveyLanguage": "EN"},
  "SurveyElements": [
    null,
    7,
    {"Element": "STAT", "PrimaryAttribute": 1, "Payload": {}},
    {"Element": "BL", "Payload": [
      null,
      {"ID": "BL_0", "Type": 0, "BlockElements": []},
      {"ID": "BL_1", "Type": "Standard", "type": "Trash", "Description": "Main",
       "BlockElements": [{"Type": "Question", "QuestionID": "QID1"}, 7, null]}
    ]},
    {"Element": "SQ", "PrimaryAttribute": "QID1", "Payload": {"QuestionID": "QID1"}}
  ]
}`

func TestSummarizeQSFToleratesLooseShapes(t *testing.T) {
	info, err := SummarizeQSF([]byte(looseQSF))
	if err != nil {
		t.Fatalf("SummarizeQSF: %v", err)
	}
	if info.SurveyID != "SV_1" || info.TotalQCount != 1 {
		t.Fatalf("unexpected summary: %+v", info)
	}
	if _, ok := info.Elements[""]; ok {
		t.Fatalf("null or non-object element counted: %v", info.Elements)
	}
	if info.BlockCount != 2 {
		t.Fatalf("want 2 blocks (BL_0 with non-string Type kept), got %+v", info.Blocks)
	}
	if b := info.Blocks[1]; b.ID != "BL_1" || b.Questions != 1 {
		t.Fatalf("BL_1 should keep its valid question: %+v", b)
	}
}

func TestConvertQSFToDefinitionToleratesLooseShapes(t *testing.T) {
	out, err := ConvertQSFToDefinition([]byte(looseQSF))
	if err != nil {
		t.Fatalf("ConvertQSFToDefinition: %v", err)
	}
	var def struct {
		Blocks    map[string]json.RawMessage `json:"blocks"`
		Questions map[string]json.RawMessage `json:"questions"`
	}
	if err := json.Unmarshal(out, &def); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if _, ok := def.Blocks["BL_0"]; !ok {
		t.Fatalf("block with non-string Type dropped: %v", def.Blocks)
	}
	if _, ok := def.Questions["QID1"]; !ok {
		t.Fatalf("question missing: %v", def.Questions)
	}
}
