package publicsite

import "webtyp.com/model"

func (b *BrandInfo) IsNil() bool { return b == nil }

func (b *BrandInfo) EncodeFields(w model.FieldWriter) {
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
	if h.Date != "" {
		w.String("date", h.Date)
	}
	if h.Name != "" {
		w.String("name", h.Name)
	}
}

func (h *HolidayItem) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("date"); ok {
		h.Date = v
	}
	if v, ok := r.String("name"); ok {
		h.Name = v
	}
}

func (s *Snapshot) IsNil() bool { return s == nil }

// EncodeFields serializes the public projection of Snapshot for the in-browser preview (/site/snapshot.json).
func (s *Snapshot) EncodeFields(w model.FieldWriter) {
	w.Object("brand", &s.Brand)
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
