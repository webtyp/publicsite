package ui

import (
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameDrawerFooter is the widget identity of the foot of the editor drawer.
const NameDrawerFooter = widget.Name("publicsite-footer")

const (
	PartPending        = widget.Part("pending")
	PartPendingSummary = widget.Part("pending-summary")
	PartPendingCount   = widget.Part("pending-count")
	PartPendingToggle  = widget.Part("pending-toggle") // ▴ opens the list, × closes it
	PartPendingList    = widget.Part("pending-list")
	PartPendingItem    = widget.Part("pending-item")
	PartPendingState   = widget.Part("pending-state") // why a change is still here, when Publish is not what it waits for
	PartApprove        = widget.Part("approve")
	PartPublish        = widget.Part("publish")
	PartLast           = widget.Part("last")
)

var (
	clsPending        = NameDrawerFooter.Class(PartPending)
	clsPendingSummary = NameDrawerFooter.Class(PartPendingSummary)
	clsPendingCount   = NameDrawerFooter.Class(PartPendingCount)
	clsPendingToggle  = NameDrawerFooter.Class(PartPendingToggle)
	clsPendingList    = NameDrawerFooter.Class(PartPendingList)
	clsPendingItem    = NameDrawerFooter.Class(PartPendingItem)
	clsPendingState   = NameDrawerFooter.Class(PartPendingState)
	clsApprove        = NameDrawerFooter.Class(PartApprove)
	clsPublish        = NameDrawerFooter.Class(PartPublish)
	clsLast           = NameDrawerFooter.Class(PartLast)
)

// drawerFooter is what acts on the site as a whole, always at the foot of the drawer: the unpublished changes,
// «Publish» and, in a quiet line under it, when and where the site last went out.
type drawerFooter struct {
	dom.Element
	caller   router.Caller
	pending  *pendingTracker
	changes  *dom.SignalNodes  // one line per unpublished change
	count    *dom.SignalString // how many; "" = none
	listed   *dom.SignalBool   // the person asked which ones
	running  *dom.SignalBool
	onSent   func()            // the site went out: read the settings again
	last     *dom.SignalString // Settings.LastPublication; "" = never published
	notifier view.Notifier
	approves bool // the person may approve what others saved
}

// WidgetName identifies the footer for widgetstyle.
func (f *drawerFooter) WidgetName() widget.Name { return NameDrawerFooter }

// WidgetKind classifies the footer as a region container.
func (f *drawerFooter) WidgetKind() widget.Kind { return widget.Region }

// DrawerFooterStyle names the footer for the build's stylesheet.
func DrawerFooterStyle() widget.Widget { return &drawerFooter{} }

func newDrawerFooter(d view.BrowserDeps, pending *pendingTracker, onSent func()) *drawerFooter {
	f := &drawerFooter{caller: d.Caller, approves: d.Can != nil && d.Can(model.ResourceOf(&publicsite.PendingChangeModel), model.Update), pending: pending, onSent: onSent, changes: dom.NewNodes(), count: dom.NewString(""), listed: dom.NewBool(false), running: dom.NewBool(false), last: dom.NewString("")}
	f.Element = *html.Div().Set(NameDrawerFooter.Root().AsAttr()).Child(
		f.waiting(),
		html.Button().Set(clsPublish.AsAttr()).Attr("type", "button").
			BindAttrBool("disabled", f.running).
			Text(lang.Translate(textPublish).String()).
			OnClick(func(dom.Event) { f.publish() }),
		html.P().Set(clsLast.AsAttr()).
			BindStateFunc(widget.Open, func() bool { return f.last.Get() != "" }).
			BindTextFunc(func() string { return lang.Translate(textLastPublication).String() + ": " + f.last.Get() }),
	)
	pending.onLoad = append(pending.onLoad, f.showChanges)
	f.hearFacts(d.Notices)
	return f
}

// hearFacts tells the person, on whatever screen they are, what became of the public fact they just saved.
func (f *drawerFooter) hearFacts(notices events.Subscriber) {
	if notices == nil {
		return
	}
	for _, n := range [...]struct {
		topic string
		kind  msgtype.Type
		text  lang.Text
	}{
		{publicsite.TopicFactsPublished, msgtype.Success, textFactsPublished},
		{publicsite.TopicFactsWaiting, msgtype.Info, textFactsWaiting},
		{publicsite.TopicFactsFailed, msgtype.Warning, textFactsFailed},
	} {
		notices.Subscribe(n.topic, func(events.Event) { f.tell(n.kind, lang.Translate(n.text).String()) })
	}
}

// UseNotifier lets publishing say how it went.
func (f *drawerFooter) UseNotifier(n view.Notifier) { f.notifier = n }

// waiting draws the unpublished changes: how many, and which ones when the person asks. The list opens over its button,
// so the button never moves: pressing the same place again closes it, and so do Esc and a press anywhere else.
func (f *drawerFooter) waiting() *dom.Element {
	return html.Div().Set(clsPending.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return f.count.Get() != "" }).
		OnPressOutside(func(dom.Event) { f.listed.Set(false) }).
		OnKeyDown(func(e dom.KeyEvent) {
			if e.Key() == dom.KeyEscape {
				f.listed.Set(false)
			}
		}).
		Child(
			html.Ul().Set(clsPendingList.AsAttr()).BindState(widget.Open, f.listed).BindChildren(f.changes),
			html.Button().Set(clsPendingSummary.AsAttr()).Attr("type", "button").
				BindAttrBool("aria-expanded", f.listed).
				OnClick(func(dom.Event) { f.listed.Toggle() }).
				Child(
					html.Span().Text(lang.Translate(textPendingChanges).String()),
					html.Span().Set(clsPendingCount.AsAttr()).BindText(f.count),
					html.Span().Set(clsPendingToggle.AsAttr()).Attr("aria-hidden", "true").BindTextFunc(func() string {
						if f.listed.Get() {
							return "×"
						}
						return "▴"
					}),
				),
		)
}

