package publicsite

import "webtyp.com/crud"

// Create validates the section type before saving a new public site section.
func (s *Section) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if !m.validSectionKind(s.Kind) {
		return crud.RuleAnswer{}, ErrInvalidSectionKind
	}
	return crud.ApplyAndPublish(), nil
}
