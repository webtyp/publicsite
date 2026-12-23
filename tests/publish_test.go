package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

type spyPublisher struct {
	calls   int
	repoURL string
	files   []publicsite.Artifact
	message string
}

func (s *spyPublisher) Publish(repoURL string, files []publicsite.Artifact, message string) error {
	s.calls++
	s.repoURL = repoURL
	s.files = files
	s.message = message
	return nil
}

func TestBuildArtifacts_EmitsAllFiles(t *testing.T) {
	snap := publicsite.Snapshot{
		Brand:    publicsite.BrandInfo{Name: "Acme Clinic", Phone: "+1 555 0100"},
		Settings: publicsite.Settings{Domain: "acme.example", IsPublished: true},
	}
	files := publicsite.BuildArtifacts(snap, "/* typed css */")
	if len(files) != 4 {
		t.Fatalf("expected 4 artifacts, got %d", len(files))
	}
	seen := map[string]string{}
	for _, f := range files {
		seen[f.Path] = string(f.Content)
	}
	if !strings.Contains(seen["index.html"], "Acme Clinic") {
		t.Errorf("index.html missing brand name")
	}
	if !strings.Contains(seen["schema.json"], `"@type":"Organization"`) {
		t.Errorf("schema.json missing Organization JSON-LD")
	}
	if !strings.Contains(seen["llms.txt"], "# Acme Clinic") {
		t.Errorf("llms.txt missing brand heading")
	}
	if seen["style.css"] != "/* typed css */" {
		t.Errorf("style.css mismatch: %q", seen["style.css"])
	}
}

func TestPublishNow_RespectsIsPublishedFlag(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" })

	// No settings yet -> unpublished -> no-op.
	if err := m.PublishNow("init"); err != nil {
		t.Fatalf("PublishNow unpublished: %v", err)
	}
	if spy.calls != 0 {
		t.Fatalf("expected 0 publish calls when unpublished, got %d", spy.calls)
	}

	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	var err error
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{
			Domain:      "acme.example",
			Theme:       publicsite.ThemeLanding,
			PublishRepo: "git@github.com:org/site.git",
			IsPublished: true,
		}},
	}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("create settings: %v", err)
	}

	if err := m.PublishNow("manual"); err != nil {
		t.Fatalf("PublishNow published: %v", err)
	}
	if spy.calls != 1 || spy.repoURL != "git@github.com:org/site.git" || len(spy.files) != 4 {
		t.Fatalf("unexpected publish call: calls=%d repo=%q files=%d", spy.calls, spy.repoURL, len(spy.files))
	}
}

func TestWatchPublicModules_ReactsOnlyToPublicEntities(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" })

	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{
			Domain:      "acme.example",
			Theme:       publicsite.ThemeLanding,
			IsPublished: true,
		}},
	}, &out, func(error) {})

	broker := &inprocess.Broker{}
	sampleMod := model.ModuleDefinition{
		Name: "catalog",
		Entities: []model.Definition{
			{Name: "service", PublicKind: model.PublicService},
			{Name: "internal_cost"}, // private (PublicNone)
		},
	}
	m.WatchPublicModules(broker, sampleMod)

	// Private entity change must NOT trigger publish.
	broker.Publish(events.Event{Topic: crud.Topic("catalog", "internal_cost", model.Update)})
	if spy.calls != 0 {
		t.Fatalf("private entity triggered publish: calls=%d", spy.calls)
	}

	// Public entity change MUST trigger publish.
	broker.Publish(events.Event{Topic: crud.Topic("catalog", "service", model.Update)})
	if spy.calls != 1 {
		t.Fatalf("expected 1 publish call on public entity change, got %d", spy.calls)
	}
}
