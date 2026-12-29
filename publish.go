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

// Log lines of a publish attempt.
const (
	msgPublished     = "publicsite: site published to"
	errPublishFailed = "publicsite: site not published:"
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

// BuildArtifacts generates all static files of the public website from snap and the compiled stylesheet, including any
// extra static pages declared by registered SectionTemplates, and what search engines look for (sitemap.xml, robots.txt).
func BuildArtifacts(snap Snapshot, stylesheet string) []Artifact {
	files := []Artifact{
		{Path: homePage, Content: []byte(SiteHTML(snap))},
		{Path: "llms.txt", Content: []byte(LLMsTxt(snap))},
		{Path: "schema.json", Content: []byte(JSONLD(snap))},
	}
	if stylesheet != "" {
		files = append(files, Artifact{Path: "style.css", Content: []byte(stylesheet)})
	}
	pages := []string{homePage}
	for _, tmpl := range snap.Templates {
		if tmpl == nil {
			continue
		}
		for _, page := range tmpl.Pages(snap) {
			if page.Path == "" || page.Body == nil {
				continue
			}
			files = append(files, Artifact{Path: page.Path, Content: []byte(PageHTML(snap, page))})
			pages = append(pages, page.Path)
		}
	}
	if snap.Settings.Domain != "" {
		files = append(files,
			Artifact{Path: sitemapPath, Content: []byte(Sitemap(snap, pages))},
			Artifact{Path: robotsPath, Content: []byte(RobotsTxt(snap))})
	}
	return files
}

// staticImageURL is where the published static site keeps the photo id, next to index.html. No extension, for the
// same reason as ImageURL: the page derives size variants from an extension, and an uploaded photo has none.
func staticImageURL(id string) string {
	return imagePath + "/" + id
}

// imageArtifacts reads the bytes of every photo snap shows as files of the static site, at staticImageURL. A photo
// deleted since snap was published is taken off snap: a page never points at a file that is not there.
func (m *Module) imageArtifacts(snap *Snapshot) ([]Artifact, error) {
	var ids []string
	if err := m.StoreImage().ReadAll(func() model.Model { return &Image{} }, crud.Query{Limit: maxImages}, func(row model.Model) {
		ids = append(ids, row.(*Image).Id)
	}); err != nil {
		return nil, err
	}
	if err := m.StoreNoticeImage().ReadAll(func() model.Model { return &NoticeImage{} }, crud.Query{Limit: maxImages}, func(row model.Model) {
		ids = append(ids, row.(*NoticeImage).Id)
	}); err != nil {
		return nil, err
	}
	var files []Artifact
	take := func(url string) (there bool, err error) {
		for _, id := range ids {
			if staticImageURL(id) != url {
				continue
			}
			var file []byte
			m.readImage(id, func(b []byte, _ string, readErr error) { file, err = b, readErr })
			files = append(files, Artifact{Path: url[1:], Content: file})
			return true, err
		}
		return false, nil
	}
	var shown []SectionImage
	for _, img := range snap.Images {
		there, err := take(img.URL)
		if err != nil {
			return nil, err
		}
		if there {
			shown = append(shown, img)
		}
	}
	snap.Images = shown
	notices := append([]NoticeItem(nil), snap.Notices...)
	for i := range notices {
		if notices[i].Image == "" {
			continue
		}
		there, err := take(notices[i].Image)
		if err != nil {
			return nil, err
		}
		if !there {
			notices[i].Image = ""
		}
	}
	snap.Notices = notices
	return files, nil
}

// PublishNow publishes the site with everything it has now, when publishing is enabled: every unpublished change goes
// with it, the ones that waited for approval too. Without a publisher, or with Settings.IsPublished off, it publishes
// nothing and returns an empty Publication.
func (m *Module) PublishNow(reason string) (Publication, error) {
	if m.publisher == nil {
		return Publication{}, nil
	}
	carried, err := m.pendingChanges() // before reading the content: a change saved meanwhile keeps waiting
	if err != nil {
		return Publication{}, err
	}
	snap, err := m.buildSnapshot(staticImageURL)
	if err != nil {
		return Publication{}, err
	}
	if !snap.Settings.IsPublished {
		return Publication{}, nil
	}
	if reason == "" {
		reason = "publicsite: update site"
	}
	pub, err := m.send(snap, reason)
	if err != nil {
		return pub, err
	}
	if pub.Destination != "" {
		err := m.rememberSite(snap)
		if err == nil {
			err = m.clearChanges(carried)
		}
		if err != nil && m.log != nil {
			m.log(errPendingNotCleared, err)
		}
	}
	return pub, nil
}

// send draws snap as a static site and delivers it.
func (m *Module) send(snap Snapshot, reason string) (Publication, error) {
	snap.HomeURL = "/"
	cssText := ""
	if m.stylesheet != nil {
		// The brand colours travel at the end of the one stylesheet: a static site links no ThemeURL.
		cssText = m.stylesheet() + m.themeCSS(snap)
	}
	files, err := m.imageArtifacts(&snap)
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

// WatchPublicModules subscribes to crud change events for publicsite's own tables (settings, sections, photos, notices)
// and every entity in modules that explicitly declares PublicKind != model.PublicNone; private entities are never
// watched. Each change is stored as a pending change row in public_site_pending_change until the site goes out with it.
// A fact (PublicTiming: model.PublishedOnSave) goes out by itself when whoever saved it may publish the site; saved by
// anybody else, it goes out once somebody who may approves it.
func (m *Module) WatchPublicModules(sub events.Subscriber, modules ...model.ModuleDefinition) {
	if sub == nil {
		return
	}
	actions := [...]model.Action{model.Create, model.Update, model.Delete}
	watchEntity := func(modName string, ent model.Definition) {
		for _, a := range actions {
			topic := crud.Topic(modName, ent.Name, a)
			if topic == "" {
				continue
			}
			act := a
			sub.Subscribe(topic, func(e events.Event) {
				m.recordPendingChange(modName, ent, act, e)
			})
		}
	}

	watchEntity(Definition.Name, SettingsModel)
	watchEntity(Definition.Name, SectionModel)
	watchEntity(Definition.Name, ImageModel)
	watchEntity(Definition.Name, asFact(NoticeModel))
	watchEntity(Definition.Name, asFact(NoticeImageModel))

	for _, mod := range modules {
		for _, ent := range mod.Entities {
			if ent.PublicKind != model.PublicNone {
				watchEntity(mod.Name, ent)
			}
		}
	}
	// An approval: the notice publicsite itself sends on this topic (announce) carries no change.
	sub.Subscribe(crud.Topic(Definition.Name, PendingChangeModel.Name, model.Update), func(e events.Event) {
		if ch, ok := e.Payload.(*crud.Change); ok && ch != nil && ch.Touched(PendingChange_.ApprovedAt) {
			m.goOut(ch.UserID)
		}
	})
}

// asFact is one of publicsite's own tables that goes out when saved, as the entities of other modules declare it.
func asFact(def model.Definition) model.Definition {
	def.PublicTiming = model.PublishedOnSave
	return def
}

// remember keeps the outcome of a publish for LastPublication and logs it.
func (m *Module) remember(pub Publication, err error) {
	m.report(pub, err)
	m.publishing.Lock()
	m.lastPublication, m.lastPublishErr = pub, err
	m.publishing.Unlock()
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
