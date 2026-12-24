package publicsite

import (
	"slices"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Update publishes the site when the person presses Publish (the update carries publish_requested_at) and records
// where it went in last_publication, in the same transaction; a failed publish refuses the update, so the person sees
// why. Any other edit is stored as is and publishes on its own (WatchPublicModules).
func (s *Settings) Update(a crud.CurrentUser, tx crud.Tx, prev *Settings, changed []string, m *Module) (crud.RuleAnswer, error) {
	if !slices.Contains(changed, Settings_.PublishRequestedAt) {
		return crud.ApplyAndPublish(), nil
	}
	if m.publisher == nil {
		return crud.RuleAnswer{}, ErrNoPublisher
	}
	pub, err := m.PublishNow(reasonPublishPressed)
	m.remember(pub, err)
	if err != nil {
		return crud.RuleAnswer{}, refusedPublish(err)
	}
	if pub.Destination == "" {
		return crud.RuleAnswer{}, ErrNotPublished
	}
	s.LastPublication = pub.summary(time.NowUnix())
	if err := tx.UpdateFields(s, prev.Id, []string{Settings_.LastPublication}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyWithoutPublishing(), nil // the publish already ran: announcing it would publish again
}

// publishRefused is a publish the destination refused, told to the person with its cause.
type publishRefused struct{ cause error }

func (e publishRefused) Error() string         { return errPublishFailed + " " + e.cause.Error() }
func (e publishRefused) Kind() model.ErrorKind { return model.ErrorConflict }
func (e publishRefused) Unwrap() error         { return e.cause }

// refusedPublish keeps an error that already says its kind (ErrSiteOwnedByAnotherCopy) and gives one to any other,
// so the person reads the cause instead of «internal error».
func refusedPublish(err error) error {
	if _, kinded := err.(model.Kinded); kinded {
		return err
	}
	return publishRefused{cause: err}
}
