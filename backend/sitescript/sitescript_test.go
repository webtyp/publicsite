package sitescript_test

import (
	"strings"
	"testing"

	"webtyp.com/publicsite/backend/sitescript"
)

// The site's menu button needs the header component's own script, not a copy that drifts from it.
func TestCodeCarriesTheMenuToggle(t *testing.T) {
	if code := sitescript.Code(); !strings.Contains(code, "__sitenavInit") || !strings.Contains(code, "sitenav-menu") {
		t.Fatalf("Code must carry the site header's menu toggle, got: %q", code)
	}
}
