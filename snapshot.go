package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// BrandInfo holds the public identity of the organization (from organization module).
type BrandInfo struct {
	ID      string // its record, for a fact that waits for approval (HoursItem.ID)
	OnSave  bool   // it goes out as soon as it is saved
	Name    string
	Address string
	City    string // city or town of Address
	Phone   string
	Email   string
	Website string
	LogoURL string // a square mark (the app icon): the header writes the name beside it
	// LogoFile is the content of the file at LogoURL, so the published static site carries its own copy: that
	// site has none of the app's routes. Without it the static page goes without a logo, never with a broken one.
	LogoFile []byte
}

// ServiceItem holds the explicitly public fields of a service or specialty.
type ServiceItem struct {
	Name        string
	Slug        string
	Description string
	Category    string
	Image       string
	// Icon is the address of the item's own small drawing, shown in a round chip on its card: a data: URL of a
	// sanitized SVG (backend.IconDataURL) or a route of the app. It is drawn as an <img>, where an SVG never runs anything.
	Icon  string
	Price string
}

// StatItem holds one public metric shown in a stats strip (e.g. "15+", "Años de experiencia").
type StatItem struct {
	Value string
	Label string
}

// PersonItem holds the explicitly public fields of a team member (never private identifiers).
type PersonItem struct {
	Name      string
	Specialty string
}

// HoursItem holds one public opening-hours row.
type HoursItem struct {
	ID     string // its record: a change of it may have to wait for approval
	OnSave bool   // it goes out as soon as it is saved (model.PublishedOnSave)
	Days   string
	Hours  string
	// The same for search engines; left empty when Days or Hours is free text.
	Weekday int    // 1 = Monday … 7 = Sunday; 0 = not one day
	Opens   string // "08:30"
	Closes  string // "18:00"
}

// HolidayItem is one day the place does not open: a holiday, or a closure of its own.
type HolidayItem struct {
	ID     string
	OnSave bool
	Date   string // "2026-12-30"
	Name   string // the holiday, or why it closes, as somebody typed it; often empty
}

// NoticeItem is one notice the place wrote (public_site_notice).
type NoticeItem struct {
	ID          string
	Title, Text string
	Image       string // its photo, as SectionImage.URL; "" = none
	From, Until string // the days it shows, "2026-12-30"
}

// ArticleItem holds one published editorial article or news entry.
type ArticleItem struct {
	Slug    string
	Title   string
	Summary string
	Body    string
	Image   string
	Date    string
}

// SectionImage is one photo of a section, ready to show. URL is where the page being drawn reads it from: a route of
// the live site (ImageURL), a blob: URL in the admin preview, or a file of the published static site.
type SectionImage struct {
	SectionID string
	URL       string
}

// Snapshot is the complete public projection assembled from the app's modules and publicsite settings.
// Every field here is explicitly public; internal business fields never enter Snapshot.
type Snapshot struct {
	Brand       BrandInfo
	Settings    Settings
	Sections    []Section
	Images      []SectionImage // photos of the sections, in the order they were added
	Stats       []StatItem
	Specialties []ServiceItem
	Services    []ServiceItem
	Team        []PersonItem
	Hours       []HoursItem
	Holidays    []HolidayItem
	Notices     []NoticeItem
	Today       string // the day the page is drawn, "2026-12-30": what is over is left out
	Articles    []ArticleItem
	Templates   []SectionTemplate // open section templates registered via Module.WithTemplates (in-memory only)
	// ThemeURL is where the live page links its brand colours (Module.WithTheme, served by MountPublicSite). Empty
	// when no colour or no theme is set, and in the published static site, whose style.css carries them.
	ThemeURL string
	// ScriptURL is where the page loads its components' script (Module.WithScript): the live site's route, or the
	// file next to index.html in the published static site. Empty when no script is set.
	ScriptURL string
	// HomeURL is where the site's name links back to: the live site's prefix, or the root of the published static
	// site.
	HomeURL string
	// BusinessType is what the place is for search engines (Module.WithBusinessType).
	BusinessType BusinessType
	// Sprite is the inline <svg> of the symbols the page's icons point at (Module.WithSprite), drawn first in <body>.
	Sprite string
}

// Source supplies the public data from the app's other modules without creating module-to-module imports.
type Source interface {
	LoadPublicSnapshot() (Snapshot, error)
}

// ImagesOf returns the URLs of the photos of one section, in the order they were added.
func (s Snapshot) ImagesOf(sectionID string) []string {
	var urls []string
	for _, img := range s.Images {
		if img.SectionID == sectionID {
			urls = append(urls, img.URL)
		}
	}
	return urls
}