func (f *drawerFooter) showChanges(items publicsite.PendingChangeList) {
	lines := make([]*dom.Element, 0, len(items))
	for _, item := range items {
		if item != nil {
			lines = append(lines, f.pendingLine(item))
		}
	}
	f.changes.Set(lines)
	if len(lines) == 0 {
		f.count.Set("")
		f.listed.Set(false)
		return
	}
	f.count.Set(fmt.Sprint(len(lines)))
}

// pendingLine is one unpublished change. A fact does not wait for «Publish»: the line says what it waits for and, to who
// may, offers to approve it.
func (f *drawerFooter) pendingLine(item *publicsite.PendingChange) *dom.Element {
	line := html.Li().Key(item.Id + "-" + fmt.Sprint(int64(item.ApprovedAt))).Set(clsPendingItem.AsAttr()).
		Child(html.Span().Text(pendingItemText(item)))
	switch {
	case !item.OnSave:
	case item.ApprovedAt != 0:
		line.Child(html.Span().Set(clsPendingState.AsAttr()).Text(lang.Translate(textGoesByItself).String()))
	default:
		line.Child(html.Span().Set(clsPendingState.AsAttr()).Text(lang.Translate(textWaitsApproval).String()))
		if f.approves {
			line.Child(html.Button().Set(clsApprove.AsAttr()).Attr("type", "button").
				Text(lang.Translate(textApprove).String()).
				OnClick(func(dom.Event) { f.approve(item.Id) }))
		}
	}
	return line
}

// approve lets one change out, and only that one: the server publishes it as soon as this is saved.
func (f *drawerFooter) approve(id string) {
	f.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: publicsite.PendingChangeModel.Name, Action: model.Update},
		&crud.UpdateArgs{
			IDs:    []string{id},
			Fields: []string{publicsite.PendingChange_.ApprovedAt},
			Record: &publicsite.PendingChange{ApprovedAt: time.NowNano()},
		},
		nil,
		func(err error) {
			if err != nil {
				f.tell(msgtype.Error, lang.Translate(textApprove).String()+": "+err.Error())
			}
			f.pending.Refresh()
		},
	)
}

// publish publishes the site now, from this copy of the app: it writes publish_requested_at and the server's Update
// rule publishes, clears pending changes and saves where the site went in last_publication.
func (f *drawerFooter) publish() {
	if f.running.Get() {
		return
	}
	f.running.Set(true)
	f.tell(msgtype.Info, lang.Translate(textPublishing).String())
	var settings publicsite.SettingsList
	f.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: publicsite.SettingsModel.Name, Action: model.Read},
		&crud.ReadArgs{Limit: 1},
		&settings,
		func(err error) {
			if err == nil && len(settings) == 0 {
				err = fmt.Err(string(textSettingsMissing))
			}
			if err != nil {
				f.finish(err)
				return
			}
			f.caller.Call(
				router.Operation{Module: publicsite.ModelName, Entity: publicsite.SettingsModel.Name, Action: model.Update},
				&crud.UpdateArgs{
					IDs:    []string{settings[0].Id},
					Fields: []string{publicsite.Settings_.PublishRequestedAt},
					Record: &publicsite.Settings{PublishRequestedAt: time.NowNano()},
				},
				nil,
				f.finish,
			)
		},
	)
}

func (f *drawerFooter) finish(err error) {
	f.running.Set(false)
	f.pending.Refresh()
	if err != nil {
		f.tell(msgtype.Error, lang.Translate(textPublish).String()+": "+err.Error())
		return
	}
	f.onSent()
	f.tell(msgtype.Success, lang.Translate(textPublished).String())
}

func (f *drawerFooter) tell(t msgtype.Type, msg string) {
	if f.notifier != nil {
		f.notifier.Notify(t, msg, view.Auto())
	}
}

func pendingItemText(item *publicsite.PendingChange) string {
	var verb lang.Text
	switch item.ChangeKind {
	case publicsite.ChangeAdded:
		verb = textPendingAdded
	case publicsite.ChangeRemoved:
		verb = textPendingRemoved
	default:
		verb = textPendingUpdated
	}
	label := item.RecordLabel
	if label == "" {
		label = item.EntityName
	}
	line := lang.Translate(verb).String() + ": " + label
	if item.ChangedBy != "" {
		line += " (" + item.ChangedBy + ")"
	}
	return line
}
