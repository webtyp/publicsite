package siteassets_test

import (
	"strings"
	"testing"

	"webtyp.com/publicsite/backend/siteassets"
)

// The site's menu button needs the header component's own script, not a copy that drifts from it.
func TestScriptCarriesTheMenuToggle(t *testing.T) {
	if code := siteassets.Script(); !strings.Contains(code, "__sitenavInit") || !strings.Contains(code, "sitenav-menu") {
		t.Fatalf("Script must carry the site header's menu toggle, got: %q", code)
	}
}

// The published page links one stylesheet and one hidden sprite: both must come out of the components.
func TestStylesheetAndSpriteAreBuilt(t *testing.T) {
	if css := siteassets.Stylesheet(); len(css) == 0 {
		t.Fatal("Stylesheet is empty: the published site would have no styles")
	}
	if s := siteassets.Sprite(); !strings.HasPrefix(s, `<svg hidden aria-hidden="true" `) {
		t.Fatalf("Sprite must be a hidden <svg>, got prefix %q", s[:min(len(s), 40)])
	}
}

// The published page has no application sheet around it: its own sheet carries the base reset (body font, the
// hidden sprite stays hidden) or the browser shows serif text, underlined links and the icon sprite as a blank band.
func TestStylesheetCarriesTheBaseReset(t *testing.T) {
	css := siteassets.Stylesheet()
	for _, rule := range []string{"[hidden]", "body{", "--font-sans"} {
		if !strings.Contains(strings.ReplaceAll(css, " ", ""), strings.ReplaceAll(rule, " ", "")) {
			t.Fatalf("the site stylesheet lacks %q", rule)
		}
	}
}
