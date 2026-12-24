package ui

import (
	"webtyp.com/icons/globe"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
)

// Screens declares the public website screens of an app: the live preview (PreviewID), drawn by the server with
// the app's real data, then site settings and sections. The preview reloads whenever a save of settings, sections or
// photos is confirmed, and each time its screen opens (data of other modules may have changed meanwhile).
func Screens(d view.BrowserDeps) []view.Screen {
	settings, sections, photos := settingsView(d.Caller), sectionsView(d.Caller), photosView(d.Caller)
	live := NewLivePreview()
	settings.OnChange(live.Activate)
	sections.OnChange(live.Activate)
	photos.OnChange(live.Activate)
	preview := view.Screen{
		ID:          PreviewID,
		Label:       PreviewLabel,
		Icon:        globe.Ref.ID(),
		Help:        descPreview,
		Permission:  model.ResourceOf(&publicsite.SettingsModel),
		PrimaryCard: live,
	}
	return append([]view.Screen{preview}, adminScreens(settings, sections)...)
}

// ScreensWithPreview includes the live website preview screen first, followed by Settings and Sections.
// The preview redraws whenever a save of either screen is confirmed: reading only when the screen opens
// raced the save still in flight and showed the old text (PreviewView.Activate ran before the update landed).
func ScreensWithPreview(d view.BrowserDeps, baseSnap func() publicsite.Snapshot) []view.Screen {
	settings, sections, photos := settingsView(d.Caller), sectionsView(d.Caller), photosView(d.Caller)
	pv := NewPreviewView(d.Caller, photos.(view.FileReader), baseSnap)
	settings.OnChange(pv.Activate)
	sections.OnChange(pv.Activate)
	photos.OnChange(pv.Activate)
	preview := view.Screen{
		ID:          PreviewID,
		Label:       PreviewLabel,
		Icon:        globe.Ref.ID(),
		Help:        descPreview,
		Permission:  model.ResourceOf(&publicsite.SettingsModel),
		PrimaryCard: pv,
	}
	return append([]view.Screen{preview}, adminScreens(settings, sections)...)
}

func adminScreens(settings, sections view.Presenter) []view.Screen {
	return []view.Screen{
		{
			ID:         SettingsID,
			Label:      SettingsLabel,
			Icon:       globe.Ref.ID(),
			Permission: model.ResourceOf(&publicsite.SettingsModel),
			Presenter:  settings,
		},
		{
			ID:         SectionsID,
			Label:      SectionsLabel,
			Icon:       globe.Ref.ID(),
			Permission: model.ResourceOf(&publicsite.SectionModel),
			Presenter:  sections,
		},
	}
}

func settingsView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.SettingsList{} })
	return view.New(l, &publicsite.Settings{}, view.WithTitle(lang.Translate(SettingsLabel).String()), view.WithDescription(descSettings))
}

func sectionsView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.SectionList{} })
	return view.New(l, &publicsite.Section{}, view.WithTitle(lang.Translate(SectionsLabel).String()), view.WithDescription(descSections),
		view.WithOptions(publicsite.Section_.Kind, sectionTemplates...))
}

// photosView is the section photos: the preview reads their bytes through it and redraws when one is added or
// deleted on a section's form.
func photosView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.ImageList{} })
	return view.New(l, &publicsite.Image{})
}
