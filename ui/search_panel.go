package ui

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/publicsite"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameSearchPanel is the widget identity of the «Search engines» tab of the editor.
const NameSearchPanel = widget.Name("publicsite-search")

const (
	PartSearchBlock  = widget.Part("block")  // one question of the tab: its heading and what answers it
	PartSearchTitle  = widget.Part("title")  // the heading of a block
	PartResult       = widget.Part("result") // the site as a search shows it
	PartResultSite   = widget.Part("result-site")
	PartResultLogo   = widget.Part("result-logo")
	PartResultOrigin = widget.Part("result-origin")
	PartResultLink   = widget.Part("result-link")
	PartResultText   = widget.Part("result-text")
	PartNames        = widget.Part("names")
	PartNameList     = widget.Part("name-list")
	PartName         = widget.Part("name")
	PartNameRemove   = widget.Part("name-remove")
	PartNote         = widget.Part("note")
	PartChecks       = widget.Part("checks")
	PartCheck        = widget.Part("check")
	PartCheckHead    = widget.Part("check-head")
	PartCheckDone    = widget.Part("check-done")
	PartCheckMissing = widget.Part("check-missing")
	PartCheckText    = widget.Part("check-text")
	PartCheckHow     = widget.Part("check-how")
	PartGuide        = widget.Part("guide")
	PartGuideLink    = widget.Part("guide-link")
	PartGuideAnswer  = widget.Part("guide-answer") // a step that ends in the box where its answer goes
)

var (
	clsSearchBlock  = NameSearchPanel.Class(PartSearchBlock)
	clsSearchTitle  = NameSearchPanel.Class(PartSearchTitle)
	clsResult       = NameSearchPanel.Class(PartResult)
	clsResultSite   = NameSearchPanel.Class(PartResultSite)
	clsResultLogo   = NameSearchPanel.Class(PartResultLogo)
	clsResultOrigin = NameSearchPanel.Class(PartResultOrigin)
	clsResultLink   = NameSearchPanel.Class(PartResultLink)
	clsResultText   = NameSearchPanel.Class(PartResultText)
	clsNames        = NameSearchPanel.Class(PartNames)
	clsNameList     = NameSearchPanel.Class(PartNameList)
	clsName         = NameSearchPanel.Class(PartName)
	clsNameRemove   = NameSearchPanel.Class(PartNameRemove)
	clsNote         = NameSearchPanel.Class(PartNote)
	clsChecks       = NameSearchPanel.Class(PartChecks)
	clsCheck        = NameSearchPanel.Class(PartCheck)
	clsCheckHead    = NameSearchPanel.Class(PartCheckHead)
	clsCheckDone    = NameSearchPanel.Class(PartCheckDone)
	clsCheckMissing = NameSearchPanel.Class(PartCheckMissing)
	clsCheckText    = NameSearchPanel.Class(PartCheckText)
	clsCheckHow     = NameSearchPanel.Class(PartCheckHow)
	clsGuide        = NameSearchPanel.Class(PartGuide)
	clsGuideAnswer  = NameSearchPanel.Class(PartGuideAnswer)
	clsGuideLink    = NameSearchPanel.Class(PartGuideLink)

	clsInput    = widget.NameField.Class(widget.PartInput)
	clsTextarea = widget.NameField.Class(widget.PartTextarea)
)

// SearchPanel is the «Search engines» tab: how the site looks in a search while it is written, the names people use for
// the place, the text under the title, and what is still missing for the site to be found. Each answer is saved when
// the person leaves it, like any other field of the app.
type SearchPanel struct {
	dom.Element
	settings view.Presenter
	notifier view.Notifier

	snap  publicsite.Snapshot // what the preview drew last, with the settings saved in it
	shown bool                // snap holds the site already
	title *dom.SignalString   // the search result
	site  *dom.SignalString
	host  *dom.SignalString
	logo  *dom.SignalString
	text  *dom.SignalString // the description, as typed so far
	lead  *dom.SignalString // what a search shows while there is no description
	names *dom.SignalNodes
	added *dom.SignalString // the name being typed

	google    *dom.SignalString // the three answers of the guides, as typed so far
	maps      *dom.SignalString
	instagram *dom.SignalString

	titled   *dom.SignalBool // what is ready
	located  *dom.SignalBool
	mapped   *dom.SignalBool
	verified *dom.SignalBool
	listed   *dom.SignalBool
	linked   *dom.SignalBool
}

