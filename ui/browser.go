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
	"webtyp.com/time"
	"webtyp.com/view"
)

// publishButton publishes the site now, from this copy of the app: it writes publish_requested_at and the server's
// Update rule publishes, clears pending changes and saves where the site went in last_publication.
var publishButton = view.ChosenButton{
	Operation:    router.Operation{Module: publicsite.ModelName, Entity: publicsite.SettingsModel.Name, Action: model.Update},
	Label:        textPublish,
	WhileRunning: textPublishing,
	WhenDone:     textPublished,
	Args: func(chosen model.Model) model.Encodable {
		return &crud.UpdateArgs{
			IDs:    []string{chosen.(*publicsite.Settings).Id},
			Fields: []string{publicsite.Settings_.PublishRequestedAt},
			Record: &publicsite.Settings{PublishRequestedAt: time.NowNano()},
		}
	},
}

// Screens declares the single «Website» screen of an app: full-screen live DOM preview (reading public module data
// from /site/snapshot.json and settings/sections/photos through RPC) with a floating collapsible editor drawer on the
// right for sections, site settings and publishing.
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
	pv.attachDrawer(drawerOpen)
	pv.attachTemplates(templates)
	pending := wirePending(d, settings, sections, photos)
	pv.attachPending(pending)
	settings.OnChange(pv.Activate)
	sections.OnChange(pv.Activate)
	photos.OnChange(pv.Activate)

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
				Open:      drawerOpen,
				Companion: &view.FloatingCompanion{
					Label:     SettingsLabel,
					Presenter: settings,
				},
				OnReady: pv.SetSelectSection,
			},
		},
	}
}

func wirePending(d view.BrowserDeps, settings, sections, photos view.Presenter) *pendingTracker {
	tracker := newPendingTracker(d.Caller)
	settings.OnChange(tracker.Refresh)
	sections.OnChange(tracker.Refresh)
	photos.OnChange(tracker.Refresh)
	if d.Notices != nil {
		d.Notices.Subscribe(crud.EntityChangedTopic(publicsite.PendingChangeModel.Name), func(events.Event) {
			tracker.Refresh()
		})
	}
	tracker.Refresh()
	return tracker
}

func settingsView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.SettingsList{} })
	return view.New(l, &publicsite.Settings{}, view.WithTitle(lang.Translate(SettingsLabel).String()), view.WithDescription(descSettings),
		view.WithButtonForChosen(publishButton))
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
		view.WithOptions(publicsite.Section_.Kind, opts...))
}

// photosView is the section photos: the preview reads their bytes through it and redraws when one is added or
// deleted on a section's form.
func photosView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.ImageList{} })
	return view.New(l, &publicsite.Image{})
}
