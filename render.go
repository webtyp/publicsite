package publicsite

import (
	"webtyp.com/dom"
	"webtyp.com/escape"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/input"
	"webtyp.com/layout/landing"
	"webtyp.com/markdowntext"
)

// homeLabel is the menu entry of the hero section: the top of the page.
const homeLabel = "Inicio"

// RenderLanding turns a public Snapshot into a webtyp/layout/landing Page. The page is its visible sections in
// position order, each drawn by the template of its kind (sectionFor); a data section with nothing to show (no team,
// no hours) is left out instead of drawn empty.
func RenderLanding(snap Snapshot) *landing.Page {
	return RenderLandingWithClick(snap, nil)
}

// RenderLandingWithClick builds the same landing Page as RenderLanding and, when onSection is non-nil, attaches a
// click-to-edit handler to every content section band.
func RenderLandingWithClick(snap Snapshot, onSection func(Section)) *landing.Page {
	brandName := snap.Brand.Name
	if brandName == "" {
		brandName = snap.Settings.Domain
	}
	if brandName == "" {
		brandName = "Public site"
	}

	brand := landing.Brand{
		Name:    brandName,
		Tagline: snap.Settings.KnownAs,
		// The logo is the app's icon, a square mark: the header writes the name beside it.
		CompactLogoSrc: snap.Brand.LogoURL,
		LogoAlt:        brandName,
		Href:           snap.HomeURL,
	}

	contact := landing.Contact{
		Phone:   input.FormatPhone(snap.Brand.Phone),
		Email:   snap.Brand.Email,
		Address: snap.Brand.Address,
	}

	// Anchors first: the hero's call to action points at a section drawn after it.
	shown := make([]Section, 0, len(snap.Sections))
	anchors := make([]string, 0, len(snap.Sections))
	for _, sec := range snap.Sections {
		if !hasContent(sec, snap, contact) {
			continue
		}
		shown = append(shown, sec)
		anchors = append(anchors, sectionAnchor(sec, shown[:len(shown)-1]))
	}

	var menu []landing.Link
	var body []*landing.Section
	for i, sec := range shown {
		label := sec.Title
		if sec.Kind == SectionHero {
			label = homeLabel
		}
		menu = append(menu, landing.Link{Label: label, Href: "#" + anchors[i]})
		sectionEl := sectionFor(sec, snap, contact, brandName, heroAction(shown, anchors, i)).At(anchors[i])
		if onSection != nil {
			clicked := sec
			sectionEl.OnClick(func() { onSection(clicked) })
		}
		body = append(body, sectionEl)
	}

	var sections []*landing.Section
	if contact.Phone != "" || contact.Email != "" || contact.Address != "" {
		sections = append(sections, landing.InfoBar(contact))
	}
	sections = append(sections, landing.Header(menu...))
	sections = append(sections, body...)
	sections = append(sections, landing.FooterContact(contact, menu...))

	page := landing.New(brand, sections...)
	desc := snap.Settings.MetaDescription
	if desc == "" {
		for _, sec := range shown {
			if sec.Kind == SectionHero && sec.Subtitle != "" {
				desc = sec.Subtitle
				break
			}
		}
	}
	// Both names in the title: the one on the door and the one the city uses, so a search for either finds the page.
	title := brandName
	if snap.Settings.KnownAs != "" {
		title += " · " + snap.Settings.KnownAs
	}
	canonical := ""
	if snap.Settings.Domain != "" {
		canonical = "https://" + snap.Settings.Domain + "/"
	}
	return page.WithSEO(html.DocumentOptions{
		Lang:        "es",
		Title:       title,
		Description: desc,
		Canonical:   canonical,
		CSSURL:      "/style.css",
		ThemeURL:    snap.ThemeURL,
		JSURL:       snap.ScriptURL,
		FaviconURL:  snap.Brand.LogoURL,
		JSONLD:      JSONLD(snap),
	})
}

// hasContent reports whether sec has something to draw: a data section whose data is empty is left out.
func hasContent(sec Section, snap Snapshot, contact landing.Contact) bool {
	if tmpl := templateFor(snap.Templates, sec.Kind); tmpl != nil {
		return tmpl.HasContent(sec, snap)
	}
	switch sec.Kind {
	case SectionServices:
		return len(snap.Specialties) > 0 || len(snap.Services) > 0
	case SectionTeam:
		return len(snap.Team) > 0
	case SectionHours:
		return len(snap.Hours) > 0 || contact.Phone != "" || contact.Address != ""
	}
	return true
}