// WidgetName identifies the panel for widgetstyle.
func (p *SearchPanel) WidgetName() widget.Name { return NameSearchPanel }

// WidgetKind classifies the panel: its answers are typed.
func (p *SearchPanel) WidgetKind() widget.Kind { return widget.Form }

// UseNotifier lets the panel say why an answer was not saved.
func (p *SearchPanel) UseNotifier(n view.Notifier) { p.notifier = n }

// NewSearchPanel creates the tab; settings is the presenter that saves the site settings.
func NewSearchPanel(settings view.Presenter) *SearchPanel {
	p := &SearchPanel{
		settings: settings,
		title:    dom.NewString(""), site: dom.NewString(""), host: dom.NewString(""), logo: dom.NewString(""),
		text: dom.NewString(""), lead: dom.NewString(""), names: dom.NewNodes(), added: dom.NewString(""),
		google: dom.NewString(""), maps: dom.NewString(""), instagram: dom.NewString(""),
		titled: dom.NewBool(false), located: dom.NewBool(false), mapped: dom.NewBool(false),
		verified: dom.NewBool(false), listed: dom.NewBool(false), linked: dom.NewBool(false),
	}
	p.Element = *html.Div().Set(NameSearchPanel.Root().AsAttr()).Child(
		p.block(textLooksInGoogle, p.result()),
		p.block(textOtherNames, p.nameList()),
		p.block(textUnderTitle, p.description()...),
		p.block(textAllReady, p.checks()),
	)
	return p
}

// block is one question of the tab.
func (p *SearchPanel) block(title lang.Text, answer ...dom.Component) *dom.Element {
	return html.Section().Set(clsSearchBlock.AsAttr()).
		Child(html.H3().Set(clsSearchTitle.AsAttr()).Text(lang.Translate(title).String())).
		Child(answer...)
}

// result draws the site as a search lists it, with what is typed so far.
func (p *SearchPanel) result() *dom.Element {
	noLogo := dom.DeriveBool(func() bool { return p.logo.Get() == "" })
	return html.Div().Set(clsResult.AsAttr()).Child(
		html.Div().Set(clsResultSite.AsAttr()).Child(
			dom.NewElement("img").NoCloseTag().Set(clsResultLogo.AsAttr()).Attr("alt", "").
				BindAttr("src", p.logo).BindState(widget.Hidden, noLogo),
			html.Div().Set(clsResultOrigin.AsAttr()).Child(
				html.Span().BindText(p.site),
				html.Small().BindTextFunc(func() string { return httpsPrefix + p.host.Get() }),
			),
		),
		html.P().Set(clsResultLink.AsAttr()).BindText(p.title),
		html.P().Set(clsResultText.AsAttr()).BindTextFunc(p.shownText),
	)
}

// shownText is the text under the title: the one typed so far, or what a search takes from the page without it.
func (p *SearchPanel) shownText() string {
	typed, lead := p.text.Get(), p.lead.Get() // both read, or a change of one is missed
	if typed == "" {
		typed = lead
	}
	return cutForSearch(typed)
}

// nameList holds the names people use for the place and the box that adds one.
func (p *SearchPanel) nameList() *dom.Element {
	add := lang.Translate(textAddName).String()
	return html.Div().Set(clsNames.AsAttr()).Child(
		html.Div().Set(clsNameList.AsAttr()).BindChildren(p.names),
		html.Input("text").Set(clsInput.AsAttr()).Attr("placeholder", "+ "+add).Attr("aria-label", add).
			Bind(p.added).
			OnInput(func(e dom.Event) { p.added.Set(e.TargetValue()) }).
			OnKeyDown(func(e dom.KeyEvent) {
				if e.Key() == dom.KeyEnter {
					e.PreventDefault()
					p.addName()
				}
			}).
			OnBlur(func(dom.Event) { p.addName() }),
	)
}

