package questing

import (
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
)

func TestWorkTimeOverridesSavedQuest(t *testing.T) {
	tests := []struct {
		name                              string
		elapsed, work, wantCur, wantTotal int
	}{
		{"no override", 100, 0, 100, 1500},
		{"keeps clock", 100, 200, 100, 200},
		{"past new length", 100, 5, 0, 5},
		{"finished quest", 1500, 5, 1500, 1500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "times.db")
			t.Cleanup(func() { _ = app.CloseDB(dbPath) })
			quest := app.Quest{Title: "Cave", TotalSecs: 1500, ElapsedSecs: tc.elapsed, Status: "Active"}
			if _, err := app.SaveActiveQuestToPath(dbPath, quest); err != nil {
				t.Fatal(err)
			}
			cfg := domain.DefaultConfig()
			cfg.Timers.WorkSecs = tc.work
			p := NewModelWithDBPath(cfg, dbPath).ProgressData
			if p.CurrentSecs != tc.wantCur || p.TotalSecs != tc.wantTotal {
				t.Errorf("clock %d/%d, want %d/%d", p.CurrentSecs, p.TotalSecs, tc.wantCur, tc.wantTotal)
			}
		})
	}
}
