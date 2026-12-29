//go:build wasm

package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/js"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/publicsite/ui"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

const searchRoot = "search-root"

// openSearchPanel draws the «Search engines» tab of the demo site.
func openSearchPanel(t *testing.T) (*publicsite.Module, *ui.SearchPanel) {
	t.Helper()
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	screens := ui.ScreensWithPreview(view.BrowserDeps{Caller: view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", m))}, seed.DemoSnapshot)
	stage := screens[0].FloatingOver
	settings := companion(t, stage, ui.SettingsLabel)
	search := stage.Companions[len(stage.Companions)-1].Card.(*ui.SearchPanel)
	settings.Reload(nil)
	stage.Stage.(*ui.PreviewView).Activate()

	domtest.Mount(t, searchRoot)
	t.Cleanup(func() { domtest.Mount(t, searchRoot) })
	if err := dom.Render(searchRoot, search); err != nil {
		t.Fatal(err)
	}
	return m, search
}

func inPanel(sel string) js.Value {
	return js.Global().Get("document").Call("querySelector", "#"+searchRoot+" "+sel)
}

func textOf(part string) string {
	return inPanel(".publicsite-search__" + part).Get("textContent").String()
}

// typeIn types text in a box, and leaves it when leave is true.
func typeIn(box js.Value, text string, leave bool) {
	box.Set("value", text)
	event := js.Global().Get("Event")
	box.Call("dispatchEvent", event.New("input", map[string]any{"bubbles": true}))
	if leave {
		box.Call("dispatchEvent", event.New("blur"))
	}
}

// The person sees the result change while typing, and it is saved when they leave the box, not on every letter.
func TestSearchPanel_ShowsTheResultWhileTypingAndSavesOnLeaving(t *testing.T) {
	m, _ := openSearchPanel(t)
	if got := textOf("result-link"); got != "Centro Médico del Sur (Los Aromos) en Puerto Claro" {
		t.Fatalf("title in the search = %q", got)
	}
	const typed = "Medicina para toda la familia."
	typeIn(inPanel("textarea"), typed, false)
	if got := textOf("result-text"); got != typed {
		t.Errorf("the result still says %q", got)
	}
	if got := storedSettings(t, m).MetaDescription; got == typed {
		t.Error("saved before the person finished")
	}
	typeIn(inPanel("textarea"), typed, true)
	if got := storedSettings(t, m).MetaDescription; got != typed {
		t.Errorf("saved description = %q", got)
	}
}

func TestSearchPanel_AddsAndRemovesTheNamesPeopleUse(t *testing.T) {
	m, _ := openSearchPanel(t)
	typeIn(inPanel(".publicsite-search__names input"), "  El Centro ", true)
	if got := storedSettings(t, m).OtherNames(); len(got) != 3 || got[2] != "El Centro" {
		t.Fatalf("names = %q", got)
	}
	if inPanel(".publicsite-search__names input").Get("value").String() != "" {
		t.Error("the box must be empty for the next name")
	}
	inPanel(".publicsite-search__name-remove").Call("click")
	if got := storedSettings(t, m).OtherNames(); len(got) != 2 || got[0] != "Clínica Aromos" {
		t.Fatalf("names after removing the first = %q", got)
	}
	if got := textOf("result-link"); got != "Centro Médico del Sur (Clínica Aromos) en Puerto Claro" {
		t.Errorf("the title must use the first name left: %q", got)
	}
}

// Google gives a whole <meta> tag to copy: people paste it as it is.
func TestSearchPanel_TakesTheCodeOutOfWhatGoogleGives(t *testing.T) {
	m, _ := openSearchPanel(t)
	boxes := js.Global().Get("document").Call("querySelectorAll", "#"+searchRoot+" .publicsite-search__guide input")
	google, maps := boxes.Index(0), boxes.Index(1)

	typeIn(google, `<meta name="google-site-verification" content="abc_DEF-123456" />`, true)
	if got := storedSettings(t, m).GoogleVerification; got != "abc_DEF-123456" {
		t.Errorf("code = %q", got)
	}
	typeIn(maps, "javascript:alert(1)", true)
	if got := storedSettings(t, m).MapsUrl; got != "" {
		t.Errorf("an address that is not one was saved: %q", got)
	}
	typeIn(maps, "maps.app.goo.gl/abc", true)
	if got := storedSettings(t, m).MapsUrl; got != "https://maps.app.goo.gl/abc" {
		t.Errorf("map = %q, want it completed with https://", got)
	}
}
