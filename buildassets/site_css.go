// Package buildassets assembles the typed widgetstyle stylesheet of the public website at build time.
package buildassets

import (
	contentcardcss "webtyp.com/components/contentcard/buildassets"
	herobannercss "webtyp.com/components/herobanner/buildassets"
	infobarcss "webtyp.com/components/infobar/buildassets"
	sitenavcss "webtyp.com/components/sitenav/buildassets"
	"webtyp.com/css"
	landingcss "webtyp.com/layout/landing/buildassets"
)

// RenderCSS builds the complete static stylesheet from the typed widgetstyle producers of landing
// and its components, with zero hardcoded CSS.
func RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(
		css.Theme(css.DefaultLight()),
		landingcss.RenderCSS(),
		infobarcss.RenderCSS(),
		sitenavcss.RenderCSS(),
		herobannercss.RenderCSS(),
		contentcardcss.RenderCSS(),
	)
}

// DefaultStylesheet returns the rendered CSS string for static site publishing.
func DefaultStylesheet() string {
	return RenderCSS().String()
}
