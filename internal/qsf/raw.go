package qsf

// The raw QSF view is a streaming, zero-copy scan of the document: the root
// object is walked exactly once, SurveyElements entries stream through a
// callback while their payload bytes are being validated, and every payload
// stays a slice of the input instead of a decoded map. Lookups use exact,
// case-sensitive keys, matching the earlier map-based parser: fields are read
// only by their exact key, non-string values read as "", and null or
// non-object entries are skipped instead of rejecting the document.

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

// scanQSFDocument validates data as one JSON document in a single pass,
// streaming every object entry of SurveyElements through fn as it is
// scanned. fn returning false stops iteration; because the scan validates as
// it goes, stopping early leaves the document tail unvalidated, so consumers
// should iterate to completion. The survey entry is extracted inline.
func scanQSFDocument(data []byte, fn func(el qsfElement) bool) (qsfSurveyEntry, error) {
	var entry qsfSurveyEntry
	i := scanWS(data, 0)
	// encoding/json accepts a null document as a no-op, and the earlier
	// map-based parser treated it as an empty survey.
	if i < len(data) && data[i] == 'n' {
		if end := scanValueEnd(data, i); end > 0 && scanWS(data, end) == len(data) && string(data[i:end]) == "null" {
			return entry, nil
		}
	}
	if i >= len(data) || data[i] != '{' {
		return entry, errScanInvalidJSON
	}
	i = scanWS(data, i+1)
	if i < len(data) && data[i] == '}' {
		if scanWS(data, i+1) != len(data) {
			return entry, errScanInvalidJSON
		}
		return entry, nil
	}
	for {
		i = scanWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return entry, errScanInvalidJSON
		}
		keyEnd := scanStringEnd(data, i)
		if keyEnd < 0 {
			return entry, errScanInvalidJSON
		}
		key := data[i+1 : keyEnd-1]
		i = scanWS(data, keyEnd)
		if i >= len(data) || data[i] != ':' {
			return entry, errScanInvalidJSON
		}
		i = scanWS(data, i+1)
		switch {
		case scanKeyEqual(key, "SurveyElements") && i < len(data) && data[i] == '[':
			var err error
			i, err = scanElementsStream(data, i, fn)
			if err != nil {
				return entry, err
			}
		default:
			ve := scanValueEnd(data, i)
			if ve < 0 {
				return entry, errScanInvalidJSON
			}
			if scanKeyEqual(key, "SurveyEntry") {
				entry = scanSurveyEntry(data[i:ve])
			}
			i = ve
		}
		i = scanWS(data, i)
		if i >= len(data) {
			return entry, errScanInvalidJSON
		}
		if data[i] == ',' {
			i++
			continue
		}
		if data[i] != '}' || scanWS(data, i+1) != len(data) {
			return entry, errScanInvalidJSON
		}
		return entry, nil
	}
}

// scanElementsStream iterates the array starting at data[i] in one pass,
// extracting each object entry's envelope with the same scan that validates
// it and skipping null and non-object entries. It returns the index just past
// the closing bracket.
func scanElementsStream(data []byte, i int, fn func(el qsfElement) bool) (int, error) {
	i = scanWS(data, i+1)
	if i < len(data) && data[i] == ']' {
		return i + 1, nil
	}
	stopped := false
	for {
		i = scanWS(data, i)
		var end int
		if i < len(data) && data[i] == '{' {
			el, e, ok := scanElementHeaderAt(data, i)
			if !ok {
				return -1, errScanInvalidJSON
			}
			end = e
			if !stopped && !fn(el) {
				stopped = true
			}
		} else {
			end = scanValueEnd(data, i)
			if end < 0 {
				return -1, errScanInvalidJSON
			}
		}
		i = scanWS(data, end)
		if i >= len(data) {
			return -1, errScanInvalidJSON
		}
		if data[i] == ',' {
			i++
			continue
		}
		if data[i] != ']' {
			return -1, errScanInvalidJSON
		}
		return i + 1, nil
	}
}

// scanElementHeaderAt extracts the envelope fields of the object starting at
// d[start] in the same single pass that validates it and locates its end,
// which it returns just past the closing brace.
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

// scanSurveyEntry extracts the entry fields of an already-validated object
// slice, reading only exact keys and treating non-string values as "".
func scanSurveyEntry(obj []byte) qsfSurveyEntry {
	var entry qsfSurveyEntry
	scanFields(obj, func(key, val []byte) bool {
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
