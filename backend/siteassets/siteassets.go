// Package siteassets builds, on the server, what the public site's page needs from the components it draws: the
// inline icon sprite, the page script and the stylesheet. It reads each component's build-time code, so the package
// is marked as such: the server may run it, a shipped module (page, edge, Web Worker) never reaches it.
//
//	m.WithSprite(siteassets.Sprite()).WithScript(siteassets.Script()).WithPublisher(pub, siteassets.Stylesheet)
package siteassets

import (
	_ "webtyp.com/buildassets"
	infobarassets "webtyp.com/components/infobar/buildassets"
	sitenavassets "webtyp.com/components/sitenav/buildassets"
	landingassets "webtyp.com/layout/landing/buildassets"
	sitecss "webtyp.com/publicsite/buildassets"
	"webtyp.com/svg/sprite"
)

// Sprite is the inline sprite of the icons the public site draws — the info bar and contact icons, the mobile
// menu — for publicsite.Module.WithSprite. Built from each component's own icon sprite, so a glyph changed there
// changes here. Hidden: it only holds symbols for the page's <use> references.
func Sprite() string {
	markup := sprite.MergeAll(infobarassets.IconSvg(), sitenavassets.IconSvg()).String()
	const open = "<svg "
	if len(markup) > len(open) && markup[:len(open)] == open {
		return open + `hidden aria-hidden="true" ` + markup[len(open):]
	}
	return markup
}

// Script is the script of what the public site draws — the mobile menu's toggle, the window of the notices — for
// publicsite.Module.WithScript. Read from each component's own RenderJS, so a fix there reaches the site.
func Script() string {
	code := ""
	for _, s := range append(sitenavassets.RenderJS(), landingassets.RenderJS()...) {
		code += s.Content + "\n"
	}
	return code
}

// Stylesheet is the public site's own stylesheet (landing and the components it draws), for the static site a
// publicsite.Module publishes: the page needs these rules, not the whole application's sheet.
func Stylesheet() string {
	return sitecss.DefaultStylesheet()
}
