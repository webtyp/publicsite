package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/publicsite/ui"
	"webtyp.com/widgetstyle"
)

// RenderCSS hands sitec the stylesheet of the site preview.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.PreviewView{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FillAndGrow(),
		).
		Part(ui.PartPending,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.PadInline(widgetstyle.Space4),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartPendingSummary,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.Interactive(widgetstyle.Inset),
		).
		Part(ui.PartPendingCount,
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartPendingList,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
		).
		Part(ui.PartPendingItem,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartHint,
			widgetstyle.As(widgetstyle.Notice),
			widgetstyle.PadInline(widgetstyle.Space4),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
