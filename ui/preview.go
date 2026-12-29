package ui

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/fetch"
	"webtyp.com/html"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/layout/landing"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NamePreview is the widget identity of the live public website preview panel.
const NamePreview = widget.Name("publicsite-preview")

// PreviewView renders the live public website directly in DOM inside the admin panel, in the site's own colours
// and as its visitors see it: only the section open in the editor is marked, reloading settings, sections, photos and (when no baseSnap is injected) the
// server's /site/snapshot.json.
type PreviewView struct {
	dom.Element
	caller        router.Caller
	photos        view.FileReader // reads the bytes of each section photo
	baseSnap      func() publicsite.Snapshot
	templates     []publicsite.SectionTemplate
	pending       *pendingTracker
	openDrawer    *dom.SignalBool
	selectSection func(id string)
	note          *sectionNote
	search        *SearchPanel
	footer        *drawerFooter
	chosen        *dom.SignalString // id of the section open in the editor
	primary       *dom.SignalString // the site's brand colours, set on the preview's own box
	accent        *dom.SignalString
	bands         []sectionBand // the sections on screen, to scroll to the chosen one
	lastSnap      *publicsite.Snapshot
	nodes         *dom.SignalNodes
	shown         []photoURL // blob: URLs of the photos already read, reused across redraws
}

// sectionBand is one section of the site as the preview drew it.
type sectionBand struct {
	id   string
	band *landing.Section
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
	p := &PreviewView{caller: caller, photos: photos, baseSnap: baseSnap, nodes: dom.NewNodes(),
		chosen: dom.NewString(""), primary: dom.NewString(""), accent: dom.NewString("")}
	p.Element = *html.Div().Set(NamePreview.Root().AsAttr()).
		BindStyleProp("--color-primary", p.primary).
		BindStyleProp("--color-accent", p.accent).
		Child(html.Div().BindChildren(p.nodes))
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
}

func (p *PreviewView) attachNote(n *sectionNote) {
	p.note = n
}

func (p *PreviewView) attachSearch(s *SearchPanel) {
	p.search = s
	if p.lastSnap != nil {
		s.show(*p.lastSnap)
	}
}

func (p *PreviewView) attachFooter(f *drawerFooter) {
	p.footer = f
}

// showChosen follows a section picked in the list: the site scrolls to it and frames it. A section pressed
// on the site is already on screen and already chosen, so the site does not move.
func (p *PreviewView) showChosen(id string) {
	if p.chosen.Get() == id {
		return
	}
	p.markChosen(id)
	p.reveal(id)
}

// reveal scrolls the site to a section.
func (p *PreviewView) reveal(id string) {
	for _, b := range p.bands {
		if b.id == id {
			b.band.Reveal()
		}
	}
}

// markChosen frames in the preview the section open in the editor; "" = none.
func (p *PreviewView) markChosen(id string) {
	p.chosen.Set(id)
	if id == "" && p.note != nil {
		p.note.askForSection()
	}
	if p.lastSnap == nil || p.note == nil {
		return
	}
	for _, sec := range p.lastSnap.Sections {
		if sec.Id == id {
			p.note.explain(sec.Kind)
		}
	}
}

// Activate fetches the current public snapshot, settings, sections and their photos, and re-renders the site.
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
							if sec != nil {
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

// editSection opens a section pressed on the site. With the drawer closed the site is only looked at.
func (p *PreviewView) editSection(sec publicsite.Section) {
	if !p.editing() {
		return
	}
	p.markChosen(sec.Id)
	if p.selectSection != nil && sec.Id != "" {
		p.selectSection(sec.Id)
	}
}

// editing says whether the drawer is open.
func (p *PreviewView) editing() bool { return p.openDrawer != nil && p.openDrawer.Get() }

func (p *PreviewView) editor() publicsite.SectionEditor {
	return publicsite.SectionEditor{
		Label: func(sec publicsite.Section) string {
			return lang.Translate(textEdit).String() + ": " + sec.Title
		},
		Chosen: func(sec publicsite.Section) bool {
			open, chosen := p.editing(), p.chosen.Get() // both read, or a change of one is missed
			return open && sec.Id != "" && chosen == sec.Id
		},
		Open: p.editSection,
		Drawn: func(sec publicsite.Section, band *landing.Section) {
			p.bands = append(p.bands, sectionBand{id: sec.Id, band: band})
		},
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
	moved := p.lastSnap != nil && sectionPlace(p.lastSnap, p.chosen.Get()) != sectionPlace(&copySnap, p.chosen.Get())
	p.lastSnap = &copySnap
	if p.search != nil {
		p.search.show(copySnap)
	}
	if p.footer != nil {
		p.footer.last.Set(snap.Settings.LastPublication)
	}
	p.primary.Set(snap.Settings.PrimaryColor)
	p.accent.Set(snap.Settings.AccentColor)
	p.bands = p.bands[:0]
	p.nodes.Set([]*dom.Element{publicsite.RenderLandingForEditing(copySnap, p.editor()).Render()})
	if moved { // «Move up»/«Move down»: the site follows the section to its new place
		p.reveal(p.chosen.Get())
	}
}

// sectionPlace is where the section id is drawn in snap, from 1; 0 = it is not drawn.
func sectionPlace(snap *publicsite.Snapshot, id string) int {
	for i := range snap.Sections {
		if snap.Sections[i].Id == id {
			return i + 1
		}
	}
	return 0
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
