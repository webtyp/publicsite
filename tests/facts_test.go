package tests

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"time"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	webtime "webtyp.com/time"
)

// day is the calendar day n days from today, "2026-12-30".
func day(n int) string { return time.Now().AddDate(0, 0, n).Format("2006-01-02") }

// tinyPNG is a photo one pixel wide.
var tinyPNG = func() []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		panic(err)
	}
	return b.Bytes()
}()

// site plays the rest of the app: the public data of its modules, in memory.
type site struct {
	mu   sync.Mutex
	snap publicsite.Snapshot
}

func (s *site) LoadPublicSnapshot() (publicsite.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := s.snap
	snap.Holidays = append([]publicsite.HolidayItem(nil), s.snap.Holidays...)
	return snap, nil
}

// people remembers what each person was told.
type people struct {
	mu   sync.Mutex
	told []string
}

func (p *people) Notify(userID, topic string) {
	p.mu.Lock()
	p.told = append(p.told, userID+" "+topic)
	p.mu.Unlock()
}

func (p *people) heard(line string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, t := range p.told {
		if t == line {
			return true
		}
	}
	return false
}

// flakyPublisher is a destination that can stop answering.
type flakyPublisher struct {
	spyPublisher
	down bool
}

func (f *flakyPublisher) Publish(files []publicsite.Artifact, message string) (publicsite.Publication, error) {
	f.mu.Lock()
	down := f.down
	f.mu.Unlock()
	if down {
		return publicsite.Publication{}, errDestinationDown
	}
	return f.spyPublisher.Publish(files, message)
}

func (f *flakyPublisher) setDown(down bool) {
	f.mu.Lock()
	f.down = down
	f.mu.Unlock()
}

func (s *spyPublisher) file(path string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.files {
		if f.Path == path {
			return string(f.Content)
		}
	}
	return ""
}

const (
	calendarModule = "calendar"
	owner          = "owner"  // may publish
	doctor         = "doctor" // may close days, not publish
)

var closureDef = model.Definition{Name: "closure", PublicKind: model.PublicHoliday, PublicTiming: model.PublishedOnSave}

// factsApp is an app whose site is published once: a cover, and a calendar that closes days.
type factsApp struct {
	t       *testing.T
	m       *publicsite.Module
	data    *site
	dest    *flakyPublisher
	told    *people
	broker  *inprocess.Broker
	section publicsite.Section
}

func newFactsApp(t *testing.T) *factsApp {
	t.Helper()
	crud.SetDefaultUseResolver(func(userID, module string) model.ModuleUse {
		if userID == owner {
			return model.WorksWithAllRecords
		}
		return model.ReadsOnly
	})
	t.Cleanup(func() { crud.SetDefaultUseResolver(nil) })
	a := &factsApp{t: t, data: &site{}, dest: &flakyPublisher{}, told: &people{}, broker: &inprocess.Broker{}}
	a.data.snap.Brand = publicsite.BrandInfo{Name: "Acme Clinic", Address: "Main St 1"}
	for weekday := 1; weekday <= 7; weekday++ {
		a.data.snap.Hours = append(a.data.snap.Hours, publicsite.HoursItem{ID: "h" + string(rune('0'+weekday)), OnSave: true,
			Days: "Day", Hours: "08:00 – 18:00", Weekday: weekday, Opens: "08:00", Closes: "18:00"})
	}
	a.m = newModule(t, orm.New(mem.New()), "tenant-1", &counterIDs{})
	a.m.WithSource(a.data).WithPublisher(a.dest, func() string { return "css" }).WithNotices(a.broker, a.told)
	a.m.WatchPublicModules(a.broker, model.ModuleDefinition{Name: calendarModule, Entities: []model.Definition{closureDef}})
	return a
}

func (a *factsApp) as(user string) router.Caller { return crud.LoopbackActingAs(a.broker, user, a.m) }

func (a *factsApp) call(user, entity string, action model.Action, args model.Encodable, into model.Decodable) error {
	var err error
	a.as(user).Call(op(entity, action), args, into, func(e error) { err = e })
	return err
}

