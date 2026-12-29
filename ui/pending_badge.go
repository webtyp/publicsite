package ui

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
)

const maxPendingRead = 200

// pendingTracker loads unpublished changes from public_site_pending_change and keeps the red menu CountBadge
// updated whenever publicsite data or another watched module changes.
type pendingTracker struct {
	caller  router.Caller
	count   *dom.SignalString
	visible *dom.SignalBool
	badge   *countbadge.CountBadge
	items   publicsite.PendingChangeList
	onLoad  []func(publicsite.PendingChangeList)
}

func newPendingTracker(caller router.Caller) *pendingTracker {
	count := dom.NewString("")
	visible := dom.NewBool(false)
	return &pendingTracker{
		caller:  caller,
		count:   count,
		visible: visible,
		badge:   &countbadge.CountBadge{Count: count, Visible: visible, Level: countbadge.Fixed(countbadge.Error)},
	}
}

func (t *pendingTracker) Badge() *countbadge.CountBadge {
	if t == nil {
		return nil
	}
	return t.badge
}

func (t *pendingTracker) Items() publicsite.PendingChangeList {
	if t == nil {
		return nil
	}
	return t.items
}

// waits reports whether a public fact is saved but nobody who may publish has approved it: visitors do not see it.
func (t *pendingTracker) waits(recordID string) bool {
	return t != nil && publicsite.FactWaits(t.items, recordID)
}

func (t *pendingTracker) Refresh() {
	if t == nil || t.caller == nil {
		return
	}
	var list publicsite.PendingChangeList
	t.caller.Call(
		router.Operation{Module: publicsite.ModelName, Entity: publicsite.PendingChangeModel.Name, Action: model.Read},
		&crud.ReadArgs{Limit: maxPendingRead},
		&list,
		func(err error) {
			if err != nil {
				return
			}
			t.items = list
			n := len(list)
			if n > 0 {
				t.count.Set(fmt.Sprint(n))
				t.visible.Set(true)
			} else {
				t.count.Set("")
				t.visible.Set(false)
			}
			for _, fn := range t.onLoad {
				fn(list)
			}
		},
	)
}
