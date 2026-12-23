package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/publicsite/ui"
	"webtyp.com/widgetstyle"
)

// RenderCSS hands sitec the stylesheet for PreviewView.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.PreviewView{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FillAndGrow(),
		).
		Stylesheet()
}
