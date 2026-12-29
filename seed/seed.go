package seed

import (
	_ "embed"

	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/router"
	"webtyp.com/time"
)

// demoUser is who uses the standalone demo (its only DemoCase) and who uploads the demo data.
const demoUser = "demo-user"

// DemoTenant is the tenant id used by the standalone demo.
const DemoTenant = "demo-tenant"

// DemoSnapshot returns realistic generic public data (organization, specialties, team, hours)
// for previewing the public website in standalone demos without importing other modules.
func DemoSnapshot() publicsite.Snapshot {
	today := time.MachineZone().Date(time.NowUnix())
	closed := demoClosures(today)
	return publicsite.Snapshot{
		Today:    today,
		Holidays: closed[:],
		Brand: publicsite.BrandInfo{
			Name:    "Centro Médico del Sur",
			Address: "Av. Libertad 420, Piso 2",
			City:    "Puerto Claro",
			Phone:   "+56 42 200 1100",
			Email:   "contacto@centrosur.example",
			Website: "https://centrosur.example",
		},
		Specialties: []publicsite.ServiceItem{
			{Name: "Medicina General", Image: "/img/about-care.jpg", Description: "Consultas preventivas, control crónico y atención cercana para toda la familia."},
			{Name: "Odontología y Ortodoncia", Image: "/img/specialty-dental.jpg", Description: "Diagnóstico digital, rehabilitación oral y ortodoncia en un espacio luminoso."},
			{Name: "Cardiología y Diagnóstico", Image: "/img/specialty-diagnostics.jpg", Description: "Evaluación cardiovascular, electrocardiogramas y ecografías con resultados oportunos."},
			{Name: "Atención Integral", Image: "/img/hero-clinic.jpg", Description: "Recepción ágil, espacios pensados para tu tranquilidad y horarios actualizados."},
		},
		Team: []publicsite.PersonItem{
			{Name: "Dra. Carolina Fuentes", Specialty: "Medicina General"},
			{Name: "Dr. Alejandro Morales", Specialty: "Cardiología"},
			{Name: "Dra. Sofía Valenzuela", Specialty: "Pediatría"},
			{Name: "Dr. Matías Rojas", Specialty: "Odontología"},
			{Name: "Dra. Valentina Paredes", Specialty: "Oftalmología"},
			{Name: "TM. Diego Herrera", Specialty: "Imagenología"},
		},
		Hours: []publicsite.HoursItem{
			{Days: "Lunes", Hours: "08:00 a 18:00", Weekday: 1, Opens: "08:00", Closes: "18:00"},
			{Days: "Martes", Hours: "08:00 a 18:00", Weekday: 2, Opens: "08:00", Closes: "18:00"},
			{Days: "Miércoles", Hours: "08:00 a 18:00", Weekday: 3, Opens: "08:00", Closes: "18:00"},
			{Days: "Jueves", Hours: "08:00 a 18:00", Weekday: 4, Opens: "08:00", Closes: "18:00"},
			{Days: "Viernes", Hours: "08:00 a 17:30", Weekday: 5, Opens: "08:00", Closes: "17:30"},
			{Days: "Sábado", Hours: "08:30 a 13:00", Weekday: 6, Opens: "08:30", Closes: "13:00"},
		},
	}
}

// demoClosures are two coming days the demo clinic closes, as its calendar would give them: the first one already
// announced; the second, marked by a doctor, waits for approval.
func demoClosures(today string) [2]publicsite.HolidayItem {
	return [2]publicsite.HolidayItem{
		{ID: "demo-closure-1", OnSave: true, Date: nextWeekday(today, 1), Name: "Desinfección general de los pabellones. Si tenías hora, te llamaremos para darte otra."},
		{ID: "demo-closure-2", OnSave: true, Date: nextWeekday(today, 4), Name: "Jornada de capacitación del equipo."},
	}
}

// nextWeekday is the first day from Monday to Friday at least n days after day.
func nextWeekday(day string, n int) string {
	at, _ := time.ParseDateUTC(day) // day comes from the clock
	at += time.Unix(n) * oneDay
	for time.WeekdayUTC(at)%6 == 0 { // Saturday or Sunday
		at += oneDay
	}
	year, month, d, _, _, _ := time.CivilUTC(at)
	return fmt.Sprintf("%04d-%02d-%02d", year, month, d)
}

const oneDay = time.Unix(time.Day)

type demoSource struct{}

func (demoSource) LoadPublicSnapshot() (publicsite.Snapshot, error) {
	return DemoSnapshot(), nil
}

