package generator

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/lucasepe/standupgen/internal/catalog"
)

type Standup struct {
	Yesterday string
	Today     string
	Blocker   string
}

type Generator struct {
	catalog catalog.Catalog
	rng     *rand.Rand
}

func New(lang string, seed int64) (*Generator, error) {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	cat, err := catalog.Load(lang, catalog.DefaultLanguage)
	if err != nil {
		return nil, err
	}

	return &Generator{
		catalog: cat,
		rng:     rand.New(rand.NewSource(seed)),
	}, nil
}

func (g *Generator) Catalog() catalog.Catalog {
	return g.catalog
}

func (g *Generator) Generate(mode string) (Standup, error) {
	data, ok := g.catalog.Modes[mode]
	if !ok {
		return Standup{}, fmt.Errorf("mode %q not found", mode)
	}

	yesterday := sentence(
		pick(g.rng, data.YesterdayStart),
		pick(g.rng, data.YesterdaySubject),
		pick(g.rng, data.YesterdayObject),
	)

	today := sentence(
		pick(g.rng, data.TodayStart),
		pick(g.rng, data.TodayAction),
		pick(g.rng, data.TodayObject),
	)

	blocker := sentence(
		pick(g.rng, data.BlockerStart),
		pick(g.rng, data.Blockers),
	)

	return Standup{
		Yesterday: yesterday,
		Today:     today,
		Blocker:   blocker,
	}, nil
}

func pick(rng *rand.Rand, items []string) string {
	return items[rng.Intn(len(items))]
}

func sentence(parts ...string) string {
	s := strings.TrimSpace(strings.Join(parts, " "))
	if s == "" {
		return s
	}

	runes := []rune(s)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	s = string(runes)

	if !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "!") && !strings.HasSuffix(s, "?") {
		s += "."
	}

	return s
}

func FormatStandup(s Standup, labels catalog.Labels, format string) string {
	switch format {
	case "slack":
		return strings.Join([]string{
			"🧾 *" + labels.Yesterday + "*: " + s.Yesterday,
			"🔧 *" + labels.Today + "*: " + s.Today,
			"🚧 *" + labels.Blockers + "*: " + s.Blocker,
		}, "\n")
	default:
		return strings.Join([]string{
			labels.Yesterday + ": " + s.Yesterday,
			labels.Today + ": " + s.Today,
			labels.Blockers + ": " + s.Blocker,
		}, "\n")
	}
}
