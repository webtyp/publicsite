package tests

import (
	"strings"
	"sync"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

// spyPublisher records what it was asked to publish.
type spyPublisher struct {
	mu      sync.Mutex
	calls   int
	files   []publicsite.Artifact
	message string
}

func (s *spyPublisher) Publish(files []publicsite.Artifact, message string) (publicsite.Publication, error) {
	s.mu.Lock()
	s.calls++
	s.files = files
	s.message = message
	s.mu.Unlock()
	return publicsite.Publication{Destination: "acme.example", PublishedFrom: "office"}, nil
}

func (s *spyPublisher) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func readPendingChanges(t *testing.T, m *publicsite.Module) publicsite.PendingChangeList {
	t.Helper()
	var list publicsite.PendingChangeList
	var err error
	crud.LoopbackActingAs(nil, "u1", m).Call(
		op(publicsite.PendingChangeModel.Name, model.Read),
		&crud.ReadArgs{Limit: 100},
		&list,
		func(e error) { err = e },
	)
	if err != nil {
		t.Fatalf("read pending changes: %v", err)
	}
	return list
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
	if _, err := m.PublishNow("init"); err != nil {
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
			IsPublished: true,
		}},
	}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("create settings: %v", err)
	}

	pub, err := m.PublishNow("manual")
	if err != nil {
		t.Fatalf("PublishNow published: %v", err)
	}
	if spy.calls != 1 || len(spy.files) != 4 || pub.PublishedFrom != "office" {
		t.Fatalf("unexpected publish call: calls=%d files=%d publication=%+v", spy.calls, len(spy.files), pub)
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

	// Private entity change must NOT record a pending change or publish.
	broker.Publish(events.Event{Topic: crud.Topic("catalog", "internal_cost", model.Update)})
	if pending := readPendingChanges(t, m); len(pending) != 0 {
		t.Fatalf("expected 0 pending changes for private entity, got %d", len(pending))
	}

	// Public entity change records a pending change with actor, kind and section, and NEVER auto-publishes.
	broker.Publish(events.Event{
		Topic: crud.Topic("catalog", "service", model.Create),
		Payload: &crud.Change{
			Record: &publicsite.Section{Id: "svc-1", Title: "Cardiología", Kind: publicsite.SectionServices},
			UserID: "admin-1",
		},
	})
	if n := spy.callCount(); n != 0 {
		t.Fatalf("expected 0 auto-publish calls, got %d", n)
	}
	pending := readPendingChanges(t, m)
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending change, got %d", len(pending))
	}
	got := pending[0]
	if got.ModuleName != "catalog" || got.EntityName != "service" || got.SectionKind != publicsite.SectionServices ||
		got.RecordId != "svc-1" || got.RecordLabel != "Cardiología" || got.ChangeKind != publicsite.ChangeAdded ||
		got.ChangedBy != "admin-1" || got.ChangedAt == 0 {
		t.Fatalf("unexpected pending change: %+v", got)
	}
}

func TestWatchPublicModules_RecordsImageAndClearsOnPublish(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" })

	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: true}},
	}, &out, func(error) {})

	var sec publicsite.Section
	c.Call(op(publicsite.SectionModel.Name, model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Section{Kind: publicsite.SectionAbout, Title: "Historia", IsVisible: true}},
	}, &sec, func(error) {})

	broker := &inprocess.Broker{}
	m.WatchPublicModules(broker)

	// Adding a photo to About records a pending change mapped to SectionAbout.
	broker.Publish(events.Event{
		Topic: crud.Topic(publicsite.ModelName, publicsite.ImageModel.Name, model.Create),
		Payload: &crud.Change{
			Record: &publicsite.Image{Id: "img-1", SectionId: sec.Id},
			UserID: "editor-2",
		},
	})
	// Publish-only update to Settings must NOT record a pending change.
	broker.Publish(events.Event{
		Topic: crud.Topic(publicsite.ModelName, publicsite.SettingsModel.Name, model.Update),
		Payload: &crud.Change{
			Record: &publicsite.Settings{Id: out.Id, PublishRequestedAt: 123},
			Fields: []string{publicsite.Settings_.PublishRequestedAt},
			UserID: "editor-2",
		},
	})

	pending := readPendingChanges(t, m)
	if len(pending) != 1 || pending[0].EntityName != publicsite.ImageModel.Name || pending[0].SectionKind != publicsite.SectionAbout {
		t.Fatalf("expected 1 image pending change for about section, got %+v", pending)
	}

	if _, err := m.PublishNow("manual"); err != nil {
		t.Fatalf("PublishNow: %v", err)
	}
	if remaining := readPendingChanges(t, m); len(remaining) != 0 {
		t.Fatalf("expected 0 pending changes after publish, got %d", len(remaining))
	}
}

