package qsf

import (
	"strings"
	"testing"
)

func benchSurveySource() string {
	var b strings.Builder
	b.WriteString("---\ntitle: Benchmark Survey\nlanguage: en\n---\n")
	for blk := 0; blk < 5; blk++ {
		b.WriteString("# Block\n")
		for q := 0; q < 20; q++ {
			b.WriteString("## How satisfied are you with item one two three four five? [mc] *@q")
			b.WriteString(strings.Repeat("x", 3))
			b.WriteString("\n- Strongly disagree\n- Disagree\n- Neutral\n- Agree [VAR_A=1]\n- Strongly agree [+text]\n")
			b.WriteString("## Essay question text here [text-essay]\n")
			b.WriteString("## Rate each row [matrix]\nscale: Bad, Ok, Good\n- Row one\n- Row two\n- Row three\n")
		}
	}
	return b.String()
}

func BenchmarkParseSurvey(b *testing.B) {
	src := benchSurveySource()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ParseSurvey(src); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBuildQSF(b *testing.B) {
	src := benchSurveySource()
	spec, err := ParseSurvey(src)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := BuildQSF(spec); err != nil {
			b.Fatal(err)
		}
	}
}
