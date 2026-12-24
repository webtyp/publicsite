package backend

import (
	"strings"

	"webtyp.com/svg/sanitize"
)

// IconDataURL turns the SVG of an item's icon, as an app stores it, into the data: URL a public card shows
// (publicsite.ServiceItem.Icon). The drawing is sanitized first (webtyp.com/svg/sanitize: nothing executable, nothing
// that reaches the network) and then shown as an <img>, where an SVG never runs anything either. The URL keeps
// "currentColor" readable, so the site paints the icon in its brand colour (publicsite.TintIcon).
func IconDataURL(svg string) (string, error) {
	clean, err := sanitize.Clean([]byte(svg))
	if err != nil {
		return "", err
	}
	return "data:image/svg+xml," + escapeDataURL(string(clean)), nil
}

// escapeDataURL percent-encodes the characters a data: URL cannot carry verbatim in an attribute.
func escapeDataURL(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '%':
			b.WriteString("%25")
		case '#':
			b.WriteString("%23")
		case '<':
			b.WriteString("%3C")
		case '>':
			b.WriteString("%3E")
		case '"':
			b.WriteString("'")
		case '\n', '\r', '\t':
			b.WriteString(" ")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
