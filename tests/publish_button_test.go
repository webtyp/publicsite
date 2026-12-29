package tests

import (
	"errors"
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

// failingPublisher stands for a destination that refuses the files.
type failingPublisher struct{}

var errDestinationDown = errors.New("destination down")

func (failingPublisher) Publish([]publicsite.Artifact, string) (publicsite.Publication, error) {
	return publicsite.Publication{}, errDestinationDown
}

// settingsModule is a module whose tenant has its site settings; pub nil = a copy with no destination.
func settingsModule(t *testing.T, pub publicsite.SitePublisher, published bool) (*publicsite.Module, router.Caller, publicsite.Settings) {
	t.Helper()
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	if pub != nil {
		m.WithPublisher(pub, func() string { return "css" })
	}
	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	var err error
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{Records: []model.Model{
		&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: published},
	}}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("create settings: %v", err)
	}
	return m, c, out
}

// pressPublish does what the Publish button sends: an update of publish_requested_at only.
func pressPublish(c router.Caller, id string) error {
	var err error
	c.Call(op("public_site_settings", model.Update), &crud.UpdateArgs{
		IDs: []string{id}, Fields: []string{publicsite.Settings_.PublishRequestedAt},
		Record: &publicsite.Settings{PublishRequestedAt: 1},
	}, nil, func(e error) { err = e })
	return err
}

func storedSettings(t *testing.T, m *publicsite.Module) *publicsite.Settings {
	t.Helper()
	var got *publicsite.Settings
	if err := m.StoreSettings().ReadAll(func() model.Model { return &publicsite.Settings{} }, crud.Query{Limit: 1},
		func(r model.Model) { got = r.(*publicsite.Settings) }); err != nil || got == nil {
		t.Fatalf("read settings: %v", err)
	}
	return got
}

// Publish sends the site at once, clears pending changes and records when, from which copy and to which address it went.
func TestPublishButton_PublishesAndSavesWhereTheSiteWent(t *testing.T) {
	spy := &spyPublisher{}
	m, c, s := settingsModule(t, spy, true)
	pstore := m.StorePendingChange()
	if err := pstore.Create(&publicsite.PendingChange{
		Id:          pstore.NewID(),
		ModuleName:  publicsite.ModelName,
		EntityName:  publicsite.SectionModel.Name,
		SectionKind: publicsite.SectionAbout,
		RecordLabel: "Historia",
		ChangeKind:  publicsite.ChangeUpdated,
		ChangedAt:   1,
	}); err != nil {
		t.Fatalf("seed pending change: %v", err)
	}
	if err := pressPublish(c, s.Id); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if spy.callCount() != 1 {
		t.Fatalf("publishes = %d, want exactly the one pressed (the update must not announce a second)", spy.callCount())
	}
	status := storedSettings(t, m).LastPublication
	if !strings.Contains(status, "office") || !strings.HasSuffix(status, "→ acme.example") {
		t.Fatalf("last_publication = %q, want the copy and the address", status)
	}
	if remaining := readPendingChanges(t, m); len(remaining) != 0 {
		t.Fatalf("pending changes remaining after Publish = %d, want 0", len(remaining))
	}
}

// A publish that fails, or that cannot happen, refuses the press: the person is told why and nothing is saved.
func TestPublishButton_RefusesWhenThePublishCannotHappen(t *testing.T) {
	cases := []struct {
		name      string
		pub       publicsite.SitePublisher
		published bool
		want      string
	}{
		{"no destination in this copy", nil, true, string(publicsite.ErrNoPublisher)},
		{"Published is off", &spyPublisher{}, false, string(publicsite.ErrNotPublished)},
		{"destination refuses", failingPublisher{}, true, errDestinationDown.Error()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, c, s := settingsModule(t, tc.pub, tc.published)
			err := pressPublish(c, s.Id)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if got := storedSettings(t, m); got.LastPublication != "" || got.PublishRequestedAt != 0 {
				t.Fatalf("a refused publish saved %+v", got)
			}
		})
	}
}
