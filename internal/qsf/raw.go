package qsf

// qsfDocument is the typed, zero-copy view of a QSF file: the survey entry
// and every element payload stay as raw slices of the input and are decoded
// only when needed. Lookups use exact, case-sensitive keys, matching the
// earlier map-based parser: fields are read only by their exact key,
// non-string values read as "", and null or non-object entries are skipped
// instead of rejecting the document.
type qsfDocument struct {
	surveyEntry    []byte
	surveyElements []byte
}

type qsfElement struct {
	element        string
	primaryAttrRaw []byte
	payload        []byte
	hasPrimaryAttr bool
}

func (el qsfElement) primaryAttribute() string {
	s, _ := scanStr(el.primaryAttrRaw)
	return s
}

type qsfSurveyEntry struct {
	SurveyID       string
	SurveyName     string
	SurveyLanguage string
}

func parseQSFDocument(data []byte) (*qsfDocument, error) {
	doc := &qsfDocument{}
	if !scanFields(data, func(key, val []byte) bool {
		switch {
		case scanKeyEqual(key, "SurveyEntry"):
			doc.surveyEntry = val
		case scanKeyEqual(key, "SurveyElements"):
			doc.surveyElements = val
		}
		return true
	}) {
		return nil, errScanInvalidJSON
	}
	return doc, nil
}

func (doc *qsfDocument) entry() qsfSurveyEntry {
	var entry qsfSurveyEntry
	scanFields(doc.surveyEntry, func(key, val []byte) bool {
		s, _ := scanStr(val)
		switch {
		case scanKeyEqual(key, "SurveyID"):
			entry.SurveyID = s
		case scanKeyEqual(key, "SurveyName"):
			entry.SurveyName = s
		case scanKeyEqual(key, "SurveyLanguage"):
			entry.SurveyLanguage = s
		}
		return true
	})
	return entry
}

// scanElementHeaderAt extracts the envelope fields of the object starting at
// d[start] in the same single pass that locates its end, which it returns just
// past the closing brace. It reports false when the object is malformed.
func scanElementHeaderAt(d []byte, start int) (qsfElement, int, bool) {
	var el qsfElement
	i := scanWS(d, start+1)
	if i < len(d) && d[i] == '}' {
		return el, i + 1, true
	}
	for {
		i = scanWS(d, i)
		if i >= len(d) || d[i] != '"' {
			return el, -1, false
		}
		keyEnd := scanStringEnd(d, i)
		if keyEnd < 0 {
			return el, -1, false
		}
		key := d[i+1 : keyEnd-1]
		i = scanWS(d, keyEnd)
		if i >= len(d) || d[i] != ':' {
			return el, -1, false
		}
		vs := scanWS(d, i+1)
		ve := scanValueEnd(d, vs)
		if ve < 0 {
			return el, -1, false
		}
		val := d[vs:ve]
		switch {
		case scanKeyEqual(key, "Element"):
			el.element, _ = scanStr(val)
		case scanKeyEqual(key, "PrimaryAttribute"):
			el.primaryAttrRaw = val
			el.hasPrimaryAttr = true
		case scanKeyEqual(key, "Payload"):
			el.payload = val
		}
		i = scanWS(d, ve)
		if i >= len(d) {
			return el, -1, false
		}
		if d[i] == ',' {
			i++
			continue
		}
		if d[i] == '}' {
			return el, i + 1, true
		}
		return el, -1, false
	}
}

// eachElement lazily iterates the object entries of SurveyElements in a
// single pass, skipping null and non-object entries. fn returning false stops
// iteration. The input is already validated by parseQSFDocument, so malformed
// entries cannot occur here; scan failures simply end iteration.
func (doc *qsfDocument) eachElement(fn func(el qsfElement) bool) {
	arr := doc.surveyElements
	if arr == nil {
		return
	}
	i := scanWS(arr, 0)
	if i >= len(arr) || arr[i] != '[' {
		return
	}
	i = scanWS(arr, i+1)
	if i < len(arr) && arr[i] == ']' {
		return
	}
	for {
		i = scanWS(arr, i)
		var end int
		if i < len(arr) && arr[i] == '{' {
			el, e, ok := scanElementHeaderAt(arr, i)
			if !ok {
				return
			}
			end = e
			if !fn(el) {
				return
			}
		} else {
			end = scanValueEnd(arr, i)
			if end < 0 {
				return
			}
		}
		i = scanWS(arr, end)
		if i >= len(arr) || arr[i] != ',' {
			return
		}
		i++
	}
}
