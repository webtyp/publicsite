package ui

import (
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NamePreview is the widget identity of the live public website preview panel.
const NamePreview = widget.Name("publicsite-preview")

// PreviewView renders the live public website inside the admin panel, reloading settings and
// sections from the module whenever the screen is activated.
type PreviewView struct {
	dom.Element
	caller   router.Caller
	photos   view.FileReader // reads the bytes of each section photo
	baseSnap func() publicsite.Snapshot
	nodes    *dom.SignalNodes
	shown    []photoURL // blob: URLs of the photos already read, reused across redraws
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
// base snapshot provider.
func NewPreviewView(caller router.Caller, photos view.FileReader, baseSnap func() publicsite.Snapshot) *PreviewView {
	nodes := dom.NewNodes()
	p := &PreviewView{caller: caller, photos: photos, baseSnap: baseSnap, nodes: nodes}
	p.Element = *html.Div().Class(string(NamePreview.Root())).BindChildren(nodes)
	if baseSnap != nil {
		p.renderSnapshot(baseSnap())
	}
	return p
}

// Activate fetches the current settings, visible sections and their photos, and re-renders the public website.
func (p *PreviewView) Activate() {
	var snap publicsite.Snapshot
	if p.baseSnap != nil {
		snap = p.baseSnap()
	}

	var settingsList publicsite.SettingsList
	p.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: "public_site_settings", Action: model.Read},
		&crud.ReadArgs{Limit: 1},
		&settingsList,
		func(err error) {
			if err == nil && len(settingsList) > 0 {
				snap.Settings = *settingsList[0]
			}
			var sectionList publicsite.SectionList
			p.caller.Call(
				router.Operation{Module: publicsite.ModelName, Entity: "public_site_section", Action: model.Read},
				&crud.ReadArgs{Limit: 50},
				&sectionList,
				func(err error) {
					if err == nil {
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

func (p *PreviewView) renderSnapshot(snap publicsite.Snapshot) {
	page := publicsite.RenderLanding(snap)
	p.nodes.Set([]*dom.Element{page.Render()})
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
