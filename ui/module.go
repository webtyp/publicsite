// Package ui is the browser side of webtyp.com/publicsite: a single «Website» screen pairing the live DOM preview
// with a collapsible floating right-hand editor drawer (sections + notices + site settings + search engines + publish).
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
	SearchLabel   lang.Text = "Search engines"
	NoticesLabel  lang.Text = "Notices"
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
	textLastPublication   lang.Text = "Last publication"
	textPendingAdded      lang.Text = "Added"
	textPendingUpdated    lang.Text = "Updated"
	textPendingRemoved    lang.Text = "Removed"
	textManagedExternally lang.Text = "Items in this section come from their own module; here you can edit its heading and order."
	textPickSection       lang.Text = "Press a section of the site, or pick it in the list, to edit it."
	textDraft             lang.Text = "Draft"
	textAddSection        lang.Text = "Add section"
	textAddNotice         lang.Text = "Add notice"
	textClosedDays        lang.Text = "Closed days"
	textFromCalendar      lang.Text = "They come from the calendar by themselves: change them there."
	textShownNow          lang.Text = "Shown now"
	textShownFrom         lang.Text = "Shown from day"
	textNoticeOver        lang.Text = "No longer shown"
	textWaitsApproval     lang.Text = "Waiting for approval"
	textGoesByItself      lang.Text = "It goes out by itself"
	textApprove           lang.Text = "Approve"
	textFactsPublished    lang.Text = "The website already shows the change"
	textFactsWaiting      lang.Text = "Saved. The website will show it when somebody who may publish approves it"
	textFactsFailed       lang.Text = "Saved. The website did not answer: it will be tried again by itself"
	textSettingsMissing   lang.Text = "Save the site settings before publishing"
)

// Texts of the «Search engines» tab.
const (
	textLooksInGoogle lang.Text = "This is how it would look in Google"
	textOtherNames    lang.Text = "What other names do people search it by?"
	textAddName       lang.Text = "add a name"
	textRemove        lang.Text = "Remove"
	textUnderTitle    lang.Text = "Text under the title"
	textLengthFine    lang.Text = "letters. Google usually cuts near 155."
	textLengthLong    lang.Text = "letters. Google usually cuts near 155: shorten it a little."
	textAllReady      lang.Text = "Is everything ready?"
	textDone          lang.Text = "Done"
	textMissing       lang.Text = "Missing"
	textHowTo         lang.Text = "How to do it"
	textChange        lang.Text = "Change"
	textNotValid      lang.Text = "is not complete: copy it again"

	textCheckTitle     lang.Text = "Name and city in the title"
	textCheckPlace     lang.Text = "Address, phone and opening hours"
	textCheckSitemap   lang.Text = "Site map for search engines"
	textCheckGoogle    lang.Text = "Tell Google the site exists"
	textCheckMaps      lang.Text = "Google Maps listing with this site"
	textCheckInstagram lang.Text = "Link to the site from Instagram"

	textGoogleCode    lang.Text = "Google code"
	textMapsLink      lang.Text = "Link of the listing in Google Maps"
	textInstagramLink lang.Text = "Address of the Instagram profile"

	stepWriteCity     lang.Text = "Write the name and the city of the place in the Organization screen."
	stepWritePlace    lang.Text = "Write the address and the phone in the Organization screen, and the hours in the Opening hours screen."
	stepWriteDomain   lang.Text = "Write the domain of the site in the Site settings tab."
	stepOpenConsole   lang.Text = "Open this page with the Google account of the place:"
	stepAddSite       lang.Text = "Choose «URL prefix» and write"
	stepCopyCode      lang.Text = "Choose «HTML tag», copy it and paste it here:"
	stepPublishVerify lang.Text = "Press Publish here, and then «Verify» in Google."
	stepSendSitemap   lang.Text = "In Google, open «Sitemaps» and send"
	stepOpenBusiness  lang.Text = "Open this page with the Google account of the place, and claim its listing or create it:"
	stepSameData      lang.Text = "Write the same name, address, phone and hours as on this site."
	stepWebsiteThere  lang.Text = "As the website, write"
	stepCopyMaps      lang.Text = "In Google Maps, open the listing, press «Share», copy the link and paste it here:"
	stepOpenInstagram lang.Text = "In Instagram, open the profile of the place, press «Edit profile» and then «Links»."
	stepCopyInstagram lang.Text = "Save it, and paste here the address of the profile:"
)

const (
	descSite     lang.Text = "Preview, edit sections, review unpublished changes and publish the website."
	descNotices  lang.Text = "What visitors read first when they enter the site."
	descSettings lang.Text = "Domain, theme, colors and publish state of the site."
)