// ImageURL is where the live site serves the photo id (MountPublicSite). It carries no file extension on purpose:
// an uploaded photo has no S/M/L size variants, and webtyp/image asks for variants only for a path with one.
func ImageURL(id string) string {
	return PublicSitePrefix + imagePath + "?id=" + id
}

// BuildSnapshot combines the tenant's publicsite settings/sections with the public data from Source; photos point
// at the live site's ImageURL.
func (m *Module) BuildSnapshot() (Snapshot, error) {
	snap, err := m.buildSnapshot(ImageURL)
	snap.HomeURL = PublicSitePrefix + "/"
	if err == nil && m.theme != nil && (snap.Settings.PrimaryColor != "" || snap.Settings.AccentColor != "") {
		snap.ThemeURL = PublicSitePrefix + themePath
	}
	if err == nil && m.script != "" {
		snap.ScriptURL = PublicSitePrefix + scriptPath
	}
	return snap, err
}

func (m *Module) buildSnapshot(imageURL func(id string) string) (Snapshot, error) {
	var snap Snapshot
	if m.source != nil {
		var err error
		snap, err = m.source.LoadPublicSnapshot()
		if err != nil {
			return Snapshot{}, err
		}
	}

	var settings Settings
	hasSettings := false
	_ = m.StoreSettings().ReadAll(func() model.Model { return &Settings{} }, crud.Query{Limit: 1}, func(row model.Model) {
		if s, ok := row.(*Settings); ok {
			settings = *s
			hasSettings = true
		}
	})
	if hasSettings {
		snap.Settings = settings
	}
	if snap.Settings.Theme == "" {
		snap.Settings.Theme = ThemeLanding
	}

	var sections []Section
	_ = m.StoreSection().ReadAll(func() model.Model { return &Section{} }, crud.Query{Limit: 50}, func(row model.Model) {
		if sec, ok := row.(*Section); ok && sec.IsVisible {
			sections = append(sections, *sec)
		}
	})
	SortByPosition(sections)
	snap.Sections = sections

	snap.Images = nil
	_ = m.StoreImage().ReadAll(func() model.Model { return &Image{} }, crud.Query{Limit: maxImages}, func(row model.Model) {
		if img, ok := row.(*Image); ok {
			snap.Images = append(snap.Images, SectionImage{SectionID: img.SectionId, URL: imageURL(img.Id)})
		}
	})

	snap.Notices = nil
	if err := m.StoreNotice().ReadAll(func() model.Model { return &Notice{} }, crud.Query{Limit: maxPublicRowsPerEntity}, func(row model.Model) {
		n := row.(*Notice)
		snap.Notices = append(snap.Notices, NoticeItem{ID: n.Id, Title: n.Title, Text: n.Message, From: n.ShowFrom, Until: n.ShowUntil})
	}); err != nil {
		return Snapshot{}, err
	}
	if err := m.StoreNoticeImage().ReadAll(func() model.Model { return &NoticeImage{} }, crud.Query{Limit: maxImages}, func(row model.Model) {
		img := row.(*NoticeImage)
		for i := range snap.Notices {
			if snap.Notices[i].ID == img.NoticeId && snap.Notices[i].Image == "" {
				snap.Notices[i].Image = imageURL(img.Id)
			}
		}
	}); err != nil {
		return Snapshot{}, err
	}
	snap.Today = time.MachineZone().Date(time.NowUnix())

	snap.Sprite = m.sprite
	snap.BusinessType = m.businessType
	snap.Templates = m.templates
	for i := range snap.Specialties {
		snap.Specialties[i].Icon = TintIcon(snap.Specialties[i].Icon, snap.Settings.PrimaryColor)
	}
	for i := range snap.Services {
		snap.Services[i].Icon = TintIcon(snap.Services[i].Icon, snap.Settings.PrimaryColor)
	}
	return snap, nil
}

// SortByPosition orders sections as the page shows them: lower Position first, ties kept in the order read. The
// server snapshot and the admin preview both draw through it, so they never disagree on the order.
func SortByPosition(sections []Section) {
	for i := 1; i < len(sections); i++ { // insertion sort: no sort/slices dependency in the browser bundle
		cur := sections[i]
		j := i - 1
		for j >= 0 && sections[j].Position > cur.Position {
			sections[j+1] = sections[j]
			j--
		}
		sections[j+1] = cur
	}
}
