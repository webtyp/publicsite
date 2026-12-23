package publicsite

import "webtyp.com/image"

// RenderImages declares every raster image served by the publicsite standalone demo.
// Read by sitec via AST: must remain a hand-written composite literal.
func RenderImages() []image.Asset {
	return []image.Asset{
		{Path: "img/hero-clinic.jpg", Variants: image.AllVariants, Alt: "Recepción luminosa de Centro Médico del Sur"},
		{Path: "img/about-care.jpg", Variants: image.AllVariants, Alt: "Consulta médica cercana en Centro Médico del Sur"},
		{Path: "img/specialty-dental.jpg", Variants: image.AllVariants, Alt: "Box moderno de odontología y ortodoncia"},
		{Path: "img/specialty-diagnostics.jpg", Variants: image.AllVariants, Alt: "Sala de cardiología y diagnóstico por imágenes"},
	}
}
