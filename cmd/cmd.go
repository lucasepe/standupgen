package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/lucasepe/standupgen/internal/catalog"
	"github.com/lucasepe/standupgen/internal/generator"
	"github.com/lucasepe/standupgen/internal/output"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) error {
	cfg, err := parseArgs(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if cfg.listLangs {
		return listLanguages(stdout)
	}

	if cfg.version {
		_, err := fmt.Fprintln(stdout, versionString())
		return err
	}

	cat, err := catalog.Load(cfg.lang, catalog.DefaultLanguage)
	if err != nil {
		return err
	}

	if cfg.listModes {
		return listModes(stdout, cat)
	}

	if err := validateConfig(cfg, cat); err != nil {
		return err
	}

	gen, err := generator.New(cfg.lang, cfg.seed)
	if err != nil {
		return err
	}

	for i := 0; i < cfg.count; i++ {
		s, err := gen.Generate(cfg.mode)
		if err != nil {
			return err
		}

		fmt.Fprintln(stdout, output.RenderStandup(s, gen.Catalog().Meta.Labels, cfg.format))
		if i != cfg.count-1 {
			fmt.Fprint(stdout, "\n---\n\n")
		}
	}

	return nil
}

func listLanguages(stdout io.Writer) error {
	locales, err := catalog.AvailableLanguages()
	if err != nil {
		return err
	}

	fmt.Fprintln(stdout, "Available languages:")
	for _, locale := range locales {
		fmt.Fprintf(stdout, "- %s (%s)\n", locale.Code, locale.LanguageName)
	}

	return nil
}

func listModes(stdout io.Writer, cat catalog.Catalog) error {
	fmt.Fprintf(stdout, "Available modes for %s:\n", cat.Meta.LanguageName)
	for _, modeID := range catalog.AvailableModes() {
		fmt.Fprintf(stdout, "- %s\n", modeID)
	}

	return nil
}
