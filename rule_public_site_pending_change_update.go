package publicsite

import (
	"slices"

	"webtyp.com/crud"
)

// Update approves one fact saved by somebody who may not publish: it goes out as soon as it is saved
// (WatchPublicModules), alone. Who may approve is who may publish: the permission to update this module's records.
func (p *PendingChange) Update(a crud.CurrentUser, tx crud.Tx, prev *PendingChange, changed []string, m *Module) (crud.RuleAnswer, error) {
	switch {
	case !slices.Contains(changed, PendingChange_.ApprovedAt):
		return crud.RuleAnswer{}, ErrNotAnApproval
	case !prev.OnSave:
		return crud.RuleAnswer{}, ErrGoesWithPublish
	case m.publisher == nil:
		return crud.RuleAnswer{}, ErrNoPublisher
	}
	p.ApprovedBy = a.UserID
	if err := tx.UpdateFields(p, prev.Id, []string{PendingChange_.ApprovedBy}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
