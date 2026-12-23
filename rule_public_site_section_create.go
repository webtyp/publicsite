package publicsite

import "webtyp.com/crud"

func validSectionKind(k string) bool {
	switch k {
	case SectionHero, SectionAbout, SectionServices, SectionTeam, SectionHours, SectionCustom:
		return true
	}
	return false
}

// Create validates the section type before saving a new public site section.
func (s *Section) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if !validSectionKind(s.Kind) {
		return crud.RuleAnswer{}, ErrInvalidSectionKind
	}
	return crud.ApplyAndPublish(), nil
}
