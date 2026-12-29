package publicsite

import "webtyp.com/model"

// encodeRecord writes the record a fact comes from.
func encodeRecord(w model.FieldWriter, id string, onSave bool) {
	if id != "" {
		w.String("id", id)
	}
	if onSave {
		w.Bool("on_save", true)
	}
}

func decodeRecord(r model.FieldReader) (id string, onSave bool) {
	id, _ = r.String("id")
	onSave, _ = r.Bool("on_save")
	return id, onSave
}

func (b *BrandInfo) IsNil() bool { return b == nil }

func (b *BrandInfo) EncodeFields(w model.FieldWriter) {
	encodeRecord(w, b.ID, b.OnSave)
	if b.Name != "" {
		w.String("name", b.Name)
	}
	if b.Address != "" {
		w.String("address", b.Address)
	}
	if b.City != "" {
		w.String("city", b.City)
	}
	if b.Phone != "" {
		w.String("phone", b.Phone)
	}
	if b.Email != "" {
		w.String("email", b.Email)
	}
	if b.Website != "" {
		w.String("website", b.Website)
	}
	if b.LogoURL != "" {
		w.String("logo_url", b.LogoURL)
	}
}

func (b *BrandInfo) DecodeFields(r model.FieldReader) {
	b.ID, b.OnSave = decodeRecord(r)
	if v, ok := r.String("name"); ok {
		b.Name = v
	}
	if v, ok := r.String("address"); ok {
		b.Address = v
	}
	if v, ok := r.String("city"); ok {
		b.City = v
	}
	if v, ok := r.String("phone"); ok {
		b.Phone = v
	}
	if v, ok := r.String("email"); ok {
		b.Email = v
	}
	if v, ok := r.String("website"); ok {
		b.Website = v
	}
	if v, ok := r.String("logo_url"); ok {
		b.LogoURL = v
	}
}

func (s *ServiceItem) IsNil() bool { return s == nil }

func (s *ServiceItem) EncodeFields(w model.FieldWriter) {
	if s.Name != "" {
		w.String("name", s.Name)
	}
	if s.Slug != "" {
		w.String("slug", s.Slug)
	}
	if s.Description != "" {
		w.String("description", s.Description)
	}
	if s.Category != "" {
		w.String("category", s.Category)
	}
	if s.Image != "" {
		w.String("image", s.Image)
	}
	if s.Icon != "" {
		w.String("icon", s.Icon)
	}
	if s.Price != "" {
		w.String("price", s.Price)
	}
}

func (s *ServiceItem) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("name"); ok {
		s.Name = v
	}
	if v, ok := r.String("slug"); ok {
		s.Slug = v
	}
	if v, ok := r.String("description"); ok {
		s.Description = v
	}
	if v, ok := r.String("category"); ok {
		s.Category = v
	}
	if v, ok := r.String("image"); ok {
		s.Image = v
	}
	if v, ok := r.String("icon"); ok {
		s.Icon = v
	}
	if v, ok := r.String("price"); ok {
		s.Price = v
	}
}

func (p *PersonItem) IsNil() bool { return p == nil }

func (p *PersonItem) EncodeFields(w model.FieldWriter) {
	if p.Name != "" {
		w.String("name", p.Name)
	}
	if p.Specialty != "" {
		w.String("specialty", p.Specialty)
	}
}

func (p *PersonItem) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("name"); ok {
		p.Name = v
	}
	if v, ok := r.String("specialty"); ok {
		p.Specialty = v
	}
}

func (h *HoursItem) IsNil() bool { return h == nil }

func (h *HoursItem) EncodeFields(w model.FieldWriter) {
	encodeRecord(w, h.ID, h.OnSave)
	if h.Days != "" {
		w.String("days", h.Days)
	}
	if h.Hours != "" {
		w.String("hours", h.Hours)
	}
	if h.Weekday != 0 {
		w.Int("weekday", int64(h.Weekday))
	}
	if h.Opens != "" {
		w.String("opens", h.Opens)
	}
	if h.Closes != "" {
		w.String("closes", h.Closes)
	}
}

