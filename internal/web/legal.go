package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// legalDoc описывает как встроенный документ, так и переопределение из
// theme.json. Поля совпадают с форматом data.legal в темах.
type legalDoc struct {
	Title    string         `json:"title"`
	Updated  string         `json:"updated"`
	Intro    string         `json:"intro"`
	Sections []legalSection `json:"sections"`
}

type legalSection struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Paragraphs []string      `json:"paragraphs"`
	Bullets    []string      `json:"bullets"`
	Links      []legalLink   `json:"links"`
	Cookies    []legalCookie `json:"cookies"`
}

type legalLink struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type legalCookie struct {
	Name     string `json:"name"`
	Purpose  string `json:"purpose"`
	Duration string `json:"duration"`
}

type documentData struct {
	Title      string
	Paragraphs []string
	External   string
	Document   *legalDoc
}

//go:embed legal_defaults.json
var legalDefaultsJSON []byte

func (s *Server) termsPage(w http.ResponseWriter, r *http.Request) {
	s.legalPage(w, r, "terms", s.render.theme.TermsURL, s.render.theme.TermsText)
}

func (s *Server) privacyPage(w http.ResponseWriter, r *http.Request) {
	s.legalPage(w, r, "privacy", s.render.theme.PrivacyURL, s.render.theme.PrivacyText)
}

func (s *Server) cookiesPage(w http.ResponseWriter, r *http.Request) {
	// До появления встроенной страницы /cookies уже был свободным адресом для
	// пользовательских страниц темы. Такой странице по-прежнему отдаём приоритет.
	if s.customPage(w, r) {
		return
	}
	s.legalPage(w, r, "cookies", "", "")
}

func (s *Server) legalPage(w http.ResponseWriter, r *http.Request, name, external, legacyText string) {
	// Внешние документы сохраняют прежнее поведение ссылок сайта. Локальные
	// документы не требуют настройки URL и доступны при пустых переменных.
	if external != "" {
		http.Redirect(w, r, external, http.StatusSeeOther)
		return
	}
	if _, themed := themeLegalDocument(s.render.theme.Data, name); !themed {
		if chunks := paragraphs(legacyText); len(chunks) > 0 {
			title := map[string]string{"terms": "Пользовательское соглашение", "privacy": "Политика конфиденциальности"}[name]
			s.renderPage(w, r, "documents.html", http.StatusOK, pageMeta{Title: title}, documentData{Title: title, Paragraphs: chunks})
			return
		}
	}
	doc := s.legalDocument(r, name)
	s.renderPage(w, r, "documents.html", http.StatusOK, pageMeta{Title: doc.Title},
		documentData{Title: doc.Title, Document: &doc})
}

// legalDocument сначала ищет документ в data.legal темы, а затем использует
// встроенный шаблон. Собственный documents.html темы при этом продолжает
// работать напрямую с .Site.Data и не зависит от этой структуры.
func (s *Server) legalDocument(r *http.Request, name string) legalDoc {
	if doc, ok := themeLegalDocument(s.render.theme.Data, name); ok {
		replaceLegalTokens(&doc, s.legalTokens(r))
		return doc
	}
	var docs map[string]legalDoc
	if err := json.Unmarshal(legalDefaultsJSON, &docs); err != nil {
		// Ошибка встроенного JSON — ошибка сборки/теста, а не повод для паники
		// в публичном обработчике.
		s.log.Error("встроенный юридический документ", "document", name, "err", err)
		return legalDoc{Title: "Документ сервиса"}
	}
	doc := docs[name]
	replaceLegalTokens(&doc, s.legalTokens(r))
	return doc
}

func themeLegalDocument(data map[string]any, name string) (legalDoc, bool) {
	raw, ok := data["legal"]
	if !ok {
		return legalDoc{}, false
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return legalDoc{}, false
	}
	var docs map[string]legalDoc
	if err := json.Unmarshal(encoded, &docs); err != nil {
		return legalDoc{}, false
	}
	doc, ok := docs[name]
	return doc, ok && strings.TrimSpace(doc.Title) != ""
}

