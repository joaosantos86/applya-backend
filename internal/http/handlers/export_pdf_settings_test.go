package handlers

import (
	"strings"
	"testing"
	"time"
)

func TestPDFFilename(t *testing.T) {
	cases := []struct{ pattern, name, version, want string }{
		{"{nome}-{versao}-{data}", "../Joao\r\n", "a/b", "Joao-ab-2026-01-02.pdf"},
		{"{nome}", "../\n", "", "Curriculo.pdf"},
	}
	for _, tc := range cases {
		got := pdfFilename(tc.pattern, tc.name, tc.version, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
		if got != tc.want || strings.ContainsAny(got, "\r\n/\\") {
			t.Fatalf("got %q want %q", got, tc.want)
		}
	}
}
