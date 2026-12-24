package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

// Editing only a section's text was refused with «unsupported section type»: the rule checked the type of the
// partial record, which a partial update leaves empty. The type is checked when it is one of the changed fields.
func TestSectionUpdate_ChecksTheTypeOnlyWhenItChanges(t *testing.T) {
	c := crud.LoopbackActingAs(nil, "u1", newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{}))
	var created publicsite.Section
	var err error
	c.Call(op(publicsite.SectionModel.Name, model.Create), &crud.CreateArgs{Records: []model.Model{
		&publicsite.Section{Kind: publicsite.SectionAbout, Title: "Nuestra historia", Position: 1, IsVisible: true},
	}}, &created, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}

	var out publicsite.Section
	c.Call(op(publicsite.SectionModel.Name, model.Update), &crud.UpdateArgs{IDs: []string{created.Id}, Fields: []string{"body"},
		Record: &publicsite.Section{Body: "Desde 1950 en el barrio."}}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("a text-only update must pass, got %v", err)
	}

	err = nil
	c.Call(op(publicsite.SectionModel.Name, model.Update), &crud.UpdateArgs{IDs: []string{created.Id}, Fields: []string{"kind"},
		Record: &publicsite.Section{Kind: "carousel"}}, &out, func(e error) { err = e })
	if err == nil {
		t.Fatalf("changing the type to one that does not exist must be refused")
	}
}
