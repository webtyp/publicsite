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

// A section is a draft until someone ticks «Ready to publish»: the list says so and the published site does not have it.
func TestDraft_TheListSaysItAndTheSiteLeavesItOut(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	const draft = "Campaña de invierno"
	snap, err := m.BuildSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if site := publicsite.RenderLanding(snap).String(); strings.Contains(site, draft) {
		t.Error("the published site carries a draft")
	}

	screen := ui.ScreensWithPreview(view.BrowserDeps{Caller: view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", m))}, seed.DemoSnapshot)[0]
	screen.Presenter.Reload(nil)
	seen := false
	for _, it := range screen.Presenter.Items() {
		seen = seen || it.Label == draft
		if marked := it.Description != ""; marked != (it.Label == draft) {
			t.Errorf("%q: mark %q", it.Label, it.Description)
		}
	}
	if !seen {
		t.Error("the editor's list must have the draft")
	}

	// A site menu entry to a section its visitors cannot see would lead nowhere.
	screen.FloatingOver.Stage.(*ui.PreviewView).Activate()
	if page := screen.FloatingOver.Stage.String(); strings.Contains(page, "href='#"+publicsite.SectionCustom) {
		t.Error("the menu of the preview offers a draft")
	}
}
