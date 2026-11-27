//go:build android

package util

import (
	"context"
	"sync"

	"github.com/containerd/containerd/v2/core/mount"
	fstypes "github.com/tonistiigi/fsutil/types"
)

// MountFunc lazily resolves a snapshot's mount list and its release callback.
type MountFunc func() ([]mount.Mount, func() error, error)

// MountSession caches open snapshot views across ReadFile/ReadDir/StatFile
// calls within one gateway session and releases them on Close.
type MountSession interface {
	ReadFile(ctx context.Context, id string, mountFn MountFunc, req ReadRequest, maxSize int) ([]byte, error)
	ReadDir(ctx context.Context, id string, mountFn MountFunc, req ReadDirRequest) ([]*fstypes.Stat, error)
	StatFile(ctx context.Context, id string, mountFn MountFunc, path string) (*fstypes.Stat, error)
	Close() error
}

// MountReader creates session-scoped snapshot readers without host mounting.
type MountReader interface {
	NewSession() MountSession
}

var (
	mountReaderMu sync.RWMutex
	mountReader   MountReader
)

// SetMountReader registers the embedder's mount reader on Android.
func SetMountReader(r MountReader) {
	mountReaderMu.Lock()
	mountReader = r
	mountReaderMu.Unlock()
}

// NewMountSession creates a session-scoped MountSession if a MountReader is registered.
func NewMountSession() MountSession {
	mountReaderMu.RLock()
	r := mountReader
	mountReaderMu.RUnlock()
	if r == nil {
		return nil
	}
	return r.NewSession()
}
