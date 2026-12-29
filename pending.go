package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
	"webtyp.com/time"
)

const (
	errPendingNotSaved   = "publicsite: pending change not recorded:"
	errPendingNotCleared = "publicsite: pending changes not cleared:"
	maxPendingChanges    = 500
)

// recordPendingChange stores one unpublished change row in public_site_pending_change. A fact saved by somebody who may
// publish is approved already, and leaves for the site at once.
func (m *Module) recordPendingChange(modName string, ent model.Definition, action model.Action, e events.Event) {
	entityName := ent.Name
	var rec model.Model
	var changedBy string
	if ch, ok := e.Payload.(*crud.Change); ok && ch != nil {
		// Pressing Publish updates publish_requested_at / last_publication only: that is not an unpublished edit.
		if entityName == SettingsModel.Name && action == model.Update && isPublishOnlyUpdate(ch.Fields) {
			return
		}
		rec = ch.Record
		changedBy = ch.UserID
	}

	store := m.StorePendingChange()
	recordID, recordLabel := m.recordMeta(rec)
	row := &PendingChange{
		Id:          store.NewID(),
		ModuleName:  modName,
		EntityName:  entityName,
		SectionKind: m.sectionKindFor(entityName, ent.PublicKind, rec),
		RecordId:    recordID,
		RecordLabel: recordLabel,
		ChangeKind:  changeKindFor(action),
		ChangedBy:   changedBy,
		ChangedAt:   time.NowNano(),
		OnSave:      ent.PublicTiming == model.PublishedOnSave,
	}
	if row.OnSave && mayPublish(changedBy) {
		row.ApprovedAt, row.ApprovedBy = row.ChangedAt, changedBy
	}
	if err := store.Create(row); err != nil {
		if m.log != nil {
			m.log(errPendingNotSaved, err)
		}
		return
	}
	switch {
	case m.publisher == nil || !row.OnSave:
	case row.ApprovedAt != 0:
		m.goOut(changedBy)
		return // it announces the outcome
	default:
		m.tell(changedBy, TopicFactsWaiting)
	}
	m.announce()
}

// pendingChanges reads every pending change of this tenant.
func (m *Module) pendingChanges() ([]*PendingChange, error) {
	var rows []*PendingChange
	err := m.StorePendingChange().ReadAll(func() model.Model { return &PendingChange{} }, crud.Query{Limit: maxPendingChanges}, func(row model.Model) {
		if p, ok := row.(*PendingChange); ok && p.Id != "" {
			rows = append(rows, p)
		}
	})
	return rows, err
}

// clearChanges deletes the pending changes the site went out with.
func (m *Module) clearChanges(carried []*PendingChange) error {
	store := m.StorePendingChange()
	for _, row := range carried {
		if err := store.Delete(&PendingChange{}, row.Id); err != nil {
			return err
		}
	}
	return nil
}

func isPublishOnlyUpdate(fields []string) bool {
	if len(fields) == 0 {
		return false
	}
	for _, f := range fields {
		if f != Settings_.PublishRequestedAt && f != Settings_.LastPublication {
			return false
		}
	}
	return true
}

func changeKindFor(action model.Action) string {
	switch action {
	case model.Create:
		return ChangeAdded
	case model.Delete:
		return ChangeRemoved
	default:
		return ChangeUpdated
	}
}

func (m *Module) sectionKindFor(entityName string, pubKind model.PublicKind, rec model.Model) string {
	switch entityName {
	case SettingsModel.Name:
		return SectionSettings
	case SectionModel.Name:
		if sec, ok := rec.(*Section); ok && sec.Kind != "" {
			return sec.Kind
		}
		return SectionCustom
	case NoticeModel.Name, NoticeImageModel.Name:
		return SectionNotices
	case ImageModel.Name:
		if img, ok := rec.(*Image); ok && img.SectionId != "" {
			var sec Section
			if err := m.StoreSection().ReadOne(&sec, img.SectionId); err == nil && sec.Kind != "" {
				return sec.Kind
			}
		}
		return SectionHero
	}

	switch pubKind {
	case model.PublicPerson:
		return SectionTeam
	case model.PublicService:
		return SectionServices
	case model.PublicHours, model.PublicHoliday:
		return SectionHours
	case model.PublicOrganization:
		return SectionSettings
	case model.PublicArticle:
		return SectionArticles
	default:
		return SectionCustom
	}
}

// recordMeta is the record a change belongs to and what to call it. The photo of a notice belongs to the notice. A dated
// fact is called by its day: many closed days have no name, and the day is what tells one from another.
func (m *Module) recordMeta(rec model.Model) (id, label string) {
	if rec == nil || rec.IsNil() {
		return "", ""
	}
	if img, ok := rec.(*NoticeImage); ok {
		var notice Notice
		if err := m.StoreNotice().ReadOne(&notice, img.NoticeId); err != nil {
			return img.NoticeId, ""
		}
		return img.NoticeId, notice.Title
	}
	fields := rec.Schema()
	ptrs := rec.Pointers()
	n := len(fields)
	if len(ptrs) < n {
		n = len(ptrs)
	}
	var title, day string
	for i := 0; i < n; i++ {
		f := fields[i]
		if f.PublicRole == model.PublicDate {
			day = ShortDay(readPublicDate(ptrs[i]))
		}
		s, ok := ptrs[i].(*string)
		if !ok || *s == "" {
			continue
		}
		if id == "" && f.DB != nil && f.DB.PK {
			id = *s
		}
		if label == "" && f.Item == model.ItemLabel {
			label = *s
		}
		if title == "" && f.PublicRole == model.PublicTitle {
			title = *s
		}
	}
	if label == "" {
		label = title
	}
	return id, model.JoinItem(day, label)
}
