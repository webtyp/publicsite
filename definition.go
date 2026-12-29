package publicsite

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// Theme names supported by publicsite.
const (
	ThemeLanding = "landing"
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
)

// Change kinds stored in PendingChange.ChangeKind.
const (
	ChangeAdded   = "added"
	ChangeUpdated = "updated"
	ChangeRemoved = "removed"
)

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

// hexColor admits a colour written as #RRGGBB and nothing else, so a value lands in the site's stylesheet as a colour
// and never as CSS of its own.
var hexColor = model.Permitted{Numbers: true, Extra: []rune{'#', 'a', 'b', 'c', 'd', 'e', 'f', 'A', 'B', 'C', 'D', 'E', 'F'},
	StartWith: &model.Permitted{Extra: []rune{'#'}}, Minimum: 7, Maximum: 7}

// SettingsModel holds the public website configuration of one tenant: domain, theme, SEO description and publish
// state. The page itself — hero headline included — is its sections (SectionModel). One row per tenant (like organization.ProfileModel).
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
		{Name: "theme", Type: input.Text(), Label: "Theme", Help: "Visual theme package name (default: landing).", NotNull: true, Item: model.ItemBadge,
			Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 2, Maximum: 40}},
		{Name: "known_as", Type: input.Text(), Label: "Also known as", Help: "Another name people use for the place, e.g. what the city calls it: shown under the name in the site header and given to search engines, so a search for either name finds the site.", OmitEmpty: true,
			Permitted: model.Permitted{Letters: true, Numbers: true, Spaces: true, Tilde: true, Extra: []rune{'.', ',', '-', '\''}, Minimum: 2, Maximum: 80}},
		{Name: "meta_description", Type: input.Textarea(), Label: "SEO description", Help: "Summary used by search engines, Open Graph previews and llms.txt.", OmitEmpty: true, Item: model.ItemDescription},
		{Name: "primary_color", Type: input.Text(), Label: "Brand color", Help: "Main color of the site as #RRGGBB, e.g. #16a34a: buttons, icons and the footer take it.", OmitEmpty: true,
			Permitted: hexColor},
		{Name: "accent_color", Type: input.Text(), Label: "Accent color", Help: "Second color as #RRGGBB, blended with the brand color in gradients.", OmitEmpty: true,
			Permitted: hexColor},
		{Name: "is_published", Type: input.Checkbox(), Label: "Published", Help: "Turn on to allow publishing the site."},
		{Name: "publish_requested_at", Type: model.NanoTime(), OmitEmpty: true},
		{Name: "last_publication", Type: input.Text(), Label: "Last publication", Help: "When the site last went out, from which copy of the app and to which address.", OmitEmpty: true, ServerOnly: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// SectionModel is one block of the public website: which template it uses (kind), its texts, its place in the page
// (position) and whether it shows. The page is drawn by walking the visible sections in position order, so adding a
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
		{Name: "subtitle", Type: input.Text(), Label: "Subtitle", OmitEmpty: true, Item: model.ItemDescription,
			Permitted: model.Permitted{Letters: true, Tilde: true, Numbers: true, Spaces: true, Extra: []rune{'.', ',', '-', '!', '?', ':', '(', ')'}, Minimum: 1, Maximum: 200}},
		{Name: "body", Type: input.Textarea(), Label: "Content", Help: "Optional Markdown text for about or custom sections.", OmitEmpty: true, Permitted: markdownBody},
		{Name: "position", Type: input.Number(), Label: "Order", Help: "Place of the section in the page: lower numbers go first.", OmitEmpty: true},
		{Name: "is_visible", Type: input.Checkbox(), Label: "Visible", Help: "Include this section on the site."},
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

// PendingChangeModel records each unpublished change in a public table (settings, sections, photos, or any module
// entity declaring PublicKind). Rows are written by WatchPublicModules and cleared when Publish succeeds.
var PendingChangeModel = model.Definition{
	Name:    "public_site_pending_change",
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Read,
	Rules: model.Rules{
		Read: model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "module_name", Type: model.Text(), NotNull: true},
		{Name: "entity_name", Type: model.Text(), NotNull: true},
		{Name: "section_kind", Type: model.Text(), OmitEmpty: true},
		{Name: "record_id", Type: model.Text(), OmitEmpty: true},
		{Name: "record_label", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
		{Name: "change_kind", Type: model.Text(), NotNull: true, Item: model.ItemBadge},
		{Name: "changed_by", Type: model.Text(), OmitEmpty: true},
		{Name: "changed_at", Type: model.NanoTime(), NotNull: true},
	},
}

// Definition is the module declaration mounted by appkit.App.Modules.
//
//	appkit.App{Modules: []model.ModuleDefinition{publicsite.Definition /* , … */}}
var Definition = model.ModuleDefinition{
	Name:     "publicsite",
	Entities: []model.Definition{SettingsModel, SectionModel, ImageModel, PendingChangeModel},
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
	// ErrSiteOwnedByAnotherCopy is what a SitePublisher returns when another copy of the app publishes the
	// destination: only one copy publishes a site, so a copy with demonstration data never replaces the real one.
	ErrSiteOwnedByAnotherCopy model.Conflict = "publicsite: another copy of the app publishes this site; take it over before publishing from here"
)
