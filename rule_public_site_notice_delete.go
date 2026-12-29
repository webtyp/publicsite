package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Delete refuses a notice that still has its photo, as a section does: deleting the photo first removes its file.
func (n *Notice) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	hasImage := false
	q := crud.Query{Conditions: []storage.Condition{storage.Eq(NoticeImage_.NoticeId, n.Id)}, Limit: 1}
	if err := tx.ReadAll(func() model.Model { return &NoticeImage{} }, q, func(model.Model) { hasImage = true }); err != nil {
		return crud.RuleAnswer{}, err
	}
	if hasImage {
		return crud.RuleAnswer{}, ErrNoticeHasImages
	}
	return crud.ApplyAndPublish(), nil
}
