package generator

import "testing"

func TestNewGeneratorFallsBackToDefaultLanguage(t *testing.T) {
	t.Parallel()

	gen, err := New("fr", 2)
	if err != nil {
		t.Fatalf("New error = %v", err)
	}

	if gen.Catalog().Meta.LanguageName != "Italiano" {
		t.Fatalf("language name = %q, want %q", gen.Catalog().Meta.LanguageName, "Italiano")
	}
}

func TestGenerateReturnsStandupContent(t *testing.T) {
	t.Parallel()

	gen, err := New("en", 1)
	if err != nil {
		t.Fatalf("New error = %v", err)
	}

	standup, err := gen.Generate("corporate")
	if err != nil {
		t.Fatalf("Generate error = %v", err)
	}

	if standup.Yesterday == "" || standup.Today == "" || standup.Blocker == "" {
		t.Fatalf("unexpected empty standup: %+v", standup)
	}
}
