package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/publicsite/ui"
	"webtyp.com/widgetstyle"
)

// RenderCSS hands sitec the stylesheet of the site preview (PreviewView and LivePreview).
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.PreviewView{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FillAndGrow(),
		).
		Part(ui.PartFrame, widgetstyle.FillAndGrow()). // LivePreview: the server's page fills the card
		Stylesheet()
}

