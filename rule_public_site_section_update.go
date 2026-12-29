package publicsite

import "webtyp.com/crud"

// Update validates the section type when the update changes it: a partial update of the text leaves the type out
// of the record, and the stored one is already valid.
func (s *Section) Update(a crud.CurrentUser, tx crud.Tx, prev *Section, changed []string, m *Module) (crud.RuleAnswer, error) {
	for _, f := range changed {
		if f == Section_.Kind && !m.validSectionKind(s.Kind) {
			return crud.RuleAnswer{}, ErrInvalidSectionKind
		}
	}
	return crud.ApplyAndPublish(), nil
}