func (h *HoursItem) DecodeFields(r model.FieldReader) {
	h.ID, h.OnSave = decodeRecord(r)
	if v, ok := r.String("days"); ok {
		h.Days = v
	}
	if v, ok := r.String("hours"); ok {
		h.Hours = v
	}
	if v, ok := r.Int("weekday"); ok {
		h.Weekday = int(v)
	}
	if v, ok := r.String("opens"); ok {
		h.Opens = v
	}
	if v, ok := r.String("closes"); ok {
		h.Closes = v
	}
}

func (h *HolidayItem) IsNil() bool { return h == nil }

func (h *HolidayItem) EncodeFields(w model.FieldWriter) {
	encodeRecord(w, h.ID, h.OnSave)
	if h.Date != "" {
		w.String("date", h.Date)
	}
	if h.Name != "" {
		w.String("name", h.Name)
	}
}

func (h *HolidayItem) DecodeFields(r model.FieldReader) {
	h.ID, h.OnSave = decodeRecord(r)
	if v, ok := r.String("date"); ok {
		h.Date = v
	}
	if v, ok := r.String("name"); ok {
		h.Name = v
	}
}

func (n *NoticeItem) IsNil() bool { return n == nil }

func (n *NoticeItem) EncodeFields(w model.FieldWriter) {
	w.String("id", n.ID)
	w.String("title", n.Title)
	if n.Text != "" {
		w.String("text", n.Text)
	}
	if n.Image != "" {
		w.String("image", n.Image)
	}
	w.String("from", n.From)
	w.String("until", n.Until)
}

func (n *NoticeItem) DecodeFields(r model.FieldReader) {
	n.ID, _ = r.String("id")
	n.Title, _ = r.String("title")
	n.Text, _ = r.String("text")
	n.Image, _ = r.String("image")
	n.From, _ = r.String("from")
	n.Until, _ = r.String("until")
}

func (i *SectionImage) IsNil() bool { return i == nil }

func (i *SectionImage) EncodeFields(w model.FieldWriter) {
	w.String("section", i.SectionID)
	w.String("url", i.URL)
}

func (i *SectionImage) DecodeFields(r model.FieldReader) {
	i.SectionID, _ = r.String("section")
	i.URL, _ = r.String("url")
}

func (a *ArticleItem) IsNil() bool { return a == nil }

func (a *ArticleItem) EncodeFields(w model.FieldWriter) {
	w.String("slug", a.Slug)
	w.String("title", a.Title)
	w.String("summary", a.Summary)
	w.String("body", a.Body)
	w.String("image", a.Image)
	w.String("date", a.Date)
}

func (a *ArticleItem) DecodeFields(r model.FieldReader) {
	a.Slug, _ = r.String("slug")
	a.Title, _ = r.String("title")
	a.Summary, _ = r.String("summary")
	a.Body, _ = r.String("body")
	a.Image, _ = r.String("image")
	a.Date, _ = r.String("date")
}

func (i *StatItem) IsNil() bool { return i == nil }

func (i *StatItem) EncodeFields(w model.FieldWriter) {
	w.String("value", i.Value)
	w.String("label", i.Label)
}

func (i *StatItem) DecodeFields(r model.FieldReader) {
	i.Value, _ = r.String("value")
	i.Label, _ = r.String("label")
}

// storedSite is the whole content of the site as the module keeps it for itself (PublishedSiteModel): the public data of
// Snapshot and also what its editor writes. It is never served.
type storedSite struct{ site *Snapshot }

func (s storedSite) IsNil() bool { return s.site == nil }

func (s storedSite) EncodeFields(w model.FieldWriter) {
	public := *s.site
	public.Today = "" // when it was drawn is not content
	public.EncodeFields(w)
	w.Object("settings", &s.site.Settings)
	encodeList(w, "sections", s.site.Sections, func(i *Section) model.Encodable { return i })
	encodeList(w, "images", s.site.Images, func(i *SectionImage) model.Encodable { return i })
	encodeList(w, "notices", s.site.Notices, func(i *NoticeItem) model.Encodable { return i })
	encodeList(w, "articles", s.site.Articles, func(i *ArticleItem) model.Encodable { return i })
	encodeList(w, "stats", s.site.Stats, func(i *StatItem) model.Encodable { return i })
}

