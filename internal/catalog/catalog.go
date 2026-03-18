package catalog

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

var stableModes = []string{
	"corporate",
	"serious",
	"sincere",
	"surreal",
	"evasive",
}

const (
	DefaultLanguage = "it"
)

//go:embed assets/locales/*/*.json
var assetsFS embed.FS

type Catalog struct {
	Meta  LocaleMeta
	Modes map[string]ModeData
}

type ModeData struct {
	YesterdayStart   []string `json:"yesterday_start"`
	YesterdaySubject []string `json:"yesterday_subject"`
	YesterdayObject  []string `json:"yesterday_object"`

	TodayStart  []string `json:"today_start"`
	TodayAction []string `json:"today_action"`
	TodayObject []string `json:"today_object"`

	BlockerStart []string `json:"blocker_start"`
	Blockers     []string `json:"blockers"`
}

type LocaleMeta struct {
	LanguageName string            `json:"language_name"`
	Modes        map[string]string `json:"modes"`
	Labels       Labels            `json:"labels"`
}

type Labels struct {
	Yesterday string `json:"yesterday"`
	Today     string `json:"today"`
	Blockers  string `json:"blockers"`
}

type LocaleInfo struct {
	Code         string
	LanguageName string
}

func Load(lang string, defaultLang string) (Catalog, error) {
	defaultCatalog, err := loadLocaleCatalog(defaultLang)
	if err != nil {
		return Catalog{}, fmt.Errorf("unable to load default language %q: %w", defaultLang, err)
	}

	if err := validateDefaultCatalog(defaultLang, defaultCatalog); err != nil {
		return Catalog{}, err
	}

	lang = normalizeLanguage(lang, defaultLang)
	if lang == defaultLang {
		return defaultCatalog, nil
	}

	requestedCatalog, err := loadLocaleCatalog(lang)
	if err != nil {
		if isLocaleMissing(err) {
			return defaultCatalog, nil
		}
		return Catalog{}, err
	}

	return mergeCatalogs(defaultCatalog, requestedCatalog), nil
}

func AvailableLanguages() ([]LocaleInfo, error) {
	entries, err := fs.ReadDir(assetsFS, "assets/locales")
	if err != nil {
		return nil, fmt.Errorf("unable to read assets/locales: %w", err)
	}

	locales := make([]LocaleInfo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		code := entry.Name()
		catalog, err := loadLocaleCatalog(code)
		if err != nil {
			continue
		}

		locales = append(locales, LocaleInfo{
			Code:         code,
			LanguageName: catalog.Meta.LanguageName,
		})
	}

	slices.SortFunc(locales, func(a, b LocaleInfo) int {
		return strings.Compare(a.Code, b.Code)
	})

	return locales, nil
}

func AvailableModes() []string {
	out := make([]string, len(stableModes))
	copy(out, stableModes)
	return out
}

func loadLocaleCatalog(lang string) (Catalog, error) {
	return loadLocaleCatalogFromFS(assetsFS, lang)
}

func loadLocaleCatalogFromFS(assetFS fs.FS, lang string) (Catalog, error) {
	basePath := path.Join("assets", "locales", lang)

	rawMeta, err := fs.ReadFile(assetFS, path.Join(basePath, "meta.json"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Catalog{}, fmt.Errorf("language %q not found: %w", lang, err)
		}
		return Catalog{}, fmt.Errorf("unable to read meta for %q: %w", lang, err)
	}

	var meta LocaleMeta
	if err := json.Unmarshal(rawMeta, &meta); err != nil {
		return Catalog{}, fmt.Errorf("invalid meta for %q: %w", lang, err)
	}

	if err := validateLocaleMeta(lang, meta); err != nil {
		return Catalog{}, err
	}

	catalog := Catalog{
		Meta:  meta,
		Modes: make(map[string]ModeData, len(stableModes)),
	}

	for _, modeID := range stableModes {
		data, err := readModeFile(assetFS, basePath, modeID)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return Catalog{}, err
		}
		catalog.Modes[modeID] = data
	}

	if len(catalog.Modes) == 0 {
		return Catalog{}, fmt.Errorf("no valid modes found for %q", lang)
	}

	return catalog, nil
}

