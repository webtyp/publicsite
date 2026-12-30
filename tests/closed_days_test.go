package tests

import (
	"strings"
	"testing"
	"time"

	"webtyp.com/layout/landing"
	"webtyp.com/publicsite"
)

// weekHours opens every day of the week but Sunday.
func weekHours() []publicsite.HoursItem {
	var hours []publicsite.HoursItem
	for weekday := 1; weekday <= 6; weekday++ {
		hours = append(hours, publicsite.HoursItem{Days: "Day", Hours: "08:00 a 18:00", Weekday: weekday, Opens: "08:00", Closes: "18:00"})
	}
	return hours
}

func closedSite(holidays ...publicsite.HolidayItem) publicsite.Snapshot {
	return publicsite.Snapshot{
		Today:    "2026-12-28",
		Brand:    publicsite.BrandInfo{Name: "Acme Clinic", Address: "Main St 1"},
		Settings: publicsite.Settings{Domain: "acme.example"},
		Sections: []publicsite.Section{{Id: "s1", Kind: publicsite.SectionHours, Title: "Horarios", IsVisible: true}},
		Hours:    weekHours(),
		Holidays: holidays,
	}
}

// The coming days, in order, once each; the ones that are over and the ones on a day that never opens are not news.
func TestClosedDays(t *testing.T) {
	snap := closedSite(
		publicsite.HolidayItem{Date: "2027-01-01", Name: "Año Nuevo"},
		publicsite.HolidayItem{Date: "2026-12-25", Name: "Navidad"},
		publicsite.HolidayItem{Date: "2026-12-30"},
		publicsite.HolidayItem{Date: "2027-01-03", Name: "A Sunday"},
		publicsite.HolidayItem{Date: "2026-12-30", Name: "Inventario"},
	)
	var got []string
	for _, d := range snap.ClosedDays() {
		got = append(got, d.Name()+"|"+d.Reason+"|"+d.Shown.From+"|"+d.Shown.Until)
	}
	want := "miércoles 30 de diciembre|Inventario|2026-12-23|2026-12-30; viernes 1 de enero|Año Nuevo|2026-12-25|2027-01-01"
	if s := strings.Join(got, "; "); s != want {
		t.Fatalf("closed days = %s\nwant          %s", s, want)
	}
}

// Every reader of the site learns of a closed day: the visitor in the window and in the hours, search engines and
// assistants in theirs, and when the place opens again.
func TestClosedDay_IsSaidEverywhere(t *testing.T) {
	snap := closedSite(publicsite.HolidayItem{Date: "2026-12-30"})
	home := strings.ReplaceAll(publicsite.SiteHTML(snap), "'", `"`)
	for _, want := range []string{"Estaremos cerrados", "Volvemos a atender el jueves 31 de diciembre.", "Miércoles 30 de diciembre: cerrado", ">Cerrado<", `href="#hours"`} {
		if !strings.Contains(home, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if want := `"opens":"00:00","closes":"00:00","validFrom":"2026-12-30","validThrough":"2026-12-30"`; !strings.Contains(publicsite.JSONLD(snap), want) {
		t.Errorf("search engines are not told: %s", publicsite.JSONLD(snap))
	}
	if want := "- 30-12-2026 (miércoles 30 de diciembre)"; !strings.Contains(publicsite.LLMsTxt(snap), want) {
		t.Errorf("assistants are not told:\n%s", publicsite.LLMsTxt(snap))
	}
}

// Closed days with no opening day between them are one notice: a Sunday that never opens neither cuts the run nor is the
// day the place opens again. An opening day between them makes two.
func TestClosedDays_InARowAreOneNotice(t *testing.T) {
	snap := closedSite(
		publicsite.HolidayItem{Date: "2026-12-31"},
		publicsite.HolidayItem{Date: "2027-01-01", Name: "Año Nuevo"},
		publicsite.HolidayItem{Date: "2027-01-02"},
	)
	home := strings.ReplaceAll(publicsite.SiteHTML(snap), "'", `"`)
	if n := strings.Count(home, `data-notice="closed-`); n != 1 {
		t.Fatalf("notices = %d, want 1", n)
	}
	for _, want := range []string{
		`data-from="2026-12-24" data-until="2027-01-02"`,
		"31–2", "diciembre–enero", "jueves a sábado",
		"Del jueves 31 de diciembre al sábado 2 de enero.", "Viernes 1: Año Nuevo",
		"Volvemos a atender el lunes 4 de enero.",
		"Del jueves 31 de diciembre al sábado 2 de enero: cerrado",
	} {
		if !strings.Contains(home, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	preview := publicsite.RenderNoticePreview(snap, "closed-2027-01-01")
	if preview == nil || !strings.Contains(preview.String(), "sábado 2 de enero.") {
		t.Error("the preview of a day is not the notice that announces it")
	}

	weekend := closedSite(publicsite.HolidayItem{Date: "2027-01-02"}, publicsite.HolidayItem{Date: "2027-01-04"})
	if home := publicsite.SiteHTML(weekend); !strings.Contains(home, "Volvemos a atender el martes 5 de enero.") {
		t.Error("a Saturday and the Monday after it, with a Sunday that never opens between, are one run")
	}
	apart := closedSite(publicsite.HolidayItem{Date: "2026-12-29"}, publicsite.HolidayItem{Date: "2026-12-31"})
	if n := strings.Count(strings.ReplaceAll(publicsite.SiteHTML(apart), "'", `"`), `data-notice="closed-`); n != 2 {
		t.Errorf("notices with an opening day between = %d, want 2", n)
	}

	unknown := closedSite(publicsite.HolidayItem{Date: "2026-12-30", Name: "Inventario"})
	unknown.Hours = nil
	if strings.Contains(publicsite.SiteHTML(unknown), "Volvemos a atender") {
		t.Error("without opening hours the site promises a day it does not know")
	}
}

// A site with nothing to announce has no window and no line.
func TestNotices_NoneDrawNothing(t *testing.T) {
	if home := publicsite.SiteHTML(closedSite()); strings.Contains(home, "<dialog") || strings.Contains(home, "Ver aviso") {
		t.Error("an empty window is on the page")
	}
}

// The editor's page shows what a visitor would see today, and the closed days of its week only.
func TestNotices_InTheEditorOnlyTheOnesOfToday(t *testing.T) {
	snap := closedSite(publicsite.HolidayItem{Date: "2026-12-30", Name: "Soon"}, publicsite.HolidayItem{Date: "2027-02-10", Name: "Far"})
	editor := publicsite.SectionEditor{
		Label: func(publicsite.Section) string { return "" }, Chosen: func(publicsite.Section) bool { return false },
		Open: func(publicsite.Section) {}, Drawn: func(publicsite.Section, *landing.Section) {},
	}
	page := publicsite.RenderLandingForEditing(snap, editor).Render().String()
	if !strings.Contains(page, "Soon") || strings.Contains(page, "Far") {
		t.Errorf("want today's notices only")
	}
	if strings.Contains(page, "data-notices") {
		t.Error("the page's script would open the window over the editor")
	}
}

func TestSnapshot_KnowsItsDay(t *testing.T) {
	m := newFactsApp(t).m
	snap, err := m.BuildSnapshot()
	if err != nil || snap.Today != time.Now().Format("2006-01-02") {
		t.Fatalf("Today = %q, %v", snap.Today, err)
	}
}
