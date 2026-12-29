package ui

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/fetch"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NamePreview is the widget identity of the live public website preview panel.
const NamePreview = widget.Name("publicsite-preview")

const (
	PartPending        = widget.Part("pending")
	PartPendingSummary = widget.Part("pending-summary")
	PartPendingCount   = widget.Part("pending-count")
	PartPendingList    = widget.Part("pending-list")
	PartPendingItem    = widget.Part("pending-item")
	PartHint           = widget.Part("hint")
)

var (
	clsPending        = NamePreview.Class(PartPending)
	clsPendingSummary = NamePreview.Class(PartPendingSummary)
	clsPendingCount   = NamePreview.Class(PartPendingCount)
	clsPendingList    = NamePreview.Class(PartPendingList)
	clsPendingItem    = NamePreview.Class(PartPendingItem)
	clsHint           = NamePreview.Class(PartHint)
)

// PreviewView renders the live public website directly in DOM inside the admin panel, reloading settings, sections,
// photos, pending changes and (when no baseSnap is injected) the server's /site/snapshot.json.
type PreviewView struct {
	dom.Element
	caller        router.Caller
	photos        view.FileReader // reads the bytes of each section photo
	baseSnap      func() publicsite.Snapshot
	templates     []publicsite.SectionTemplate
	pending       *pendingTracker
	openDrawer    *dom.SignalBool
	selectSection func(id string)
	hintNodes     *dom.SignalNodes
	lastSnap      *publicsite.Snapshot
	nodes         *dom.SignalNodes
	shown         []photoURL // blob: URLs of the photos already read, reused across redraws
}

// photoURL is the in-browser URL of one section photo, kept so a redraw does not read the same bytes again.
type photoURL struct {
	id  string
	url string
}

// WidgetName identifies PreviewView for widgetstyle.
func (p *PreviewView) WidgetName() widget.Name { return NamePreview }

// WidgetKind classifies PreviewView as a region container.
func (p *PreviewView) WidgetKind() widget.Kind { return widget.Region }

// NewPreviewView creates a live preview component backed by caller, the reader of the section photos and an optional
// base snapshot provider (nil fetches /site/snapshot.json from the running server).
func NewPreviewView(caller router.Caller, photos view.FileReader, baseSnap func() publicsite.Snapshot) *PreviewView {
	nodes := dom.NewNodes()
	hintNodes := dom.NewNodes()
	p := &PreviewView{caller: caller, photos: photos, baseSnap: baseSnap, hintNodes: hintNodes, nodes: nodes}
	p.Element = *html.Div().Set(NamePreview.Root().AsAttr()).Child(
		html.Div().BindChildren(hintNodes),
		html.Div().BindChildren(nodes),
	)
	if baseSnap != nil {
		p.renderSnapshot(baseSnap())
	}
	return p
}

// Badge returns the red unpublished-changes bubble shown on the menu entry.
func (p *PreviewView) Badge() *countbadge.CountBadge {
	return p.pending.Badge()
}

// SetSelectSection wires click-to-edit so clicking a section in the preview opens that section in the floating drawer.
func (p *PreviewView) SetSelectSection(fn func(id string)) {
	p.selectSection = fn
}

func (p *PreviewView) attachDrawer(open *dom.SignalBool) {
	p.openDrawer = open
}

func (p *PreviewView) attachTemplates(templates []publicsite.SectionTemplate) {
	p.templates = templates
}

func (p *PreviewView) attachPending(t *pendingTracker) {
	p.pending = t
	if t != nil {
		t.onLoad = func(publicsite.PendingChangeList) {
			if p.lastSnap != nil {
				p.renderSnapshot(*p.lastSnap)
			}
		}
	}
}

// Activate fetches the current public snapshot, settings, visible sections and their photos, and re-renders the site.
func (p *PreviewView) Activate() {
	p.pending.Refresh()
	if p.baseSnap != nil {
		p.loadEditableData(p.baseSnap())
		return
	}
	fetch.Get(publicsite.PublicSitePrefix + "/snapshot.json").Send(func(resp *fetch.Response, err error) {
		var snap publicsite.Snapshot
		if err == nil && resp != nil && len(resp.Body()) > 0 {
			_ = json.Decode(resp.Body(), &snap)
		}
		p.loadEditableData(snap)
	})
}

func (p *PreviewView) loadEditableData(snap publicsite.Snapshot) {
	var settingsList publicsite.SettingsList
	p.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: publicsite.SettingsModel.Name, Action: model.Read},
		&crud.ReadArgs{Limit: 1},
		&settingsList,
		func(err error) {
			if err == nil && len(settingsList) > 0 {
				snap.Settings = *settingsList[0]
				if snap.Settings.PrimaryColor != "" {
					snap.PrimaryColor = snap.Settings.PrimaryColor
				}
				if snap.Settings.AccentColor != "" {
					snap.AccentColor = snap.Settings.AccentColor
				}
			}
			var sectionList publicsite.SectionList
			p.caller.Call(
				router.Operation{Module: publicsite.ModelName, Entity: publicsite.SectionModel.Name, Action: model.Read},
				&crud.ReadArgs{Limit: 50},
				&sectionList,
				func(err error) {
					if err == nil {
						snap.Sections = nil
						for _, sec := range sectionList {
							if sec != nil && sec.IsVisible {
								snap.Sections = append(snap.Sections, *sec)
							}
						}
						publicsite.SortByPosition(snap.Sections)
					}
					p.loadPhotos(snap)
				},
			)
		},
	)
}

