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

// recordPendingChange stores one unpublished change row in public_site_pending_change.
func (m *Module) recordPendingChange(modName, entityName string, pubKind model.PublicKind, action model.Action, e events.Event) {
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
	recordID, recordLabel := recordMeta(rec)
	row := &PendingChange{
		Id:          store.NewID(),
		ModuleName:  modName,
		EntityName:  entityName,
		SectionKind: m.sectionKindFor(entityName, pubKind, rec),
		RecordId:    recordID,
		RecordLabel: recordLabel,
		ChangeKind:  changeKindFor(action),
		ChangedBy:   changedBy,
		ChangedAt:   time.NowNano(),
	}
	if err := store.Create(row); err != nil && m.log != nil {
		m.log(errPendingNotSaved, err)
	}
}

// clearPendingChanges deletes every pending change row of this tenant after a successful publish.
func (m *Module) clearPendingChanges() error {
	store := m.StorePendingChange()
	var ids []string
	if err := store.ReadAll(func() model.Model { return &PendingChange{} }, crud.Query{Limit: maxPendingChanges}, func(row model.Model) {
		if p, ok := row.(*PendingChange); ok && p.Id != "" {
			ids = append(ids, p.Id)
		}
	}); err != nil {
		return err
	}
	for _, id := range ids {
		if err := store.Delete(&PendingChange{}, id); err != nil {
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

// recordMeta extracts the primary key and human-readable label of rec using its declared schema (no reflect, no map).
func recordMeta(rec model.Model) (id, label string) {
	if rec == nil || rec.IsNil() {
		return "", ""
	}
	fields := rec.Schema()
	ptrs := rec.Pointers()
	n := len(fields)
	if len(ptrs) < n {
		n = len(ptrs)
	}
	var fallbackTitle string
	for i := 0; i < n; i++ {
		s, ok := ptrs[i].(*string)
		if !ok || *s == "" {
			continue
		}
		f := fields[i]
		if id == "" && f.DB != nil && f.DB.PK {
			id = *s
		}
		if label == "" && f.Item == model.ItemLabel {
			label = *s
		}
		if fallbackTitle == "" && f.PublicRole == model.PublicTitle {
			fallbackTitle = *s
		}
	}
	if label == "" {
		label = fallbackTitle
	}
	return id, label
}
