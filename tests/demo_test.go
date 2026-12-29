package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/css"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/publicsite"
	"webtyp.com/publicsite/seed"
	"webtyp.com/publicsite/ui"
	"webtyp.com/router"
	"webtyp.com/view"
)

// readSettings reads the site settings as the screen does.
func readSettings(t *testing.T, c router.Caller) publicsite.Settings {
	t.Helper()
	var list publicsite.SettingsList
	var err error
	c.Call(op("public_site_settings", model.Read), &crud.ReadArgs{Limit: 1}, &list, func(e error) { err = e })
	if err != nil || len(list) != 1 {
		t.Fatalf("read settings: %d rows, %v", len(list), err)
	}
	return *list[0]
}

func pendingCount(t *testing.T, c router.Caller) int {
	t.Helper()
	var list publicsite.PendingChangeList
	var err error
	c.Call(op("public_site_pending_change", model.Read), &crud.ReadArgs{Limit: 100}, &list, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	return len(list)
}

// companion is the tab of the editor called label.
func companion(t *testing.T, stage *view.FloatingStage, label lang.Text) view.Presenter {
	t.Helper()
	for _, c := range stage.Companions {
		if c.Label == label {
			return c.Presenter
		}
	}
	t.Fatalf("the editor has no tab %q", label)
	return nil
}

// The demo showed a site in colours its settings did not have, never counted a change, and had no last publication.
func TestDemo_ChangesAndPublishesLikeTheApp(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	c := view.NewRecords().Caller(crud.LoopbackActingAs(d.Events, d.Cases[0].ActingAs, d.Modules...))
	before := readSettings(t, c)
	if before.PrimaryColor == "" || before.AccentColor == "" {
		t.Errorf("the settings do not have the site's colours: %q, %q", before.PrimaryColor, before.AccentColor)
	}
	if before.LastPublication == "" {
		t.Error("the demo opens without a last publication")
	}

	screen := d.Screens(view.BrowserDeps{Caller: c})[0].FloatingOver
	screen.Stage.(*ui.PreviewView).Activate()
	settings := companion(t, screen, ui.SettingsLabel)
	settings.Reload(nil)
	waiting := pendingCount(t, c)
	const green = "#16a34a"
	var saveErr error
	settings.(view.Updater).Update([]string{before.Id}, &publicsite.Settings{Id: before.Id, PrimaryColor: green}, []string{publicsite.Settings_.PrimaryColor}, func(e error) { saveErr = e })
	if saveErr != nil {
		t.Fatal(saveErr)
	}
	if got := readSettings(t, c).PrimaryColor; got != green {
		t.Errorf("stored colour = %q", got)
	}
	if got := pendingCount(t, c); got != waiting+1 {
		t.Errorf("unpublished changes = %d, want %d", got, waiting+1)
	}

	if err := pressPublish(c, before.Id); err != nil {
		t.Fatal(err)
	}
	if got := pendingCount(t, c); got != 0 {
		t.Errorf("unpublished changes after publishing = %d", got)
	}
	if got := readSettings(t, c).LastPublication; !strings.Contains(got, "centrosur.example") {
		t.Errorf("LastPublication = %q", got)
	}
}

// The settings said a site with no colours of its own had none, while the page showed the framework's.
func TestSettings_AnEmptyColorShowsTheOneTheSiteHas(t *testing.T) {
	want := map[string]string{publicsite.Settings_.PrimaryColor: css.ColorPrimary.Dark, publicsite.Settings_.AccentColor: css.ColorAccent.Dark}
	for _, f := range publicsite.SettingsModel.Fields {
		if site, ok := want[f.Name]; ok {
			if got := f.Type.(interface{ DefaultColor() string }).DefaultColor(); got != site {
				t.Errorf("%s: the field shows %q, the site has %q", f.Name, got, site)
			}
		}
	}
}

// A theme is one the framework draws, and a colour is a colour: both reach the page every visitor loads.
func TestSettings_RefuseAnUnknownThemeOrColor(t *testing.T) {
	_, c, s := settingsModule(t, nil, true)
	for name, tc := range map[string]struct {
		field string
		rec   publicsite.Settings
		ok    bool
	}{
		"theme of the framework": {publicsite.Settings_.Theme, publicsite.Settings{Theme: publicsite.ThemeLanding}, true},
		"unknown theme":          {publicsite.Settings_.Theme, publicsite.Settings{Theme: "neon"}, false},
		"a colour":               {publicsite.Settings_.PrimaryColor, publicsite.Settings{PrimaryColor: "#16a34a"}, true},
		"no colour":              {publicsite.Settings_.AccentColor, publicsite.Settings{}, true},
		"CSS of its own":         {publicsite.Settings_.AccentColor, publicsite.Settings{AccentColor: "red;}*{"}, false},
	} {
		var err error
		c.Call(op("public_site_settings", model.Update), &crud.UpdateArgs{IDs: []string{s.Id}, Fields: []string{tc.field}, Record: &tc.rec}, nil, func(e error) { err = e })
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, want accepted=%v", name, err, tc.ok)
		}
	}
}
