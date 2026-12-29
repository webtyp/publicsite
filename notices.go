package publicsite

import (
	"webtyp.com/fmt"
	"webtyp.com/layout/landing"
	"webtyp.com/time"
)

// closedNoticeDays is how many days before a closed day the site starts to announce it.
const closedNoticeDays = 7

// Words of the notices. The site is written in Spanish (landing.Page.Doc.Lang).
const (
	noticeEyebrow = "Aviso"
	noticeAccept  = "Entendido"
	noticeClose   = "Cerrar"
	noticeAgain   = "Ver aviso"
	closedTitle   = "Ese día estará cerrado"
	closedReason  = "No atenderemos ese día." // when nobody typed one
	closedHours   = "Cerrado"
	closedTitleOf = "Cerrado el "
	closedLine    = "cerrado"
	seeHours      = "Ver horarios"
	closedDays    = "## Próximos días cerrados\n"
)

var monthNames = [...]string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

// ClosedDay is one coming day the place does not open, out of its calendar.
type ClosedDay struct {
	Date   string // "2026-12-30"
	Reason string // as somebody typed it; "" = none
	Shown  landing.Period
	// Records are the ids of the calendar rows it comes from (PendingChange.RecordId).
	Records []string
}

// ClosedDays lists the coming days the place closes, by date. A holiday on a weekday that never opens is left out:
// there is nothing to announce.
func (s Snapshot) ClosedDays() []ClosedDay {
	yesterday := addDays(s.Today, -1) // the visitor may still be in the day this server already left
	var days []ClosedDay
	for _, h := range s.Holidays {
		at, err := time.ParseDateUTC(h.Date)
		if err != nil || (s.Today != "" && h.Date < yesterday) || !s.opensOn(time.WeekdayUTC(at)) {
			continue
		}
		day := ClosedDay{Date: h.Date, Reason: h.Name, Shown: landing.Period{From: addDays(h.Date, -closedNoticeDays), Until: h.Date}, Records: []string{h.ID}}
		i := len(days)
		for i > 0 && days[i-1].Date > day.Date {
			i--
		}
		if i > 0 && days[i-1].Date == day.Date { // a holiday the place also marked as its own closure: one day, one notice
			if days[i-1].Reason == "" {
				days[i-1].Reason = day.Reason
			}
			days[i-1].Records = append(days[i-1].Records, h.ID)
			continue
		}
		days = append(days, ClosedDay{})
		copy(days[i+1:], days[i:])
		days[i] = day
	}
	return days
}

// opensOn reports whether the place opens on a weekday (0 = Sunday); without hours, it is taken to.
func (s Snapshot) opensOn(weekday int) bool {
	if weekday == 0 {
		weekday = 7
	}
	known := false
	for _, h := range s.Hours {
		if h.Weekday == weekday {
			return true
		}
		known = known || h.Weekday != 0
	}
	return !known
}

// Name is the day as people say it: "miércoles 30 de diciembre".
func (d ClosedDay) Name() string {
	at, err := time.ParseDateUTC(d.Date)
	if err != nil {
		return d.Date
	}
	_, month, day, _, _, _ := time.CivilUTC(at)
	return fmt.Convert(weekdayNames[time.WeekdayUTC(at)]).ToLower().String() + " " + fmt.Sprint(day) + " de " + monthNames[month]
}

// Title is the closed day in a list: "Cerrado el miércoles 30 de diciembre".
func (d ClosedDay) Title() string { return closedTitleOf + d.Name() }

// NoticeID is the id of the notice the site makes of the day (RenderNoticePreview).
func (d ClosedDay) NoticeID() string { return "closed-" + d.Date }

// noticeBoard is every notice of the site. hoursHref is where the opening hours are on the page; "" = nowhere. An
// editor's page has no script and shows only what a visitor would see today.
func noticeBoard(snap Snapshot, hoursHref string, forEditor bool) landing.Board {
	board := emptyBoard()
	if forEditor {
		board.Today = snap.Today
	}
	for _, d := range snap.ClosedDays() {
		board.Notices = append(board.Notices, closedNotice(d, hoursHref))
	}
	for _, n := range snap.Notices {
		if snap.Today != "" && n.Until < addDays(snap.Today, -1) {
			continue
		}
		board.Notices = append(board.Notices, ownNotice(n))
	}
	return board
}

func emptyBoard() landing.Board {
	return landing.Board{Eyebrow: noticeEyebrow, Accept: noticeAccept, Close: noticeClose, Again: noticeAgain}
}

func closedNotice(d ClosedDay, hoursHref string) landing.Notice {
	at, _ := time.ParseDateUTC(d.Date)
	_, month, day, _, _, _ := time.CivilUTC(at)
	weekday := weekdayNames[time.WeekdayUTC(at)]
	n := landing.Notice{
		ID: d.NoticeID(), Shown: d.Shown,
		Day: fmt.Sprint(day), Month: monthNames[month], Weekday: fmt.Convert(weekday).ToLower().String(),
		Title: closedTitle, Text: d.Reason,
		Line: weekday + " " + fmt.Sprint(day) + " de " + monthNames[month] + ": " + closedLine,
	}
	if n.Text == "" {
		n.Text = closedReason
	}
	if hoursHref != "" {
		n.Link = landing.Link{Label: seeHours, Href: hoursHref}
	}
	return n
}

func ownNotice(n NoticeItem) landing.Notice {
	return landing.Notice{ID: n.ID, Shown: landing.Period{From: n.From, Until: n.Until}, Image: n.Image, Title: n.Title, Text: n.Text, Line: n.Title}
}

// closedRows are the closed days as rows of the opening hours, each one shown as it comes.
func closedRows(snap Snapshot, forEditor bool) []landing.Schedule {
	var rows []landing.Schedule
	for _, d := range snap.ClosedDays() {
		row := landing.Schedule{Days: capitalized(d.Name()), Hours: closedHours, Shown: d.Shown}
		if forEditor {
			if !d.Shown.Includes(snap.Today) {
				continue
			}
			row.Shown = landing.Period{}
		}
		rows = append(rows, row)
	}
	return rows
}

// capitalized starts a sentence with name, a weekday: every one starts with a plain letter.
func capitalized(name string) string {
	if name == "" || name[0] < 'a' || name[0] > 'z' {
		return name
	}
	return string(name[0]-'a'+'A') + name[1:]
}

// isoDay is a day as "2026-12-30", from any instant of it in UTC.
func isoDay(at time.Unix) string {
	year, month, day, _, _, _ := time.CivilUTC(at)
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

// addDays moves a day; "" stays "".
func addDays(day string, n int) string {
	at, err := time.ParseDateUTC(day)
	if err != nil {
		return ""
	}
	return isoDay(at + time.Unix(int64(n)*int64(time.Day)))
}

// ShortDay is a day as a list writes it, "30-12-2026"; "" stays "".
func ShortDay(day string) string {
	if len(day) != 10 {
		return day
	}
	return day[8:] + "-" + day[5:7] + "-" + day[:4]
}
