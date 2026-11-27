//go:build android

package util

import (
	"context"
	"sync"

	"github.com/containerd/containerd/v2/core/mount"
	fstypes "github.com/tonistiigi/fsutil/types"
)

// MountReader accesses files in a snapshot's mount list without host mounting.
type MountReader interface {
	ReadFile(ctx context.Context, mounts []mount.Mount, req ReadRequest, maxSize int) ([]byte, error)
	ReadDir(ctx context.Context, mounts []mount.Mount, req ReadDirRequest) ([]*fstypes.Stat, error)
	StatFile(ctx context.Context, mounts []mount.Mount, path string) (*fstypes.Stat, error)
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

func GetMountReader() MountReader {
	mountReaderMu.RLock()
	defer mountReaderMu.RUnlock()
	return mountReader
}
