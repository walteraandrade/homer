package narrator

import (
	"context"
	"time"

	"github.com/waltervargas/homer/internal/analyzer"
	"github.com/waltervargas/homer/internal/db"
)

type NarrativeInput struct {
	ProjectName   string
	Unit          analyzer.NarrativeUnit
	RecentEntries []db.ChronicleEntry
}

type NarrativeOutput struct {
	Prose    string
	Narrator string
	Model    string
}

type Narrator interface {
	Narrate(ctx context.Context, input NarrativeInput) (NarrativeOutput, error)
}

type FallbackNarrator struct {
	Primary  Narrator
	Fallback Narrator
}

func (f *FallbackNarrator) Narrate(ctx context.Context, input NarrativeInput) (NarrativeOutput, error) {
	out, err := f.Primary.Narrate(ctx, input)
	if err != nil {
		return f.Fallback.Narrate(ctx, input)
	}
	return out, nil
}

func FormatTimestamp(t time.Time) string {
	return t.Format("Jan 2 15:04")
}