func TestSectionBody_AcceptsMarkdownSyntax(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	c := crud.LoopbackActingAs(nil, "u1", m)
	body := "## ¿Quiénes somos?\n\n**Atención** con *cercanía*:\n- [Reserva en línea](https://reservas.example/agendar?s=1&t=2)\n- ¡Te esperamos!"
	var out publicsite.Section
	var err error
	c.Call(op(publicsite.SectionModel.Name, model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Section{
			Kind:      publicsite.SectionAbout,
			Title:     "Historia",
			Body:      body,
			IsVisible: true,
		}},
	}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatalf("section create with markdown body failed: %v", err)
	}
	if out.Body != body {
		t.Fatalf("saved body mismatch: got %q, want %q", out.Body, body)
	}
}

// brandSource is a Source with only the organization's identity.
type brandSource struct{ brand publicsite.BrandInfo }

func (s brandSource) LoadPublicSnapshot() (publicsite.Snapshot, error) {
	return publicsite.Snapshot{Brand: s.brand}, nil
}

// publishWithBrand publishes a site whose source gives brand, and returns the files by path.
func publishWithBrand(t *testing.T, brand publicsite.BrandInfo) map[string]string {
	t.Helper()
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" }).WithSource(brandSource{brand})
	var err error
	crud.LoopbackActingAs(nil, "u1", m).Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: true}},
	}, &publicsite.Settings{}, func(e error) { err = e })
	if err != nil {
		t.Fatalf("create settings: %v", err)
	}
	if _, err := m.PublishNow("manual"); err != nil {
		t.Fatalf("PublishNow: %v", err)
	}
	files := map[string]string{}
	for _, f := range spy.files {
		files[f.Path] = string(f.Content)
	}
	return files
}

// The static site has none of the app's routes: it carries its own copy of the logo, and the name links to its
// root, not to the live site's /site/ (both answered 404 on the first publish).
func TestPublishNow_TheStaticSiteCarriesItsLogoAndLinksHomeToItsRoot(t *testing.T) {
	files := publishWithBrand(t, publicsite.BrandInfo{Name: "Acme Clinic", LogoURL: "/icon-512.png", LogoFile: []byte("png")})
	if files["icon-512.png"] != "png" {
		t.Fatalf("the logo file is not published; files: %v", keysOf(files))
	}
	page := files["index.html"]
	if !strings.Contains(page, "/icon-512.png") || strings.Contains(page, "/site/") {
		t.Fatalf("the page must show the published logo and link home to /, not /site/")
	}
}

// Without the logo's content the static page goes without a logo, never with one pointing at a missing route.
func TestPublishNow_WithoutTheLogoFileThePageShowsNoLogo(t *testing.T) {
	files := publishWithBrand(t, publicsite.BrandInfo{Name: "Acme Clinic", LogoURL: "/icon-512.png"})
	if strings.Contains(files["index.html"], "/icon-512.png") {
		t.Fatal("the page points at a logo the static site does not have")
	}
}

func keysOf(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