// sectionAnchor is the in-page id of sec: its kind, or kind-id when an earlier section already took that kind.
func sectionAnchor(sec Section, before []Section) string {
	for _, b := range before {
		if b.Kind == sec.Kind {
			return sec.Kind + "-" + sec.Id
		}
	}
	return sec.Kind
}

// heroAction is the one call to action of the hero at i: the services section when there is one, else the section
// right after the hero. Any other section gets none.
func heroAction(shown []Section, anchors []string, i int) []landing.Link {
	if shown[i].Kind != SectionHero {
		return nil
	}
	target := -1
	for j, sec := range shown {
		if sec.Kind == SectionServices {
			target = j
			break
		}
	}
	if target < 0 && i+1 < len(shown) {
		target = i + 1
	}
	if target < 0 {
		return nil
	}
	return []landing.Link{{Label: shown[target].Title, Href: "#" + anchors[target]}}
}

// sectionFor draws sec with the landing template of its kind.
func sectionFor(sec Section, snap Snapshot, contact landing.Contact, brandName string, ctas []landing.Link) *landing.Section {
	if tmpl := templateFor(snap.Templates, sec.Kind); tmpl != nil {
		return tmpl.DrawSection(sec, snap)
	}
	blocks := markdowntext.Elements(sec.Body)
	images := snap.ImagesOf(sec.Id)

	switch sec.Kind {
	case SectionHero:
		title := sec.Title
		if title == "" {
			title = brandName
		}
		slides := make([]landing.Slide, 0, len(images))
		for _, img := range images {
			slides = append(slides, landing.Slide{Image: img})
		}
		return landing.Hero(title, sec.Subtitle, ctas, slides...)
	case SectionAbout:
		first := ""
		if len(images) > 0 {
			first = images[0]
		}
		return landing.SplitLed(sec.Title, sec.Subtitle, first, blocks...)
	case SectionServices:
		return landing.CardsLed(sec.Title, sec.Subtitle, serviceCards(snap)...)
	case SectionTeam:
		people := make([]landing.Person, 0, len(snap.Team))
		for _, p := range snap.Team {
			people = append(people, landing.Person{Name: input.FormatName(p.Name), Role: p.Specialty})
		}
		return landing.Team(sec.Title, sec.Subtitle, people...)
	case SectionHours:
		schedules := make([]landing.Schedule, 0, len(snap.Hours))
		for _, h := range snap.Hours {
			schedules = append(schedules, landing.Schedule{Days: h.Days, Hours: h.Hours})
		}
		return landing.HoursLed(sec.Title, sec.Subtitle, contact, schedules...)
	default: // SectionCustom: the rules accept no other kind
		return landing.SplitLed(sec.Title, sec.Subtitle, "", blocks...)
	}
}

// serviceCards lists the specialties, or the services with their price when the app has no specialties.
func serviceCards(snap Snapshot) []landing.Card {
	if len(snap.Specialties) > 0 {
		cards := make([]landing.Card, 0, len(snap.Specialties))
		for _, sp := range snap.Specialties {
			cards = append(cards, landing.Card{Title: sp.Name, Description: sp.Description, Image: sp.Image, Icon: sp.Icon})
		}
		return cards
	}
	cards := make([]landing.Card, 0, len(snap.Services))
	for _, sv := range snap.Services {
		desc := sv.Description
		if sv.Price != "" {
			if desc != "" {
				desc += " · " + sv.Price
			} else {
				desc = sv.Price
			}
		}
		cards = append(cards, landing.Card{Title: sv.Name, Description: desc, Image: sv.Image, Icon: sv.Icon})
	}
	return cards
}

// SiteHTML returns the complete HTML5 document of the public website.
func SiteHTML(snap Snapshot) string {
	page := RenderLanding(snap)
	if snap.Sprite == "" {
		return html.DocumentString(page.Doc, page.Render())
	}
	// The sprite is the app's own build output (siteassets.Sprite), never data from a request or the database.
	sprite := html.Div().Raw(dom.Trust(snap.Sprite))
	return html.DocumentString(page.Doc, sprite, page.Render())
}

