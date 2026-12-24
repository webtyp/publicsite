// Package sitesprite builds the inline icon sprite of the public site on the server. It reads each component's icon
// geometry, which is build-time code, so the package is marked as such: the server may run it, a shipped module
// (page, edge, Web Worker) never reaches it.
package sitesprite

import (
	_ "webtyp.com/buildassets"
	infobarsvg "webtyp.com/components/infobar/buildassets"
	sitenavsvg "webtyp.com/components/sitenav/buildassets"
	"webtyp.com/svg/sprite"
)

// Markup is the inline sprite of the icons the public site draws — the info bar and contact icons, the mobile
// menu — for publicsite.Module.WithSprite. Built from each component's own icon sprite, so a glyph changed there
// changes here. Hidden: it only holds symbols for the page's <use> references.
//
//	m.WithSprite(sitesprite.Markup())
func Markup() string {
	markup := sprite.MergeAll(infobarsvg.IconSvg(), sitenavsvg.IconSvg()).String()
	const open = "<svg "
	if len(markup) > len(open) && markup[:len(open)] == open {
		return open + `hidden aria-hidden="true" ` + markup[len(open):]
	}
	return markup
}
