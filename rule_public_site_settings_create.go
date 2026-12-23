package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create accepts public site settings only once per tenant: after that they are edited, never added again.
func (s *Settings) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	exists := false
	if err := tx.ReadAll(func() model.Model { return &Settings{} }, crud.Query{Limit: 1}, func(model.Model) { exists = true }); err != nil {
		return crud.RuleAnswer{}, err
	}
	if exists {
		return crud.RuleAnswer{}, ErrSettingsExists
	}
	return crud.ApplyAndPublish(), nil
}
