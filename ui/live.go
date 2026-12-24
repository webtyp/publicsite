package ui

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/publicsite"
	"webtyp.com/widget"
)

// PartFrame is the frame that holds the public website inside the panel. LivePreview shares NamePreview with
// PreviewView: both are the site preview, one drawn by the server, the other in the browser (standalone demo).
const PartFrame = widget.Part("frame")

// textLiveFrame names the frame for assistive technology.
const textLiveFrame lang.Text = "Public website"

// LivePreview shows, inside the panel, the very page the server serves at publicsite.PublicSitePrefix: the
// settings, sections and photos of publicsite and the live data of the app's other modules (its Source), drawn by
// the server. Activate reloads it, so a saved change shows on the next redraw.
type LivePreview struct {
	dom.Element
	nodes  *dom.SignalNodes
	reload int
}

// WidgetName identifies LivePreview for widgetstyle.
func (p *LivePreview) WidgetName() widget.Name { return NamePreview }

// WidgetKind classifies LivePreview as a region container.
func (p *LivePreview) WidgetKind() widget.Kind { return widget.Region }

// NewLivePreview creates the live preview; it loads the page on its first Activate.
func NewLivePreview() *LivePreview {
	nodes := dom.NewNodes()
	p := &LivePreview{nodes: nodes}
	p.Element = *html.Div().Class(string(NamePreview.Root())).BindChildren(nodes)
	return p
}

// Activate (re)loads the public website: each load asks the server again, never a cached copy.
func (p *LivePreview) Activate() {
	p.reload++
	src := publicsite.PublicSitePrefix + "/?" + previewParam + "=" + fmt.Sprint(p.reload)
	p.nodes.Set([]*dom.Element{
		dom.NewElement("iframe").
			Class(string(NamePreview.Class(PartFrame))).
			Attr("title", lang.Translate(textLiveFrame).String()).
			Attr("src", src),
	})
}

// previewParam only makes each reload a new address; the server ignores it.
const previewParam = "preview"
