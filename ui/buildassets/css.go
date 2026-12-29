package buildassets

import (
	"webtyp.com/css"
	"webtyp.com/publicsite/ui"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS hands sitec the stylesheet of the site preview, of the drawer's foot and of its «Search engines» tab. The preview carries the public
// site's own theme (light, with the gradient between its two colours), whatever theme the app is using.
func RenderCSS() *css.Stylesheet {
	preview := widgetstyle.For(&ui.PreviewView{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FillAndGrow(),
			widgetstyle.As(widgetstyle.Page),
		).
		Stylesheet()
	footer := widgetstyle.For(ui.DrawerFooterStyle()).
		Root(
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(ui.PartPending,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(ui.PartPendingSummary,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(ui.PartPendingToggle,
			widgetstyle.FontSize(widgetstyle.TextLg),
		).
		Part(ui.PartPendingCount,
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartPendingList, // many changes scroll inside: they never push «Publish» off the screen
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Capped(widgetstyle.ExtentHalf),
			widgetstyle.Scroll(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(ui.PartPendingItem,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartPendingState,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(ui.PartApprove,
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.Round(widgetstyle.RadiusFull),
		).
		Part(ui.PartPublish,
			widgetstyle.Button(widgetstyle.Accent),
			widgetstyle.Round(widgetstyle.RadiusFull),
		).
		Part(ui.PartLast, // news, not an action: it never competes with the button over it
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.TextCenter(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Stylesheet()
	note := widgetstyle.For(ui.SectionNoteStyle()).
		Root(widgetstyle.Stack(widgetstyle.SpaceNone)).
		Part(ui.PartNoteText,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space2),
		).
		Stylesheet()
	search := widgetstyle.For(&ui.SearchPanel{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartSearchBlock,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartSearchTitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(ui.PartResult,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(ui.PartResultSite,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
		).
		Part(ui.PartResultLogo,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Round(widgetstyle.RadiusFull),
		).
		When(widget.Hidden, ui.PartResultLogo, widgetstyle.Hide()).
		Part(ui.PartResultOrigin,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartResultLink,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.Glyph(widgetstyle.Primary),
		).
		Part(ui.PartResultText,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartNames,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(ui.PartNameList,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
		).
		Part(ui.PartName,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartNameRemove,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.ControlBoxCompact(),
			widgetstyle.Round(widgetstyle.RadiusFull),
		).
		Part(ui.PartNote,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(ui.PartChecks,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.DividerBetween(),
		).
		Part(ui.PartCheck,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space1),
		).
		Part(ui.PartCheckHead,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.ControlBoxCompact(),
			widgetstyle.Interactive(widgetstyle.Bare),
		).
		Part(ui.PartCheckDone,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Glyph(widgetstyle.Success),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		When(widget.Hidden, ui.PartCheckDone, widgetstyle.Hide()).
		Part(ui.PartCheckMissing,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Glyph(widgetstyle.Warning),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		When(widget.Hidden, ui.PartCheckMissing, widgetstyle.Hide()).
		Part(ui.PartCheckText,
			widgetstyle.GiveWay(),
			widgetstyle.TextStart(),
		).
		Part(ui.PartCheckHow,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Primary),
			widgetstyle.KeepSize(),
		).
		When(widget.Hidden, ui.PartCheckHow, widgetstyle.Hide()).
		Part(ui.PartGuide,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Hidden, ui.PartGuide, widgetstyle.Hide()).
		Part(ui.PartGuideAnswer,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(ui.PartGuideLink,
			widgetstyle.Glyph(widgetstyle.Primary),
		).
		Stylesheet()
	closed := widgetstyle.For(ui.ClosedDaysStyle()).
		Root(
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space3),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartClosedTitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(ui.PartClosedNote,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(ui.PartClosedList,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2),
		).
		Part(ui.PartClosedDay,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.TextStart(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartClosedName,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		When(widget.Current, ui.PartClosedDay,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Stylesheet()
	return css.NewStylesheet(
		closed,
		preview,
		css.ThemeWithin(ui.NamePreview.Root(), css.DefaultLight(),
			css.SetGradient(css.ColorPrimary, "135deg", css.ColorPrimary, css.ColorAccent)),
		footer,
		note,
		search,
	)
}
