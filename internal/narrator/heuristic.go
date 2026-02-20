package narrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/waltervargas/homer/internal/analyzer"
)

type Heuristic struct{}

func (h *Heuristic) Narrate(_ context.Context, input NarrativeInput) (NarrativeOutput, error) {
	prose := generate(input)
	return NarrativeOutput{
		Prose:    prose,
		Narrator: "heuristic",
		Model:    "",
	}, nil
}

func generate(input NarrativeInput) string {
	unit := input.Unit
	project := input.ProjectName
	if project == "" {
		project = "the project"
	}

	switch unit.Type {
	case analyzer.TypeSingle:
		return singleTemplate(project, unit)
	case analyzer.TypeMerge:
		return mergeTemplate(project, unit)
	case analyzer.TypeBurst:
		return burstTemplate(project, unit)
	default:
		return burstTemplate(project, unit)
	}
}

func singleTemplate(project string, unit analyzer.NarrativeUnit) string {
	c := unit.Commits[0]
	return fmt.Sprintf(
		"On %s, a single commit arrived in %s: \"%s\" — by %s on the %s branch.",
		FormatTimestamp(c.Timestamp), project, c.Message, c.Author, c.Branch,
	)
}

func mergeTemplate(project string, unit analyzer.NarrativeUnit) string {
	var lines []string
	lines = append(lines, fmt.Sprintf(
		"Between %s and %s, a merge brought %d commits into %s:",
		FormatTimestamp(unit.StartedAt), FormatTimestamp(unit.EndedAt),
		len(unit.Commits), project,
	))
	for _, c := range unit.Commits {
		lines = append(lines, fmt.Sprintf("  - \"%s\" (%s)", c.Message, c.Author))
	}
	return strings.Join(lines, "\n")
}

func burstTemplate(project string, unit analyzer.NarrativeUnit) string {
	var lines []string
	lines = append(lines, fmt.Sprintf(
		"Between %s and %s, a burst of %d commits hit %s:",
		FormatTimestamp(unit.StartedAt), FormatTimestamp(unit.EndedAt),
		len(unit.Commits), project,
	))
	for _, c := range unit.Commits {
		lines = append(lines, fmt.Sprintf("  - \"%s\" (%s)", c.Message, c.Author))
	}
	return strings.Join(lines, "\n")
}
