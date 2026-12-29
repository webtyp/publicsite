package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/schedule"
	"webtyp.com/time"
)

// Facts are the public data a visitor acts on (model.PublishedOnSave: opening hours, closed days, the organization, a
// notice). They go out by themselves, put on top of what the site last went out with: what nobody has published yet, or
// approved, stays as it was.

// Notices to the browser of whoever saved or approved a fact, saying what became of it.
const (
	TopicFactsPublished = "publicsite.facts.published" // it is on the site
	TopicFactsWaiting   = "publicsite.facts.waiting"   // it waits for somebody who may publish
	TopicFactsFailed    = "publicsite.facts.failed"    // the destination did not answer: it is tried again by itself
)

// reasonFacts is the message of a publish started by a fact.
const reasonFacts = "publicsite: facts changed"

const errLastSiteUnreadable = "publicsite: what the site last went out with cannot be read:"

// Notifier tells the browsers of one person that something happened (appkit's Deps.Notices).
type Notifier interface {
	Notify(userID, topic string)
}

// WithNotices tells people what becomes of the facts they save: people reaches the one who saved, and pub, the app's
// broker, makes every open editor read the unpublished changes again.
//
//	m.WithNotices(d.Events, d.Notices)
func (m *Module) WithNotices(pub events.Publisher, people Notifier) *Module {
	m.announcer, m.people = pub, people
	return m
}

// mayPublish reports whether userID may publish the site. In an app without roles, whoever gets in may.
func mayPublish(userID string) bool {
	use, scoped := crud.UseOf(userID, ModelName)
	return !scoped || use == model.ManagesEverything || use == model.WorksWithAllRecords
}

func (m *Module) tell(userID, topic string) {
	if m.people != nil && userID != "" {
		m.people.Notify(userID, topic)
	}
}

// announce makes the open editors read the unpublished changes and the last publication again.
func (m *Module) announce() {
	if m.announcer != nil {
		m.announcer.Publish(events.Event{Topic: crud.Topic(ModelName, PendingChangeModel.Name, model.Update)})
	}
}

// Tasks tries again the facts that could not go out, and once a day puts on the site the ones no change announced
// (official holidays loaded by a scheduled task).
func (m *Module) Tasks() []schedule.Task {
	return []schedule.Task{
		{Name: "facts", When: schedule.Cron("*/5 * * * *"), Run: func(time.Unix) error { return m.retryFacts() }},
		{Name: "daily", When: schedule.Cron("15 4 * * *"), Run: func(time.Unix) error { return m.refreshFacts() }},
	}
}

func (m *Module) retryFacts() error {
	if m.publisher == nil {
		return nil
	}
	rows, err := m.pendingChanges()
	if err != nil {
		return err
	}
	for _, row := range factsReady(rows) {
		m.goOut(row.ApprovedBy)
	}
	return nil
}

func (m *Module) refreshFacts() error {
	if m.publisher == nil {
		return nil
	}
	_, _, err := m.publishFacts(true)
	return err
}

// goOut publishes the approved facts in the background, so saving never waits for the destination, and tells userID how
// it went. Several changes close together go out in one or two publishes.
func (m *Module) goOut(userID string) {
	m.publishing.Lock()
	defer m.publishing.Unlock()
	if userID != "" {
		known := false
		for _, id := range m.waitingFor {
			known = known || id == userID
		}
		if !known {
			m.waitingFor = append(m.waitingFor, userID)
		}
	}
	if m.sending {
		m.sendAgain = true
		return
	}
	m.sending = true
	go m.sendFacts()
}

func (m *Module) sendFacts() {
	for {
		m.publishing.Lock()
		people := m.waitingFor
		m.waitingFor, m.sendAgain = nil, false
		m.publishing.Unlock()

		pub, sent, err := m.publishFacts(false)
		topic := TopicFactsPublished
		switch {
		case err != nil:
			topic = TopicFactsFailed
		case !sent:
			topic = TopicFactsWaiting
		}
		if err != nil || sent {
			m.remember(pub, err)
		}
		m.announce()
		for _, id := range people {
			m.tell(id, topic)
		}

		m.publishing.Lock()
		if !m.sendAgain {
			m.sending = false
			m.publishing.Unlock()
			return
		}
		m.publishing.Unlock()
	}
}

// publishFacts puts the approved facts on top of what the site last went out with and publishes the result. always
// publishes without an approved change when the facts of the site are not the ones it shows. sent is false when there is
// nothing to publish, or nothing that may go out yet: the site is off, or it never went out and other changes wait.
func (m *Module) publishFacts(always bool) (pub Publication, sent bool, err error) {
	for {
		rows, err := m.pendingChanges()
		if err != nil {
			return Publication{}, false, err
		}
		ready := factsReady(rows)
		if len(ready) == 0 && !always {
			return Publication{}, false, nil
		}
		live, err := m.buildSnapshot(staticImageURL)
		if err != nil || !live.Settings.IsPublished {
			return Publication{}, false, err
		}
		last, found, err := m.lastPublished()
		if err != nil {
			return Publication{}, false, err
		}
		site := live
		if found {
			waits := func(recordID string) bool { return FactWaits(rows, recordID) }
			site = last.site.withFacts(live, waits)
			if len(ready) == 0 && sameSite(site, last.site) {
				return Publication{}, false, nil
			}
		} else if always || len(ready) != len(rows) {
			return Publication{}, false, nil // nobody has published this site yet: the first time is a person's decision
		}
		pub, err := m.send(site, reasonFacts)
		if err != nil {
			return pub, false, err
		}
		now, stillFound, err := m.lastPublished()
		if err != nil {
			return pub, false, err
		}
		if found != stillFound || now.id != last.id {
			continue // somebody pressed Publish meanwhile: the facts go on top of that
		}
		if err := m.published(site, pub, ready); err != nil {
			return pub, true, err
		}
		return pub, true, nil
	}
}

