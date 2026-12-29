package publicsite

import (
	"sync"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
	"webtyp.com/orm"
)

// Module manages the public website configuration, sections, live rendering and publishing of one tenant.
type Module struct {
	db           *orm.DB
	ids          model.IDGenerator
	tenantID     string
	source       Source
	templates    []SectionTemplate
	publisher    SitePublisher
	stylesheet   func() string
	theme        func(primary, accent string) string
	sprite       string
	script       string
	businessType BusinessType

	publishing      sync.Mutex
	lastPublication Publication
	lastPublishErr  error
	log             func(...any)

	// Facts on their way out (goOut): one goroutine at a time, and what arrived while it was sending.
	sending    bool
	sendAgain  bool
	waitingFor []string // who saved or approved them: they are told how it went
	announcer  events.Publisher
	people     Notifier
}

// New validates dependencies and creates the publicsite module.
//
//	m, err := publicsite.New(db, ids, "main-clinic")
func New(db *orm.DB, ids model.IDGenerator, tenantID string) (*Module, error) {
	switch {
	case db == nil:
		return nil, ErrNoDB
	case ids == nil:
		return nil, ErrNoIDs
	case tenantID == "":
		return nil, ErrNoTenant
	}
	return &Module{db: db, ids: ids, tenantID: tenantID}, nil
}

// WithSource attaches the public data source that feeds the rendered website from other modules.
func (m *Module) WithSource(src Source) *Module {
	m.source = src
	return m
}

// StoreSettings returns the tenant-scoped store of public_site_settings.
func (m *Module) StoreSettings() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StoreImage returns the tenant-scoped store of public_site_image.
func (m *Module) StoreImage() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StoreSection returns the tenant-scoped store of public_site_section.
func (m *Module) StoreSection() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StorePendingChange returns the tenant-scoped store of public_site_pending_change.
func (m *Module) StorePendingChange() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StoreNotice returns the tenant-scoped store of public_site_notice.
func (m *Module) StoreNotice() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StoreNoticeImage returns the tenant-scoped store of public_site_notice_image.
func (m *Module) StoreNoticeImage() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// storePublished returns the tenant-scoped store of public_site_published.
func (m *Module) storePublished() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}
