// Package ui is the browser side of webtyp.com/publicsite: a single «Website» screen pairing the live DOM preview
// with a collapsible floating right-hand editor drawer (sections + site settings + publish).
package ui

import (
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/publicsite"
)

// Screen identifier for config.Browser.Menu.
const (
	SiteID = "publicsite.site"
)

// Screen and drawer tab labels.
const (
	SiteLabel     lang.Text = "Website"
	SettingsLabel lang.Text = "Site settings"
	SectionsLabel lang.Text = "Sections"
	textEdit      lang.Text = "Edit"
)

// sectionTemplates is what «Section type» offers: one entry per template publicsite draws (publicsite.SectionHero…).
var sectionTemplates = []fmt.KeyValue{
	{Key: publicsite.SectionHero, Value: string(templateHero)},
	{Key: publicsite.SectionAbout, Value: string(templateAbout)},
	{Key: publicsite.SectionServices, Value: string(templateServices)},
	{Key: publicsite.SectionTeam, Value: string(templateTeam)},
	{Key: publicsite.SectionHours, Value: string(templateHours)},
	{Key: publicsite.SectionCustom, Value: string(templateCustom)},
}

// Template names shown in «Section type».
const (
	templateHero     lang.Text = "Cover with photos"
	templateAbout    lang.Text = "Story with photo"
	templateServices lang.Text = "Services"
	templateTeam     lang.Text = "Team"
	templateHours    lang.Text = "Hours and contact"
	templateCustom   lang.Text = "Free text"
)

// Texts of the Publish button, pending-changes strip, and click-to-edit external hint.
const (
	textPublish           lang.Text = "Publish"
	textPublishing        lang.Text = "Publishing the site…"
	textPublished         lang.Text = "Site published"
	textPendingChanges    lang.Text = "Unpublished changes"
	textPendingAdded      lang.Text = "Added"
	textPendingUpdated    lang.Text = "Updated"
	textPendingRemoved    lang.Text = "Removed"
	textManagedExternally lang.Text = "Items in this section come from their own module; here you can edit its heading and order."
)

const (
	descSite     lang.Text = "Preview, edit sections, review unpublished changes and publish the website."
	descSettings lang.Text = "Domain, theme, SEO summary and publish state of the site."
)
