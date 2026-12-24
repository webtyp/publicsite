// Package sitescript builds, on the server, the JavaScript the public site's components need on the page. It reads
// each component's script, which is build-time code, so the package is marked as such: the server may run it, a
// shipped module (page, edge, Web Worker) never reaches it.
package sitescript

import (
	_ "webtyp.com/buildassets"
	sitenavjs "webtyp.com/components/sitenav/buildassets"
)

// Code is the script of the components the public site draws — the mobile menu's toggle — for
// publicsite.Module.WithScript. Read from each component's own RenderJS, so a fix there reaches the site.
//
//	m.WithScript(sitescript.Code())
func Code() string {
	code := ""
	for _, s := range sitenavjs.RenderJS() {
		code += s.Content + "\n"
	}
	return code
}