func (p *SearchPanel) description() []dom.Component {
	return []dom.Component{
		dom.NewElement("textarea").Set(clsInput.AsAttr()).Set(clsTextarea.AsAttr()).
			Attr("aria-label", lang.Translate(textUnderTitle).String()).
			Bind(p.text).
			OnInput(func(e dom.Event) { p.text.Set(e.TargetValue()) }).
			OnBlur(func(dom.Event) {
				p.save(publicsite.Settings_.MetaDescription, p.snap.Settings.MetaDescription, fmt.TrimSpace(p.text.Get()))
			}),
		html.P().Set(clsNote.AsAttr()).BindTextFunc(func() string { return lengthNote(p.text.Get()) }),
	}
}

// checks lists what makes the site easy to find: ✓ is done, ! tells how to do it.
func (p *SearchPanel) checks() *dom.Element {
	google := func() dom.Component {
		return p.answer(textGoogleCode, p.google, publicsite.Settings_.GoogleVerification,
			func() string { return p.snap.Settings.GoogleVerification }, verificationCode)
	}
	maps := func() dom.Component {
		return p.answer(textMapsLink, p.maps, publicsite.Settings_.MapsUrl,
			func() string { return p.snap.Settings.MapsUrl }, completeAddress)
	}
	instagram := func() dom.Component {
		return p.answer(textInstagramLink, p.instagram, publicsite.Settings_.InstagramUrl,
			func() string { return p.snap.Settings.InstagramUrl }, completeAddress)
	}
	return html.Ul().Set(clsChecks.AsAttr()).Child(
		p.check(textCheckTitle, p.titled, guide{steps: []step{{text: stepWriteCity}}}),
		p.check(textCheckPlace, p.located, guide{steps: []step{{text: stepWritePlace}}}),
		p.check(textCheckSitemap, p.mapped, guide{steps: []step{{text: stepWriteDomain}}}),
		p.check(textCheckGoogle, p.verified, guide{steps: []step{
			{text: stepOpenConsole, link: "https://search.google.com/search-console", linkText: "Google Search Console"},
			{text: stepAddSite, site: true},
			{text: stepCopyCode, answer: google},
			{text: stepPublishVerify},
			{text: stepSendSitemap, literal: "sitemap.xml"},
		}}),
		p.check(textCheckMaps, p.listed, guide{steps: []step{
			{text: stepOpenBusiness, link: "https://business.google.com", linkText: "Google Business Profile"},
			{text: stepSameData},
			{text: stepWebsiteThere, site: true},
			{text: stepCopyMaps, answer: maps},
		}}),
		p.check(textCheckInstagram, p.linked, guide{steps: []step{
			{text: stepOpenInstagram},
			{text: stepWebsiteThere, site: true},
			{text: stepCopyInstagram, answer: instagram},
		}}),
	)
}

// guide is how to do one thing of the list, step by step.
type guide struct{ steps []step }

// step is one instruction: its text, then at most a link to open, the address of the site, a word to type as it is, or
// the box where the answer goes.
type step struct {
	text     lang.Text
	link     string
	linkText string
	site     bool
	literal  string
	answer   func() dom.Component
}

