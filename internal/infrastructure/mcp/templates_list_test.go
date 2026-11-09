package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/green-api/mcp-gateway-waba/internal/domain"
)

func sampleTemplate(i int, status string) domain.Template {
	text := strings.Repeat("Здравствуйте! Это шаблон с длинным текстом для проверки размера. ", 8)
	containerMeta, _ := json.Marshal(map[string]any{
		"data":       text,
		"sampleText": text,
		"buttons":    []map[string]string{{"type": "QUICK_REPLY", "text": "Обсудить"}, {"type": "URL", "text": "GREEN API", "url": "https://green-api.com/"}},
		"mediaUrl":   "https://example.com/doc.pdf",
		"isCPR":      false,
	})
	meta, _ := json.Marshal(map[string]string{"example": text})
	return domain.Template{
		TemplateID:      fmt.Sprintf("tpl-%04d", i),
		ElementName:     fmt.Sprintf("template_%d", i),
		Status:          status,
		Category:        "MARKETING",
		TemplateType:    "DOCUMENT",
		LanguageCode:    "ru",
		Data:            text + " | [Обсудить] | [GREEN API,https://green-api.com/]",
		ContainerMeta:   string(containerMeta),
		Meta:            string(meta),
		ButtonSupported: "QR,URL",
		Namespace:       "e417d928_4f0d_49c1_b312_0d6fb2b80576",
		Stage:           "NONE",
		CreatedOn:       int64(1789000000000 + i),
		ModifiedOn:      int64(1790000000000 + i),
	}
}

func TestSlimTemplateKeepsWhatTheWidgetReads(t *testing.T) {
	slim := slimTemplate(sampleTemplate(1, "APPROVED"))
	if slim.Meta != "" || slim.Namespace != "" || slim.Stage != "" || slim.ButtonSupported != "" || slim.CreatedOn != 0 {
		t.Errorf("unused fields were kept: %+v", slim)
	}
	if slim.TemplateID == "" || slim.ElementName == "" || slim.Status == "" || slim.Data == "" || slim.ModifiedOn == 0 {
		t.Errorf("fields the widget reads were dropped: %+v", slim)
	}
	var cm map[string]json.RawMessage
	if err := json.Unmarshal([]byte(slim.ContainerMeta), &cm); err != nil {
		t.Fatalf("containerMeta is not valid JSON: %v", err)
	}
	for _, key := range []string{"buttons", "mediaUrl"} {
		if _, ok := cm[key]; !ok {
			t.Errorf("containerMeta lost %q", key)
		}
	}
	for _, key := range []string{"data", "sampleText", "isCPR"} {
		if _, ok := cm[key]; ok {
			t.Errorf("containerMeta still has duplicate or unused %q", key)
		}
	}
}

func TestTemplatesListFiltersByStatus(t *testing.T) {
	list := templatesList([]domain.Template{sampleTemplate(1, "APPROVED"), sampleTemplate(2, "REJECTED"), sampleTemplate(3, "APPROVED")}, "APPROVED", 0)
	if list.Total != 2 || list.Returned != 2 || list.Note != "" || list.NextOffset != 0 {
		t.Fatalf("total=%d returned=%d note=%q", list.Total, list.Returned, list.Note)
	}
	if list.Templates[0].TemplateID != "tpl-0003" {
		t.Errorf("first template = %s, want the most recently modified", list.Templates[0].TemplateID)
	}
}

func TestTemplatesListStaysUnderTheClaudeLimit(t *testing.T) {
	templates := make([]domain.Template, 0, 600)
	for i := 0; i < 600; i++ {
		templates = append(templates, sampleTemplate(i, "APPROVED"))
	}
	full, _ := json.Marshal(domain.GetTemplatesResponse{Templates: templates})
	list := templatesList(templates, "", 0)
	out, _ := json.Marshal(list)
	chars := utf8.RuneCount(out)
	if chars > templatesResultCharBudget+1000 {
		t.Errorf("result is %d characters, budget is %d", chars, templatesResultCharBudget)
	}
	if list.Total != 600 || list.Returned >= 600 || list.Returned == 0 || list.Note == "" || list.NextOffset != list.Returned {
		t.Errorf("total=%d returned=%d note=%q", list.Total, list.Returned, list.Note)
	}
	if list.Templates[0].TemplateID != "tpl-0599" {
		t.Errorf("first template = %s, want the newest", list.Templates[0].TemplateID)
	}
	t.Logf("600 templates: raw %d chars -> trimmed %d chars, %d returned", utf8.RuneCount(full), chars, list.Returned)
}

func TestTemplatesListPagesCoverEveryTemplateOnce(t *testing.T) {
	templates := make([]domain.Template, 0, 600)
	for i := 0; i < 600; i++ {
		templates = append(templates, sampleTemplate(i, "APPROVED"))
	}
	seen := make(map[string]bool, 600)
	offset, pages := 0, 0
	for {
		page := templatesList(templates, "", offset)
		pages++
		for _, tpl := range page.Templates {
			if seen[tpl.TemplateID] {
				t.Fatalf("template %s returned twice", tpl.TemplateID)
			}
			seen[tpl.TemplateID] = true
		}
		if page.NextOffset == 0 {
			break
		}
		if page.NextOffset <= offset || pages > 20 {
			t.Fatalf("paging does not advance: offset %d -> %d", offset, page.NextOffset)
		}
		offset = page.NextOffset
	}
	if len(seen) != 600 {
		t.Errorf("pages covered %d of 600 templates", len(seen))
	}
	t.Logf("600 templates in %d pages", pages)
}

func TestTemplatesListOffsetPastTheEnd(t *testing.T) {
	list := templatesList([]domain.Template{sampleTemplate(1, "APPROVED")}, "", 50)
	if list.Total != 1 || list.Returned != 0 || list.NextOffset != 0 || list.Offset != 1 {
		t.Errorf("offset past the end: %+v", list)
	}
}
