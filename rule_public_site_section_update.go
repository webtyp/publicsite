package publicsite

import "webtyp.com/crud"

// Update validates the section type before updating a public site section.
func (s *Section) Update(a crud.CurrentUser, tx crud.Tx, prev *Section, changed []string, m *Module) (crud.RuleAnswer, error) {
	if !validSectionKind(s.Kind) {
		return crud.RuleAnswer{}, ErrInvalidSectionKind
	}
	return crud.ApplyAndPublish(), nil
}
