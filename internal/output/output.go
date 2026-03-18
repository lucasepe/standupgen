package output

import (
	"strings"

	"github.com/lucasepe/standupgen/internal/catalog"
	"github.com/lucasepe/standupgen/internal/generator"
)

type section struct {
	label string
	icon  string
	text  string
}

type Section struct {
	Label string
	Icon  string
	Text  string
}

func RenderStandup(s generator.Standup, labels catalog.Labels, format string) string {
	sections := Sections(s, labels)

	switch format {
	case "slack":
		lines := make([]string, 0, len(sections))
		for _, section := range sections {
			lines = append(lines, section.Icon+" *"+section.Label+"*: "+section.Text)
		}
		return strings.Join(lines, "\n")
	default:
		lines := make([]string, 0, len(sections))
		for _, section := range sections {
			lines = append(lines, section.Label+": "+section.Text)
		}
		return strings.Join(lines, "\n")
	}
}

func Sections(s generator.Standup, labels catalog.Labels) []Section {
	return []Section{
		{Label: labels.Yesterday, Icon: "🧾", Text: s.Yesterday},
		{Label: labels.Today, Icon: "🔧", Text: s.Today},
		{Label: labels.Blockers, Icon: "🚧", Text: s.Blocker},
	}
}
