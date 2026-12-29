package publicsite

import (
	"strings"

	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/time"
)

const maxPublicRowsPerEntity = 200

var weekdayNames = [8]string{
	0: "Domingo",
	1: "Lunes",
	2: "Martes",
	3: "Miércoles",
	4: "Jueves",
	5: "Viernes",
	6: "Sábado",
	7: "Domingo",
}

// ModulesSource implements Source by reading every entity across Modules that declares PublicKind != model.PublicNone.
// Rows whose PublicShownWhenTrue boolean field is false are omitted; only fields carrying a PublicRole enter Snapshot.
//
//	m.WithSource(publicsite.ModulesSource{
//		Modules:      func() []crud.Module { return d.Modules() },
//		SanitizeIcon: publicsitebackend.IconDataURL,
//		LogoURL:      "/" + favicon.LargestIcon,
//		LogoFile:     func() []byte { return appIcon(d) },
//		Log:          d.Log,
//	})
type ModulesSource struct {
	Modules      func() []crud.Module
	SanitizeIcon func(svg string) (string, error)
	LogoURL      string
	LogoFile     func() []byte
	Log          func(...any)
}

type entityCollector struct {
	entities []crud.StoredEntity
}

func (c *entityCollector) AddStoredEntity(e crud.StoredEntity) {
	c.entities = append(c.entities, e)
}

type noopRoute struct{}

func (noopRoute) RequiresMFA() crud.Route    { return noopRoute{} }
func (noopRoute) Describe(string) crud.Route { return noopRoute{} }

func (c *entityCollector) AddReadOnlyEntity(model.ModuleNaming, func() model.Model, func(crud.CurrentUser, crud.ReadArgs, model.Model) (model.ModelSlice, error)) crud.Route {
	return noopRoute{}
}

// LoadPublicSnapshot walks every mounted module and projects only declared public entities and public fields.
func (s ModulesSource) LoadPublicSnapshot() (Snapshot, error) {
	var snap Snapshot
	if s.Modules == nil {
		return snap, nil
	}

	for _, mod := range s.Modules() {
		if mod == nil {
			continue
		}
		def := mod.Definition()
		var publicDefs []model.Definition
		for _, entDef := range def.Entities {
			if entDef.PublicKind != model.PublicNone {
				publicDefs = append(publicDefs, entDef)
			}
		}
		if len(publicDefs) == 0 {
			continue
		}

		var col entityCollector
		mod.MountOperations(&col)

		for _, entDef := range publicDefs {
			stored, ok := findStoredEntity(col.entities, entDef.Name)
			if !ok || stored.Store == nil || stored.NewList == nil {
				continue
			}
			newRow := func() model.Model {
				return stored.NewList().Append().(model.Model)
			}
			_ = stored.Store.ReadAll(newRow, crud.Query{Limit: maxPublicRowsPerEntity}, func(row model.Model) {
				s.projectRow(&snap, entDef, row)
			})
		}
	}

	if snap.Brand.LogoURL == "" && s.LogoURL != "" {
		snap.Brand.LogoURL = s.LogoURL
	}
	if len(snap.Brand.LogoFile) == 0 && s.LogoFile != nil {
		snap.Brand.LogoFile = s.LogoFile()
	}
	return snap, nil
}

func findStoredEntity(list []crud.StoredEntity, name string) (crud.StoredEntity, bool) {
	for _, e := range list {
		if e.Model != nil && e.Model.ModelName() == name {
			return e, true
		}
	}
	return crud.StoredEntity{}, false
}

func (s ModulesSource) projectRow(snap *Snapshot, def model.Definition, row model.Model) {
	if row == nil || row.IsNil() {
		return
	}
	fields := row.Schema()
	ptrs := row.Pointers()
	n := len(fields)
	if len(ptrs) < n {
		n = len(ptrs)
	}

	// Gate check: every PublicShownWhenTrue field must be true for the row to appear publicly.
	for i := 0; i < n; i++ {
		if fields[i].PublicRole == model.PublicShownWhenTrue {
			if b, ok := ptrs[i].(*bool); ok && !*b {
				return
			}
		}
	}

	onSave := def.PublicTiming == model.PublishedOnSave
	switch def.PublicKind {
	case model.PublicOrganization:
		snap.Brand.ID, snap.Brand.OnSave = keyOf(fields[:n], ptrs[:n]), onSave
		projectOrganization(&snap.Brand, fields[:n], ptrs[:n])
	case model.PublicService:
		s.projectService(snap, fields[:n], ptrs[:n])
	case model.PublicPerson:
		projectPerson(snap, fields[:n], ptrs[:n])
	case model.PublicHours:
		projectHours(snap, onSave, fields[:n], ptrs[:n])
	case model.PublicHoliday:
		projectHoliday(snap, onSave, fields[:n], ptrs[:n])
	case model.PublicArticle:
		projectArticle(snap, fields[:n], ptrs[:n])
	}
}

func projectOrganization(brand *BrandInfo, fields []model.Field, ptrs []any) {
	for i, f := range fields {
		v := readPublicString(ptrs[i])
		if v == "" {
			continue
		}
		switch f.PublicRole {
		case model.PublicTitle:
			brand.Name = v
		case model.PublicAddress:
			brand.Address = v
		case model.PublicCity:
			brand.City = v
		case model.PublicPhone:
			brand.Phone = v
		case model.PublicEmail:
			brand.Email = v
		case model.PublicWebsite:
			brand.Website = v
		}
	}
}

