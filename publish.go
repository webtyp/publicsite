package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
)

// Artifact is one generated static file of the public website (path relative to the site root).
type Artifact struct {
	Path    string
	Content []byte
}

// SitePublisher delivers generated static site artifacts to a destination (e.g. git via sitepub).
type SitePublisher interface {
	Publish(repoURL string, files []Artifact, message string) error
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
// same reason as ImageURL: an uploaded photo has no size variants.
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

// PublishNow builds the current public snapshot and delivers its artifacts when publishing is enabled.
// It is a safe no-op when no publisher is configured or Settings.IsPublished is false.
func (m *Module) PublishNow(reason string) error {
	if m.publisher == nil {
		return nil
	}
	snap, err := m.buildSnapshot(staticImageURL)
	if err != nil {
		return err
	}
	if !snap.Settings.IsPublished {
		return nil
	}
	cssText := ""
	if m.stylesheet != nil {
		// The brand colours travel at the end of the one stylesheet: a static site links no ThemeURL.
		cssText = m.stylesheet() + m.themeCSS(snap)
	}
	if reason == "" {
		reason = "publicsite: update site"
	}
	images, err := m.imageArtifacts()
	if err != nil {
		return err
	}
	files := images
	if m.script != "" {
		snap.ScriptURL = "/" + staticScriptPath
		files = append(files, Artifact{Path: staticScriptPath, Content: []byte(m.script)})
	}
	return m.publisher.Publish(snap.Settings.PublishRepo, append(BuildArtifacts(snap, cssText), files...), reason)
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
				_ = m.PublishNow("publicsite: " + t)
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
