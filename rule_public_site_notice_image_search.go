package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search narrows the photos to one notice when the caller names it, as Image.Search does with a section.
func (p *NoticeImage) Search(a crud.CurrentUser, filter *NoticeImage, m *Module) ([]storage.Condition, error) {
	if filter.NoticeId == "" {
		return nil, nil
	}
	return []storage.Condition{storage.Eq(NoticeImage_.NoticeId, filter.NoticeId)}, nil
}
