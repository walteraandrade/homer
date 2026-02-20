package analyzer

import (
	"sort"
	"time"

	"github.com/waltervargas/homer/internal/git"
)

type NarrativeUnit struct {
	Type            string
	Title           string
	Commits         []git.CommitInfo
	FirstCommitHash string
	LastCommitHash  string
	StartedAt       time.Time
	EndedAt         time.Time
}

const (
	TypeBurst  = "burst"
	TypeSingle = "single"
	TypeMerge  = "merge"
)

const (
	gapThreshold   = 2 * time.Hour
	burstThreshold = 30 * time.Minute
	burstMinCount  = 3
)

func Analyze(commits []git.CommitInfo) []NarrativeUnit {
	if len(commits) == 0 {
		return nil
	}

	sorted := make([]git.CommitInfo, len(commits))
	copy(sorted, commits)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	groups := groupByBranch(sorted)

	var units []NarrativeUnit
	for _, group := range groups {
		units = append(units, splitAndClassify(group)...)
	}

	sort.Slice(units, func(i, j int) bool {
		return units[i].StartedAt.Before(units[j].StartedAt)
	})

	return units
}

func groupByBranch(commits []git.CommitInfo) [][]git.CommitInfo {
	byBranch := make(map[string][]git.CommitInfo)
	var order []string
	for _, c := range commits {
		if _, exists := byBranch[c.Branch]; !exists {
			order = append(order, c.Branch)
		}
		byBranch[c.Branch] = append(byBranch[c.Branch], c)
	}

	groups := make([][]git.CommitInfo, 0, len(order))
	for _, b := range order {
		groups = append(groups, byBranch[b])
	}
	return groups
}

func splitAndClassify(commits []git.CommitInfo) []NarrativeUnit {
	var chunks [][]git.CommitInfo
	var current []git.CommitInfo

	for i, c := range commits {
		if i > 0 && c.Timestamp.Sub(commits[i-1].Timestamp) > gapThreshold {
			if len(current) > 0 {
				chunks = append(chunks, current)
			}
			current = nil
		}
		current = append(current, c)
	}
	if len(current) > 0 {
		chunks = append(chunks, current)
	}

	var units []NarrativeUnit
	for _, chunk := range chunks {
		units = append(units, classify(chunk))
	}
	return units
}

func classify(commits []git.CommitInfo) NarrativeUnit {
	unit := NarrativeUnit{
		Commits:         commits,
		FirstCommitHash: commits[0].Hash,
		LastCommitHash:  commits[len(commits)-1].Hash,
		StartedAt:       commits[0].Timestamp,
		EndedAt:         commits[len(commits)-1].Timestamp,
	}

	for _, c := range commits {
		if len(c.Parents) > 1 {
			unit.Type = TypeMerge
			unit.Title = summarize(commits, TypeMerge)
			return unit
		}
	}

	if len(commits) == 1 {
		unit.Type = TypeSingle
		unit.Title = summarize(commits, TypeSingle)
		return unit
	}

	duration := unit.EndedAt.Sub(unit.StartedAt)
	if len(commits) >= burstMinCount && duration <= burstThreshold {
		unit.Type = TypeBurst
		unit.Title = summarize(commits, TypeBurst)
		return unit
	}

	unit.Type = TypeBurst
	unit.Title = summarize(commits, TypeBurst)
	return unit
}

func summarize(commits []git.CommitInfo, unitType string) string {
	if len(commits) == 1 {
		msg := commits[0].Message
		if len(msg) > 80 {
			return msg[:77] + "..."
		}
		return msg
	}

	first := commits[0].Message
	if len(first) > 60 {
		first = first[:57] + "..."
	}

	switch unitType {
	case TypeMerge:
		return "merge: " + first
	case TypeBurst:
		return first
	default:
		return first
	}
}
