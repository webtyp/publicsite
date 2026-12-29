package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create refuses a notice that ends before it starts: nobody would ever see it.
func (n *Notice) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if n.ShowUntil < n.ShowFrom {
		return crud.RuleAnswer{}, errNoticeEndsFirst()
	}
	return crud.ApplyAndPublish(), nil
}

func errNoticeEndsFirst() error {
	return &model.FieldError{Field: Notice_.ShowUntil, Err: ErrNoticeEndsFirst}
}
