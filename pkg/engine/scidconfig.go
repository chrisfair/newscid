package engine

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"newscid/pkg/fileformat"
)

// EngineConfig represents a configured chess engine discovered from Scid or system.
type EngineConfig struct {
	Name        string `json:"name"`
	Cmd         string `json:"cmd"`
	ResolvedCmd string `json:"resolvedCmd"`
	Args        string `json:"args"`
	Dir         string `json:"dir"`
	UCI         bool   `json:"uci"`
	Elo         int    `json:"elo"`
	Available   bool   `json:"available"`
}

// ParseEnginesDat parses the Scid engines.dat format.
func ParseEnginesDat(r io.Reader) ([]EngineConfig, error) {
	var engines []EngineConfig
	scanner := bufio.NewScanner(r)

	var current *EngineConfig
	inEngineBlock := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "engine {") {
			inEngineBlock = true
			current = &EngineConfig{UCI: true} // default to UCI
			continue
		}

		if inEngineBlock {
			if line == "}" {
				if current != nil && (current.Name != "" || current.Cmd != "") {
					engines = append(engines, *current)
				}
				inEngineBlock = false
				current = nil
				continue
			}

			// Parse key-value pairs (e.g., "Name Stockfish-17", "Cmd /path/to/bin", "UCI 1")
			parts := strings.SplitN(line, " ", 2)
			if len(parts) < 2 {
				continue
			}
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			// Strip surrounding braces if any, e.g. "{}" or "{arg1 arg2}"
			if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") && len(val) >= 2 {
				val = val[1 : len(val)-1]
			}

			switch key {
			case "Name":
				current.Name = val
			case "Cmd":
				current.Cmd = val
			case "Args":
				current.Args = val
			case "Dir":
				current.Dir = val
			case "Elo":
				current.Elo, _ = strconv.Atoi(val)
			case "UCI":
				current.UCI = (val == "1" || strings.ToLower(val) == "true")
			}
		}
	}

	return engines, scanner.Err()
}

// CheckEngineAvailability checks whether an engine command is available and executable.
func CheckEngineAvailability(cfg *EngineConfig) {
	if cfg.Cmd == "" {
		cfg.Available = false
		return
	}

	// Direct path check
	if filepath.IsAbs(cfg.Cmd) {
		fi, err := os.Stat(cfg.Cmd)
		if err == nil && !fi.IsDir() && (fi.Mode()&0111 != 0) {
			cfg.Available = true
			cfg.ResolvedCmd = cfg.Cmd
			return
		}
	}

	// Look in PATH
	if resolved, err := exec.LookPath(cfg.Cmd); err == nil {
		cfg.Available = true
		cfg.ResolvedCmd = resolved
		return
	}

	// Expand ~ if path starts with ~/
	if strings.HasPrefix(cfg.Cmd, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			expanded := filepath.Join(home, cfg.Cmd[2:])
			fi, err := os.Stat(expanded)
			if err == nil && !fi.IsDir() && (fi.Mode()&0111 != 0) {
				cfg.Available = true
				cfg.ResolvedCmd = expanded
				return
			}
		}
	}

	cfg.Available = false
}

