package starterdata

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"newscid/pkg/chess"
	"newscid/pkg/database/scid"
	"newscid/pkg/fileformat"
)

//go:embed classic_games.pgn
var classicGamesPGN string

// ClassicDatabaseName is the base filename (without extension) for the bundled classic games database.
const ClassicDatabaseName = "Classic_Master_Games"

// ClassicGamesPGN returns the embedded PGN collection of classic master games.
func ClassicGamesPGN() string {
	return classicGamesPGN
}

// EnsureStarterClassicDatabase unpacks the embedded classic master games into dbDir as a Scid v4 database
// if it does not already exist. Returns the base path, whether it was newly created, and the game count.
func EnsureStarterClassicDatabase(dbDir string) (string, bool, int, error) {
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return "", false, 0, fmt.Errorf("creating database directory: %w", err)
	}

	targetBase := filepath.Join(dbDir, ClassicDatabaseName)
	if _, err := os.Stat(fileformat.ScidIndexPath(targetBase)); err == nil {
		meta := scid.InspectDatabase(targetBase, "Starter Databases")
		if meta.Exists && meta.NumGames > 0 {
			return targetBase, false, meta.NumGames, nil
		}
	}

	games, err := chess.ParsePGNDatabase(strings.NewReader(classicGamesPGN))
	if err != nil {
		return "", false, 0, fmt.Errorf("parsing bundled classic games PGN: %w", err)
	}
	if len(games) == 0 {
		return "", false, 0, fmt.Errorf("bundled classic games PGN contained no games")
	}

	for _, ext := range fileformat.ScidV4Extensions() {
		_ = os.Remove(targetBase + ext)
	}

	db := scid.NewDatabase()
	if err := db.Create(targetBase, "Bundled Classic Master Games (Morphy, Capablanca, Fischer, Tal, Kasparov, Carlsen)"); err != nil {
		return "", false, 0, fmt.Errorf("creating %s: %w", ClassicDatabaseName, err)
	}
	if _, err := db.ImportGames(games); err != nil {
		_ = db.Close()
		return "", false, 0, fmt.Errorf("importing bundled classic games: %w", err)
	}
	numGames := db.NumGames()
	if err := db.Close(); err != nil {
		return "", false, numGames, fmt.Errorf("closing %s: %w", ClassicDatabaseName, err)
	}
	return targetBase, true, numGames, nil
}