// check is one line of the list. Its guide unfolds, and stays there once done when it holds an answer to correct.
func (p *SearchPanel) check(title lang.Text, done *dom.SignalBool, g guide) *dom.Element {
	missing := dom.DeriveBool(func() bool { return !done.Get() })
	steps := html.Ol().Set(clsGuide.AsAttr())
	answered := false
	for i, s := range g.steps {
		number := ""
		if len(g.steps) > 1 {
			number = fmt.Sprint(i+1) + ". "
		}
		item := html.Li().Text(number + lang.Translate(s.text).String() + " ")
		switch {
		case s.link != "":
			item.Child(html.A(s.link).Set(clsGuideLink.AsAttr()).Attr("target", "_blank").Attr("rel", "noopener").Text(s.linkText))
		case s.site:
			item.Child(html.Strong().BindTextFunc(func() string { return httpsPrefix + p.host.Get() }))
		case s.literal != "":
			item.Child(html.Strong().Text(s.literal))
		case s.answer != nil:
			answered = true
			item.Set(clsGuideAnswer.AsAttr()).Child(s.answer())
		}
		steps.Child(item)
	}
	how := html.Span().Set(clsCheckHow.AsAttr())
	if answered {
		how.BindTextFunc(func() string {
			if done.Get() {
				return lang.Translate(textChange).String()
			}
			return lang.Translate(textHowTo).String()
		})
	} else {
		how.Text(lang.Translate(textHowTo).String()).BindState(widget.Hidden, done)
		steps.BindState(widget.Hidden, done)
	}
	return html.Li().Set(clsCheck.AsAttr()).Child(html.Details().Child(
		html.Summary().Set(clsCheckHead.AsAttr()).Child(
			mark("✓", textDone).Set(clsCheckDone.AsAttr()).BindState(widget.Hidden, missing),
			mark("!", textMissing).Set(clsCheckMissing.AsAttr()).BindState(widget.Hidden, done),
			html.Span().Set(clsCheckText.AsAttr()).Text(lang.Translate(title).String()),
			how,
		),
		steps,
	))
}

// mark is the sign before a line of the list, with the word a screen reader says for it.
func mark(sign string, meaning lang.Text) *dom.Element {
	return html.Span().Attr("role", "img").Attr("aria-label", lang.Translate(meaning).String()).Text(sign)
}

// answer is the box inside a guide where the person pastes what the other site gave them; clean keeps the part of it
// that is stored, and "" when it is not that.
func (p *SearchPanel) answer(label lang.Text, typed *dom.SignalString, field string, saved func() string, clean func(string) string) *dom.Element {
	name := lang.Translate(label).String()
	return html.Input("text").Set(clsInput.AsAttr()).Attr("placeholder", name).Attr("aria-label", name).
		Bind(typed).
		OnInput(func(e dom.Event) { typed.Set(e.TargetValue()) }).
		OnBlur(func(dom.Event) {
			pasted := fmt.TrimSpace(typed.Get())
			value := clean(pasted)
			if value == "" && pasted != "" {
				p.refuse(fmt.Err(string(label), string(textNotValid)))
				return
			}
			typed.Set(value)
			p.save(field, saved(), value)
		})
}

// show follows the preview: snap is the site as it draws it now. What the person is typing is kept: an answer is
// replaced only when what is saved changed.
func (p *SearchPanel) show(snap publicsite.Snapshot) {
	before, first := p.snap.Settings, !p.shown
	p.snap, p.shown = snap, true
	now := snap.Settings

	p.title.Set(publicsite.SearchTitle(snap))
	p.site.Set(publicsite.SiteName(snap))
	p.host.Set(now.Domain)
	p.logo.Set(snap.Brand.LogoURL)
	follow(p.text, before.MetaDescription, now.MetaDescription, first)
	p.lead.Set(publicsite.SearchDescription(snap))
	follow(p.google, before.GoogleVerification, now.GoogleVerification, first)
	follow(p.maps, before.MapsUrl, now.MapsUrl, first)
	follow(p.instagram, before.InstagramUrl, now.InstagramUrl, first)
	p.showNames(now.OtherNames())

	p.titled.Set(snap.Brand.Name != "" && snap.Brand.City != "")
	p.located.Set(snap.Brand.Address != "" && snap.Brand.Phone != "" && len(snap.Hours) > 0)
	p.mapped.Set(now.Domain != "")
	p.verified.Set(now.GoogleVerification != "")
	p.listed.Set(now.MapsUrl != "")
	p.linked.Set(now.InstagramUrl != "")
}

func follow(typed *dom.SignalString, before, now string, first bool) {
	if first || before != now {
		typed.Set(now)
	}
}

func (p *SearchPanel) showNames(names []string) {
	chips := make([]*dom.Element, 0, len(names))
	for _, name := range names {
		chips = append(chips, html.Span().Key(name).Set(clsName.AsAttr()).Text(name).Child(
			html.Button().Set(clsNameRemove.AsAttr()).Attr("type", "button").
				Attr("aria-label", lang.Translate(textRemove).String()+": "+name).Text("×").
				OnClick(func(dom.Event) { p.removeName(name) })))
	}
	p.names.Set(chips)
}