func (s storedSite) DecodeFields(r model.FieldReader) {
	s.site.DecodeFields(r)
	r.Object("settings", &s.site.Settings)
	s.site.Sections = decodeList(r, "sections", func(i *Section) model.Decodable { return i })
	s.site.Images = decodeList(r, "images", func(i *SectionImage) model.Decodable { return i })
	s.site.Notices = decodeList(r, "notices", func(i *NoticeItem) model.Decodable { return i })
	s.site.Articles = decodeList(r, "articles", func(i *ArticleItem) model.Decodable { return i })
	s.site.Stats = decodeList(r, "stats", func(i *StatItem) model.Decodable { return i })
}

func encodeList[T any](w model.FieldWriter, name string, list []T, item func(*T) model.Encodable) {
	if len(list) == 0 {
		return
	}
	arr := w.Array(name, len(list))
	for i := range list {
		arr.Object(item(&list[i]))
	}
}

func decodeList[T any](r model.FieldReader, name string, item func(*T) model.Decodable) []T {
	ar, ok := r.Array(name)
	if !ok {
		return nil
	}
	var list []T
	for i := 0; i < ar.Len(); i++ {
		var v T
		if ar.Object(i, item(&v)) {
			list = append(list, v)
		}
	}
	return list
}

func (s *Snapshot) IsNil() bool { return s == nil }

// EncodeFields serializes the public projection of Snapshot for the in-browser preview (/site/snapshot.json).
func (s *Snapshot) EncodeFields(w model.FieldWriter) {
	w.Object("brand", &s.Brand)
	if s.Today != "" {
		w.String("today", s.Today)
	}
	if len(s.Specialties) > 0 {
		arr := w.Array("specialties", len(s.Specialties))
		for i := range s.Specialties {
			arr.Object(&s.Specialties[i])
		}
	}
	if len(s.Services) > 0 {
		arr := w.Array("services", len(s.Services))
		for i := range s.Services {
			arr.Object(&s.Services[i])
		}
	}
	if len(s.Team) > 0 {
		arr := w.Array("team", len(s.Team))
		for i := range s.Team {
			arr.Object(&s.Team[i])
		}
	}
	if len(s.Hours) > 0 {
		arr := w.Array("hours", len(s.Hours))
		for i := range s.Hours {
			arr.Object(&s.Hours[i])
		}
	}
	if len(s.Holidays) > 0 {
		arr := w.Array("holidays", len(s.Holidays))
		for i := range s.Holidays {
			arr.Object(&s.Holidays[i])
		}
	}
}

// DecodeFields restores the public projection of Snapshot received from /site/snapshot.json.
func (s *Snapshot) DecodeFields(r model.FieldReader) {
	r.Object("brand", &s.Brand)
	if v, ok := r.String("today"); ok {
		s.Today = v
	}
	if ar, ok := r.Array("specialties"); ok {
		for i := 0; i < ar.Len(); i++ {
			var item ServiceItem
			if ar.Object(i, &item) {
				s.Specialties = append(s.Specialties, item)
			}
		}
	}
	if ar, ok := r.Array("services"); ok {
		for i := 0; i < ar.Len(); i++ {
			var item ServiceItem
			if ar.Object(i, &item) {
				s.Services = append(s.Services, item)
			}
		}
	}
	if ar, ok := r.Array("team"); ok {
		for i := 0; i < ar.Len(); i++ {
			var item PersonItem
			if ar.Object(i, &item) {
				s.Team = append(s.Team, item)
			}
		}
	}
	if ar, ok := r.Array("hours"); ok {
		for i := 0; i < ar.Len(); i++ {
			var item HoursItem
			if ar.Object(i, &item) {
				s.Hours = append(s.Hours, item)
			}
		}
	}
	if ar, ok := r.Array("holidays"); ok {
		for i := 0; i < ar.Len(); i++ {
			var item HolidayItem
			if ar.Object(i, &item) {
				s.Holidays = append(s.Holidays, item)
			}
		}
	}
}
