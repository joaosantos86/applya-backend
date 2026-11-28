package settings

import (
	"encoding/json"
	"testing"
)

func TestValidatePatch(t *testing.T) {
	cases := []struct {
		body  string
		valid bool
	}{
		{`{"editor":{"autosave":false,"last_step":null},"resume_defaults":{"paper_size":"Letter","contact":{"website":"https://example.com"},"github_username":"foo-bar","pdf_filename_pattern":"{nome}-{versao}-{data}"}}`, true},
		{`{"editor":{"last_step":"dados-pessoais"}}`, true}, {`{"editor":{"last_step":"UP"}}`, false},
		{`{"editor":{"autosave":null}}`, false}, {`{"editor":{"unknown":true}}`, false},
		{`{"resume_defaults":{"language":"fr"}}`, false}, {`{"resume_defaults":{"paper_size":"Legal"}}`, false},
		{`{"resume_defaults":{"template":"other"}}`, false}, {`{"resume_defaults":{"contact":{"website":"javascript:alert(1)"}}}`, false},
		{`{"resume_defaults":{"github_username":"-foo"}}`, false}, {`{"resume_defaults":{"github_username":"a--b"}}`, false},
		{`{"resume_defaults":{"pdf_filename_pattern":"../x"}}`, false}, {`{"resume_defaults":{"pdf_filename_pattern":"x\nfoo"}}`, false},
		{`{"resume_defaults":{"pdf_filename_pattern":"a.pdf"}}`, false}, {`{"resume_defaults":{"pdf_filename_pattern":"{bad}"}}`, false},
		{`{"resume_defaults":null}`, false}, {`null`, false},
	}
	for _, tc := range cases {
		t.Run(tc.body, func(t *testing.T) {
			_, err := ValidatePatch(json.RawMessage(tc.body))
			if (err == nil) != tc.valid {
				t.Fatalf("err=%v", err)
			}
		})
	}
}
func TestMergePreservesOtherFields(t *testing.T) {
	dst := map[string]any{"editor": map[string]any{"autosave": true, "last_step": "one"}}
	merge(dst, map[string]any{"editor": map[string]any{"last_step": nil}})
	e := dst["editor"].(map[string]any)
	if e["autosave"] != true || e["last_step"] != nil {
		t.Fatal(dst)
	}
}