func (a *factsApp) must(err error) {
	a.t.Helper()
	if err != nil {
		a.t.Fatal(err)
	}
}

// publishedOnce writes a cover and presses Publish.
func (a *factsApp) publishedOnce() *factsApp {
	a.t.Helper()
	var settings publicsite.Settings
	a.must(a.call(owner, publicsite.SettingsModel.Name, model.Create, &crud.CreateArgs{Records: []model.Model{
		&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: true}}}, &settings))
	a.must(a.call(owner, publicsite.SectionModel.Name, model.Create, &crud.CreateArgs{Records: []model.Model{
		&publicsite.Section{Kind: publicsite.SectionHero, Title: "Published title", IsVisible: true}}}, &a.section))
	a.must(a.call(owner, publicsite.SettingsModel.Name, model.Update, &crud.UpdateArgs{IDs: []string{settings.Id},
		Fields: []string{publicsite.Settings_.PublishRequestedAt}, Record: &publicsite.Settings{PublishRequestedAt: 1}}, nil))
	return a
}

// saves does what the calendar does when user closes a day: the data changes and its change is announced.
func (a *factsApp) saves(user, id, date, reason string) {
	a.data.mu.Lock()
	a.data.snap.Holidays = append(a.data.snap.Holidays, publicsite.HolidayItem{ID: id, OnSave: true, Date: date, Name: reason})
	a.data.mu.Unlock()
	a.announce(user, id, model.Create)
}

func (a *factsApp) deletes(user, id string) {
	a.data.mu.Lock()
	kept := a.data.snap.Holidays[:0:0]
	for _, h := range a.data.snap.Holidays {
		if h.ID != id {
			kept = append(kept, h)
		}
	}
	a.data.snap.Holidays = kept
	a.data.mu.Unlock()
	a.announce(user, id, model.Delete)
}

func (a *factsApp) announce(user, id string, action model.Action) {
	a.broker.Publish(events.Event{Topic: crud.Topic(calendarModule, closureDef.Name, action),
		Payload: &crud.Change{Record: &publicsite.Section{Id: id}, UserID: user}})
}