// PageHTML wraps one extra PublicPage declared by a SectionTemplate in a complete HTML5 document sharing the site's
// stylesheet, theme, script and favicon.
func PageHTML(snap Snapshot, page PublicPage) string {
	brandName := snap.Brand.Name
	if brandName == "" {
		brandName = snap.Settings.Domain
	}
	title := page.Title
	if brandName != "" {
		if title != "" {
			title += " · " + brandName
		} else {
			title = brandName
		}
	}
	doc := html.DocumentOptions{
		Lang:        "es",
		Title:       title,
		Description: page.Description,
		CSSURL:      "/style.css",
		ThemeURL:    snap.ThemeURL,
		JSURL:       snap.ScriptURL,
		FaviconURL:  snap.Brand.LogoURL,
	}
	if snap.Sprite == "" {
		return html.DocumentString(doc, page.Body)
	}
	sprite := html.Div().Raw(dom.Trust(snap.Sprite))
	return html.DocumentString(doc, sprite, page.Body)
}

// JSONLD produces a schema.org JSON-LD document from the public Snapshot.
func JSONLD(snap Snapshot) string {
	b := fmt.Convert(`{"@context":"https://schema.org","@type":"Organization"`)
	if snap.Brand.Name != "" {
		b.Write(`,"name":"` + escapeJSON(snap.Brand.Name) + `"`)
	}
	if snap.Settings.KnownAs != "" {
		b.Write(`,"alternateName":"` + escapeJSON(snap.Settings.KnownAs) + `"`)
	}
	if snap.Settings.Domain != "" {
		b.Write(`,"url":"https://` + escapeJSON(snap.Settings.Domain) + `"`)
	}
	if snap.Settings.MetaDescription != "" {
		b.Write(`,"description":"` + escapeJSON(snap.Settings.MetaDescription) + `"`)
	}
	if snap.Brand.Phone != "" {
		b.Write(`,"telephone":"` + escapeJSON(snap.Brand.Phone) + `"`)
	}
	if snap.Brand.Email != "" {
		b.Write(`,"email":"` + escapeJSON(snap.Brand.Email) + `"`)
	}
	if snap.Brand.Address != "" {
		b.Write(`,"address":"` + escapeJSON(snap.Brand.Address) + `"`)
	}
	b.Write(`}`)
	return b.String()
}

// LLMsTxt produces the markdown summary read by AI assistants and search engines.
func LLMsTxt(snap Snapshot) string {
	b := fmt.Convert("# ")
	if snap.Brand.Name != "" {
		b.Write(snap.Brand.Name)
	} else {
		b.Write("Public site")
	}
	b.Write("\n\n")
	if snap.Settings.KnownAs != "" {
		b.Write("También conocido como: " + snap.Settings.KnownAs + "\n\n")
	}
	if snap.Settings.MetaDescription != "" {
		b.Write("> " + snap.Settings.MetaDescription + "\n\n")
	}
	if snap.Brand.Address != "" || snap.Brand.Phone != "" || snap.Brand.Email != "" {
		b.Write("## Contacto\n")
		if snap.Brand.Address != "" {
			b.Write("- Dirección: " + snap.Brand.Address + "\n")
		}
		if snap.Brand.Phone != "" {
			b.Write("- Teléfono: " + snap.Brand.Phone + "\n")
		}
		if snap.Brand.Email != "" {
			b.Write("- Correo: " + snap.Brand.Email + "\n")
		}
		b.Write("\n")
	}
	if len(snap.Specialties) > 0 {
		b.Write("## Especialidades\n")
		for _, s := range snap.Specialties {
			b.Write("- **" + s.Name + "**")
			if s.Description != "" {
				b.Write(": " + s.Description)
			}
			b.Write("\n")
		}
		b.Write("\n")
	}
	if len(snap.Team) > 0 {
		b.Write("## Equipo\n")
		for _, p := range snap.Team {
			b.Write("- " + p.Name)
			if p.Specialty != "" {
				b.Write(" (" + p.Specialty + ")")
			}
			b.Write("\n")
		}
		b.Write("\n")
	}
	if len(snap.Hours) > 0 {
		b.Write("## Horarios\n")
		for _, h := range snap.Hours {
			b.Write("- " + h.Days + ": " + h.Hours + "\n")
		}
	}
	return b.String()
}

func escapeJSON(s string) string {
	b := fmt.Convert("")
	escape.JSON(b, s)
	return b.String()
}
