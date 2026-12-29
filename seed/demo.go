package seed

import (
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/migrate"
	"webtyp.com/publicsite/ui"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

type demoPublisher struct{}

func (demoPublisher) Publish(_ []publicsite.Artifact, _ string) (publicsite.Publication, error) {
	return publicsite.Publication{Destination: "https://centrosur.example", PublishedFrom: "demo"}, nil
}

// Demo creates a runnable standalone demo of webtyp/publicsite over an in-memory database.
func Demo() (view.Demo, error) {
	db := orm.New(mem.New())
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := publicsite.New(db, ids, DemoTenant)
	if err != nil {
		return view.Demo{}, err
	}
	mod.WithPublisher(demoPublisher{}, nil)
	if err := Load(mod); err != nil {
		return view.Demo{}, err
	}
	now := time.NowNano()
	store := mod.StorePendingChange()
	for _, ch := range []*publicsite.PendingChange{
		{
			Id:          store.NewID(),
			ModuleName:  "staff_manager",
			EntityName:  "staff_member",
			SectionKind: publicsite.SectionTeam,
			RecordId:    "demo-staff-1",
			RecordLabel: "Dra. Carolina Fuentes",
			ChangeKind:  publicsite.ChangeUpdated,
			ChangedBy:   demoUser,
			ChangedAt:   now,
		},
		{
			Id:          store.NewID(),
			ModuleName:  "service_catalog",
			EntityName:  "specialty",
			SectionKind: publicsite.SectionServices,
			RecordId:    "demo-spec-1",
			RecordLabel: "Cardiología y Diagnóstico",
			ChangeKind:  publicsite.ChangeAdded,
			ChangedBy:   demoUser,
			ChangedAt:   now,
		},
	} {
		if err := store.Create(ch); err != nil {
			return view.Demo{}, err
		}
	}
	return view.Demo{
		Label:      string(ui.SiteLabel),
		Timezone:   "America/Santiago",
		Cases:      []view.DemoCase{{ActingAs: demoUser}},
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: publicsite.ModelName, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.ScreensWithPreview(d, DemoSnapshot)
		},
	}, nil
}
