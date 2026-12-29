package tests

import (
	"strings"
	"testing"

	"webtyp.com/json"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/router/backend/mock"
	"webtyp.com/router/security"
	"webtyp.com/storage/mem"
)

// The admin panel shows the site in a frame (ui.LivePreview): the page may be framed by its own origin, never by
// another one, and the frame headers never disagree (frame-ancestors 'self', X-Frame-Options SAMEORIGIN).
func TestSitePage_FramedByItsOwnOriginOnly(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "t1", &counterIDs{})
	r := &mock.Router{}
	r.Use(security.Policy{}.Middleware()) // the app's policy: frame-ancestors 'none'
	m.MountPublicSite(r)

	ctx := &mock.Context{InMethod: "GET", InPath: publicsite.PublicSitePrefix + "/"}
	r.Invoke("GET", publicsite.PublicSitePrefix+"/", ctx)

	csp := ctx.GetHeader(security.HeaderContentSecurityPolicy)
	if !strings.Contains(csp, "frame-ancestors 'self'") || strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("CSP = %q, want frame-ancestors 'self'", csp)
	}
	if got := ctx.GetHeader(security.HeaderXFrameOptions); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want SAMEORIGIN", got)
	}
}

func TestSiteSnapshotJSON_RoundTripsPublicData(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	r := &mock.Router{}
	m.MountPublicSite(r)

	ctx := &mock.Context{InMethod: "GET", InPath: publicsite.PublicSitePrefix + "/snapshot.json"}
	r.Invoke("GET", publicsite.PublicSitePrefix+"/snapshot.json", ctx)
	if ctx.Status != 200 {
		t.Fatalf("status = %d, want 200", ctx.Status)
	}
	var got publicsite.Snapshot
	if err := json.Decode(ctx.ResponseBody(), &got); err != nil {
		t.Fatalf("decode snapshot.json: %v", err)
	}
	if got.Brand.Name != "Centro Médico del Sur" || len(got.Team) == 0 || len(got.Specialties) == 0 {
		t.Fatalf("unexpected decoded snapshot: %+v", got)
	}
}