func (s ModulesSource) projectService(snap *Snapshot, fields []model.Field, ptrs []any) {
	var item ServiceItem
	hasPriceRole := false
	for i, f := range fields {
		if f.PublicRole == model.PublicPrice {
			hasPriceRole = true
		}
		v := readPublicString(ptrs[i])
		if v == "" {
			continue
		}
		switch f.PublicRole {
		case model.PublicTitle:
			item.Name = v
		case model.PublicSummary, model.PublicBody:
			if item.Description == "" {
				item.Description = v
			}
		case model.PublicPrice:
			item.Price = v
		case model.PublicImage:
			trimmed := strings.TrimSpace(v)
			if strings.HasPrefix(trimmed, "<svg") || strings.HasPrefix(trimmed, "<?xml") {
				if s.SanitizeIcon != nil {
					if dataURL, err := s.SanitizeIcon(trimmed); err == nil {
						item.Icon = dataURL
					} else if s.Log != nil {
						s.Log("publicsite: icon rejected for", item.Name, ":", err)
					}
				}
			} else {
				item.Image = v
			}
		}
	}
	if item.Name == "" {
		return
	}
	if hasPriceRole {
		snap.Services = append(snap.Services, item)
	} else {
		snap.Specialties = append(snap.Specialties, item)
	}
}

func projectPerson(snap *Snapshot, fields []model.Field, ptrs []any) {
	var p PersonItem
	hasSummaryRole := false
	for i, f := range fields {
		switch f.PublicRole {
		case model.PublicTitle:
			p.Name = readPublicString(ptrs[i])
		case model.PublicSummary:
			hasSummaryRole = true
			p.Specialty = readPublicString(ptrs[i])
		}
	}
	if p.Name == "" || (hasSummaryRole && p.Specialty == "") {
		return
	}
	snap.Team = append(snap.Team, p)
}

func projectHours(snap *Snapshot, onSave bool, fields []model.Field, ptrs []any) {
	var day string
	weekday := 0
	var parts []string
	for i, f := range fields {
		if f.PublicRole != model.PublicSchedule {
			continue
		}
		if iv, ok := readPublicInt(ptrs[i]); ok {
			if day == "" && iv >= 0 && int(iv) < len(weekdayNames) {
				day = weekdayNames[iv]
				if weekday = int(iv); weekday == 0 {
					weekday = 7 // both 0 and 7 are Sunday
				}
			}
			continue
		}
		if v := readPublicString(ptrs[i]); v != "" {
			parts = append(parts, v)
		}
	}
	if day == "" && len(parts) == 0 {
		return
	}
	hours := strings.Join(parts, " – ")
	item := HoursItem{ID: keyOf(fields, ptrs), OnSave: onSave, Days: day, Hours: hours}
	if len(parts) == 2 {
		item.Weekday, item.Opens, item.Closes = weekday, parts[0], parts[1]
	}
	snap.Hours = append(snap.Hours, item)
}

func projectHoliday(snap *Snapshot, onSave bool, fields []model.Field, ptrs []any) {
	item := HolidayItem{ID: keyOf(fields, ptrs), OnSave: onSave}
	for i, f := range fields {
		switch f.PublicRole {
		case model.PublicTitle:
			item.Name = readPublicString(ptrs[i])
		case model.PublicDate:
			item.Date = readPublicDate(ptrs[i])
		}
	}
	if item.Date != "" {
		snap.Holidays = append(snap.Holidays, item)
	}
}

func projectArticle(snap *Snapshot, fields []model.Field, ptrs []any) {
	var item ArticleItem
	for i, f := range fields {
		if f.DB != nil && f.DB.PK && item.Slug == "" {
			item.Slug = readPublicString(ptrs[i])
		}
		v := readPublicString(ptrs[i])
		if v == "" {
			continue
		}
		switch f.PublicRole {
		case model.PublicTitle:
			item.Title = v
		case model.PublicSummary:
			item.Summary = v
		case model.PublicBody:
			item.Body = v
		case model.PublicImage:
			item.Image = v
		case model.PublicDate:
			item.Date = v
		}
	}
	if item.Title != "" {
		snap.Articles = append(snap.Articles, item)
	}
}

// keyOf is the primary key of a row.
func keyOf(fields []model.Field, ptrs []any) string {
	for i, f := range fields {
		if f.DB != nil && f.DB.PK {
			return readPublicString(ptrs[i])
		}
	}
	return ""
}

// readPublicDate reads a day as "2026-12-30": a text already is, a number is its midnight in UTC, in seconds.
func readPublicDate(ptr any) string {
	if seconds, ok := readPublicInt(ptr); ok {
		if seconds == 0 {
			return ""
		}
		return isoDay(time.Unix(seconds))
	}
	return readPublicString(ptr)
}

func readPublicInt(ptr any) (int64, bool) {
	switch p := ptr.(type) {
	case *int64:
		if p != nil {
			return *p, true
		}
	case *int:
		if p != nil {
			return int64(*p), true
		}
	}
	return 0, false
}

func readPublicString(ptr any) string {
	switch p := ptr.(type) {
	case *string:
		if p != nil {
			return *p
		}
	case *int64:
		if p != nil && *p != 0 {
			return fmt.Sprint(*p)
		}
	case *int:
		if p != nil && *p != 0 {
			return fmt.Sprint(*p)
		}
	case *float64:
		if p != nil && *p != 0 {
			return fmt.Sprint(*p)
		}
	}
	return ""
}
