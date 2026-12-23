package foulpapers

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain puts a stand-in hunspell first on the PATH: it knows every word but
// recieved, managable and Doiel, so the tests do not depend on what is installed.
func TestMain(m *testing.M) {
	os.Exit(func() int {
		dir, err := os.MkdirTemp("", "fakehunspell")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		script := "#!/bin/sh\ngrep -x -E 'recieved|managable|Doiel'\nexit 0\n"
		if err := os.WriteFile(filepath.Join(dir, "hunspell"), []byte(script), 0o755); err != nil {
			panic(err)
		}
		os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		return m.Run()
	}())
}
