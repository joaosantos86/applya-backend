package resume

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// ExportPDF gera um A4 com o documento recebido, inclusive alterações ainda não salvas.
func ExportPDF(input DataPatch) ([]byte, error) {
	return ExportPDFWithPaperSize(input, "A4")
}

// ExportPDFWithPaperSize gera o documento no formato de papel solicitado.
func ExportPDFWithPaperSize(input DataPatch, paperSize string) ([]byte, error) {
	return ExportPDFWithOptions(input, paperSize, "pt-BR")
}

// ExportPDFWithOptions usa o idioma para os textos fixos do documento.
func ExportPDFWithOptions(input DataPatch, paperSize, language string) ([]byte, error) {
	labels, ok := pdfLabelsForLanguage(language)
	if !ok {
		return nil, NewValidationError("idioma de exportacao invalido")
	}
	if paperSize != "A4" && paperSize != "Letter" {
		return nil, NewValidationError("tamanho de papel inválido")
	}
	if err := input.validate(); err != nil {
		return nil, err
	}
	data := applyDataPatch(Data{}, input)
	p := data.Personal
	if p == (PersonalInfo{}) && data.Summary == "" && len(data.Experiences)+len(data.Education)+len(data.Skills)+len(data.Projects)+len(data.Languages) == 0 {
		return nil, NewValidationError("preencha ao menos uma seção para exportar")
	}

	font, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		return nil, fmt.Errorf("ler fonte do currículo: %w", err)
	}
	pdf := fpdf.New("P", "mm", paperSize, "")
	pdf.SetMargins(18, 17, 18)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	pdf.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
	pdf.SetTitle(labels.title, true)
	pdf.AddPage()

	var fontBuffer sfnt.Buffer
	text := func(value, style string, size float64) {
		pdf.SetFont("Go", style, size)
		// MultiCell espera caracteres presentes na fonte. Mantemos o restante do
		// texto legível quando um nome ou descrição inclui um glifo ausente.
		for _, paragraph := range strings.Split(value, "\n") {
			line := strings.Join(strings.Fields(paragraph), " ")
			if line == "" {
				continue
			}
			line = strings.Map(func(r rune) rune {
				glyph, err := font.GlyphIndex(&fontBuffer, r)
				if r > 0xffff || glyph == 0 || err != nil {
					return '?'
				}
				return r
			}, line)
			pdf.MultiCell(0, size*0.46, line, "", "L", false)
		}
	}
	section := func(title string) {
		_, pageHeight := pdf.GetPageSize()
		if pdf.GetY() > pageHeight-34 {
			pdf.AddPage()
		}
		pdf.Ln(3)
		text(title, "B", 14)
	}

	text(p.FullName, "B", 22)
	text(p.Title, "", 13)
	text(joinPDF(" · ", p.Email, p.Phone, p.City, p.State), "", 10)
	for _, link := range []string{p.LinkedIn, p.GitHub, p.Website} {
		text(link, "", 10)
	}
	if data.Summary != "" {
		section(labels.summary)
		text(data.Summary, "", 11)
	}
	if len(data.Experiences) > 0 {
		section(labels.experience)
	}
	for _, item := range data.Experiences {
		pdf.Ln(2)
		text(joinPDF(" — ", item.Role, item.Company), "B", 11)
		end := item.EndDate
		if item.Current {
			end = labels.present
		}
		text(joinPDF(" · ", joinPDF(labels.dateSeparator, item.StartDate, end), item.Location), "", 10)
		text(item.Description, "", 11)
	}
	if len(data.Education) > 0 {
		section(labels.education)
	}
	for _, item := range data.Education {
		pdf.Ln(2)
		text(joinPDF(" — ", item.Course, item.Institution), "B", 11)
		text(joinPDF(" · ", item.Degree, joinPDF(labels.dateSeparator, item.StartDate, item.EndDate)), "", 10)
		text(item.Description, "", 11)
	}
	if len(data.Skills) > 0 {
		section(labels.skills)
		var names []string
		for _, skill := range data.Skills {
			names = append(names, skill.Name)
		}
		text(strings.Join(names, " · "), "", 11)
	}
	if len(data.Projects) > 0 {
		section(labels.projects)
	}
	for _, item := range data.Projects {
		pdf.Ln(2)
		text(item.Name, "B", 11)
		text(item.Description, "", 11)
		text(strings.Join(item.Technologies, " · "), "", 10)
		text(item.URL, "", 10)
		text(item.Repository, "", 10)
	}
	if len(data.Languages) > 0 {
		section(labels.languages)

		for _, item := range data.Languages {
			text(joinPDF(" — ", item.Language, labels.levels[item.Proficiency]), "", 11)
		}
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, fmt.Errorf("gerar PDF: %w", err)
	}
	return out.Bytes(), nil
}

func joinPDF(separator string, values ...string) string {
	var parts []string
	for _, value := range values {
		if value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, separator)
}

// pdfLabels contem somente textos gerados pelo servidor; dados do usuario nao sao traduzidos.
type pdfLabels struct {
	title, summary, experience, education, skills, projects, languages, present, dateSeparator string
	levels                                                                                     map[string]string
}

func pdfLabelsForLanguage(language string) (pdfLabels, bool) {
	switch language {
	case "pt-BR":
		return pdfLabels{title: "Currículo", summary: "Resumo profissional", experience: "Experiência profissional", education: "Formação", skills: "Habilidades", projects: "Projetos", languages: "Idiomas", present: "atual", dateSeparator: " a ", levels: map[string]string{ProficiencyBeginner: "Básico", ProficiencyIntermediate: "Intermediário", ProficiencyAdvanced: "Avançado", ProficiencyFluent: "Fluente", ProficiencyNative: "Nativo"}}, true
	case "en":
		return pdfLabels{title: "Resume", summary: "Professional Summary", experience: "Work Experience", education: "Education", skills: "Skills", projects: "Projects", languages: "Languages", present: "Present", dateSeparator: " to ", levels: map[string]string{ProficiencyBeginner: "Beginner", ProficiencyIntermediate: "Intermediate", ProficiencyAdvanced: "Advanced", ProficiencyFluent: "Fluent", ProficiencyNative: "Native"}}, true
	default:
		return pdfLabels{}, false
	}
}
