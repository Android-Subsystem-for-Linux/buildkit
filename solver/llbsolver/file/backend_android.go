//go:build android

package file

import (
	"sync"

	"github.com/moby/buildkit/solver/llbsolver/ops/fileoptypes"
)

var (
	androidBackendMu  sync.RWMutex
	registeredBackend fileoptypes.Backend
)

// SetBackend registers the embedder's FileOp backend on Android so file
// actions operate on layered snapshots without host mount(2) or chown(2).
func SetBackend(b fileoptypes.Backend) {
	androidBackendMu.Lock()
	registeredBackend = b
	androidBackendMu.Unlock()
}

func androidBackend() fileoptypes.Backend {
	androidBackendMu.RLock()
	defer androidBackendMu.RUnlock()
	return registeredBackend
}
