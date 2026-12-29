package seed

import (
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/migrate"
	"webtyp.com/publicsite/ui"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

// demoPublisher plays the destination of the site: nothing leaves the page, and everything the editor does around a
// publish (the notice, «Last publication», the cleared list of changes) happens for real.
type demoPublisher struct{}

func (demoPublisher) Publish(_ []publicsite.Artifact, _ string) (publicsite.Publication, error) {
	return publicsite.Publication{Destination: "https://centrosur.example", PublishedFrom: "demo"}, nil
}

// demoNotices plays the server's notices to one person: the demo has only one.
type demoNotices struct{ broker *inprocess.Broker }

func (n demoNotices) Notify(_, topic string) { n.broker.Publish(events.Event{Topic: topic}) }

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
	broker := &inprocess.Broker{}
	mod.WithPublisher(demoPublisher{}, nil).WithNotices(broker, demoNotices{broker})
	if err := Load(mod); err != nil {
		return view.Demo{}, err
	}
	if err := publishOnce(mod); err != nil {
		return view.Demo{}, err
	}
	mod.WatchPublicModules(broker) // after the seed: what the person changes is what counts as unpublished
	// The server's word reaches the page as in the app: an entity that changed, with no data.
	broker.Subscribe(crud.Topic(publicsite.ModelName, publicsite.PendingChangeModel.Name, model.Update), func(events.Event) {
		broker.Publish(events.Event{Topic: crud.EntityChangedTopic(publicsite.PendingChangeModel.Name)})
	})
	now := time.NowNano()
	waiting := demoClosures(time.MachineZone().Date(time.NowUnix()))[1]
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
		{ // saved by somebody who may not publish
			Id:          store.NewID(),
			ModuleName:  "business_calendar",
			EntityName:  "closure",
			SectionKind: publicsite.SectionHours,
			RecordId:    waiting.ID,
			RecordLabel: model.JoinItem(publicsite.ShortDay(waiting.Date), waiting.Name),
			ChangeKind:  publicsite.ChangeAdded,
			ChangedBy:   "demo-doctor",
			ChangedAt:   now,
			OnSave:      true,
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
		Events:     broker,
		Migrations: []ddl.Step{{Name: publicsite.ModelName, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			d.Notices = broker
			return ui.ScreensWithPreview(d, DemoSnapshot)
		},
	}, nil
}

// publishOnce presses Publish as the editor does, so the demo opens with a site already published once.
func publishOnce(m *publicsite.Module) error {
	c := crud.LoopbackActingAs(nil, demoUser, m)
	var settings publicsite.SettingsList
	var err error
	c.Call(crudOp(publicsite.SettingsModel.Name, model.Read), &crud.ReadArgs{Limit: 1}, &settings, func(e error) { err = e })
	if err != nil {
		return err
	}
	for _, s := range settings {
		c.Call(crudOp(publicsite.SettingsModel.Name, model.Update), &crud.UpdateArgs{
			IDs:    []string{s.Id},
			Fields: []string{publicsite.Settings_.PublishRequestedAt},
			Record: &publicsite.Settings{PublishRequestedAt: time.NowNano()},
		}, nil, func(e error) { err = e })
	}
	return err
}
