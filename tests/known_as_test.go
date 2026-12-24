package tests

import (
	"strings"
	"testing"

	"webtyp.com/publicsite"
)

// A clinic the city knows by a second name ("El Hospitalito") was found only by its official one: the second name
// was nowhere on the page. It goes under the name in the header, into the page title, and to search engines and
// AI assistants as the organization's alternate name.
func TestKnownAsNameReachesTheHeaderTitleAndSearchEngines(t *testing.T) {
	snap := publicsite.Snapshot{
		Brand:    publicsite.BrandInfo{Name: "Clínica San Rafael"},
		Settings: publicsite.Settings{KnownAs: "El Hospitalito"},
		Sections: []publicsite.Section{{Id: "s-hero", Kind: publicsite.SectionHero, Title: "Salud cercana", Position: 1, IsVisible: true}},
	}
	page := publicsite.SiteHTML(snap)

	if !strings.Contains(page, "<title>Clínica San Rafael · El Hospitalito</title>") {
		t.Errorf("the page title must carry both names, got:\n%s", page)
	}
	if !strings.Contains(page, "sitenav__brand-tagline") || !strings.Contains(page, ">El Hospitalito<") {
		t.Errorf("the header must show the second name under the brand, got:\n%s", page)
	}
	if !strings.Contains(page, "landing__brand-tagline") {
		t.Errorf("the footer must show the second name under the brand too, got:\n%s", page)
	}
	if ld := publicsite.JSONLD(snap); !strings.Contains(ld, `"alternateName":"El Hospitalito"`) {
		t.Errorf("JSON-LD must give the second name as alternateName, got: %s", ld)
	}
	if txt := publicsite.LLMsTxt(snap); !strings.Contains(txt, "El Hospitalito") {
		t.Errorf("llms.txt must name the second name, got: %s", txt)
	}

	plain := publicsite.SiteHTML(publicsite.Snapshot{Brand: publicsite.BrandInfo{Name: "Acme"}})
	if !strings.Contains(plain, "<title>Acme</title>") || strings.Contains(plain, "brand-tagline") {
		t.Errorf("without a second name the title is the name alone and no tagline is drawn")
	}
}
