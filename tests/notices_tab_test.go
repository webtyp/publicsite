package tests

import (
	"strings"
	"testing"
	"time"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/publicsite/ui"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

func pendingRows(t *testing.T, c router.Caller) publicsite.PendingChangeList {
	t.Helper()
	var list publicsite.PendingChangeList
	c.Call(op("public_site_pending_change", model.Read), &crud.ReadArgs{Limit: 100}, &list, func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	})
	return list
}

// Approving lets out the fact that waited and nothing else: the texts of the page still wait for Publish.
func TestDemo_ApprovingLetsOutOnlyThatChange(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	c := view.NewRecords().Caller(crud.LoopbackActingAs(d.Events, d.Cases[0].ActingAs, d.Modules...))
	before := pendingRows(t, c)
	id := ""
	for _, row := range before {
		if row.OnSave && row.ApprovedAt == 0 {
			id = row.Id
		}
	}
	if id == "" {
		t.Fatal("the demo has no change waiting for approval")
	}
	c.Call(op("public_site_pending_change", model.Update), &crud.UpdateArgs{
		IDs: []string{id}, Fields: []string{publicsite.PendingChange_.ApprovedAt}, Record: &publicsite.PendingChange{ApprovedAt: 1},
	}, nil, func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	})
	deadline := time.Now().Add(5 * time.Second)
	for pendingCount(t, c) != len(before)-1 {
		if time.Now().After(deadline) {
			t.Fatalf("unpublished changes = %d, want %d", pendingCount(t, c), len(before)-1)
		}
		time.Sleep(5 * time.Millisecond)
	}
	for _, row := range pendingRows(t, c) {
		if row.Id == id {
			t.Error("the approved change still waits")
		}
	}
}

// The list of notices says when visitors see each one, so nobody opens the site to find out.
func TestNotices_TheListSaysWhenVisitorsSeeEachOne(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	c := view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", m))
	for _, n := range []publicsite.Notice{
		{Title: "Coming", ShowFrom: day(5), ShowUntil: day(9)},
		{Title: "Gone", ShowFrom: day(-9), ShowUntil: day(-5)},
	} {
		c.Call(op("public_site_notice", model.Create), &crud.CreateArgs{Records: []model.Model{&n}}, nil, func(e error) {
			if e != nil {
				t.Fatal(e)
			}
		})
	}
	notices := companion(t, ui.ScreensWithPreview(view.BrowserDeps{Caller: c}, seed.DemoSnapshot)[0].FloatingOver, ui.NoticesLabel)
	notices.Reload(nil)
	want := map[string]string{"Coming": "Shown from day", "Gone": "No longer shown", "Vacunación sin hora previa": "Shown now"}
	for _, it := range notices.Items() {
		if says, ok := want[it.Label]; ok && strings.Contains(it.Description, says) {
			delete(want, it.Label)
		} else {
			t.Errorf("%s: the list says %q", it.Label, it.Description)
		}
	}
	if len(want) > 0 {
		t.Errorf("not in the list as expected: %v", want)
	}
}