func (p *PreviewView) onSectionClick(sec publicsite.Section) {
	if isExternalDataSection(sec.Kind) {
		p.hintNodes.Set([]*dom.Element{html.P().Set(clsHint.AsAttr()).Text(lang.Translate(textManagedExternally).String())})
	} else {
		p.hintNodes.Set(nil)
	}
	if p.selectSection != nil && sec.Id != "" {
		p.selectSection(sec.Id)
	}
	if p.openDrawer != nil {
		p.openDrawer.Set(true)
	}
}

func isExternalDataSection(kind string) bool {
	return kind == publicsite.SectionTeam || kind == publicsite.SectionServices || kind == publicsite.SectionHours
}

func (p *PreviewView) renderSnapshot(snap publicsite.Snapshot) {
	copySnap := snap
	if len(p.templates) > 0 {
		copySnap.Templates = p.templates
	}
	p.lastSnap = &copySnap
	pageEl := publicsite.RenderLandingWithClick(copySnap, p.onSectionClick).Render()
	if snap.PrimaryColor != "" {
		pageEl.StyleProp("--color-primary", snap.PrimaryColor)
	}
	if snap.AccentColor != "" {
		pageEl.StyleProp("--color-accent", snap.AccentColor)
	}
	var els []*dom.Element
	if bar := renderPendingBar(p.pending.Items()); bar != nil {
		els = append(els, bar)
	}
	els = append(els, pageEl)
	p.nodes.Set(els)
}

func renderPendingBar(items publicsite.PendingChangeList) *dom.Element {
	if len(items) == 0 {
		return nil
	}
	summary := html.Summary().Set(clsPendingSummary.AsAttr()).
		Child(html.Span().Set(clsPendingCount.AsAttr()).Text(fmt.Sprint(len(items)))).
		Child(html.Span().Text(lang.Translate(textPendingChanges).String()))

	list := html.Ul().Set(clsPendingList.AsAttr())
	for _, item := range items {
		if item == nil {
			continue
		}
		list.Child(html.Li().Set(clsPendingItem.AsAttr()).Text(pendingItemText(item)))
	}
	return html.Details().Set(clsPending.AsAttr()).Child(summary, list)
}

func pendingItemText(item *publicsite.PendingChange) string {
	var verb lang.Text
	switch item.ChangeKind {
	case publicsite.ChangeAdded:
		verb = textPendingAdded
	case publicsite.ChangeRemoved:
		verb = textPendingRemoved
	default:
		verb = textPendingUpdated
	}
	label := item.RecordLabel
	if label == "" {
		label = item.EntityName
	}
	line := lang.Translate(verb).String() + ": " + label
	if item.ChangedBy != "" {
		line += " (" + item.ChangedBy + ")"
	}
	return line
}

// loadPhotos reads the section photos the preview does not hold yet, then draws snap with all of them.
func (p *PreviewView) loadPhotos(snap publicsite.Snapshot) {
	var rows publicsite.ImageList
	p.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: publicsite.ImageModel.Name, Action: model.Read},
		&crud.ReadArgs{Limit: maxPhotos},
		&rows,
		func(err error) {
			if err != nil {
				p.renderSnapshot(snap)
				return
			}
			p.keepOnly(rows)
			pending := 0
			for _, img := range rows {
				if p.urlOf(img.Id) == "" {
					pending++
				}
			}
			finish := func() {
				snap.Images = snap.Images[:0]
				for _, img := range rows {
					if url := p.urlOf(img.Id); url != "" {
						snap.Images = append(snap.Images, publicsite.SectionImage{SectionID: img.SectionId, URL: url})
					}
				}
				p.renderSnapshot(snap)
			}
			if pending == 0 {
				finish()
				return
			}
			for _, img := range rows {
				if p.urlOf(img.Id) != "" {
					continue
				}
				id := img.Id
				p.photos.ReadFile(id, func(file []byte, mime string, err error) {
					if err == nil {
						p.shown = append(p.shown, photoURL{id: id, url: dom.FileURL(file, mime)})
					}
					pending--
					if pending == 0 {
						finish()
					}
				})
			}
		},
	)
}

// keepOnly frees the URLs of photos that are no longer in rows (deleted since the last redraw).
func (p *PreviewView) keepOnly(rows publicsite.ImageList) {
	kept := p.shown[:0]
	for _, s := range p.shown {
		still := false
		for _, img := range rows {
			if img.Id == s.id {
				still = true
				break
			}
		}
		if still {
			kept = append(kept, s)
		} else {
			dom.ReleaseFileURL(s.url)
		}
	}
	p.shown = kept
}

func (p *PreviewView) urlOf(id string) string {
	for _, s := range p.shown {
		if s.id == id {
			return s.url
		}
	}
	return ""
}

// maxPhotos caps how many section photos the preview reads.
const maxPhotos = 200
