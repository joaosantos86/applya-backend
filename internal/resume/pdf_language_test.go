package resume

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"testing"
	"unicode/utf16"
)

func pdfTextStreams(pdf []byte) []byte {
	var result []byte
	for len(pdf) > 0 {
		start := bytes.Index(pdf, []byte("\nstream\n"))
		if start < 0 {
			break
		}
		pdf = pdf[start+len("\nstream\n"):]
		end := bytes.Index(pdf, []byte("\nendstream"))
		if end < 0 {
			break
		}
		reader, err := zlib.NewReader(bytes.NewReader(pdf[:end]))
		if err == nil {
			data, err := io.ReadAll(reader)
			_ = reader.Close()
			if err == nil {
				result = append(result, data...)
			}
		}
		pdf = pdf[end+len("\nendstream"):]
	}
	return result
}
func pdfContainsText(stream []byte, text string) bool {
	var encoded bytes.Buffer
	for _, v := range utf16.Encode([]rune(text)) {
		_ = binary.Write(&encoded, binary.BigEndian, v)
	}
	return bytes.Contains(stream, encoded.Bytes())
}
func TestExportPDFLanguage(t *testing.T) {
	summary := "Texto original"
	input := DataPatch{Summary: &summary, Experiences: []Experience{{Company: "Acme", Role: "Engineer", StartDate: "2020-01", Current: true}}, Languages: []Language{{Language: "Portuguese", Proficiency: ProficiencyAdvanced}}, Skills: []Skill{{Name: "Go"}}}
	for _, tc := range []struct {
		language string
		want     []string
		absent   string
	}{
		{"en", []string{"Professional Summary", "Work Experience", "Skills", "Languages", "Present", "Advanced", "Texto original"}, "Resumo profissional"},
		{"pt-BR", []string{"Resumo profissional", "Habilidades", "Idiomas", "atual", "Texto original"}, "Professional Summary"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			pdf, err := ExportPDFWithOptions(input, "A4", tc.language)
			if err != nil {
				t.Fatal(err)
			}
			stream := pdfTextStreams(pdf)
			for _, text := range tc.want {
				if !pdfContainsText(stream, text) {
					t.Errorf("PDF nao contem %q", text)
				}
			}
			if pdfContainsText(stream, tc.absent) {
				t.Errorf("PDF contem titulo inesperado %q", tc.absent)
			}
		})
	}
	if _, err := ExportPDFWithOptions(input, "A4", "fr"); err == nil {
		t.Fatal("idioma invalido aceito")
	}
}
