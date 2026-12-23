package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

type counterIDs struct{ n int }

func (c *counterIDs) NewID() string {
	c.n++
	return "id-" + fmt.Convert(c.n).String()
}

func newModule(t *testing.T, db *orm.DB, tenant string, ids *counterIDs) *publicsite.Module {
	t.Helper()
	m, err := publicsite.New(db, ids, tenant)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func op(entity string, action model.Action) router.Operation {
	return router.Operation{Module: publicsite.ModelName, Entity: entity, Action: action}
}

func TestSettings_OnlyOnePerTenant(t *testing.T) {
	c := crud.LoopbackActingAs(nil, "u1", newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{}))

	var out publicsite.Settings
	var err error
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{Domain: "example.com", Theme: publicsite.ThemeLanding}},
	}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{Domain: "other.com", Theme: publicsite.ThemeLanding}},
	}, &out, func(e error) { err = e })
	if model.KindOf(err) != model.ErrorConflict || !strings.Contains(err.Error(), string(publicsite.ErrSettingsExists)) {
		t.Fatalf("second create error = %v, want ErrSettingsExists", err)
	}
}

func TestSection_ValidatesKind(t *testing.T) {
	c := crud.LoopbackActingAs(nil, "u1", newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{}))

	var out publicsite.Section
	var err error
	c.Call(op("public_site_section", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Section{Kind: "unknown_kind", Title: "Bad"}},
	}, &out, func(e error) { err = e })
	if err == nil {
		t.Fatal("expected error for unsupported section kind")
	}

	c.Call(op("public_site_section", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Section{Kind: publicsite.SectionServices, Title: "Our services", IsVisible: true}},
	}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("valid section create: %v", err)
	}
}

func TestNew_ValidatesDeps(t *testing.T) {
	db := orm.New(mem.New())
	if _, err := publicsite.New(nil, &counterIDs{}, "t1"); err != publicsite.ErrNoDB {
		t.Fatalf("nil db: %v", err)
	}
	if _, err := publicsite.New(db, nil, "t1"); err != publicsite.ErrNoIDs {
		t.Fatalf("nil ids: %v", err)
	}
	if _, err := publicsite.New(db, &counterIDs{}, ""); err != publicsite.ErrNoTenant {
		t.Fatalf("empty tenant: %v", err)
	}
}
