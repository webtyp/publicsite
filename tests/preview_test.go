package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/publicsite/ui"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

// Editing a section and opening the preview right away showed the old text: the preview read
// only when it opened, while the save was still on its way. It must redraw once the save is confirmed.
func TestPreview_RedrawsWhenASectionSaveIsConfirmed(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	screens := ui.ScreensWithPreview(view.BrowserDeps{Caller: view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", m))}, seed.DemoSnapshot)
	preview := screens[0].PrimaryCard.(*ui.PreviewView)
	preview.Activate()

	var sections view.Presenter
	for _, s := range screens {
		if s.ID == ui.SectionsID {
			sections = s.Presenter
		}
	}
	var reloadErr error
	sections.Reload(func(err error) { reloadErr = err })
	if reloadErr != nil || len(sections.Items()) == 0 {
		t.Fatalf("sections did not load: %v", reloadErr)
	}
	id := ""
	for _, it := range sections.Items() {
		if it.Badge == publicsite.SectionAbout {
			id = it.ID
		}
	}
	if id == "" {
		t.Fatal("the demo has no about section")
	}

	const edited = "Más de 30 años acompañando a las familias."
	var saveErr error
	sections.(view.Updater).Update([]string{id}, &publicsite.Section{Id: id, Kind: publicsite.SectionAbout, Title: "Nuestra historia y compromiso", Subtitle: edited, IsVisible: true}, []string{publicsite.Section_.Subtitle}, func(err error) { saveErr = err })
	if saveErr != nil {
		t.Fatalf("update failed: %v", saveErr)
	}
	if !strings.Contains(preview.String(), edited) {
		t.Fatalf("the preview still shows the old text after the save was confirmed")
	}
}
