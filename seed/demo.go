package seed

import (
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/migrate"
	"webtyp.com/publicsite/ui"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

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
	if err := Load(mod); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      string(ui.SettingsLabel),
		Timezone:   "America/Santiago",
		Cases:      []view.DemoCase{{ActingAs: demoUser}},
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: publicsite.ModelName, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.ScreensWithPreview(d, DemoSnapshot)
		},
	}, nil
}
