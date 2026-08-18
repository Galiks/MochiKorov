// Package mochikorov exposes the MochiKorov host server to mobile
// platforms via gomobile bind.
package mochikorov

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"mochi_korov/internal/api"
	"mochi_korov/internal/store"
)

var (
	mu     sync.Mutex
	server *api.Server
	st     store.Store
)

// StartServer starts the MochiKorov HTTP server on addr (e.g. ":8080")
// and persists data under dataDir. Returns an empty string on success or an
// error message.
func StartServer(addr, dataDir string) string {
	mu.Lock()
	defer mu.Unlock()

	if server != nil {
		return ""
	}

	if dataDir == "" {
		dataDir = filepath.Join(os.TempDir(), "mochikorov")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Printf("mobile: mkdir: %v", err)
		return "failed to create data dir: " + err.Error()
	}

	fs := store.NewFileStore(dataDir)
	if err := fs.SeedDefaults(); err != nil {
		log.Printf("mobile: seed defaults: %v", err)
	}

	s := api.NewServer(addr, fs, "")
	st = fs
	server = s

	go func() {
		if err := s.Start(); err != nil {
			log.Printf("mobile: server error: %v", err)
		}
	}()

	return ""
}

// StopServer stops the running server and releases resources.
func StopServer() {
	mu.Lock()
	defer mu.Unlock()

	if server != nil {
		server.Stop()
		server = nil
	}
	if st != nil {
		st.Close()
		st = nil
	}
}