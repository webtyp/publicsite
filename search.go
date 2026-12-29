package publicsite

import (
	"webtyp.com/escape"
	"webtyp.com/fmt"
)

// SearchDescriptionLength is about how many letters of the description a search engine shows before it cuts it.
const SearchDescriptionLength = 155

// BusinessType is what the place is for search engines, a type of schema.org: with it and an address they can show
// the place on a map, with its phone and opening hours.
type BusinessType string

// The kinds of place in use; any other local business type of schema.org is as good.
const (
	LocalBusiness BusinessType = "LocalBusiness"
	MedicalClinic BusinessType = "MedicalClinic"
)

// organizationType is a place with no address to go to.
const organizationType = "Organization"

const httpsPrefix = "https://"

// Files search engines look for at the root of the site.
const (
	homePage    = "index.html"
	sitemapPath = "sitemap.xml"
	robotsPath  = "robots.txt"
)

// WithBusinessType says what the place is for search engines. Without it, LocalBusiness.
//
//	m.WithBusinessType(publicsite.MedicalClinic)
func (m *Module) WithBusinessType(kind BusinessType) *Module {
	m.businessType = kind
	return m
}

// OtherNames are the names people use for the place besides its own, the most used first (known_as, one per line).
func (s Settings) OtherNames() []string {
	var names []string
	for _, line := range fmt.Split(s.KnownAs, "\n") {
		if line = fmt.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names
}

// SearchTitle is the title of the home page, the line people press in a search: the name of the place, the name the
// city uses for it and the city, so a search for any of them finds the page.
func SearchTitle(snap Snapshot) string {
	title := snap.Brand.Name
	if title == "" {
		title = snap.Settings.Domain
	}
	if title == "" {
		return defaultName
	}
	if name := firstName(snap.Settings.OtherNames()); name != "" {
		title += " (" + name + ")"
	}
	if city := snap.Brand.City; city != "" && !fmt.Contains(title, city) {
		title += " en " + city
	}
	return title
}

// SearchDescription is the text a search engine shows under the title: the one written for it, else the lead of the
// cover.
func SearchDescription(snap Snapshot) string { return searchDescription(snap.Settings, snap.Sections) }

func searchDescription(settings Settings, sections []Section) string {
	if settings.MetaDescription != "" {
		return settings.MetaDescription
	}
	for _, sec := range sections {
		if sec.Kind == SectionHero && sec.IsVisible && sec.Subtitle != "" {
			return sec.Subtitle
		}
	}
	return ""
}

// SiteName is the short name of the site: the one people use, else the name of the place.
func SiteName(snap Snapshot) string {
	if name := firstName(snap.Settings.OtherNames()); name != "" {
		return name
	}
	return snap.Brand.Name
}

// JSONLD tells search engines and assistants, in schema.org's words, what the place is and that this is its site.
func JSONLD(snap Snapshot) string {
	names := snap.Settings.OtherNames()
	home := pageAddress(snap, homePage)

	place := jsonObject{}
	place.text("@type", string(businessTypeOf(snap)))
	place.text("name", snap.Brand.Name)
	place.texts("alternateName", names)
	place.text("url", home)
	place.text("description", snap.Settings.MetaDescription)
	place.text("telephone", snap.Brand.Phone)
	place.text("email", snap.Brand.Email)
	if snap.Brand.Address != "" {
		address := jsonObject{}
		address.text("@type", "PostalAddress")
		address.text("streetAddress", snap.Brand.Address)
		address.text("addressLocality", snap.Brand.City)
		place.raw("address", address.String())
		place.raw("openingHoursSpecification", openingHours(snap))
	}
	place.text("image", shareImage(snap, snap.Sections))
	place.text("hasMap", secureAddress(snap.Settings.MapsUrl))
	if profile := secureAddress(snap.Settings.InstagramUrl); profile != "" {
		place.texts("sameAs", []string{profile})
	}
	graph := place.String()

	if home != "" {
		site := jsonObject{}
		site.text("@type", "WebSite")
		site.text("name", SiteName(snap))
		if len(names) > 0 {
			site.texts("alternateName", append([]string{snap.Brand.Name}, names[1:]...))
		}
		site.text("url", home)
		graph += "," + site.String()
	}
	return `{"@context":"https://schema.org","@graph":[` + graph + `]}`
}

// businessTypeOf is what the place is in schema.org; a business on the map needs an address.
func businessTypeOf(snap Snapshot) BusinessType {
	switch {
	case snap.Brand.Address == "":
		return organizationType
	case snap.BusinessType == "":
		return LocalBusiness
	}
	return snap.BusinessType
}

// weekdaysInEnglish are schema.org's days, by HoursItem.Weekday.
var weekdaysInEnglish = [...]string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// allDayClosed is both hours of a day the place does not open, as Google reads it.
const allDayClosed = "00:00"

// openingHours lists the opening hours that say their day and both times, and the coming days the place closes; "" when
// there is none.
func openingHours(snap Snapshot) string {
	list := ""
	for _, h := range snap.Hours {
		if h.Weekday < 1 || h.Weekday >= len(weekdaysInEnglish) || h.Opens == "" || h.Closes == "" {
			continue
		}
		day := jsonObject{}
		day.text("@type", "OpeningHoursSpecification")
		day.text("dayOfWeek", weekdaysInEnglish[h.Weekday])
		day.text("opens", h.Opens)
		day.text("closes", h.Closes)
		if list != "" {
			list += ","
		}
		list += day.String()
	}
	if list == "" {
		return ""
	}
	for _, d := range snap.ClosedDays() {
		day := jsonObject{}
		day.text("@type", "OpeningHoursSpecification")
		day.text("opens", allDayClosed)
		day.text("closes", allDayClosed)
		day.text("validFrom", d.Date)
		day.text("validThrough", d.Date)
		list += "," + day.String()
	}
	return "[" + list + "]"
}

// Sitemap lists the pages of the site for search engines; "" without a domain, whose addresses are complete ones.
func Sitemap(snap Snapshot, pages []string) string {
	if snap.Settings.Domain == "" {
		return ""
	}
	b := fmt.Convert(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, page := range pages {
		b.Write("<url><loc>" + escape.HTML(pageAddress(snap, page)) + "</loc></url>\n")
	}
	b.Write("</urlset>\n")
	return b.String()
}

// RobotsTxt lets every search engine read the site and tells it where the sitemap is; "" without a domain.
func RobotsTxt(snap Snapshot) string {
	if snap.Settings.Domain == "" {
		return ""
	}
	return "User-agent: *\nAllow: /\n\nSitemap: " + httpsPrefix + snap.Settings.Domain + "/" + sitemapPath + "\n"
}

// pageAddress is the one public address of a page of the published site, as the host serves it: without index.html
// nor .html. "" without a domain.
func pageAddress(snap Snapshot, path string) string {
	if snap.Settings.Domain == "" {
		return ""
	}
	return httpsPrefix + snap.Settings.Domain + "/" + fmt.TrimSuffix(fmt.TrimSuffix(fmt.TrimPrefix(path, "/"), homePage), ".html")
}

// shareImage is the photo shown when somebody shares the site: the first one of its cover. Only a photo the published
// site carries has a public address.
func shareImage(snap Snapshot, sections []Section) string {
	if snap.Settings.Domain == "" {
		return ""
	}
	for _, sec := range sections {
		if sec.Kind != SectionHero || !sec.IsVisible {
			continue
		}
		for _, img := range snap.ImagesOf(sec.Id) {
			if fmt.HasPrefix(img, imagePath+"/") {
				return httpsPrefix + snap.Settings.Domain + img
			}
		}
	}
	return ""
}

// secureAddress is address when it is a complete https one, else "".
func secureAddress(address string) string {
	if fmt.HasPrefix(address, httpsPrefix) {
		return address
	}
	return ""
}

// placeName is what a photo of the place shows: its name and city.
func placeName(b BrandInfo) string {
	if b.City == "" || fmt.Contains(b.Name, b.City) {
		return b.Name
	}
	return b.Name + ", " + b.City
}

// fullAddress is the address as people read it, with its city unless it already says it.
func fullAddress(b BrandInfo) string {
	if b.Address == "" || b.City == "" || fmt.Contains(b.Address, b.City) {
		return b.Address
	}
	return b.Address + ", " + b.City
}

func firstName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

// jsonObject writes a JSON object field by field; an empty value is left out.
type jsonObject struct{ fields string }

func (o *jsonObject) raw(name, value string) {
	if value == "" {
		return
	}
	if o.fields != "" {
		o.fields += ","
	}
	o.fields += `"` + name + `":` + value
}

func (o *jsonObject) text(name, value string) {
	if value != "" {
		o.raw(name, `"`+escapeJSON(value)+`"`)
	}
}

// texts writes one value as a text and several as a list, both valid in schema.org.
func (o *jsonObject) texts(name string, values []string) {
	if len(values) == 1 {
		o.text(name, values[0])
		return
	}
	list := ""
	for _, v := range values {
		if v == "" {
			continue
		}
		if list != "" {
			list += ","
		}
		list += `"` + escapeJSON(v) + `"`
	}
	if list != "" {
		o.raw(name, "["+list+"]")
	}
}

func (o *jsonObject) String() string { return "{" + o.fields + "}" }

// escapeJSON escapes s for a JSON string that travels inside a <script>: a "<" could close it.
func escapeJSON(s string) string {
	b := fmt.Convert("")
	escape.JSON(b, s)
	return replaceAll(b.String(), "<", `\u003c`)
}
