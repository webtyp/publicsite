package backend

import "webtyp.com/css"

// ThemeCSS is the stylesheet of a site's brand colours, for publicsite.Module.WithTheme: the shared theme with
// primary and accent set (#RRGGBB, validated on entry by publicsite.SettingsModel) and the gradient between them.
// It lives on the server because webtyp.com/css is build-time code that never ships to the browser.
//
//	m.WithTheme(backend.ThemeCSS)
func ThemeCSS(primary, accent string) string {
	var overrides []css.Override
	if primary != "" {
		overrides = append(overrides, css.Set(css.ColorPrimary, primary))
	}
	if accent != "" {
		overrides = append(overrides, css.Set(css.ColorAccent, accent))
	}
	if primary != "" && accent != "" {
		overrides = append(overrides, css.SetGradient(css.ColorPrimary, "135deg", css.ColorPrimary, css.ColorAccent))
	}
	if len(overrides) == 0 {
		return ""
	}
	return css.Theme(overrides...).String()
}
