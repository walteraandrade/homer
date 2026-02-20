package analyzer

import (
	"testing"
	"time"

	"github.com/waltervargas/homer/internal/git"
)

func TestAnalyze_Empty(t *testing.T) {
	units := Analyze(nil)
	if len(units) != 0 {
		t.Fatalf("expected 0 units, got %d", len(units))
	}
}

func TestAnalyze_SingleCommit(t *testing.T) {
	now := time.Now()
	commits := []git.CommitInfo{
		{Hash: "abc123", Author: "dev", Message: "init", Branch: "main", Timestamp: now},
	}
	units := Analyze(commits)
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}
	if units[0].Type != TypeSingle {
		t.Errorf("expected type single, got %s", units[0].Type)
	}
}

func TestAnalyze_Burst(t *testing.T) {
	now := time.Now()
	commits := []git.CommitInfo{
		{Hash: "a", Author: "dev", Message: "first", Branch: "main", Timestamp: now},
		{Hash: "b", Author: "dev", Message: "second", Branch: "main", Timestamp: now.Add(5 * time.Minute)},
		{Hash: "c", Author: "dev", Message: "third", Branch: "main", Timestamp: now.Add(10 * time.Minute)},
	}
	units := Analyze(commits)
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}
	if units[0].Type != TypeBurst {
		t.Errorf("expected type burst, got %s", units[0].Type)
	}
	if len(units[0].Commits) != 3 {
		t.Errorf("expected 3 commits, got %d", len(units[0].Commits))
	}
}

func TestAnalyze_TimeGapSplit(t *testing.T) {
	now := time.Now()
	commits := []git.CommitInfo{
		{Hash: "a", Author: "dev", Message: "morning", Branch: "main", Timestamp: now},
		{Hash: "b", Author: "dev", Message: "evening", Branch: "main", Timestamp: now.Add(3 * time.Hour)},
	}
	units := Analyze(commits)
	if len(units) != 2 {
		t.Fatalf("expected 2 units, got %d", len(units))
	}
}

func TestAnalyze_MergeCommit(t *testing.T) {
	now := time.Now()
	commits := []git.CommitInfo{
		{Hash: "a", Author: "dev", Message: "merge feature", Branch: "main", Timestamp: now, Parents: []string{"p1", "p2"}},
	}
	units := Analyze(commits)
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}
	if units[0].Type != TypeMerge {
		t.Errorf("expected type merge, got %s", units[0].Type)
	}
}

func TestAnalyze_BranchGrouping(t *testing.T) {
	now := time.Now()
	commits := []git.CommitInfo{
		{Hash: "a", Author: "dev", Message: "main work", Branch: "main", Timestamp: now},
		{Hash: "b", Author: "dev", Message: "feature work", Branch: "feature", Timestamp: now.Add(1 * time.Minute)},
	}
	units := Analyze(commits)
	if len(units) != 2 {
		t.Fatalf("expected 2 units (one per branch), got %d", len(units))
	}
}
