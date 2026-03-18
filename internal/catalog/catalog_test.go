package catalog

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadCatalogReturnsDefaultLanguageForUnknownLocale(t *testing.T) {
	t.Parallel()

	defaultCatalog, err := Load(DefaultLanguage, DefaultLanguage)
	if err != nil {
		t.Fatalf("loadCatalog(default) error = %v", err)
	}

	got, err := Load("fr", DefaultLanguage)
	if err != nil {
		t.Fatalf("loadCatalog(unknown) error = %v", err)
	}

	if got.Meta.LanguageName != defaultCatalog.Meta.LanguageName {
		t.Fatalf("language name = %q, want %q", got.Meta.LanguageName, defaultCatalog.Meta.LanguageName)
	}

	if got.Meta.Labels != defaultCatalog.Meta.Labels {
		t.Fatalf("labels = %+v, want %+v", got.Meta.Labels, defaultCatalog.Meta.Labels)
	}

	for _, modeID := range stableModes {
		if _, ok := got.Modes[modeID]; !ok {
			t.Fatalf("missing mode %q in fallback catalog", modeID)
		}
	}
}

func TestMergeCatalogsFallsBackPerModeAndMetaField(t *testing.T) {
	t.Parallel()

	base := Catalog{
		Meta: LocaleMeta{
			LanguageName: "Italiano",
			Modes: map[string]string{
				"corporate": "corporate",
				"serious":   "serio",
				"sincere":   "sincero",
				"surreal":   "surreale",
				"evasive":   "evasivo",
			},
			Labels: Labels{
				Yesterday: "Ieri",
				Today:     "Oggi",
				Blockers:  "Bloccanti",
			},
		},
		Modes: map[string]ModeData{
			"corporate": {YesterdayStart: []string{"ieri"}, YesterdaySubject: []string{"base"}, YesterdayObject: []string{"corporate"}, TodayStart: []string{"oggi"}, TodayAction: []string{"base"}, TodayObject: []string{"corporate"}, BlockerStart: []string{"bloccanti"}, Blockers: []string{"nessuno"}},
			"serious":   {YesterdayStart: []string{"ieri"}, YesterdaySubject: []string{"base"}, YesterdayObject: []string{"serious"}, TodayStart: []string{"oggi"}, TodayAction: []string{"base"}, TodayObject: []string{"serious"}, BlockerStart: []string{"bloccanti"}, Blockers: []string{"nessuno"}},
		},
	}

	overlay := Catalog{
		Meta: LocaleMeta{
			LanguageName: "English",
			Modes: map[string]string{
				"corporate": "corporate",
			},
			Labels: Labels{
				Yesterday: "Yesterday",
			},
		},
		Modes: map[string]ModeData{
			"corporate": {YesterdayStart: []string{"yesterday"}, YesterdaySubject: []string{"overlay"}, YesterdayObject: []string{"corporate"}, TodayStart: []string{"today"}, TodayAction: []string{"overlay"}, TodayObject: []string{"corporate"}, BlockerStart: []string{"blockers"}, Blockers: []string{"none"}},
		},
	}

	got := mergeCatalogs(base, overlay)

	if got.Meta.LanguageName != "English" {
		t.Fatalf("language name = %q, want %q", got.Meta.LanguageName, "English")
	}

	if got.Meta.Labels.Yesterday != "Yesterday" {
		t.Fatalf("yesterday label = %q, want %q", got.Meta.Labels.Yesterday, "Yesterday")
	}

	if got.Meta.Labels.Today != "Oggi" {
		t.Fatalf("today label = %q, want fallback %q", got.Meta.Labels.Today, "Oggi")
	}

	if got.Meta.Modes["serious"] != "serio" {
		t.Fatalf("serious display name = %q, want fallback %q", got.Meta.Modes["serious"], "serio")
	}

	if got.Modes["corporate"].YesterdayStart[0] != "yesterday" {
		t.Fatalf("corporate mode not overridden")
	}

	if got.Modes["serious"].YesterdayObject[0] != "serious" {
		t.Fatalf("serious mode fallback not preserved")
	}
}

func TestAvailableLanguagesIsSorted(t *testing.T) {
	t.Parallel()

	langs, err := AvailableLanguages()
	if err != nil {
		t.Fatalf("availableLanguages error = %v", err)
	}

	if len(langs) < 2 {
		t.Fatalf("availableLanguages returned %d languages, want at least 2", len(langs))
	}

	codes := make([]string, 0, len(langs))
	for _, locale := range langs {
		codes = append(codes, locale.Code)
	}

	if !slices.IsSorted(codes) {
		t.Fatalf("language codes are not sorted: %v", codes)
	}
}

func TestLoadLocaleCatalogFromFSFailsForInvalidMeta(t *testing.T) {
	assetFS := fstest.MapFS{
		"assets/locales/en/meta.json": &fstest.MapFile{
			Data: []byte(`{"language_name":`),
		},
	}

	_, err := loadLocaleCatalogFromFS(assetFS, "en")
	if err == nil {
		t.Fatal("expected error for invalid meta, got nil")
	}

	if !strings.Contains(err.Error(), "invalid meta") {
		t.Fatalf("error = %q, want invalid meta error", err)
	}
}

func TestLoadLocaleCatalogFromFSFailsForInvalidMode(t *testing.T) {
	assetFS := fstest.MapFS{
		"assets/locales/en/meta.json": &fstest.MapFile{
			Data: []byte(`{
				"language_name":"English",
				"modes":{"corporate":"corporate"},
				"labels":{"yesterday":"Yesterday","today":"Today","blockers":"Blockers"}
			}`),
		},
		"assets/locales/en/corporate.json": &fstest.MapFile{
			Data: []byte(`{"yesterday_start":[]}`),
		},
	}

	_, err := loadLocaleCatalogFromFS(assetFS, "en")
	if err == nil {
		t.Fatal("expected error for invalid mode, got nil")
	}

	if !strings.Contains(err.Error(), "assets/locales/en/corporate.json") {
		t.Fatalf("error = %q, want mode validation error", err)
	}
}
