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
	if len(screens) != 1 || screens[0].ID != ui.SiteID || screens[0].FloatingOver == nil {
		t.Fatalf("expected 1 FloatingOver Website screen, got %d screens", len(screens))
	}
	if err := screens[0].Validate(); err != nil {
		t.Fatalf("screen validation failed: %v", err)
	}
	preview := screens[0].FloatingOver.Stage.(*ui.PreviewView)
	preview.Activate()

	sections := screens[0].Presenter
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

func TestPreview_ShowsPendingBadgeAndList(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	pstore := m.StorePendingChange()
	if err := pstore.Create(&publicsite.PendingChange{
		Id:          pstore.NewID(),
		ModuleName:  "staff_manager",
		EntityName:  "staff_member",
		SectionKind: publicsite.SectionTeam,
		RecordLabel: "Dra. Ana Pérez",
		ChangeKind:  publicsite.ChangeRemoved,
		ChangedBy:   "admin-1",
		ChangedAt:   1,
	}); err != nil {
		t.Fatal(err)
	}

	screens := ui.ScreensWithPreview(view.BrowserDeps{Caller: view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", m))}, seed.DemoSnapshot)
	preview := screens[0].FloatingOver.Stage.(*ui.PreviewView)
	badge := preview.Badge()
	if badge == nil || !badge.Visible.Get() || badge.Count.Get() != "1" {
		t.Fatalf("expected red pending badge with count 1, got badge=%+v", badge)
	}
	preview.Activate()
	rendered := screens[0].FloatingOver.Footer.String()
	if !strings.Contains(rendered, "Dra. Ana Pérez") {
		t.Fatalf("expected pending change label at the foot of the drawer, got %q", rendered)
	}
}
