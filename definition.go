package publicsite

import (
	"webtyp.com/color"
	"webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/model"
)

// Themes a site can have. Each one is drawn by a layout of the framework; a theme nothing draws is never offered.
const (
	ThemeLanding = "landing" // one page with every section, drawn by webtyp/layout/landing
)

// Section kind codes: the closed list of page templates a section can be. Each one is drawn by one builder of
// webtyp/layout/landing (render.go); a kind that nothing draws is never offered.
const (
	SectionHero     = "hero"     // full-bleed photo slides with the main headline and one call to action
	SectionAbout    = "about"    // story text beside one photo
	SectionServices = "services" // cards of the public services or specialties (from Source)
	SectionTeam     = "team"     // cards of the public team (from Source)
	SectionHours    = "hours"    // opening hours and contact details (from Source)
	SectionCustom   = "custom"   // free text block
	SectionSettings = "settings" // site-wide settings or organization profile
	SectionArticles = "articles" // news or editorial posts
	SectionNotices  = "notices"  // the window the site opens with
)

// Change kinds stored in PendingChange.ChangeKind.
const (
	ChangeAdded   = "added"
	ChangeUpdated = "updated"
	ChangeRemoved = "removed"
)

// subtitleText admits the prose under a section title. A line break is taken and drawn as a space.
var subtitleText = model.Permitted{
	Letters:   true,
	Numbers:   true,
	Tilde:     true,
	Spaces:    true,
	BreakLine: true,
	Extra:     []rune{'.', ',', '-', ':', ';', '(', ')', '!', '?', '¡', '¿', '"', '\'', '/', '&', '%', '+', '°', '«', '»', '–', '—'},
	Minimum:   1,
	Maximum:   200,
}

// markdownBody admits prose and the safe Markdown subset supported by webtyp/markdowntext.
var markdownBody = model.Permitted{
	Letters:   true,
	Numbers:   true,
	Tilde:     true,
	Spaces:    true,
	BreakLine: true,
	Extra:     []rune{'.', ',', '-', '_', ':', ';', '(', ')', '[', ']', '*', '#', '/', '\\', '!', '?', '¡', '¿', '"', '\'', '=', '&', '@', '+', '$', '%', '|', '~'},
	Maximum:   8000,
}

// otherNames admits the names people use for the place, one per line.
var otherNames = model.Permitted{Letters: true, Numbers: true, Spaces: true, Tilde: true, BreakLine: true,
	Extra: []rune{'.', ',', '-', '\''}, Minimum: 2, Maximum: 400}

// searchText admits the summary search engines show under the title: prose in one paragraph.
var searchText = model.Permitted{Letters: true, Numbers: true, Tilde: true, Spaces: true, BreakLine: true,
	Extra:   []rune{'.', ',', '-', '_', ':', ';', '(', ')', '$', '#', '!', '?', '¡', '¿', '"', '\'', '/', '&', '%', '+', '°', '«', '»', '–', '—', '·', '@'},
	Maximum: 2000}

// noticeTitle and noticeText admit the words of a notice. A line break in the message is drawn as one.
var noticeTitle = model.Permitted{Letters: true, Numbers: true, Tilde: true, Spaces: true,
	Extra: []rune{'.', ',', '-', ':', ';', '(', ')', '!', '?', '¡', '¿', '"', '\'', '/', '&', '%', '+', '°', '«', '»'}, Minimum: 2, Maximum: 100}

var noticeText = model.Permitted{Letters: true, Numbers: true, Tilde: true, Spaces: true, BreakLine: true,
	Extra: []rune{'.', ',', '-', '_', ':', ';', '(', ')', '!', '?', '¡', '¿', '"', '\'', '/', '&', '%', '+', '°', '«', '»', '–', '—', '@', '#', '$'}, Maximum: 600}

// webAddress admits a complete web address; one that does not start with https:// is never written on the site.
var webAddress = model.Permitted{Letters: true, Numbers: true,
	Extra: []rune{'.', '-', '_', '/', ':', '?', '=', '&', '%', '@', '!', '+', '~', '#', ','}, Minimum: 12, Maximum: 500}

