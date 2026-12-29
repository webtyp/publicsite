package publicsite

// themePath is where, under PublicSitePrefix, the live site serves its brand colours (ThemeCSS).
const themePath = "/theme.css"

// WithTheme attaches what turns the site's brand colours (Settings.PrimaryColor, AccentColor) into a stylesheet:
// backend.ThemeCSS, on the server. Without it the site keeps the shared look whatever colours are set.
func (m *Module) WithTheme(theme func(primary, accent string) string) *Module {
	m.theme = theme
	return m
}

// WithSprite attaches the inline sprite of the icons the site's components draw (siteassets.Sprite, on the server).
// The site page is rendered on the server, which does not know the app's hashed sprite file, so the page carries the
// few symbols it uses. Without it the icons of the info bar, the contact column and the menu do not show.
func (m *Module) WithSprite(markup string) *Module {
	m.sprite = markup
	return m
}

// themeCSS is the stylesheet of snap's brand colours, empty when there is no theme or no colour.
func (m *Module) themeCSS(snap Snapshot) string {
	if m.theme == nil || (snap.Settings.PrimaryColor == "" && snap.Settings.AccentColor == "") {
		return ""
	}
	return m.theme(snap.Settings.PrimaryColor, snap.Settings.AccentColor)
}

// TintIcon paints an icon made by backend.IconDataURL in color (#RRGGBB): every currentColor of its drawing becomes
// the colour. Shown as an <img>, an SVG does not inherit the page's colour, so the site sets it here; with no colour
// the icon keeps currentColor, which an <img> draws black.
func TintIcon(iconURL, color string) string {
	if color == "" || len(color) != 7 || color[0] != '#' {
		return iconURL
	}
	return replaceAll(iconURL, "currentColor", "%23"+color[1:])
}

// replaceAll is strings.ReplaceAll without the strings package in the browser bundle.
func replaceAll(s, old, repl string) string {
	if old == "" {
		return s
	}
	out := ""
	for {
		i := indexOf(s, old)
		if i < 0 {
			return out + s
		}
		out += s[:i] + repl
		s = s[i+len(old):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// scriptPath is where, under PublicSitePrefix, the live site serves its components' script (WithScript); the
// published static site keeps it next to index.html as staticScriptPath.
const (
	scriptPath       = "/site.js"
	staticScriptPath = "site.js"
)

// WithScript attaches the JavaScript the site's components need on the page — the mobile menu's toggle
// (siteassets.Script, on the server). The page is rendered on the server and carries no app bundle; the script is
// served as a file of the site, never inline, because the page's CSP allows scripts only from 'self'.
//
//	m.WithScript(siteassets.Script())
func (m *Module) WithScript(code string) *Module {
	m.script = code
	return m
}