func (p *SearchPanel) addName() {
	added := fmt.TrimSpace(p.added.Get())
	p.added.Set("")
	if added == "" {
		return
	}
	names := p.snap.Settings.OtherNames()
	for _, name := range names {
		if fmt.ToLower(name) == fmt.ToLower(added) {
			return
		}
	}
	p.saveNames(append(names, added))
}

func (p *SearchPanel) removeName(removed string) {
	var kept []string
	for _, name := range p.snap.Settings.OtherNames() {
		if name != removed {
			kept = append(kept, name)
		}
	}
	p.saveNames(kept)
}

func (p *SearchPanel) saveNames(names []string) {
	p.save(publicsite.Settings_.KnownAs, p.snap.Settings.KnownAs, fmt.Convert(names).Join("\n").String())
}

// save stores one answer when it changed. The preview redraws when it is confirmed, and show follows it.
func (p *SearchPanel) save(field, saved, value string) {
	if value == saved {
		return
	}
	updater, ok := p.settings.(view.Updater)
	if p.snap.Settings.Id == "" || !ok {
		p.refuse(fmt.Err(string(textSettingsMissing)))
		return
	}
	next := p.snap.Settings
	switch field {
	case publicsite.Settings_.KnownAs:
		next.KnownAs = value
	case publicsite.Settings_.MetaDescription:
		next.MetaDescription = value
	case publicsite.Settings_.GoogleVerification:
		next.GoogleVerification = value
	case publicsite.Settings_.MapsUrl:
		next.MapsUrl = value
	case publicsite.Settings_.InstagramUrl:
		next.InstagramUrl = value
	}
	updater.Update([]string{next.Id}, &next, []string{field}, func(err error) {
		if err != nil {
			p.refuse(err)
		}
	})
}

func (p *SearchPanel) refuse(err error) {
	if p.notifier != nil {
		p.notifier.Notify(msgtype.Error, err.Error(), view.Auto())
	}
}

const httpsPrefix = "https://"

// completeAddress is a web address with its https://, which people leave out; "" when it is not one.
func completeAddress(pasted string) string {
	if fmt.HasPrefix(pasted, "http://") {
		pasted = fmt.TrimPrefix(pasted, "http://")
	}
	pasted = fmt.TrimPrefix(pasted, httpsPrefix)
	if pasted == "" || !fmt.Contains(pasted, ".") || fmt.Contains(pasted, " ") || fmt.Contains(pasted, ":") {
		return ""
	}
	return httpsPrefix + pasted
}

// verificationCode is the code inside what Google gives to copy, a whole <meta … content="code"> tag, or the code
// alone; "" when there is none.
func verificationCode(pasted string) string {
	const before = "content="
	if at := fmt.Index(pasted, before); at >= 0 {
		pasted = pasted[at+len(before):]
		if pasted == "" {
			return ""
		}
		quote := pasted[:1]
		pasted = pasted[1:]
		end := fmt.Index(pasted, quote)
		if end < 0 {
			return ""
		}
		pasted = pasted[:end]
	}
	for _, r := range pasted {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_'
		if !letter {
			return ""
		}
	}
	return pasted
}

// cutForSearch is the text as a search shows it: a long one ends at a whole word near the limit.
func cutForSearch(text string) string {
	letters := []rune(text)
	if len(letters) <= publicsite.SearchDescriptionLength {
		return text
	}
	end := publicsite.SearchDescriptionLength
	for end > 0 && letters[end] != ' ' {
		end--
	}
	if end == 0 {
		end = publicsite.SearchDescriptionLength
	}
	return string(letters[:end]) + " …"
}

func lengthNote(text string) string {
	n := len([]rune(text))
	note := textLengthFine
	if n > publicsite.SearchDescriptionLength {
		note = textLengthLong
	}
	return fmt.Sprint(n) + " " + lang.Translate(note).String()
}
