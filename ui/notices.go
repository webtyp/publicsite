package ui

import (
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameClosedDays is the widget identity of the closed days over the list of notices.
const NameClosedDays = widget.Name("publicsite-closed")

const (
	PartClosedTitle = widget.Part("title")
	PartClosedNote  = widget.Part("note")
	PartClosedList  = widget.Part("list")
	PartClosedDay   = widget.Part("day")
	PartClosedName  = widget.Part("name")
)

var (
	clsClosedTitle = NameClosedDays.Class(PartClosedTitle)
	clsClosedNote  = NameClosedDays.Class(PartClosedNote)
	clsClosedList  = NameClosedDays.Class(PartClosedList)
	clsClosedDay   = NameClosedDays.Class(PartClosedDay)
	clsClosedName  = NameClosedDays.Class(PartClosedName)
)

// closedDays lists, over the notices somebody wrote, the ones the site makes by itself out of the calendar. They are
// read here and changed there.
type closedDays struct {
	dom.Element
	rows   *dom.SignalNodes
	shown  *dom.SignalBool
	open   *dom.SignalString // NoticeID of the one drawn over the site; "" = none
	days   []publicsite.ClosedDay
	today  string
	chosen func(noticeID string)
	waits  func(recordID string) bool
}

// WidgetName identifies the list for widgetstyle.
func (c *closedDays) WidgetName() widget.Name { return NameClosedDays }

// WidgetKind classifies the list as a region.
func (c *closedDays) WidgetKind() widget.Kind { return widget.Region }

// ClosedDaysStyle names the list for the build's stylesheet.
func ClosedDaysStyle() widget.Widget { return &closedDays{} }

// newClosedDays draws the list; chosen is told the notice pressed, to show it on the site, and "" when it is pressed
// again.
func newClosedDays(chosen func(noticeID string), waits func(recordID string) bool) *closedDays {
	c := &closedDays{chosen: chosen, waits: waits, rows: dom.NewNodes(), shown: dom.NewBool(false), open: dom.NewString("")}
	c.Element = *html.Div().Set(NameClosedDays.Root().AsAttr()).BindState(widget.Open, c.shown).Child(
		html.P().Set(clsClosedTitle.AsAttr()).Text(lang.Translate(textClosedDays).String()),
		html.P().Set(clsClosedNote.AsAttr()).Text(lang.Translate(textFromCalendar).String()),
		html.Div().Set(clsClosedList.AsAttr()).BindChildren(c.rows),
	)
	return c
}

func (c *closedDays) show(snap publicsite.Snapshot) {
	c.days, c.today = snap.ClosedDays(), snap.Today
	c.draw()
}

func (c *closedDays) draw() {
	rows := make([]*dom.Element, 0, len(c.days))
	for _, d := range c.days {
		waiting := true
		for _, id := range d.Records {
			waiting = waiting && c.waits(id)
		}
		rows = append(rows, c.row(d, noticeState(c.today, d.Shown.From, d.Shown.Until, waiting)))
	}
	c.rows.Set(rows)
	c.shown.Set(len(rows) > 0)
}

func (c *closedDays) row(d publicsite.ClosedDay, state string) *dom.Element {
	id := d.NoticeID()
	isOpen := func() bool { return c.open.Get() == id }
	row := html.Button().Key(id+state+d.Reason).Set(clsClosedDay.AsAttr()).Attr("type", "button").
		BindStateFunc(widget.Current, isOpen).BindAttrBoolFunc("aria-pressed", isOpen).
		OnClick(func(dom.Event) {
			if isOpen() {
				c.chosen("")
				return
			}
			c.chosen(id)
		}).
		Child(html.Span().Set(clsClosedName.AsAttr()).Text(d.Title()), html.Span().Set(clsClosedNote.AsAttr()).Text(state))
	if d.Reason != "" {
		row.Child(html.Span().Set(clsClosedNote.AsAttr()).Text(d.Reason))
	}
	return row
}

// noticeState says when visitors see a notice, with respect to today; waiting = nobody has approved it yet.
func noticeState(today, from, until string, waiting bool) string {
	switch {
	case waiting:
		return lang.Translate(textWaitsApproval).String()
	case today < from:
		return lang.Translate(textShownFrom).String() + " " + publicsite.ShortDay(from)
	case today > until:
		return lang.Translate(textNoticeOver).String()
	}
	return lang.Translate(textShownNow).String()
}

func noticesView(caller router.Caller, today func() string, waits func(recordID string) bool) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.NoticeList{} })
	return view.New(l, &publicsite.Notice{}, view.WithTitle(lang.Translate(NoticesLabel).String()), view.WithDescription(descNotices),
		view.WithItem(func(rec view.Record) model.Item {
			it := rec.Item()
			if n, ok := rec.(*publicsite.Notice); ok {
				it.Description = noticeState(today(), n.ShowFrom, n.ShowUntil, waits(n.Id))
			}
			return it
		}))
}

func noticePhotosView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: publicsite.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &publicsite.NoticeImageList{} })
	return view.New(l, &publicsite.NoticeImage{})
}
