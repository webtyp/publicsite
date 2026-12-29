package publicsite

import (
	"webtyp.com/crud"
)

// Update checks the two days together, whichever of them changes.
func (n *Notice) Update(a crud.CurrentUser, tx crud.Tx, prev *Notice, changed []string, m *Module) (crud.RuleAnswer, error) {
	from, until := prev.ShowFrom, prev.ShowUntil
	for _, f := range changed {
		switch f {
		case Notice_.ShowFrom:
			from = n.ShowFrom
		case Notice_.ShowUntil:
			until = n.ShowUntil
		}
	}
	if until < from {
		return crud.RuleAnswer{}, errNoticeEndsFirst()
	}
	return crud.ApplyAndPublish(), nil
}