func (a *factsApp) eventually(what string, ok func() bool) {
	a.t.Helper()
	for i := 0; i < 400; i++ {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	a.t.Fatalf("never happened: %s", what)
}

func (a *factsApp) home() string { return a.dest.file("index.html") }

// retries runs the scheduled task that tries again.
func (a *factsApp) retries() {
	a.t.Helper()
	for _, task := range a.m.Tasks() {
		if task.Name == "facts" {
			a.must(task.Run(webtime.NowUnix()))
		}
	}
}

// A closed day reaches the visitors when it is saved, and takes with it nothing that nobody has published.
func TestFacts_GoOutWhenSavedAndTakeNothingElseWithThem(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	a.must(a.call(owner, publicsite.SectionModel.Name, model.Update, &crud.UpdateArgs{IDs: []string{a.section.Id},
		Fields: []string{publicsite.Section_.Title}, Record: &publicsite.Section{Title: "Half-written title"}}, nil))

	a.saves(owner, "c1", day(3), "Year-end closing")
	a.eventually("the closed day on the site", func() bool { return strings.Contains(a.home(), "Year-end closing") })
	if home := a.home(); strings.Contains(home, "Half-written title") || !strings.Contains(home, "Published title") {
		t.Fatal("the closed day took an unpublished text with it")
	}
	a.eventually("whoever saved it is told", func() bool { return a.told.heard(owner + " " + publicsite.TopicFactsPublished) })
	pending := readPendingChanges(t, a.m)
	if len(pending) != 1 || pending[0].EntityName != publicsite.SectionModel.Name {
		t.Fatalf("unpublished changes = %+v, want only the text", pending)
	}
	if last := storedSettings(t, a.m).LastPublication; !strings.HasSuffix(last, "→ acme.example") {
		t.Fatalf("last_publication = %q", last)
	}

	a.deletes(owner, "c1")
	a.eventually("the day opens again on the site", func() bool { return !strings.Contains(a.home(), "Year-end closing") })
}

// Saved by somebody who may not publish, it waits: approving it sends that change alone.
func TestFacts_WaitForApprovalAndGoOutAlone(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	before := a.dest.callCount()
	a.saves(doctor, "c1", day(3), "First closing")
	a.saves(doctor, "c2", day(4), "Second closing")
	if !a.told.heard(doctor + " " + publicsite.TopicFactsWaiting) {
		t.Fatal("the doctor was not told that it waits")
	}
	a.saves(owner, "c3", day(5), "Third closing")
	a.eventually("the owner's own on the site", func() bool { return strings.Contains(a.home(), "Third closing") })
	if home := a.home(); strings.Contains(home, "First closing") || strings.Contains(home, "Second closing") {
		t.Fatal("a change that nobody approved went out with another")
	}

	pending := readPendingChanges(t, a.m)
	if len(pending) != 2 {
		t.Fatalf("waiting = %d, want the doctor's two", len(pending))
	}
	approve := &crud.UpdateArgs{IDs: []string{pending[0].Id}, Fields: []string{publicsite.PendingChange_.ApprovedAt}, Record: &publicsite.PendingChange{ApprovedAt: 1}}
	a.must(a.call(owner, publicsite.PendingChangeModel.Name, model.Update, approve, nil))
	a.eventually("the approved one on the site", func() bool { return strings.Contains(a.home(), "First closing") })
	if strings.Contains(a.home(), "Second closing") {
		t.Fatal("approving one let the other out")
	}
	a.eventually("one still waits", func() bool { return len(readPendingChanges(t, a.m)) == 1 })
	if a.dest.callCount() <= before {
		t.Fatal("nothing was published")
	}
}

// A change somebody deleted without approval is still on the site, as it was.
func TestFacts_AnUnapprovedDeletionChangesNothing(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	a.saves(owner, "c1", day(3), "Kept closing")
	a.eventually("on the site", func() bool { return strings.Contains(a.home(), "Kept closing") })
	a.deletes(doctor, "c1")
	a.saves(owner, "c2", day(4), "Other closing")
	a.eventually("the other on the site", func() bool { return strings.Contains(a.home(), "Other closing") })
	if !strings.Contains(a.home(), "Kept closing") {
		t.Fatal("a deletion that nobody approved went out")
	}
}

// Only a fact can be approved on its own, and nothing else of the row can be written.
func TestPendingChange_OnlyAFactIsApproved(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	a.must(a.call(owner, publicsite.SectionModel.Name, model.Update, &crud.UpdateArgs{IDs: []string{a.section.Id},
		Fields: []string{publicsite.Section_.Title}, Record: &publicsite.Section{Title: "Other"}}, nil))
	pending := readPendingChanges(t, a.m)
	if len(pending) != 1 {
		t.Fatalf("pending = %d, want 1", len(pending))
	}
	err := a.call(owner, publicsite.PendingChangeModel.Name, model.Update, &crud.UpdateArgs{IDs: []string{pending[0].Id},
		Fields: []string{publicsite.PendingChange_.ApprovedAt}, Record: &publicsite.PendingChange{ApprovedAt: 1}}, nil)
	if err == nil || !strings.Contains(err.Error(), string(publicsite.ErrGoesWithPublish)) {
		t.Fatalf("err = %v, want %q", err, publicsite.ErrGoesWithPublish)
	}
	err = a.call(owner, publicsite.PendingChangeModel.Name, model.Update, &crud.UpdateArgs{IDs: []string{pending[0].Id},
		Fields: []string{publicsite.PendingChange_.RecordLabel}, Record: &publicsite.PendingChange{RecordLabel: "x"}}, nil)
	if err == nil {
		t.Fatal("the row of a change was rewritten")
	}
}

// A destination that does not answer never loses a closed day: whoever saved it is told and it is tried again.
func TestFacts_AreTriedAgainWhenTheDestinationIsDown(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	a.dest.setDown(true)
	a.saves(owner, "c1", day(3), "Year-end closing")
	a.eventually("the owner is told it failed", func() bool { return a.told.heard(owner + " " + publicsite.TopicFactsFailed) })
	if len(readPendingChanges(t, a.m)) != 1 {
		t.Fatal("the change that did not go out was forgotten")
	}
	a.dest.setDown(false)
	a.eventually("it goes out later by itself", func() bool {
		a.retries()
		return strings.Contains(a.home(), "Year-end closing")
	})
}

// The first time a site goes out is a person's decision: a closed day does not publish texts nobody has read.
func TestFacts_NeverPublishASiteForTheFirstTimeWithOtherChanges(t *testing.T) {
	a := newFactsApp(t)
	a.must(a.call(owner, publicsite.SettingsModel.Name, model.Create, &crud.CreateArgs{Records: []model.Model{
		&publicsite.Settings{Domain: "acme.example", Theme: publicsite.ThemeLanding, IsPublished: true}}}, &publicsite.Settings{}))
	a.saves(owner, "c1", day(3), "Year-end closing")
	a.eventually("the owner is told it waits", func() bool { return a.told.heard(owner + " " + publicsite.TopicFactsWaiting) })
	if n := a.dest.callCount(); n != 0 {
		t.Fatalf("publishes = %d, want none", n)
	}
}

// The days a scheduled task closed, that no change announced, reach the site with the daily task.
func TestFacts_TheDailyTaskFindsWhatNobodyAnnounced(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	daily := func() {
		for _, task := range a.m.Tasks() {
			if task.Name == "daily" {
				a.must(task.Run(webtime.NowUnix()))
			}
		}
	}
	before := a.dest.callCount()
	daily()
	if a.dest.callCount() != before {
		t.Fatal("a site with nothing new was published again")
	}
	a.data.mu.Lock()
	a.data.snap.Holidays = []publicsite.HolidayItem{{ID: "h1", OnSave: true, Date: day(2), Name: "Official holiday"}}
	a.data.mu.Unlock()
	daily()
	if !strings.Contains(a.home(), "Official holiday") {
		t.Fatal("the holiday is not on the site")
	}
}

// A notice of the place goes out when saved, with its photo, and ends before it starts for nobody.
func TestNotice_GoesOutWithItsPhoto(t *testing.T) {
	a := newFactsApp(t).publishedOnce()
	var notice publicsite.Notice
	err := a.call(owner, publicsite.NoticeModel.Name, model.Create, &crud.CreateArgs{Records: []model.Model{
		&publicsite.Notice{Title: "Vaccines", Message: "First line\nSecond line", ShowFrom: day(5), ShowUntil: day(1)}}}, &notice)
	if err == nil {
		t.Fatal("a notice that ends before it starts was saved")
	}
	a.must(a.call(owner, publicsite.NoticeModel.Name, model.Create, &crud.CreateArgs{Records: []model.Model{
		&publicsite.Notice{Title: "Vaccines", Message: "First line\nSecond line", ShowFrom: day(0), ShowUntil: day(9)}}}, &notice))
	photo := &publicsite.NoticeImage{NoticeId: notice.Id}
	a.as(owner).(router.FileSender).SendFile(op(publicsite.NoticeImageModel.Name, model.Create), photo, tinyPNG, photo, func(e error) { err = e })
	a.must(err)
	a.eventually("the photo on the site", func() bool { return a.dest.file("img/"+photo.Id) == string(tinyPNG) })
	home := strings.ReplaceAll(a.home(), "'", `"`)
	for _, want := range []string{"Vaccines", "First line", "Second line", `src="/img/` + photo.Id, `data-from="` + day(0) + `"`, `data-until="` + day(9) + `"`} {
		if !strings.Contains(home, want) {
			t.Errorf("the site does not have %q", want)
		}
	}
	a.eventually("nothing waits", func() bool { return len(readPendingChanges(t, a.m)) == 0 })
}
