package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

type fakeStaff struct {
	Id, Name, Specialty, Secret string
	IsActive                    bool
}

var fakeStaffDef = model.Definition{
	Name:       "staff_member",
	PublicKind: model.PublicPerson,
	Allow:      model.Create | model.Read,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), PublicRole: model.PublicTitle},
		{Name: "specialty", Type: model.Text(), PublicRole: model.PublicSummary},
		{Name: "secret", Type: model.Text()},
		{Name: "is_active", Type: model.Bool(), PublicRole: model.PublicShownWhenTrue},
	},
}

func (f *fakeStaff) ModelName() string     { return fakeStaffDef.Name }
func (f *fakeStaff) Schema() []model.Field { return fakeStaffDef.Fields }
func (f *fakeStaff) Pointers() []any {
	return []any{&f.Id, &f.Name, &f.Specialty, &f.Secret, &f.IsActive}
}
func (f *fakeStaff) IsNil() bool                    { return f == nil }
func (f *fakeStaff) EncodeFields(model.FieldWriter) {}
func (f *fakeStaff) DecodeFields(model.FieldReader) {}
func (f *fakeStaff) Validate(byte) error            { return nil }
func (*fakeStaff) Allow() model.Action              { return fakeStaffDef.Allow }

type fakeStaffList []*fakeStaff

func (l *fakeStaffList) Len() int               { return len(*l) }
func (l *fakeStaffList) At(i int) model.Fielder { return (*l)[i] }
func (l *fakeStaffList) Append() model.Fielder {
	v := &fakeStaff{}
	*l = append(*l, v)
	return v
}
func (l *fakeStaffList) IsNil() bool                    { return l == nil }
func (l *fakeStaffList) EncodeFields(model.FieldWriter) {}
func (l *fakeStaffList) DecodeFields(model.FieldReader) {}
func (*fakeStaffList) Allow() model.Action              { return fakeStaffDef.Allow }

type fakeModule struct {
	store crud.Store
}

func (m *fakeModule) ModelName() string { return "staff_manager" }
func (m *fakeModule) Definition() model.ModuleDefinition {
	return model.ModuleDefinition{Name: "staff_manager", Entities: []model.Definition{fakeStaffDef}}
}
func (m *fakeModule) MountOperations(reg crud.Registry) {
	reg.AddStoredEntity(crud.StoredEntity{
		Model:   &fakeStaff{},
		NewList: func() model.ModelSlice { return &fakeStaffList{} },
		Store:   m.store,
	})
}

func TestModulesSource_ProjectsDeclaredPublicFieldsAndRespectsShownWhenTrue(t *testing.T) {
	conn := mem.New()
	db := orm.New(conn)
	store := orm.GlobalStore(db, &counterIDs{})
	rows := []*fakeStaff{
		{Id: "s1", Name: "Dra. Ana Pérez", Specialty: "Pediatría", Secret: "12345678-9", IsActive: true},
		{Id: "s2", Name: "Dr. Inactivo", Specialty: "Medicina", Secret: "999", IsActive: false},
		{Id: "s3", Name: "Recepción", Specialty: "", Secret: "888", IsActive: true},
	}
	for _, r := range rows {
		if err := store.Create(r); err != nil {
			t.Fatal(err)
		}
	}

	src := publicsite.ModulesSource{
		Modules: func() []crud.Module { return []crud.Module{&fakeModule{store: store}} },
		LogoURL: "/icon-512.png",
	}
	snap, err := src.LoadPublicSnapshot()
	if err != nil {
		t.Fatalf("LoadPublicSnapshot: %v", err)
	}
	if len(snap.Team) != 1 {
		t.Fatalf("Team = %+v, want exactly 1 active practitioner with specialty", snap.Team)
	}
	if snap.Team[0].Name != "Dra. Ana Pérez" || snap.Team[0].Specialty != "Pediatría" {
		t.Fatalf("unexpected team member: %+v", snap.Team[0])
	}
	if snap.Brand.LogoURL != "/icon-512.png" {
		t.Fatalf("LogoURL = %q, want /icon-512.png", snap.Brand.LogoURL)
	}
}
