package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/green-api/mcp-gateway-waba/internal/domain"
)

var errUnreadableTemplates = errors.New(unreadableTemplatesText)

var containerMetaKeys = []string{"header", "footer", "buttons", "cards", "mediaUrl"}

type templatesListResult struct {
	Templates  []domain.Template `json:"templates"`
	Total      int               `json:"total"`
	Offset     int               `json:"offset"`
	Returned   int               `json:"returned"`
	NextOffset int               `json:"next_offset,omitempty"`
	Note       string            `json:"note,omitempty"`
}

func slimTemplate(t domain.Template, includeText bool) domain.Template {
	slim := domain.Template{
		TemplateID:   t.TemplateID,
		ID:           t.ID,
		ElementName:  t.ElementName,
		Status:       t.Status,
		Category:     t.Category,
		TemplateType: t.TemplateType,
		LanguageCode: t.LanguageCode,
		Quality:      t.Quality,
		ModifiedOn:   t.ModifiedOn,
	}
	if !includeText {
		return slim
	}
	slim.Data = t.Data
	slim.Vertical = t.Vertical
	var meta map[string]json.RawMessage
	if t.ContainerMeta == "" || json.Unmarshal([]byte(t.ContainerMeta), &meta) != nil {
		return slim
	}
	kept := make(map[string]json.RawMessage, len(containerMetaKeys))
	for _, key := range containerMetaKeys {
		value, ok := meta[key]
		if !ok {
			continue
		}
		switch string(value) {
		case "null", `""`, "[]", "{}":
			continue
		}
		kept[key] = value
	}
	if len(kept) == 0 {
		return slim
	}
	if data, err := json.Marshal(kept); err == nil {
		slim.ContainerMeta = string(data)
	}
	return slim
}

func templatesList(templates []domain.Template, status string, offset int, includeText bool) templatesListResult {
	matched := make([]domain.Template, 0, len(templates))
	for _, t := range templates {
		if status == "" || t.Status == status {
			matched = append(matched, slimTemplate(t, includeText))
		}
	}
	sort.SliceStable(matched, func(i, j int) bool { return matched[i].ModifiedOn > matched[j].ModifiedOn })

	if offset < 0 {
		offset = 0
	}
	if offset > len(matched) {
		offset = len(matched)
	}
	result := templatesListResult{Templates: make([]domain.Template, 0, len(matched)-offset), Total: len(matched), Offset: offset}
	size := 0
	for _, t := range matched[offset:] {
		data, err := json.Marshal(t)
		if err != nil {
			continue
		}
		chars := utf8.RuneCount(data) + 1
		if size+chars > templatesResultCharBudget && len(result.Templates) > 0 {
			break
		}
		size += chars
		result.Templates = append(result.Templates, t)
	}
	result.Returned = len(result.Templates)
	if end := offset + result.Returned; end < result.Total {
		result.NextOffset = end
		result.Note = fmt.Sprintf("Showing templates %d-%d of %d, newest first. Call again with offset %d for the next page.", offset+1, end, result.Total, end)
	}
	return result
}

func slimTemplatesResource(raw json.RawMessage) (json.RawMessage, error) {
	var resp domain.GetTemplatesResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, errUnreadableTemplates
	}
	slim := make([]domain.Template, 0, len(resp.Templates))
	for _, t := range resp.Templates {
		slim = append(slim, slimTemplate(t, false))
	}
	return json.Marshal(domain.GetTemplatesResponse{Templates: slim})
}
