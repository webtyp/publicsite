package tests

import (
	"strings"
	"sync"
	"testing"
	"time"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/storage/mem"
)

// spyPublisher records what it was asked to publish. hold, when set, keeps each publish waiting until it receives a
// value, and published gets one value per finished publish.
type spyPublisher struct {
	mu        sync.Mutex
	calls     int
	files     []publicsite.Artifact
	message   string
	hold      chan struct{}
	published chan struct{}
}

func (s *spyPublisher) Publish(files []publicsite.Artifact, message string) (publicsite.Publication, error) {
	if s.hold != nil {
		<-s.hold
	}
	s.mu.Lock()
	s.calls++
	s.files = files
	s.message = message
	s.mu.Unlock()
	if s.published != nil {
		s.published <- struct{}{}
	}
	return publicsite.Publication{Destination: "acme.example", PublishedFrom: "office"}, nil
}

func (s *spyPublisher) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

// waitPublished waits for one finished publish, failing the test after a few seconds.
func waitPublished(t *testing.T, spy *spyPublisher) {
	t.Helper()
	select {
	case <-spy.published:
	case <-time.After(5 * time.Second):
		t.Fatal("no publish finished")
	}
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
	spy := &spyPublisher{published: make(chan struct{}, 4)}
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

	// Public entity change MUST trigger publish.
	broker.Publish(events.Event{Topic: crud.Topic("catalog", "service", model.Update)})
	waitPublished(t, spy)
	if n := spy.callCount(); n != 1 {
		t.Fatalf("expected 1 publish call, only for the public entity change, got %d", n)
	}
	if pub, err := m.LastPublication(); err != nil || pub.PublishedFrom != "office" {
		t.Fatalf("LastPublication = %+v, %v", pub, err)
	}
}

// A burst of public changes publishes the site twice at most: once for the first change, and once more for every
// change that arrived while that publish ran.
func TestWatchPublicModules_ABurstOfChangesPublishesOnceMore(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	spy := &spyPublisher{hold: make(chan struct{}), published: make(chan struct{}, 4)}
	m.WithPublisher(spy, func() string { return "css" })
	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: true}},
	}, &out, func(error) {})

	broker := &inprocess.Broker{}
	m.WatchPublicModules(broker, model.ModuleDefinition{
		Name: "catalog", Entities: []model.Definition{{Name: "service", PublicKind: model.PublicService}},
	})
	topic := crud.Topic("catalog", "service", model.Update)
	broker.Publish(events.Event{Topic: topic}) // starts a publish, held by the spy
	broker.Publish(events.Event{Topic: topic}) // arrive while it runs
	broker.Publish(events.Event{Topic: topic})
	broker.Publish(events.Event{Topic: topic})
	spy.hold <- struct{}{}
	waitPublished(t, spy)
	spy.hold <- struct{}{}
	waitPublished(t, spy)

	select {
	case spy.hold <- struct{}{}:
		t.Fatal("a third publish started: the burst should publish twice")
	case <-time.After(200 * time.Millisecond):
	}
	if n := spy.callCount(); n != 2 {
		t.Fatalf("publishes = %d, want 2", n)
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
