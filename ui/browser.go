package ui

import (
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/icons/globe"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
)

// Screens declares the single «Website» screen of an app: full-screen live DOM preview (reading public module data
// from /site/snapshot.json and settings/sections/photos through RPC) with a floating collapsible editor drawer on the
// right for sections, site settings, search engines and publishing.
func Screens(d view.BrowserDeps) []view.Screen {
	return ScreensWithPreview(d, nil)
}

// ScreensWithTemplates returns a Screens factory that also registers open SectionTemplates from other modules in
// «Section type» and the live preview.
func ScreensWithTemplates(templates ...publicsite.SectionTemplate) func(view.BrowserDeps) []view.Screen {
	return func(d view.BrowserDeps) []view.Screen {
		return ScreensWithPreview(d, nil, templates...)
	}
}

// ScreensWithPreview builds the same single «Website» screen using baseSnap for standalone demos (when nil, PreviewView
// loads /site/snapshot.json from the running server).
func ScreensWithPreview(d view.BrowserDeps, baseSnap func() publicsite.Snapshot, templates ...publicsite.SectionTemplate) []view.Screen {
	settings, sections, photos := settingsView(d.Caller), sectionsView(d.Caller, templates...), photosView(d.Caller)
	drawerOpen := dom.NewBool(false)
	pv := NewPreviewView(d.Caller, photos.(view.FileReader), baseSnap)
	noticePhotos := noticePhotosView(d.Caller)
	pv.noticePhotos = noticePhotos.(view.FileReader)
	pending := newPendingTracker(d.Caller)
	notices := noticesView(d.Caller, pv.today, pending.waits)
	closed := newClosedDays(pv.showNotice, pending.waits)
	pv.closed = closed
	pv.attachDrawer(drawerOpen)
	pv.attachTemplates(templates)
	wirePending(d, pending, pv, closed, notices, settings, sections, photos, noticePhotos)
	pv.attachPending(pending)
	footer := newDrawerFooter(d, pending, pv.Activate)
	pv.attachFooter(footer)
	note := newSectionNote()
	pv.attachNote(note)
	search := NewSearchPanel(settings)
	pv.attachSearch(search)
	for _, p := range []view.Presenter{settings, sections, photos, notices, noticePhotos} {
		p.OnChange(pv.Activate)
	}

	return []view.Screen{
		{
			ID:         SiteID,
			Label:      SiteLabel,
			Icon:       globe.Ref.ID(),
			Permission: model.ResourceOf(&publicsite.SettingsModel),
			Presenter:  sections,
			FloatingOver: &view.FloatingStage{
				Stage:     pv,
				TabLabel:  textEdit,
				MainLabel: SectionsLabel,
				MainAdd:   textAddSection,
				MainNote:  note,
				Open:      drawerOpen,
				Companions: []view.FloatingCompanion{
					{Label: NoticesLabel, Presenter: notices, Add: textAddNotice, Note: closed, OnChosen: pv.showNotice},
					{Label: SettingsLabel, Presenter: settings},
					{Label: SearchLabel, Card: search},
				},
				OnReady:  pv.SetSelectSection,
				OnChosen: pv.showChosen,
				Footer:   footer,
			},
		},
	}
}

// wirePending reads the unpublished changes again whenever one may have come or gone: a record of the editor's own
// changed, or the server says so.
func wirePending(d view.BrowserDeps, tracker *pendingTracker, pv *PreviewView, closed *closedDays, notices view.Presenter, own ...view.Presenter) {
	waiting := ""
	tracker.onLoad = append(tracker.onLoad, func(publicsite.PendingChangeList) {
		closed.draw()
		now := ""
		for _, it := range notices.Items() {
			if tracker.waits(it.ID) {
				now += it.ID + " "
			}
		}
		if now != waiting { // the list says which notices wait for approval
			waiting = now
			notices.Reload(nil)
		}
	})
	for _, p := range append(own, notices) {
		p.OnChange(tracker.Refresh)
	}
	if d.Notices != nil {
		d.Notices.Subscribe(crud.EntityChangedTopic(publicsite.PendingChangeModel.Name), func(events.Event) {
			tracker.Refresh()
			pv.reload() // a fact another screen saved: the closed days and «Last publication» changed
		})
	}
	tracker.Refresh()
}

func settingsView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.SettingsList{} })
	return view.New(l, &publicsite.Settings{}, view.WithTitle(lang.Translate(SettingsLabel).String()), view.WithDescription(descSettings))
}

func sectionsView(caller router.Caller, templates ...publicsite.SectionTemplate) view.Presenter {
	opts := append([]fmt.KeyValue(nil), sectionTemplates...)
	for _, t := range templates {
		if t != nil && t.SectionKind() != "" {
			opts = append(opts, fmt.KeyValue{Key: t.SectionKind(), Value: string(t.SectionLabel())})
		}
	}
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.SectionList{} })
	return view.New(l, &publicsite.Section{}, view.WithTitle(lang.Translate(SiteLabel).String()), view.WithDescription(descSite),
		view.WithOptions(publicsite.Section_.Kind, opts...), view.WithManualOrder(publicsite.Section_.Position),
		view.WithItem(sectionItem))
}

// sectionItem is a section in the list: its title, and «Draft» until it is ready to publish.
func sectionItem(rec view.Record) model.Item {
	it := rec.Item()
	it.Description = ""
	if sec, ok := rec.(*publicsite.Section); ok && !sec.IsVisible {
		it.Description = lang.Translate(textDraft).String()
	}
	return it
}

// photosView is the section photos: the preview reads their bytes through it and redraws when one is added or
// deleted on a section's form.
func photosView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.ImageList{} })
	return view.New(l, &publicsite.Image{})
}
