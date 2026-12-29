package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"webtyp.com/publicsite"
)

// searchedClinic is a clinic with everything a search engine asks for.
func searchedClinic() publicsite.Snapshot {
	return publicsite.Snapshot{
		Brand: publicsite.BrandInfo{Name: "Clínica San Rafael", Address: "Av. Libertad 420", City: "Puerto Claro", Phone: "+56 42 200 1100"},
		Settings: publicsite.Settings{Domain: "clinic.example", KnownAs: "El Hospitalito\nClínica Rafael\n", MetaDescription: "Medicina </script> general.",
			GoogleVerification: "google-code_1", MapsUrl: "https://maps.app.goo.gl/abc", InstagramUrl: "https://www.instagram.com/clinic"},
		Sections: []publicsite.Section{{Id: "h", Kind: publicsite.SectionHero, Title: "Salud", Position: 1, IsVisible: true}},
		Images:   []publicsite.SectionImage{{SectionID: "h", URL: "/img/photo-1"}},
		Hours: []publicsite.HoursItem{
			{Days: "Lunes", Hours: "08:00 – 18:00", Weekday: 1, Opens: "08:00", Closes: "18:00"},
			{Days: "Feriados", Hours: "Cerrado"},
		},
		BusinessType: publicsite.MedicalClinic,
	}
}

func artifact(t *testing.T, files []publicsite.Artifact, path string) string {
	t.Helper()
	for _, f := range files {
		if f.Path == path {
			return string(f.Content)
		}
	}
	return ""
}

// The title said neither the city nor every name, and nothing told search engines where the place is.
func TestSearchEngines_ReadTheNamesTheCityAndThePlace(t *testing.T) {
	snap := searchedClinic()
	page := strings.ReplaceAll(publicsite.SiteHTML(snap), `"`, "'")
	for _, want := range []string{
		"<title>Clínica San Rafael (El Hospitalito) en Puerto Claro</title>",
		"<meta property='og:image' content='https://clinic.example/img/photo-1'>",
		"<meta property='og:site_name' content='El Hospitalito'>",
		"<meta name='google-site-verification' content='google-code_1'>",
		"alt='Clínica San Rafael, Puerto Claro'",
		"Av. Libertad 420, Puerto Claro",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}

	raw := publicsite.JSONLD(snap)
	if strings.Contains(raw, "</script") {
		t.Fatal("a text of the site can close the script that carries the data")
	}
	var doc struct {
		Graph []map[string]any `json:"@graph"`
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil || len(doc.Graph) != 2 {
		t.Fatalf("JSON-LD: %v in %s", err, raw)
	}
	place, site := doc.Graph[0], doc.Graph[1]
	address, _ := place["address"].(map[string]any)
	hours, _ := place["openingHoursSpecification"].([]any)
	if place["@type"] != "MedicalClinic" || address["addressLocality"] != "Puerto Claro" || place["hasMap"] != "https://maps.app.goo.gl/abc" ||
		place["sameAs"] != "https://www.instagram.com/clinic" || len(place["alternateName"].([]any)) != 2 {
		t.Errorf("place = %v", place)
	}
	if len(hours) != 1 || hours[0].(map[string]any)["dayOfWeek"] != "Monday" || hours[0].(map[string]any)["opens"] != "08:00" {
		t.Errorf("hours = %v, want only the row with a day and both times", hours)
	}
	if site["@type"] != "WebSite" || site["name"] != "El Hospitalito" {
		t.Errorf("site = %v", site)
	}
}

func TestSearchEngines_FindTheSitemapFromRobotsTxt(t *testing.T) {
	files := publicsite.BuildArtifacts(searchedClinic(), "")
	if got := artifact(t, files, "robots.txt"); !strings.Contains(got, "Sitemap: https://clinic.example/sitemap.xml") {
		t.Errorf("robots.txt = %q", got)
	}
	if got := artifact(t, files, "sitemap.xml"); !strings.Contains(got, "<loc>https://clinic.example/</loc>") {
		t.Errorf("sitemap.xml = %q", got)
	}
	noDomain := searchedClinic()
	noDomain.Settings.Domain = ""
	if files := publicsite.BuildArtifacts(noDomain, ""); artifact(t, files, "sitemap.xml")+artifact(t, files, "robots.txt") != "" {
		t.Error("without a domain there is no address to list")
	}
}

func TestSearchEngines_NeverGetAnIncompleteAddress(t *testing.T) {
	snap := searchedClinic()
	snap.Settings.MapsUrl, snap.Settings.InstagramUrl = "javascript:alert(1)", "instagram.com/clinic"
	if raw := publicsite.JSONLD(snap); strings.Contains(raw, "hasMap") || strings.Contains(raw, "sameAs") {
		t.Errorf("JSON-LD carries an address that is not https: %s", raw)
	}
	snap.Brand.Address = ""
	if raw := publicsite.JSONLD(snap); !strings.Contains(raw, `"@type":"Organization"`) {
		t.Errorf("a place with no address is not on the map: %s", raw)
	}
}
