package starterdata

import (
	"os"
	"strings"
	"testing"

	"newscid/pkg/chess"
	"newscid/pkg/fileformat"
)

func TestClassicGamesPGNValidAndLegal(t *testing.T) {
	games, err := chess.ParsePGNDatabase(strings.NewReader(ClassicGamesPGN()))
	if err != nil {
		t.Fatalf("ParsePGNDatabase failed: %v", err)
	}
	if len(games) < 20 {
		t.Fatalf("expected at least 20 classic games, got %d", len(games))
	}

	for i, g := range games {
		if g.Tags["White"] == "" || g.Tags["Black"] == "" || g.Tags["Event"] == "" || g.Tags["Result"] == "" {
			t.Errorf("game %d missing required header tags: %+v", i+1, g.Tags)
		}
		if g.RootMove == nil {
			t.Errorf("game %d (%s vs %s) has no moves", i+1, g.Tags["White"], g.Tags["Black"])
			continue
		}

		startFEN := g.StartFEN
		if startFEN == "" {
			startFEN = chess.StartingFEN
		}
		board, err := chess.ParseFEN(startFEN)
		if err != nil {
			t.Errorf("game %d invalid start FEN: %v", i+1, err)
			continue
		}

		ply := 0
		for curr := g.RootMove; curr != nil; curr = curr.Next {
			ply++
			legal := board.GenerateLegalMoves()
			found := false
			for _, lm := range legal {
				if lm == curr.Move {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("game %d (%s vs %s) illegal move at ply %d: %s (fen=%s)",
					i+1, g.Tags["White"], g.Tags["Black"], ply, curr.Move.String(), board.FEN())
				break
			}
			board.MakeMove(curr.Move)
		}
		if ply < 10 {
			t.Errorf("game %d (%s vs %s) unexpectedly short (%d plies)", i+1, g.Tags["White"], g.Tags["Black"], ply)
		}
	}
}

func TestEnsureStarterClassicDatabaseIdempotent(t *testing.T) {
	dir := t.TempDir()

	base1, created1, count1, err := EnsureStarterClassicDatabase(dir)
	if err != nil {
		t.Fatalf("first EnsureStarterClassicDatabase failed: %v", err)
	}
	if !created1 {
		t.Fatalf("expected created=true on first call")
	}
	if count1 < 20 {
		t.Fatalf("expected at least 20 games, got %d", count1)
	}
	for _, ext := range fileformat.ScidV4Extensions() {
		if _, err := os.Stat(base1 + ext); err != nil {
			t.Fatalf("expected %s%s to exist: %v", base1, ext, err)
		}
	}

	base2, created2, count2, err := EnsureStarterClassicDatabase(dir)
	if err != nil {
		t.Fatalf("second EnsureStarterClassicDatabase failed: %v", err)
	}
	if created2 {
		t.Fatalf("expected created=false on second call")
	}
	if base2 != base1 || count2 != count1 {
		t.Fatalf("expected identical path/count, got (%q, %d) vs (%q, %d)", base2, count2, base1, count1)
	}
}
