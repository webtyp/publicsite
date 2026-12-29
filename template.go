package publicsite

import (
	"webtyp.com/dom"
	"webtyp.com/lang"
	"webtyp.com/layout/landing"
)

// PublicPage is one extra static HTML page a SectionTemplate emits beside index.html (e.g. a news article or product
// detail at "noticias/<slug>/index.html").
type PublicPage struct {
	Path        string       // site-relative output path, e.g. "noticias/nuevo-horario/index.html"
	Title       string       // page <title> suffix
	Description string       // page meta description
	Body        *dom.Element // main page content drawn inside <body>
}

// SectionTemplate is an open section template contributed by any domain module (editorial news, store products, online
// booking) without publicsite importing that module.
//
//	m.WithTemplates(editorialMod.SectionTemplates()...)
type SectionTemplate interface {
	SectionKind() string
	SectionLabel() lang.Text
	HasContent(sec Section, snap Snapshot) bool
	DrawSection(sec Section, snap Snapshot) *landing.Section
	Pages(snap Snapshot) []PublicPage
}

// WithTemplates registers open section templates contributed by other modules. Registered kinds are accepted by
// Section Create/Update, rendered on the landing page, and their extra Pages are emitted by BuildArtifacts.
func (m *Module) WithTemplates(templates ...SectionTemplate) *Module {
	for _, t := range templates {
		if t != nil && t.SectionKind() != "" {
			m.templates = append(m.templates, t)
		}
	}
	return m
}

// validSectionKind reports whether k is one of the built-in section kinds or a registered open SectionTemplate.
func (m *Module) validSectionKind(k string) bool {
	switch k {
	case SectionHero, SectionAbout, SectionServices, SectionTeam, SectionHours, SectionCustom:
		return true
	}
	if m != nil {
		for _, t := range m.templates {
			if t.SectionKind() == k {
				return true
			}
		}
	}
	return false
}

func templateFor(templates []SectionTemplate, kind string) SectionTemplate {
	for _, t := range templates {
		if t != nil && t.SectionKind() == kind {
			return t
		}
	}
	return nil
}
