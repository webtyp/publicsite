//go:build wasm

package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/js"
	"webtyp.com/publicsite/seed"
	"webtyp.com/view"
)

// «Last publication» was a box of the settings form, far from the button and dressed as something to write in. It is a
// line under «Publish», and says the new one as soon as the person presses it.
func TestPublishButton_SaysTheLastPublicationUnderIt(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	c := view.NewRecords().Caller(crud.LoopbackActingAs(d.Events, d.Cases[0].ActingAs, d.Modules...))
	stage := d.Screens(view.BrowserDeps{Caller: c})[0].FloatingOver

	const root = "footer-root"
	domtest.Mount(t, root)
	t.Cleanup(func() { domtest.Mount(t, root) })
	if err := dom.Render(root, stage.Footer); err != nil {
		t.Fatal(err)
	}
	find := func(part string) js.Value {
		return js.Global().Get("document").Call("querySelector", "#"+root+" .publicsite-footer__"+part)
	}
	shown := func() bool { return find("last").Call("getAttribute", "data-open").String() == "true" }
	if shown() {
		t.Error("the line shows before any publication is known")
	}
	find("publish").Call("click")
	if text := find("last").Get("textContent").String(); !shown() || !strings.Contains(text, "centrosur.example") {
		t.Errorf("after publishing, shown=%v, the line says %q", shown(), text)
	}
}

// The list of unpublished changes opened and stayed: its button moved away from the pointer, so pressing the same place
// again did nothing, and neither did pressing anywhere else.
func TestUnpublishedChanges_TheListOpensAndCloses(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	c := view.NewRecords().Caller(crud.LoopbackActingAs(d.Events, d.Cases[0].ActingAs, d.Modules...))
	stage := d.Screens(view.BrowserDeps{Caller: c})[0].FloatingOver

	const root = "changes-root"
	domtest.Mount(t, root)
	t.Cleanup(func() { domtest.Mount(t, root) })
	if err := dom.Render(root, stage.Footer); err != nil {
		t.Fatal(err)
	}
	document := js.Global().Get("document")
	find := func(part string) js.Value {
		return document.Call("querySelector", "#"+root+" .publicsite-footer__"+part)
	}
	open := func(part string) bool { return find(part).Call("getAttribute", "data-open").String() == "true" }
	send := func(target js.Value, class, event string, init map[string]any) {
		init["bubbles"] = true
		target.Call("dispatchEvent", js.Global().Get(class).New(event, js.ValueOf(init)))
	}
	button := find("pending-summary")
	list := find("pending-list")
	if after := list.Call("compareDocumentPosition", button).Int() & 4; after == 0 {
		t.Error("the list comes after its button: opening it moves the button away")
	}

	for _, tc := range []struct {
		how   string
		close func()
	}{
		{"pressing its button again", func() { button.Call("click") }},
		{"Esc", func() { send(button, "KeyboardEvent", "keydown", map[string]any{"key": "Escape"}) }},
		{"a press outside", func() { send(document.Get("body"), "PointerEvent", "pointerdown", map[string]any{}) }},
		{"publishing", func() { find("publish").Call("click") }},
	} {
		button.Call("click")
		if !open("pending-list") {
			t.Fatalf("before %s: the list did not open", tc.how)
		}
		send(list, "PointerEvent", "pointerdown", map[string]any{})
		if !open("pending-list") {
			t.Errorf("before %s: a press inside the list closed it", tc.how)
		}
		tc.close()
		if open("pending-list") {
			t.Errorf("%s left the list open", tc.how)
		}
	}
	if open("pending") {
		t.Error("with everything published it still speaks of unpublished changes")
	}
}
