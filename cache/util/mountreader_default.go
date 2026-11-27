//go:build !android

package util

import (
	"context"

	"github.com/containerd/containerd/v2/core/mount"
	fstypes "github.com/tonistiigi/fsutil/types"
)

type MountFunc func() ([]mount.Mount, func() error, error)

type MountSession interface {
	ReadFile(ctx context.Context, id string, mountFn MountFunc, req ReadRequest, maxSize int) ([]byte, error)
	ReadDir(ctx context.Context, id string, mountFn MountFunc, req ReadDirRequest) ([]*fstypes.Stat, error)
	StatFile(ctx context.Context, id string, mountFn MountFunc, path string) (*fstypes.Stat, error)
	Close() error
}

type MountReader interface {
	NewSession() MountSession
}

func NewMountSession() MountSession { return nil }