// Demo photos uploaded to the sections, as a clinic would from each section's form.
var (
	//go:embed demo_hero_1.jpg
	demoHero1 []byte
	//go:embed demo_hero_2.jpg
	demoHero2 []byte
	//go:embed demo_about.jpg
	demoAbout []byte
)

// demoSection is one section of the demo page and the photos uploaded to it.
type demoSection struct {
	section publicsite.Section
	photos  [][]byte
	draft   bool // not ready to publish: only the editor shows it
}

// demoPage is the demo landing, top to bottom: every template once, in position order.
func demoPage() []demoSection {
	return []demoSection{
		{section: publicsite.Section{Kind: publicsite.SectionHero, Title: "Salud cercana, clara y sin filas",
			Subtitle: "Especialidades médicas, profesionales dedicados y horarios actualizados en tiempo real desde nuestra plataforma."},
			photos: [][]byte{demoHero1, demoHero2}},
		{section: publicsite.Section{Kind: publicsite.SectionAbout, Title: "Nuestra historia y compromiso",
			Subtitle: "Más de 15 años acompañando a las familias con medicina de calidad y trato humano.",
			Body:     "Combinamos **tecnología diagnóstica moderna** con un equipo clínico *cercano*.\n\n- Atención presencial y continua\n- Especialidades y horarios actualizados desde nuestro sistema\n- [Ver especialidades](#services)"},
			photos: [][]byte{demoAbout}},
		{section: publicsite.Section{Kind: publicsite.SectionServices, Title: "Especialidades"}},
		{section: publicsite.Section{Kind: publicsite.SectionTeam, Title: "Nuestro equipo"}},
		{section: publicsite.Section{Kind: publicsite.SectionHours, Title: "Horarios y contacto"}},
		{section: publicsite.Section{Kind: publicsite.SectionCustom, Title: "Campaña de invierno",
			Subtitle: "Vacunación sin hora previa durante junio y julio."}, draft: true},
	}
}

// Load populates the module's in-memory database with the demo settings, the page sections and their photos.
func Load(m *publicsite.Module) error {
	m.WithSource(demoSource{})
	c := crud.LoopbackActingAs(nil, demoUser, m)

	var outSettings publicsite.Settings
	var err error
	c.Call(crudOp(publicsite.SettingsModel.Name, model.Create), &crud.CreateArgs{
		Records: []model.Model{&publicsite.Settings{
			Domain:          "centrosur.example",
			Theme:           publicsite.ThemeLanding,
			KnownAs:         "Los Aromos\nClínica Aromos",
			MetaDescription: "Medicina general, odontología, cardiología y oftalmología en el centro de Puerto Claro. Pide tu hora por teléfono o WhatsApp.",
			PrimaryColor:    "#0f6b5b",
			AccentColor:     "#c88a2e",
			IsPublished:     true,
		}},
	}, &outSettings, func(e error) { err = e })
	if err != nil {
		return err
	}

	sender := c.(router.FileSender)
	for i, d := range demoPage() {
		sec := d.section
		sec.Position = int64(i + 1)
		sec.IsVisible = !d.draft
		var created publicsite.Section
		c.Call(crudOp(publicsite.SectionModel.Name, model.Create), &crud.CreateArgs{Records: []model.Model{&sec}}, &created, func(e error) { err = e })
		if err != nil {
			return err
		}
		for _, photo := range d.photos {
			row := &publicsite.Image{SectionId: created.Id}
			sender.SendFile(crudOp(publicsite.ImageModel.Name, model.Create), row, photo, row, func(e error) { err = e })
			if err != nil {
				return err
			}
		}
	}
	today := time.MachineZone().Date(time.NowUnix())
	var notice publicsite.Notice
	c.Call(crudOp(publicsite.NoticeModel.Name, model.Create), &crud.CreateArgs{Records: []model.Model{&publicsite.Notice{
		Title:     "Vacunación sin hora previa",
		Message:   "De lunes a viernes, de 9:00 a 13:00, en el primer piso.\nTrae tu carnet y tu libreta de vacunas.",
		ShowFrom:  today,
		ShowUntil: nextWeekday(today, 20),
	}}}, &notice, func(e error) { err = e })
	if err != nil {
		return err
	}
	photo := &publicsite.NoticeImage{NoticeId: notice.Id}
	sender.SendFile(crudOp(publicsite.NoticeImageModel.Name, model.Create), photo, demoAbout, photo, func(e error) { err = e })
	return err
}

func crudOp(entity string, action model.Action) router.Operation {
	return router.Operation{Module: publicsite.ModelName, Entity: entity, Action: action}
}