func (s *Server) legalTokens(r *http.Request) map[string]string {
	current := s.cfg.Current()
	th := s.render.theme
	brand := th.Brand
	legalEntity := th.LegalEntity
	supportEmail := th.SupportEmail
	supportUsername := th.SupportUsername
	if current != nil {
		if current.BrandName != "" {
			brand = current.BrandName
		}
		if current.LegalEntity != "" {
			legalEntity = current.LegalEntity
		}
		if current.SupportEmail != "" {
			supportEmail = current.SupportEmail
		}
		if current.SupportUser != "" {
			supportUsername = current.SupportUser
		}
	}
	operator := "Администрация сервиса «" + brand + "»"
	if strings.TrimSpace(legalEntity) != "" {
		operator = strings.TrimSpace(legalEntity)
	}
	contacts := make([]string, 0, 2)
	if strings.TrimSpace(supportEmail) != "" {
		contacts = append(contacts, "по адресу "+strings.TrimSpace(supportEmail))
	}
	if strings.TrimSpace(supportUsername) != "" {
		contacts = append(contacts, "через @"+strings.TrimPrefix(strings.TrimSpace(supportUsername), "@"))
	}
	contactText := ""
	if len(contacts) > 0 {
		contactText = " либо " + strings.Join(contacts, " или ")
	}
	return map[string]string{
		"BrandName":       brand,
		"LegalEntity":     legalEntity,
		"Operator":        operator,
		"SupportEmail":    supportEmail,
		"SupportUsername": strings.TrimPrefix(supportUsername, "@"),
		"SupportContacts": contactText,
		"Domain":          legalDomain(s.siteURL(r)),
	}
}

func legalDomain(raw string) string {
	parsed, err := url.Parse(raw)
	if err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://"))
}

func replaceLegalTokens(doc *legalDoc, tokens map[string]string) {
	replacer := strings.NewReplacer(
		"{{BrandName}}", tokens["BrandName"],
		"{{LegalEntity}}", tokens["LegalEntity"],
		"{{Operator}}", tokens["Operator"],
		"{{SupportEmail}}", tokens["SupportEmail"],
		"{{SupportUsername}}", tokens["SupportUsername"],
		"{{SupportContacts}}", tokens["SupportContacts"],
		"{{Domain}}", tokens["Domain"],
	)
	replace := replacer.Replace
	doc.Title = replace(doc.Title)
	doc.Updated = replace(doc.Updated)
	doc.Intro = replace(doc.Intro)
	for i := range doc.Sections {
		section := &doc.Sections[i]
		section.ID = replace(section.ID)
		section.Title = replace(section.Title)
		for j := range section.Paragraphs {
			section.Paragraphs[j] = replace(section.Paragraphs[j])
		}
		for j := range section.Bullets {
			section.Bullets[j] = replace(section.Bullets[j])
		}
		for j := range section.Links {
			section.Links[j].Label = replace(section.Links[j].Label)
			section.Links[j].Href = replace(section.Links[j].Href)
		}
		for j := range section.Cookies {
			section.Cookies[j].Name = replace(section.Cookies[j].Name)
			section.Cookies[j].Purpose = replace(section.Cookies[j].Purpose)
			section.Cookies[j].Duration = replace(section.Cookies[j].Duration)
		}
	}
}

func validateLegalDefaults() error {
	var docs map[string]legalDoc
	if err := json.Unmarshal(legalDefaultsJSON, &docs); err != nil {
		return err
	}
	for _, item := range []struct {
		name     string
		sections int
	}{{"terms", 9}, {"privacy", 10}, {"cookies", 3}} {
		doc, ok := docs[item.name]
		if !ok || doc.Title == "" || len(doc.Sections) != item.sections {
			return fmt.Errorf("документ %s: ожидалось %d разделов", item.name, item.sections)
		}
	}
	return nil
}
