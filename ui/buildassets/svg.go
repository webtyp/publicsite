// Package buildassets hands the build the globe icon used by the publicsite screens: only its reference reaches the browser.
package buildassets

import (
	globesvg "webtyp.com/icons/globe/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the build the publicsite icon sprite.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(globesvg.Def())
}