func readModeFile(assetFS fs.FS, basePath string, modeID string) (ModeData, error) {
	filePath := path.Join(basePath, modeID+".json")
	raw, err := fs.ReadFile(assetFS, filePath)
	if err != nil {
		return ModeData{}, err
	}

	var data ModeData
	if err := json.Unmarshal(raw, &data); err != nil {
		return ModeData{}, fmt.Errorf("invalid JSON in %s: %w", filePath, err)
	}

	if err := validateModeData(filePath, data); err != nil {
		return ModeData{}, err
	}

	return data, nil
}

func mergeCatalogs(base Catalog, overlay Catalog) Catalog {
	merged := Catalog{
		Meta:  mergeMeta(base.Meta, overlay.Meta),
		Modes: make(map[string]ModeData, len(base.Modes)),
	}

	for _, modeID := range stableModes {
		if mode, ok := base.Modes[modeID]; ok {
			merged.Modes[modeID] = mode
		}
		if mode, ok := overlay.Modes[modeID]; ok {
			merged.Modes[modeID] = mode
		}
	}

	return merged
}

func mergeMeta(base LocaleMeta, overlay LocaleMeta) LocaleMeta {
	merged := base

	if overlay.LanguageName != "" {
		merged.LanguageName = overlay.LanguageName
	}

	merged.Modes = copyStringMap(base.Modes)
	for key, value := range overlay.Modes {
		if strings.TrimSpace(value) != "" {
			merged.Modes[key] = value
		}
	}

	if strings.TrimSpace(overlay.Labels.Yesterday) != "" {
		merged.Labels.Yesterday = overlay.Labels.Yesterday
	}
	if strings.TrimSpace(overlay.Labels.Today) != "" {
		merged.Labels.Today = overlay.Labels.Today
	}
	if strings.TrimSpace(overlay.Labels.Blockers) != "" {
		merged.Labels.Blockers = overlay.Labels.Blockers
	}

	return merged
}

func validateLocaleMeta(lang string, meta LocaleMeta) error {
	if strings.TrimSpace(meta.LanguageName) == "" {
		return fmt.Errorf("language %q meta: missing language_name", lang)
	}

	return nil
}

func validateDefaultCatalog(lang string, catalog Catalog) error {
	if err := validateLocaleMeta(lang, catalog.Meta); err != nil {
		return err
	}

	for _, modeID := range stableModes {
		if _, ok := catalog.Modes[modeID]; !ok {
			return fmt.Errorf("default language %q: missing mode %q", lang, modeID)
		}
		if strings.TrimSpace(catalog.Meta.Modes[modeID]) == "" {
			return fmt.Errorf("default language %q: missing display name for mode %q", lang, modeID)
		}
	}

	if strings.TrimSpace(catalog.Meta.Labels.Yesterday) == "" ||
		strings.TrimSpace(catalog.Meta.Labels.Today) == "" ||
		strings.TrimSpace(catalog.Meta.Labels.Blockers) == "" {
		return fmt.Errorf("default language %q: incomplete labels", lang)
	}

	return nil
}

func validateModeData(name string, data ModeData) error {
	checks := map[string][]string{
		"yesterday_start":   data.YesterdayStart,
		"yesterday_subject": data.YesterdaySubject,
		"yesterday_object":  data.YesterdayObject,
		"today_start":       data.TodayStart,
		"today_action":      data.TodayAction,
		"today_object":      data.TodayObject,
		"blocker_start":     data.BlockerStart,
		"blockers":          data.Blockers,
	}

	for field, items := range checks {
		if len(items) == 0 {
			return fmt.Errorf("asset %s: field %q is empty or missing", name, field)
		}
	}

	return nil
}

func copyStringMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func normalizeLanguage(lang string, defaultLang string) string {
	lang = strings.TrimSpace(strings.ToLower(lang))
	if lang == "" {
		return defaultLang
	}
	return lang
}

func isLocaleMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}
