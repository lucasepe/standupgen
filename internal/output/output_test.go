package output

import (
	"strings"
	"testing"

	"github.com/lucasepe/standupgen/internal/catalog"
	"github.com/lucasepe/standupgen/internal/generator"
)

func TestRenderStandupPlainUsesLocalizedLabels(t *testing.T) {
	t.Parallel()

	standup := generator.Standup{
		Yesterday: "Did something yesterday.",
		Today:     "Doing something today.",
		Blocker:   "No blockers.",
	}
	labels := catalog.Labels{
		Yesterday: "Yesterday",
		Today:     "Today",
		Blockers:  "Blockers",
	}

	output := RenderStandup(standup, labels, "plain")

	if !strings.Contains(output, "Yesterday: Did something yesterday.") {
		t.Fatalf("output = %q, want yesterday label", output)
	}
	if !strings.Contains(output, "Today: Doing something today.") {
		t.Fatalf("output = %q, want today label", output)
	}
	if !strings.Contains(output, "Blockers: No blockers.") {
		t.Fatalf("output = %q, want blockers label", output)
	}
}

func TestRenderStandupSlackUsesIconsAndLabels(t *testing.T) {
	t.Parallel()

	standup := generator.Standup{
		Yesterday: "Fatto.",
		Today:     "Continuo.",
		Blocker:   "Nessuno.",
	}
	labels := catalog.Labels{
		Yesterday: "Ieri",
		Today:     "Oggi",
		Blockers:  "Bloccanti",
	}

	output := RenderStandup(standup, labels, "slack")

	if !strings.Contains(output, "🧾 *Ieri*: Fatto.") {
		t.Fatalf("output = %q, want slack yesterday section", output)
	}
	if !strings.Contains(output, "🔧 *Oggi*: Continuo.") {
		t.Fatalf("output = %q, want slack today section", output)
	}
	if !strings.Contains(output, "🚧 *Bloccanti*: Nessuno.") {
		t.Fatalf("output = %q, want slack blockers section", output)
	}
}
