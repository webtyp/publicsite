package publicsite

import (
	"strings"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Artifact is one generated static file of the public website (path relative to the site root).
type Artifact struct {
	Path    string
	Content []byte
}

// Log lines of a publish triggered by a change of public data.
const (
	msgPublished      = "publicsite: site published to"
	errPublishFailed  = "publicsite: site not published:"
	errStatusNotSaved = "publicsite: site published but its status was not saved:"
)

// reasonPublishPressed is the message of a publish the person asked for with Publish on the settings screen.
const reasonPublishPressed = "publicsite: published from its screen"

// SitePublisher delivers every static file of the public website to the one destination it was built for, replacing
// the files published before. It refuses with ErrSiteOwnedByAnotherCopy when another copy of the app publishes there.
type SitePublisher interface {
	Publish(files []Artifact, message string) (Publication, error)
}

// Publication says where the site went and which copy of the app sent it.
type Publication struct {
	Destination   string // the address the site answers at, e.g. "https://example.com"
	PublishedFrom string // the copy of the app that published, e.g. "office-server"
}

// summary is what last_publication says: when (in this machine's clock), from which copy and to which address.
func (p Publication) summary(at time.Unix) string {
	text := time.MachineZone().DateTime(at)
	if p.PublishedFrom != "" {
		text += " · " + p.PublishedFrom
	}
	return text + " → " + p.Destination
}

// WithPublisher attaches the static-site publisher and the typed widgetstyle stylesheet provider.
func (m *Module) WithPublisher(pub SitePublisher, stylesheet func() string) *Module {
	m.publisher = pub
	m.stylesheet = stylesheet
	return m
}

// BuildArtifacts generates all static files of the public website from snap and the compiled stylesheet.
func BuildArtifacts(snap Snapshot, stylesheet string) []Artifact {
	files := []Artifact{
		{Path: "index.html", Content: []byte(SiteHTML(snap))},
		{Path: "llms.txt", Content: []byte(LLMsTxt(snap))},
		{Path: "schema.json", Content: []byte(JSONLD(snap))},
	}
	if stylesheet != "" {
		files = append(files, Artifact{Path: "style.css", Content: []byte(stylesheet)})
	}
	return files
}

// staticImageURL is where the published static site keeps the photo id, next to index.html. No extension, for the
// same reason as ImageURL: the page derives size variants from an extension, and an uploaded photo has none.
func staticImageURL(id string) string {
	return imagePath + "/" + id
}

// imageArtifacts reads the bytes of every section photo as files of the static site, at staticImageURL.
func (m *Module) imageArtifacts() ([]Artifact, error) {
	var ids []string
	if err := m.StoreImage().ReadAll(func() model.Model { return &Image{} }, crud.Query{Limit: maxImages}, func(row model.Model) {
		if img, ok := row.(*Image); ok {
			ids = append(ids, img.Id)
		}
	}); err != nil {
		return nil, err
	}
	files := make([]Artifact, 0, len(ids))
	for _, id := range ids {
		var file []byte
		var readErr error
		m.readImage(id, func(b []byte, _ string, err error) { file, readErr = b, err })
		if readErr != nil {
			return nil, readErr
		}
		files = append(files, Artifact{Path: staticImageURL(id)[1:], Content: file})
	}
	return files, nil
}

// PublishNow builds the current public snapshot and delivers its artifacts when publishing is enabled. Without a
// publisher, or with Settings.IsPublished off, it publishes nothing and returns an empty Publication.
func (m *Module) PublishNow(reason string) (Publication, error) {
	if m.publisher == nil {
		return Publication{}, nil
	}
	snap, err := m.buildSnapshot(staticImageURL)
	if err != nil {
		return Publication{}, err
	}
	if !snap.Settings.IsPublished {
		return Publication{}, nil
	}
	snap.HomeURL = "/"
	cssText := ""
	if m.stylesheet != nil {
		// The brand colours travel at the end of the one stylesheet: a static site links no ThemeURL.
		cssText = m.stylesheet() + m.themeCSS(snap)
	}
	if reason == "" {
		reason = "publicsite: update site"
	}
	files, err := m.imageArtifacts()
	if err != nil {
		return Publication{}, err
	}
	if m.script != "" {
		snap.ScriptURL = "/" + staticScriptPath
		files = append(files, Artifact{Path: staticScriptPath, Content: []byte(m.script)})
	}
	switch logo := snap.Brand.LogoURL; {
	case strings.HasPrefix(logo, "https://") || strings.HasPrefix(logo, "http://"):
		// a logo hosted elsewhere loads from there
	case strings.HasPrefix(logo, "/") && len(snap.Brand.LogoFile) > 0:
		files = append(files, Artifact{Path: logo[1:], Content: snap.Brand.LogoFile})
	default:
		snap.Brand.LogoURL = "" // the static site has none of the app's routes: no logo rather than a broken one
	}
	return m.publisher.Publish(append(BuildArtifacts(snap, cssText), files...), reason)
}

// WithLog reports, through log, each publish a change of public data triggers: where the site went, or why it did
// not. Without it the outcome is only in LastPublication.
//
//	m.WithLog(d.Log)
func (m *Module) WithLog(log func(...any)) *Module {
	m.log = log
	return m
}

// LastPublication is what the latest publish triggered by a change of public data delivered, or why it failed.
func (m *Module) LastPublication() (Publication, error) {
	m.publishing.Lock()
	defer m.publishing.Unlock()
	return m.lastPublication, m.lastPublishErr
}

// publishSoon publishes once for a burst of changes: a change that arrives while a publish runs asks for one more
// publish after it, never one per change.
func (m *Module) publishSoon(reason string) {
	m.publishing.Lock()
	if m.publishRunning {
		m.publishAgain = true
		m.publishing.Unlock()
		return
	}
	m.publishRunning = true
	m.publishing.Unlock()
	go func() {
		for {
			pub, err := m.PublishNow(reason)
			m.remember(pub, err)
			if err == nil && pub.Destination != "" {
				m.saveLastPublication(pub)
			}
			m.publishing.Lock()
			if !m.publishAgain {
				m.publishRunning = false
				m.publishing.Unlock()
				return
			}
			m.publishAgain = false
			m.publishing.Unlock()
		}
	}()
}

// WatchPublicModules subscribes to crud change events for publicsite's own tables and every entity in modules
// that explicitly declares PublicKind != model.PublicNone. Private entities are never watched.
func (m *Module) WatchPublicModules(sub events.Subscriber, modules ...model.ModuleDefinition) {
	if sub == nil {
		return
	}
	actions := [...]model.Action{model.Create, model.Update, model.Delete}
	watchEntity := func(modName, entityName string) {
		for _, a := range actions {
			topic := crud.Topic(modName, entityName, a)
			if topic == "" {
				continue
			}
			t := topic
			sub.Subscribe(t, func(events.Event) {
				m.publishSoon("publicsite: " + t)
			})
		}
	}

	watchEntity(Definition.Name, SettingsModel.Name)
	watchEntity(Definition.Name, SectionModel.Name)

	for _, mod := range modules {
		for _, ent := range mod.Entities {
			if ent.PublicKind != model.PublicNone {
				watchEntity(mod.Name, ent.Name)
			}
		}
	}
}

// remember keeps the outcome of a publish for LastPublication and logs it.
func (m *Module) remember(pub Publication, err error) {
	m.report(pub, err)
	m.publishing.Lock()
	m.lastPublication, m.lastPublishErr = pub, err
	m.publishing.Unlock()
}

// saveLastPublication writes last_publication after a publish a change of data triggered. It writes through the
// module's store, which announces nothing, so the write never triggers another publish.
func (m *Module) saveLastPublication(pub Publication) {
	store := m.StoreSettings()
	var settings *Settings
	err := store.ReadAll(func() model.Model { return &Settings{} }, crud.Query{Limit: 1}, func(r model.Model) { settings = r.(*Settings) })
	if err == nil && settings != nil {
		settings.LastPublication = pub.summary(time.NowUnix())
		err = store.UpdateFields(settings, settings.Id, []string{Settings_.LastPublication})
	}
	if err != nil && m.log != nil {
		m.log(errStatusNotSaved, err)
	}
}

// report logs the outcome of a publish when the module has a log.
func (m *Module) report(pub Publication, err error) {
	switch {
	case m.log == nil:
	case err != nil:
		m.log(errPublishFailed, err)
	case pub.Destination != "":
		m.log(msgPublished, pub.Destination, pub.PublishedFrom)
	}
}
