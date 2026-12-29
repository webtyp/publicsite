package publicsite

import (
	"webtyp.com/crud"
	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/router/security"
)

// PublicSitePrefix is the default URL prefix where MountPublicSite serves the live public website.
const PublicSitePrefix = "/site"

// sitePolicy is the security policy of the site's page: the hardened default (no script of its own runs there; its
// JSON-LD is data) with one allowance, being framed by the app's own origin, for the admin preview.
var sitePolicy = security.Policy{}.AllowFrameAncestors(sameOrigin)

// sameOrigin is the frame-ancestors source of the app's own origin.
const sameOrigin = "'self'"

// imagePath is where, under PublicSitePrefix, the live site serves a section photo (ImageURL).
const imagePath = "/img"

// maxImages caps how many section photos one page reads.
const maxImages = 200

// MountPublicSite registers the public website HTML, CSS, JSON-LD and llms.txt routes on r.
// All routes are public by construction (PublicAsset) and read only explicitly public data.
func (m *Module) MountPublicSite(r router.Router) {
	serveHTML := func(ctx router.Context) {
		snap, err := m.BuildSnapshot()
		if err != nil {
			ctx.WriteStatus(500)
			_, _ = ctx.Write([]byte("publicsite: could not render site"))
			return
		}
		ctx.SetHeader("Content-Type", "text/html; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(SiteHTML(snap)))
	}
	// The admin panel shows this page in a frame (ui.LivePreview): the page may be framed by its own origin only.
	framed := sitePolicy.Middleware()(serveHTML)
	r.PublicAsset(PublicSitePrefix, framed)
	r.PublicAsset(PublicSitePrefix+"/", framed)

	// A section photo, by id: public like the page that shows it, read through the entity's own file operation.
	r.PublicAsset(PublicSitePrefix+imagePath, func(ctx router.Context) {
		id, ok := router.QueryParam("?"+ctx.RawQuery(), Image_.Id)
		if !ok || id == "" {
			ctx.WriteStatus(404)
			return
		}
		m.readImage(id, func(file []byte, mime string, err error) {
			if err != nil {
				ctx.WriteStatus(404)
				return
			}
			ctx.SetHeader("Content-Type", mime)
			ctx.WriteStatus(200)
			_, _ = ctx.Write(file)
		})
	})

	r.PublicAsset(PublicSitePrefix+themePath, func(ctx router.Context) {
		snap, err := m.BuildSnapshot()
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		sheet := m.themeCSS(snap)
		if sheet == "" {
			ctx.WriteStatus(404)
			return
		}
		ctx.SetHeader("Content-Type", "text/css; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(sheet))
	})

	r.PublicAsset(PublicSitePrefix+scriptPath, func(ctx router.Context) {
		if m.script == "" {
			ctx.WriteStatus(404)
			return
		}
		ctx.SetHeader("Content-Type", "text/javascript; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(m.script))
	})

	r.PublicAsset(PublicSitePrefix+"/llms.txt", func(ctx router.Context) {
		snap, err := m.BuildSnapshot()
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		ctx.SetHeader("Content-Type", "text/plain; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(LLMsTxt(snap)))
	})

	r.PublicAsset(PublicSitePrefix+"/schema.json", func(ctx router.Context) {
		snap, err := m.BuildSnapshot()
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		ctx.SetHeader("Content-Type", "application/ld+json; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(JSONLD(snap)))
	})

	r.PublicAsset(PublicSitePrefix+"/snapshot.json", func(ctx router.Context) {
		snap, err := m.BuildSnapshot()
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		var out []byte
		if err := json.Encode(&snap, &out); err != nil {
			ctx.WriteStatus(500)
			return
		}
		ctx.SetHeader("Content-Type", "application/json; charset=utf-8")
		ctx.WriteStatus(200)
		_, _ = ctx.Write(out)
	})
}

// publicReader is who reads the site's photos on behalf of an anonymous visitor: the page is public, so is a photo.
const publicReader = "publicsite"

// readImage brings the bytes of the photo id, of a section or of a notice, through its entity's own file operation, as
// the admin screens do.
func (m *Module) readImage(id string, done func(file []byte, mime string, err error)) {
	fetcher := crud.LoopbackActingAs(nil, publicReader, m).(router.FileFetcher)
	read := func(entity string, done func(file []byte, mime string, err error)) {
		fetcher.FetchFile(router.Operation{Module: ModelName, Entity: entity + crud.FileOperationSuffix, Action: model.Read}, id, done)
	}
	read(ImageModel.Name, func(file []byte, mime string, err error) {
		if err != nil {
			read(NoticeImageModel.Name, done)
			return
		}
		done(file, mime, nil)
	})
}
