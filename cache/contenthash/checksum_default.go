//go:build !android

package contenthash

import (
	"context"
	"io"
	"os"

	ctdmount "github.com/containerd/containerd/v2/core/mount"
	digest "github.com/opencontainers/go-digest"
	fstypes "github.com/tonistiigi/fsutil/types"
)

type SnapshotFS interface {
	Lstat(p string) (os.FileMode, error)
	Readlink(p string) (string, error)
	Walk(p string, fn func(rel string, mode os.FileMode, linkname string) error) error
	Stat(p string) (*fstypes.Stat, error)
	Open(p string) (io.ReadCloser, error)
	Close() error
}

type MountOpener func(mounts []ctdmount.Mount) (SnapshotFS, error)

func androidMountOpener() MountOpener { return nil }

func (cc *cacheContext) scanPathView(context.Context, *mount, string, bool, MountOpener) error {
	return nil
}

func prepareDigestView(context.Context, *mount, string, MountOpener) (digest.Digest, error) {
	return "", nil
}