// SettingsModel holds the public website configuration of one tenant: domain, theme, what search engines show and
// publish state. The page itself — hero headline included — is its sections (SectionModel). One row per tenant (like organization.ProfileModel).
// Publish on its screen writes publish_requested_at: the Update rule publishes then and records last_publication.
var SettingsModel = model.Definition{
	Name:               "public_site_settings",
	OneRecordPerTenant: true,
	Indexes:            []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:              model.Create | model.Read | model.Update,
	Rules: model.Rules{
		Create: model.HaveNoBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "domain", Type: input.Text(), Label: "Domain", Help: "Public domain without https://, e.g. example.com.", NotNull: true, Item: model.ItemLabel,
			Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'.', '-'}, Minimum: 3, Maximum: 120}},
		// What «Theme» offers is all it takes. Literals, here and in the colours: definitionc cannot read a constant of this package.
		{Name: "theme", Type: input.Select(fmt.KeyValue{Key: "landing", Value: "Landing: everything on one page"}), Label: "Theme", Help: "How the site is arranged on the screen.", NotNull: true, Item: model.ItemBadge},
		// What search engines show and check: written in the «Search engines» tab of the editor (ui.SearchPanel), so none
		// has an input of its own in the settings form.
		{Name: "known_as", Type: model.Text(), OmitEmpty: true, Permitted: otherNames}, // one name per line: OtherNames
		{Name: "meta_description", Type: model.Text(), OmitEmpty: true, Permitted: searchText},
		{Name: "google_verification", Type: model.Text(), OmitEmpty: true, // the code Google Search Console gives
			Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 10, Maximum: 100}},
		{Name: "maps_url", Type: model.Text(), OmitEmpty: true, Permitted: webAddress}, // the listing in Google Maps
		{Name: "instagram_url", Type: model.Text(), OmitEmpty: true, Permitted: webAddress},
		// Until its own are chosen, a site has the colours of the framework's theme (css.ColorPrimary, css.ColorAccent).
		{Name: "primary_color", Type: color.InputWithDefault("#654FF0"), Label: "Brand color", Help: "Main color of the site: buttons, icons and the footer take it. Press the square to choose it, or paste its code, e.g. #16a34a.", OmitEmpty: true},
		{Name: "accent_color", Type: color.InputWithDefault("#e8a33d"), Label: "Accent color", Help: "Second color, blended with the brand color in gradients.", OmitEmpty: true},
		{Name: "is_published", Type: input.Checkbox(), Label: "Published", Help: "Turn on to allow publishing the site."},
		{Name: "publish_requested_at", Type: model.NanoTime(), OmitEmpty: true},
		// When the site last went out, from which copy of the app and to which address: shown by «Publish» (ui.drawerFooter).
		{Name: "last_publication", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// SectionModel is one block of the public website: which template it uses (kind), its texts, its place in the page
// (position) and whether it is ready to publish or still a draft (is_visible). The page is drawn by walking the visible sections in position order, so adding a
// block is adding a row and choosing its template. Its photos are ImageModel rows.
var SectionModel = model.Definition{
	Name:    "public_site_section",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "kind", Type: input.Select(), Label: "Section type", Help: "The ready-made template this section uses.", NotNull: true, Item: model.ItemBadge},
		{Name: "title", Type: input.Text(), Label: "Title", NotNull: true, Item: model.ItemLabel,
			Permitted: model.Permitted{Letters: true, Tilde: true, Numbers: true, Spaces: true, Extra: []rune{'.', ',', '-', '!', '?', ':', '(', ')'}, Minimum: 1, Maximum: 120}},
		{Name: "subtitle", Type: input.Textarea(), Label: "Subtitle", OmitEmpty: true, Item: model.ItemDescription, Permitted: subtitleText},
		{Name: "body", Type: input.Textarea(), Label: "Content", Help: "Optional Markdown text for about or custom sections.", OmitEmpty: true, Permitted: markdownBody},
		{Name: "position", Type: model.Int(), OmitEmpty: true}, // the editor moves sections up and down (view.WithManualOrder)
		{Name: "is_visible", Type: input.Checkbox(), Label: "Ready to publish", Help: "Until you tick it, the section is a draft: it shows only in this editor and does not go out with the site. Untick it to take a section off the site for a while without losing its text or its photos."},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// ImageModel is one photo of a section, dropped on the section's own form: the slides of a hero, the picture beside an
// about text. Photos show in the order they were added; a file is kept only when its row is created, so changing a
// photo is deleting it and adding another.
var ImageModel = model.Definition{
	Name:    "public_site_image",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Delete,
	Rules: model.Rules{
		Create: model.HaveNoBusinessRule,
		Read:   model.AddMyBusinessRule,
		Delete: model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "section_id", Type: model.Text(), Ref: &SectionModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "file", Type: input.ImageFile(4 << 20), Label: "Photos", Help: "PNG, JPEG or WebP up to 4 MB. Wide photos fill a hero best.", Item: model.ItemLabel},
		{Name: "file_type", Type: model.Text(), ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// NoticeModel is something the place wants its visitors to know before anything else: a campaign, a change of address.
// The site shows it in the window it opens with, from show_from to show_until. The closed days need none: they come
// from the calendar (PublicHoliday). It goes out as soon as it is saved, like every fact.
var NoticeModel = model.Definition{
	Name:    "public_site_notice",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "title", Type: input.Text(), Label: "Title", NotNull: true, Item: model.ItemLabel, Permitted: noticeTitle},
		{Name: "message", Type: input.Textarea(), Label: "Message", OmitEmpty: true, Permitted: noticeText},
		{Name: "show_from", Type: input.Date(), Label: "Shown from", NotNull: true},
		{Name: "show_until", Type: input.Date(), Label: "Shown until", Help: "The last day visitors see it. The next day it leaves the site by itself.", NotNull: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// NoticeImageModel is the photo of a notice, dropped on the notice's own form; the site shows the first one.
var NoticeImageModel = model.Definition{
	Name:    "public_site_notice_image",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Delete,
	Rules: model.Rules{
		Create: model.HaveNoBusinessRule,
		Read:   model.AddMyBusinessRule,
		Delete: model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "notice_id", Type: model.Text(), Ref: &NoticeModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "file", Type: input.ImageFile(4 << 20), Label: "Photo (optional)", Help: "PNG, JPEG or WebP up to 4 MB. It takes the top of the notice.", Item: model.ItemLabel},
		{Name: "file_type", Type: model.Text(), ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// PublishedSiteModel is what the site last went out with, one row per tenant: a fact that changes later is put on top of
// it, so the texts and photos nobody has published yet stay where they are (publishFacts). It is the module's own
// memory: no operation reads or writes it.
var PublishedSiteModel = model.Definition{
	Name:    "public_site_published",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "tenant_id", Type: model.Text()},
		{Name: "content", Type: model.Text()}, // storedSite as JSON
		{Name: "published_at", Type: model.NanoTime()},
	},
}

// PendingChangeModel records each change in a public table (settings, sections, photos, notices, or any module entity
// declaring PublicKind) until the site goes out with it. WatchPublicModules writes the rows. A fact (on_save: its entity
// declares PublishedOnSave) goes out by itself once approved: at once when whoever saved it may publish, else when
// somebody who may writes approved_at. Any other change waits for Publish.
var PendingChangeModel = model.Definition{
	Name:    "public_site_pending_change",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Read | model.Update,
	Rules: model.Rules{
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "module_name", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "entity_name", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "section_kind", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "record_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "record_label", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel, ServerOnly: true},
		{Name: "change_kind", Type: model.Text(), NotNull: true, Item: model.ItemBadge, ServerOnly: true},
		{Name: "changed_by", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "changed_at", Type: model.NanoTime(), NotNull: true, ServerOnly: true},
		{Name: "on_save", Type: model.Bool(), ServerOnly: true},
		{Name: "approved_at", Type: model.NanoTime(), OmitEmpty: true},
		{Name: "approved_by", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
	},
}

// Definition is the module declaration mounted by appkit.App.Modules.
//
//	appkit.App{Modules: []model.ModuleDefinition{publicsite.Definition /* , … */}}
var Definition = model.ModuleDefinition{
	Name:     "publicsite",
	Entities: []model.Definition{SettingsModel, SectionModel, ImageModel, NoticeModel, NoticeImageModel, PendingChangeModel},
}

// Domain errors.
const (
	ErrNoDB               model.Invalid  = "publicsite: database is required"
	ErrNoIDs              model.Invalid  = "publicsite: id generator is required"
	ErrNoTenant           model.Invalid  = "publicsite: tenant is required"
	ErrNoPublisher        model.Invalid  = "publicsite: this copy of the app has no destination to publish the site to"
	ErrNotPublished       model.Invalid  = "publicsite: turn on Published before publishing the site"
	ErrInvalidSectionKind model.Invalid  = "publicsite: unsupported section type"
	ErrSectionHasImages   model.Conflict = "publicsite: delete the photos of this section before deleting it"
	ErrNoticeHasImages    model.Conflict = "publicsite: delete the photo of this notice before deleting it"
	ErrNoticeEndsFirst    model.Invalid  = "publicsite: the last day of a notice cannot be before the first"
	ErrNotAnApproval      model.Invalid  = "publicsite: an unpublished change can only be approved"
	ErrGoesWithPublish    model.Conflict = "publicsite: this change goes out with Publish, together with the others"
	// ErrSiteOwnedByAnotherCopy is what a SitePublisher returns when another copy of the app publishes the
	// destination: only one copy publishes a site, so a copy with demonstration data never replaces the real one.
	ErrSiteOwnedByAnotherCopy model.Conflict = "publicsite: another copy of the app publishes this site; take it over before publishing from here"
)
