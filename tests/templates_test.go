package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/landing"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

type stubBookingTemplate struct {
	url string
}

func (stubBookingTemplate) SectionKind() string     { return "online_booking" }
func (stubBookingTemplate) SectionLabel() lang.Text { return "Online booking" }
func (t stubBookingTemplate) HasContent(publicsite.Section, publicsite.Snapshot) bool {
	return t.url != ""
}
func (t stubBookingTemplate) DrawSection(sec publicsite.Section, _ publicsite.Snapshot) *landing.Section {
	return landing.SplitLed(sec.Title, sec.Subtitle, "", html.A(t.url).Text("Reservar ahora"))
}
func (t stubBookingTemplate) Pages(publicsite.Snapshot) []publicsite.PublicPage {
	return []publicsite.PublicPage{{
		Path:        "reservar/index.html",
		Title:       "Reserva en línea",
		Description: "Agenda tu hora",
		Body:        html.Main().Child(html.H1().Text("Reserva en línea"), html.A(t.url).Text("Ir a reservar")),
	}}
}

func TestSectionTemplates_OpenKindValidationRenderAndSubpages(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	tmpl := stubBookingTemplate{url: "https://reservas.example/agendar"}
	m.WithTemplates(tmpl)

	c := crud.LoopbackActingAs(nil, "u1", m)
	var created publicsite.Section
	var err error
	c.Call(op(publicsite.SectionModel.Name, model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Section{
			Kind:      "online_booking",
			Title:     "Reserva en línea",
			Subtitle:  "Agenda sin llamadas",
			Position:  1,
			IsVisible: true,
		}},
	}, &created, func(e error) { err = e })
	if err != nil {
		t.Fatalf("registered open section kind rejected: %v", err)
	}

	snap, err := m.BuildSnapshot()
	if err != nil {
		t.Fatalf("BuildSnapshot: %v", err)
	}
	files := publicsite.BuildArtifacts(snap, "/* css */")
	byPath := map[string]string{}
	for _, f := range files {
		byPath[f.Path] = string(f.Content)
	}
	if !strings.Contains(byPath["index.html"], "https://reservas.example/agendar") {
		t.Fatalf("index.html missing custom section template content")
	}
	sub, ok := byPath["reservar/index.html"]
	if !ok || !strings.Contains(sub, "Reserva en línea") {
		t.Fatalf("missing static subpage reservar/index.html; files=%v", keysOf(byPath))
	}
}
