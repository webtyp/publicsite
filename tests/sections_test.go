package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/storage/mem"
)

// The page shows the sections in the order the clinic set, each drawn by its template, and the photos of a section
// only in that section.
func TestRenderLanding_FollowsPositionAndTemplate(t *testing.T) {
	snap := publicsite.Snapshot{
		Brand: publicsite.BrandInfo{Name: "Acme Clinic"},
		Sections: []publicsite.Section{
			{Id: "s-about", Kind: publicsite.SectionAbout, Title: "Our story", Position: 2, IsVisible: true},
			{Id: "s-hero", Kind: publicsite.SectionHero, Title: "Care close to home", Position: 1, IsVisible: true},
			{Id: "s-free", Kind: publicsite.SectionCustom, Title: "Parking", Body: "Free parking behind the clinic.", Position: 3, IsVisible: true},
		},
		Images: []publicsite.SectionImage{
			{SectionID: "s-hero", URL: "/site/img?id=hero-photo"},
			{SectionID: "s-about", URL: "/site/img?id=about-photo"},
		},
	}
	publicsite.SortByPosition(snap.Sections)
	page := publicsite.SiteHTML(snap)

	// the headings, not the menu links, say where each section is drawn
	hero := strings.Index(page, ">Care close to home</h1>")
	about := strings.Index(page, ">Our story</h2>")
	free := strings.Index(page, ">Parking</h2>")
	if hero < 0 || about < 0 || free < 0 {
		t.Fatalf("a section is missing from the page: hero=%d about=%d free=%d", hero, about, free)
	}
	if hero > about || about > free {
		t.Fatalf("sections out of position order: hero=%d about=%d free=%d", hero, about, free)
	}
	heroPhoto := strings.Index(page, "id=hero-photo")
	aboutPhoto := strings.Index(page, "id=about-photo")
	if heroPhoto < 0 || heroPhoto > about {
		t.Fatalf("the hero photo is not inside the hero section (at %d, about starts at %d)", heroPhoto, about)
	}
	if aboutPhoto < about || aboutPhoto > free {
		t.Fatalf("the about photo is not inside the about section (at %d)", aboutPhoto)
	}
}

// Deleting a section that still has photos would leave their files behind: it is refused until the photos go.
func TestSectionWithPhotos_IsNotDeleted(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	c := crud.LoopbackActingAs(nil, "u1", m)
	var sections publicsite.SectionList
	var err error
	c.Call(op(publicsite.SectionModel.Name, model.Read), &crud.ReadArgs{Limit: 50}, &sections, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	withPhotos, without := "", ""
	for _, s := range sections {
		switch s.Kind {
		case publicsite.SectionAbout:
			withPhotos = s.Id
		case publicsite.SectionTeam:
			without = s.Id
		}
	}

	c.Call(op(publicsite.SectionModel.Name, model.Delete), &crud.DeleteArgs{IDs: []string{withPhotos}}, nil, func(e error) { err = e })
	if err == nil || !strings.Contains(err.Error(), string(publicsite.ErrSectionHasImages)) {
		t.Fatalf("deleting a section with photos: got %v, want %v", err, publicsite.ErrSectionHasImages)
	}
	err = nil
	c.Call(op(publicsite.SectionModel.Name, model.Delete), &crud.DeleteArgs{IDs: []string{without}}, nil, func(e error) { err = e })
	if err != nil {
		t.Fatalf("deleting a section without photos: %v", err)
	}
}

// The published static site carries every uploaded photo as a file next to index.html, and the page points at it.
func TestPublishNow_ShipsEveryPhoto(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	spy := &spyPublisher{}
	m.WithPublisher(spy, func() string { return "css" })
	if _, err := m.PublishNow("photos"); err != nil {
		t.Fatal(err)
	}

	index := ""
	var photos []publicsite.Artifact
	for _, f := range spy.files {
		if f.Path == "index.html" {
			index = string(f.Content)
		}
		if strings.HasPrefix(f.Path, "img/") {
			photos = append(photos, f)
		}
	}
	const demoPhotos = 4 // two hero slides, the about photo and the notice's
	if len(photos) != demoPhotos {
		t.Fatalf("published %d photos, want %d", len(photos), demoPhotos)
	}
	for _, p := range photos {
		if len(p.Content) < 2 || p.Content[0] != 0xFF || p.Content[1] != 0xD8 {
			t.Fatalf("%s is not the uploaded JPEG", p.Path)
		}
		if !strings.Contains(index, "/"+p.Path) {
			t.Fatalf("index.html does not show %s", p.Path)
		}
	}
}

// The section form listed every photo of the site under each section: a read filtered by a section returns only that
// section's photos, while an unfiltered read (preview, publishing) still returns them all.
func TestSectionPhotos_ListOnlyTheirOwn(t *testing.T) {
	m := newModule(t, orm.New(mem.New()), seed.DemoTenant, &counterIDs{})
	if err := seed.Load(m); err != nil {
		t.Fatal(err)
	}
	c := crud.LoopbackActingAs(nil, "u1", m)
	var sections publicsite.SectionList
	var err error
	c.Call(op(publicsite.SectionModel.Name, model.Read), &crud.ReadArgs{Limit: 50}, &sections, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	photosOf := func(sectionID string) int {
		var rows publicsite.ImageList
		args := &crud.ReadArgs{Limit: 50}
		if sectionID != "" {
			args.Filter = &publicsite.Image{SectionId: sectionID}
		}
		c.Call(op(publicsite.ImageModel.Name, model.Read), args, &rows, func(e error) { err = e })
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}
	want := map[string]int{publicsite.SectionHero: 2, publicsite.SectionAbout: 1, publicsite.SectionTeam: 0}
	for _, s := range sections {
		if n, ok := want[s.Kind]; ok && photosOf(s.Id) != n {
			t.Fatalf("section %s lists %d photos, want %d", s.Kind, photosOf(s.Id), n)
		}
	}
	if got := photosOf(""); got != 3 {
		t.Fatalf("an unfiltered read returned %d photos, want 3", got)
	}
}

func TestRenderLanding_RendersMarkdownBodySafely(t *testing.T) {
	snap := publicsite.Snapshot{
		Brand: publicsite.BrandInfo{Name: "Clínica Demo"},
		Sections: []publicsite.Section{
			{
				Id:        "sec-about",
				Kind:      publicsite.SectionAbout,
				Title:     "Historia",
				Body:      "Texto **fuerte** y *suave*.\n\n- [Reservar](https://reservas.example)\n- [No](javascript:alert(1))\n- <script>alert(1)</script>",
				IsVisible: true,
			},
		},
	}
	htmlOut := publicsite.SiteHTML(snap)
	for _, want := range []string{
		"<strong>fuerte</strong>",
		"<em>suave</em>",
		"<a href='https://reservas.example'>Reservar</a>",
		"&lt;script&gt;alert(1)&lt;/script&gt;",
	} {
		if !strings.Contains(htmlOut, want) {
			t.Errorf("expected %q in rendered site HTML", want)
		}
	}
	if strings.Contains(htmlOut, "javascript:") || strings.Contains(htmlOut, "<script>alert") {
		t.Fatalf("unsafe markdown leaked into HTML")
	}
}
