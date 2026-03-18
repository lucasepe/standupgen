package cmd

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/lucasepe/standupgen/internal/catalog"
)

type config struct {
	lang      string
	mode      string
	count     int
	seed      int64
	format    string
	version   bool
	listLangs bool
	listModes bool
}

func parseArgs(args []string, stderr io.Writer) (config, error) {
	cfg := config{}
	fs := newFlagSet(&cfg, stderr)

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	return cfg, nil
}

func newFlagSet(cfg *config, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("standupgen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	fs.StringVar(&cfg.lang, "lang", catalog.DefaultLanguage, "catalog language, for example: it|en")
	fs.StringVar(&cfg.mode, "mode", "corporate", "standup tone: corporate|serious|sincere|surreal|evasive")
	fs.IntVar(&cfg.count, "n", 1, "number of standups to generate")
	fs.Int64Var(&cfg.seed, "seed", 0, "random seed (0 = use current time)")
	fs.StringVar(&cfg.format, "format", "plain", "output format: plain|slack")
	fs.BoolVar(&cfg.version, "version", false, "show build version information")
	fs.BoolVar(&cfg.listLangs, "list-langs", false, "show available languages")
	fs.BoolVar(&cfg.listModes, "list-modes", false, "show available modes for the selected language")
	fs.Usage = func() {
		writeUsage(fs.Output())
	}

	return fs
}

func writeUsage(w io.Writer) {
	fmt.Fprintln(w, "┏━┓╺┳╸┏━┓┏┓╻╺┳┓╻ ╻┏━┓ ")
	fmt.Fprintln(w, "┗━┓ ┃ ┣━┫┃┗┫ ┃┃┃ ┃┣━┛")
	fmt.Fprintln(w, "┗━┛ ╹ ╹ ╹╹ ╹╺┻┛┗━┛╹ GEN")
	fmt.Fprintln(w, " by 𜳡𜳨𜳷𜳱 ¯\\_(ツ)_/¯  https://github.com/lucasepe")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "A stand-up generator for professionally worded nonsense.")
	fmt.Fprintln(w, "‣ When honesty is risky and coherence is optional, this tool is prepared.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "USAGE:")
	fmt.Fprintln(w, "  standupgen [options]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "EXAMPLES:")
	fmt.Fprintln(w, "  standupgen -lang it -mode evasive")
	fmt.Fprintln(w, "  standupgen -lang en -mode corporate -format slack")
	fmt.Fprintln(w, "  standupgen -list-langs")
	fmt.Fprintln(w, "  standupgen -lang en -list-modes")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "OPTIONS:")

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  -lang string\tcatalog language, for example: it|en")
	fmt.Fprintf(tw, "  -mode string\tstandup tone: %s\n", strings.Join(catalog.AvailableModes(), "|"))
	fmt.Fprintln(tw, "  -n int\tnumber of standups to generate")
	fmt.Fprintln(tw, "  -seed int\trandom seed (0 = use current time)")
	fmt.Fprintln(tw, "  -format string\toutput format: plain|slack")
	fmt.Fprintln(tw, "  -version\tshow build version information")
	fmt.Fprintln(tw, "  -list-langs\tshow available languages")
	fmt.Fprintln(tw, "  -list-modes\tshow available modes for the selected language")
	_ = tw.Flush()
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Defaults: lang=%q, mode=%q, format=%q, n=%d, seed=%d\n",
		catalog.DefaultLanguage,
		"corporate",
		"plain",
		1,
		0,
	)
}

func validateConfig(cfg config, cat catalog.Catalog) error {
	if cfg.count < 1 {
		return fmt.Errorf("-n must be >= 1")
	}

	if cfg.format != "plain" && cfg.format != "slack" {
		return fmt.Errorf("invalid format %q (use plain or slack)", cfg.format)
	}

	if _, ok := cat.Modes[cfg.mode]; !ok {
		return fmt.Errorf(
			"invalid mode %q. Available: %s",
			cfg.mode,
			strings.Join(catalog.AvailableModes(), ", "),
		)
	}

	return nil
}