// DiscoverScidEngines scans user Scid config files and standard locations for installed engines.
func DiscoverScidEngines() []EngineConfig {
	var discovered []EngineConfig
	seenCmds := make(map[string]bool)

	home, _ := os.UserHomeDir()
	var configFiles []string
	var managedDirs []string
	if xdgData := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdgData != "" {
		managedDirs = append(managedDirs, filepath.Join(xdgData, fileformat.AppDirName, fileformat.DirEngines))
	}
	if home != "" {
		managedDirs = append(managedDirs, filepath.Join(home, ".local", "share", fileformat.AppDirName, fileformat.DirEngines))
	}
	for _, managedEngDir := range managedDirs {
		if entries, err := os.ReadDir(managedEngDir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				full := filepath.Join(managedEngDir, e.Name())
				if fi, err := os.Stat(full); err == nil && (fi.Mode()&0o111 != 0) && !seenCmds[full] {
					seenCmds[full] = true
					discovered = append(discovered, EngineConfig{
						Name:        e.Name(),
						Cmd:         full,
						ResolvedCmd: full,
						UCI:         true,
						Available:   true,
					})
				}
			}
		}
	}
	if home != "" {
		configFiles = append(configFiles,
			filepath.Join(home, fileformat.LegacyScidVsPCDir, "config", fileformat.FileScidEnginesDat),
			filepath.Join(home, fileformat.LegacyScid5Dir, "config", fileformat.FileScidEnginesDat),
		)
	}

	// Load from engines.dat files
	for _, cfgPath := range configFiles {
		f, err := os.Open(cfgPath)
		if err != nil {
			continue
		}
		engs, err := ParseEnginesDat(f)
		_ = f.Close()
		if err == nil {
			for i := range engs {
				CheckEngineAvailability(&engs[i])
				key := engs[i].Cmd
				if key == "" {
					key = engs[i].Name
				}
				if !seenCmds[key] {
					seenCmds[key] = true
					if engs[i].ResolvedCmd != "" {
						seenCmds[engs[i].ResolvedCmd] = true
					}
					discovered = append(discovered, engs[i])
				}
			}
		}
	}

	// Recursively scan ~/ChessEngines (and lowercase ~/chessengines) up to depth 3
	if home != "" {
		skipDirs := map[string]bool{
			"src": true, "scripts": true, "test": true, "tests": true,
			"subprojects": true, "docs": true, "doc": true, "node_modules": true,
		}
		var scanEngineDir func(dir string, depth int)
		scanEngineDir = func(dir string, depth int) {
			if depth > 3 {
				return
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return
			}
			for _, e := range entries {
				name := e.Name()
				if strings.HasPrefix(name, ".") {
					continue
				}
				full := filepath.Join(dir, name)
				if e.IsDir() {
					if !skipDirs[strings.ToLower(name)] {
						scanEngineDir(full, depth+1)
					}
					continue
				}
				info, err := e.Info()
				if err != nil || !isLikelyEngineBinary(name, info) {
					continue
				}
				if seenCmds[full] {
					continue
				}
				seenCmds[full] = true
				discovered = append(discovered, EngineConfig{
					Name:        name,
					Cmd:         full,
					ResolvedCmd: full,
					Dir:         filepath.Dir(full),
					UCI:         true,
					Available:   true,
				})
			}
		}
		for _, candidate := range []string{
			filepath.Join(home, "ChessEngines"),
			filepath.Join(home, "chessengines"),
		} {
			if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
				scanEngineDir(candidate, 0)
			}
		}
	}

	// Scan standard system and known user engine paths
	standardEngines := []struct {
		name string
		cmd  string
	}{
		{"Stockfish", "stockfish"},
		{"Stockfish", "/usr/bin/stockfish"},
		{"Stockfish", "/usr/games/stockfish"},
		{"Stockfish", "/usr/local/bin/stockfish"},
		{"Stockfish", "/opt/homebrew/bin/stockfish"},
		{"Lc0", "lc0"},
		{"Fairy-Stockfish", "fairy-stockfish"},
		{"Komodo", "komodo"},
		{"Komodo", "dragon"},
		{"Berserk", "berserk"},
		{"Koivisto", "koivisto"},
		{"Ethereal", "ethereal"},
		{"RubiChess", "rubichess"},
		{"Viridithas", "viridithas"},
		{"Obsidian", "obsidian"},
		{"Clover", "clover"},
		{"Xiphos", "xiphos"},
		{"Critter", "critter"},
		{"Arasan", "arasan"},
		{"Arasan", "arasanx"},
		{"Texel", "texel"},
		{"Toga II", "toga2"},
		{"GNU Chess", "gnuchess"},
		{"Sjeng", "sjeng"},
		{"Fruit", "fruit"},
		{"Fruit", "/usr/bin/fruit"},
		{"Phalanx", "phalanx"},
		{"Scidlet", "scidlet"},
		{"Crafty", "crafty"},
	}
	if home != "" {
		standardEngines = append(standardEngines, struct {
			name string
			cmd  string
		}{"Stockfish", filepath.Join(home, ".local", "bin", "stockfish")})
	}

	for _, se := range standardEngines {
		resolved, err := exec.LookPath(se.cmd)
		if err == nil {
			if !seenCmds[resolved] && !seenCmds[se.cmd] {
				seenCmds[resolved] = true
				seenCmds[se.cmd] = true
				cfg := EngineConfig{
					Name:        se.name,
					Cmd:         se.cmd,
					ResolvedCmd: resolved,
					UCI:         true,
					Available:   true,
				}
				discovered = append(discovered, cfg)
			}
		}
	}

	return discovered
}

var nonEngineExtensions = map[string]bool{
	".so": true, ".a": true, ".o": true,
	".nnue": true, ".pb": true,
	".gz": true, ".zip": true, ".7z": true, ".tar": true,
	".txt": true, ".md": true, ".pdf": true,
	".json": true, ".yaml": true, ".yml": true,
	".cbk": true, ".ctg": true, ".bin": true,
	".pgn": true, ".si4": true, ".sg4": true, ".sn4": true,
	".png": true, ".jpg": true, ".svg": true,
	".py": true, ".js": true, ".ts": true,
	".c": true, ".cpp": true, ".h": true, ".go": true, ".rs": true,
	".dll": true, ".exe": true,
}

func isLikelyEngineBinary(name string, info os.FileInfo) bool {
	if info == nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
		return false
	}
	if strings.HasPrefix(name, ".") {
		return false
	}
	ext := strings.ToLower(filepath.Ext(name))
	if nonEngineExtensions[ext] {
		return false
	}
	return true
}

// PickBestAvailableEngine returns the preferred available UCI engine from engines,
// favoring Stockfish when present and falling back to the first available UCI engine.
func PickBestAvailableEngine(engines []EngineConfig) (EngineConfig, bool) {
	var fallback EngineConfig
	hasFallback := false
	for _, e := range engines {
		if !e.Available || !e.UCI {
			continue
		}
		if strings.Contains(strings.ToLower(e.Name), "stockfish") || strings.Contains(strings.ToLower(e.Cmd), "stockfish") {
			return e, true
		}
		if !hasFallback {
			fallback = e
			hasFallback = true
		}
	}
	return fallback, hasFallback
}
