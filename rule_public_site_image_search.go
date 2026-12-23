package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search narrows the photos to one section when the caller names it (the section's own form lists only its photos);
// without a section it reads every photo of the site, as the preview and the published site do: they are all public.
func (p *Image) Search(a crud.CurrentUser, filter *Image, m *Module) ([]storage.Condition, error) {
	if filter.SectionId == "" {
		return nil, nil
	}
	return []storage.Condition{storage.Eq(Image_.SectionId, filter.SectionId)}, nil
}