// published records that the site went out with site: the changes it carried no longer wait.
func (m *Module) published(site Snapshot, pub Publication, carried []*PendingChange) error {
	if err := m.rememberSite(site); err != nil {
		return err
	}
	if err := m.clearChanges(carried); err != nil {
		return err
	}
	settings := &Settings{LastPublication: pub.summary(time.NowUnix())}
	return m.StoreSettings().UpdateFields(settings, site.Settings.Id, []string{Settings_.LastPublication})
}

// publishedBefore is what the site last went out with.
type publishedBefore struct {
	id   string // changes with each publish
	site Snapshot
}

func (m *Module) lastPublished() (last publishedBefore, found bool, err error) {
	var row *PublishedSite
	err = m.storePublished().ReadAll(func() model.Model { return &PublishedSite{} }, crud.Query{Limit: 1}, func(r model.Model) {
		row = r.(*PublishedSite)
	})
	if err != nil || row == nil {
		return publishedBefore{}, false, err
	}
	stored := storedSite{site: &last.site}
	if err := json.Decode([]byte(row.Content), stored); err != nil {
		if m.log != nil {
			m.log(errLastSiteUnreadable, err)
		}
		return publishedBefore{}, false, nil // as if it had never gone out: the next Publish writes it again
	}
	last.id = row.Id
	return last, true, nil
}

// rememberSite keeps what the site went out with, in place of the one before.
func (m *Module) rememberSite(site Snapshot) error {
	var content []byte
	if err := json.Encode(storedSite{site: &site}, &content); err != nil {
		return err
	}
	store := m.storePublished()
	var old []string
	if err := store.ReadAll(func() model.Model { return &PublishedSite{} }, crud.Query{Limit: maxPendingChanges}, func(r model.Model) {
		old = append(old, r.(*PublishedSite).Id)
	}); err != nil {
		return err
	}
	for _, id := range old {
		if err := store.Delete(&PublishedSite{}, id); err != nil {
			return err
		}
	}
	return store.Create(&PublishedSite{Id: store.NewID(), Content: string(content), PublishedAt: time.NowNano()})
}

// sameSite reports whether a visitor would read the same on both.
func sameSite(a, b Snapshot) bool {
	var one, other []byte
	if json.Encode(storedSite{site: &a}, &one) != nil || json.Encode(storedSite{site: &b}, &other) != nil {
		return false
	}
	return string(one) == string(other)
}

// withFacts is s with the facts of live, except the ones that wait for approval: those stay as they went out.
func (s Snapshot) withFacts(live Snapshot, waits func(recordID string) bool) Snapshot {
	site := s
	if live.Brand.OnSave && !waits(live.Brand.ID) {
		site.Brand = live.Brand
	}
	site.Brand.LogoURL, site.Brand.LogoFile = live.Brand.LogoURL, live.Brand.LogoFile // a file of the app, not data
	site.Hours = mergeFacts(s.Hours, live.Hours, func(h HoursItem) (string, bool) { return h.ID, h.OnSave }, waits)
	site.Holidays = mergeFacts(s.Holidays, live.Holidays, func(h HolidayItem) (string, bool) { return h.ID, h.OnSave }, waits)
	site.Notices = mergeFacts(s.Notices, live.Notices, func(n NoticeItem) (string, bool) { return n.ID, true }, waits)
	// What the page is drawn with is the app's, not the content of a publish.
	site.Templates, site.Sprite, site.BusinessType, site.Today = live.Templates, live.Sprite, live.BusinessType, live.Today
	return site
}

// mergeFacts takes the items of live, in their order. One that waits, or is not a fact, is taken as it went out: not at
// all when it is new, and still there when it was deleted.
func mergeFacts[T any](before, live []T, fact func(T) (id string, onSave bool), waits func(string) bool) []T {
	keeps := func(item T) bool {
		id, onSave := fact(item)
		return !onSave || waits(id)
	}
	idOf := func(item T) string { id, _ := fact(item); return id }
	var out []T
	for _, item := range live {
		if !keeps(item) {
			out = append(out, item)
			continue
		}
		for _, old := range before {
			if idOf(old) == idOf(item) {
				out = append(out, old)
			}
		}
	}
	for _, old := range before {
		if !keeps(old) {
			continue
		}
		listed := false
		for _, item := range live {
			listed = listed || idOf(item) == idOf(old)
		}
		if !listed {
			out = append(out, old)
		}
	}
	return out
}

// FactWaits reports whether the last change of a record waits for approval.
func FactWaits(rows []*PendingChange, recordID string) bool {
	var last *PendingChange
	for _, row := range rows {
		if row.OnSave && row.RecordId == recordID && (last == nil || row.ChangedAt >= last.ChangedAt) {
			last = row
		}
	}
	return last != nil && last.ApprovedAt == 0
}

// factsReady lists the changes that may go out now: the facts whose record does not wait for approval.
func factsReady(rows []*PendingChange) []*PendingChange {
	var ready []*PendingChange
	for _, row := range rows {
		if row.OnSave && !FactWaits(rows, row.RecordId) {
			ready = append(ready, row)
		}
	}
	return ready
}
