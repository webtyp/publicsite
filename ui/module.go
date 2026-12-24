// Package ui is the browser side of webtyp.com/publicsite: the screens where an app previews and configures its
// public website (domain, theme, SEO copy, publish toggle) and the ordered sections shown on the landing page.
package ui

import (
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/publicsite"
)

// Screen identifiers for config.Browser.Menu.
const (
	PreviewID  = "publicsite.preview"
	SettingsID = "publicsite.settings"
	SectionsID = "publicsite.sections"
)

// Screen labels shown in the navigation menu.
const (
	PreviewLabel  lang.Text = "Site preview"
	SettingsLabel lang.Text = "Public site"
	SectionsLabel lang.Text = "Site sections"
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

// Texts of the Publish button on the settings screen.
const (
	textPublish    lang.Text = "Publish"
	textPublishing lang.Text = "Publishing the site…"
	textPublished  lang.Text = "Site published"
)

const (
	descPreview  lang.Text = "Live preview of the public website generated from your settings, sections and public module data."
	descSettings lang.Text = "Domain, theme, SEO summary and publish state of the public website."
	descSections lang.Text = "Sections shown on the public website and their display order."
)
