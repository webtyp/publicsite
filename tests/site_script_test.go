package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/router/backend/mock"
	"webtyp.com/storage/mem"
)

const menuScript = "window.__sitenavInit=true;"

// On a phone the site's menu button did nothing: the page is rendered on the server and carried no script, so the
// toggle the header draws had no behaviour. The components' script is served as a file of the site (the page's CSP
// allows only 'self') and the page links it; the published static site ships it next to index.html.
func TestSiteScript_ServedLinkedAndPublished(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), "t1", &counterIDs{}).WithScript(menuScript)
	r := &mock.Router{}
	m.MountPublicSite(r)

	js := &mock.Context{InMethod: "GET", InPath: publicsite.PublicSitePrefix + "/site.js"}
	r.Invoke("GET", publicsite.PublicSitePrefix+"/site.js", js)
	if js.Status != 200 || !strings.Contains(string(js.ResponseBody()), menuScript) || !strings.HasPrefix(js.GetHeader("Content-Type"), "text/javascript") {
		t.Fatalf("site.js = %d %q %q, want the components' script", js.Status, js.GetHeader("Content-Type"), js.ResponseBody())
	}
	page := &mock.Context{InMethod: "GET", InPath: publicsite.PublicSitePrefix + "/"}
	r.Invoke("GET", publicsite.PublicSitePrefix+"/", page)
	if !strings.Contains(string(page.ResponseBody()), "src='"+publicsite.PublicSitePrefix+"/site.js'") {
		t.Fatalf("the live page must link its script, got: %s", page.ResponseBody())
	}

	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" })
	c := crud.LoopbackActingAs(nil, "u1", m)
	var out publicsite.Settings
	var err error
	c.Call(op("public_site_settings", model.Create), &crud.CreateArgs{Records: []model.Model{&publicsite.Settings{
		Domain: "acme.example", Theme: publicsite.ThemeLanding, PublishRepo: "git@github.com:org/site.git", IsPublished: true,
	}}}, &out, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	if err := m.PublishNow("manual"); err != nil {
		t.Fatal(err)
	}
	var shipped, linked bool
	for _, f := range spy.files {
		if f.Path == "site.js" && strings.Contains(string(f.Content), menuScript) {
			shipped = true
		}
		if f.Path == "index.html" && strings.Contains(string(f.Content), "src='/site.js'") {
			linked = true
		}
	}
	if !shipped || !linked {
		t.Fatalf("the static site must ship site.js and link it: shipped=%v linked=%v", shipped, linked)
	}

	none := &mock.Context{InMethod: "GET", InPath: publicsite.PublicSitePrefix + "/site.js"}
	plain := &mock.Router{}
	newModule(t, orm.New(mem.New()), "t1", &counterIDs{}).MountPublicSite(plain)
	plain.Invoke("GET", publicsite.PublicSitePrefix+"/site.js", none)
	if none.Status != 404 {
		t.Fatalf("without a script site.js answers 404, got %d", none.Status)
	}
}
