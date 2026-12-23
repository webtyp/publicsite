package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Delete refuses a section that still has photos: deleting the photos first, from the section's own form, is what
// removes their files too; deleting their rows here would leave the files behind.
func (s *Section) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	hasImages := false
	q := crud.Query{Conditions: []storage.Condition{storage.Eq(Image_.SectionId, s.Id)}, Limit: 1}
	if err := tx.ReadAll(func() model.Model { return &Image{} }, q, func(model.Model) { hasImages = true }); err != nil {
		return crud.RuleAnswer{}, err
	}
	if hasImages {
		return crud.RuleAnswer{}, ErrSectionHasImages
	}
	return crud.ApplyAndPublish(), nil
}
