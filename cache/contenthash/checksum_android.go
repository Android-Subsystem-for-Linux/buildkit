//go:build android

package contenthash

import (
	"context"
	"io"
	"os"
	"path"
	"strings"
	"sync"

	ctdmount "github.com/containerd/containerd/v2/core/mount"
	digest "github.com/opencontainers/go-digest"
	"github.com/pkg/errors"
	fstypes "github.com/tonistiigi/fsutil/types"
)

// SnapshotFS provides read-only filesystem access over a snapshot's mount list
// without host mount(2), preserving virtual owners, xattrs, and overlay whiteouts.
type SnapshotFS interface {
	Lstat(p string) (os.FileMode, error)
	Readlink(p string) (string, error)
	Walk(p string, fn func(rel string, mode os.FileMode, linkname string) error) error
	Stat(p string) (*fstypes.Stat, error)
	Open(p string) (io.ReadCloser, error)
	Close() error
}

// MountOpener opens a SnapshotFS for a snapshot's raw mount list on Android.
type MountOpener func(mounts []ctdmount.Mount) (SnapshotFS, error)

var (
	androidMountOpenerMu sync.RWMutex
	registeredOpener     MountOpener
)

// SetMountOpener registers the embedder's snapshot filesystem opener on Android
// so contenthash uses its radix-tree cache and BoltDB persistence without host mount(2).
func SetMountOpener(fn MountOpener) {
	androidMountOpenerMu.Lock()
	registeredOpener = fn
	androidMountOpenerMu.Unlock()
}

func androidMountOpener() MountOpener {
	androidMountOpenerMu.RLock()
	defer androidMountOpenerMu.RUnlock()
	return registeredOpener
}

func (m *mount) openView(ctx context.Context, opener MountOpener) (SnapshotFS, error) {
	if m.view != nil {
		return m.view, nil
	}
	mountable, err := m.mountable.Mount(ctx, true, m.session)
	if err != nil {
		return nil, err
	}
	mounts, release, err := mountable.Mount()
	if err != nil {
		return nil, err
	}
	view, err := opener(mounts)
	if err != nil {
		if release != nil {
			_ = release()
		}
		return nil, err
	}
	m.view = view
	m.unmount = func() error {
		closeErr := view.Close()
		var relErr error
		if release != nil {
			relErr = release()
		}
		if closeErr != nil {
			return closeErr
		}
		return relErr
	}
	return view, nil
}

func (cc *cacheContext) scanPathView(ctx context.Context, m *mount, p string, followTrailing bool, opener MountOpener) error {
	p = path.Join("/", p)

	view, err := m.openView(ctx, opener)
	if err != nil {
		return err
	}

	n := cc.tree.Root()
	txn := cc.tree.Txn()

	resolvedPath, err := rootPathView(view, p, followTrailing, func(linkPath, link string) error {
		cr := &CacheRecord{
			Type:     CacheRecordTypeSymlink,
			Linkname: link,
		}
		txn.Insert(convertPathToKey(keyPath(linkPath)), cr)
		return nil
	})
	if err != nil {
		return err
	}

	scanTarget := path.Dir(resolvedPath)
	err = view.Walk(scanTarget, func(rel string, mode os.FileMode, linkname string) error {
		if scanCounterEnable {
			scanCounter.Add(1)
		}
		k := convertPathToKey(keyPath(rel))
		if _, ok := n.Get(k); !ok {
			cr := &CacheRecord{
				Type: CacheRecordTypeFile,
			}
			if mode&os.ModeSymlink != 0 {
				cr.Type = CacheRecordTypeSymlink
				cr.Linkname = linkname
			}
			if mode.IsDir() {
				cr.Type = CacheRecordTypeDirHeader
				cr2 := &CacheRecord{
					Type: CacheRecordTypeDir,
				}
				txn.Insert(k, cr2)
				k = append(k, 0)
			}
			txn.Insert(k, cr)
		}
		return nil
	})
	if err != nil {
		return err
	}

	cc.tree = txn.Commit()
	return nil
}

func prepareDigestView(ctx context.Context, m *mount, p string, opener MountOpener) (digest.Digest, error) {
	view, err := m.openView(ctx, opener)
	if err != nil {
		return "", err
	}
	cleanP := path.Join("/", p)
	st, err := view.Stat(cleanP)
	if err != nil {
		return "", err
	}
	isRegular := os.FileMode(st.Mode).IsRegular()
	size := st.Size
	h, err := NewFromStat(st)
	if err != nil {
		return "", errors.Wrapf(err, "failed to create hash for %s", p)
	}
	if isRegular && size > 0 {
		f, err := view.Open(cleanP)
		if err != nil {
			return "", errors.Wrapf(err, "failed to open %s", p)
		}
		defer f.Close()
		if _, err := poolsCopy(h, f); err != nil {
			return "", errors.Wrapf(err, "failed to copy file data for %s", p)
		}
	}
	return digest.NewDigest(digest.SHA256, h), nil
}

func rootPathView(view SnapshotFS, unsafePath string, followTrailing bool, cb onSymlinkFunc) (string, error) {
	if unsafePath == "" {
		return "/", nil
	}
	var (
		currentPath string
		linksWalked int
	)
	for unsafePath != "" {
		unsafePath = strings.TrimSuffix(unsafePath, "/")

		var part string
		if i := strings.IndexByte(unsafePath, '/'); i == -1 {
			part, unsafePath = unsafePath, ""
		} else {
			part, unsafePath = unsafePath[:i], unsafePath[i+1:]
		}

		nextPath := path.Join("/", currentPath, part)
		if nextPath == "/" {
			currentPath = ""
			continue
		}

		mode, err := view.Lstat(nextPath)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if errors.Is(err, os.ErrNotExist) || mode&os.ModeSymlink == 0 {
			currentPath = nextPath
			continue
		}
		if !followTrailing && unsafePath == "" {
			currentPath = nextPath
			break
		}

		linksWalked++
		if linksWalked > maxSymlinkLimit {
			return "", errTooManyLinks
		}

		dest, err := view.Readlink(nextPath)
		if err != nil {
			return "", err
		}
		if cb != nil {
			if err := cb(nextPath, dest); err != nil {
				return "", err
			}
		}

		unsafePath = dest + "/" + unsafePath
		if path.IsAbs(dest) {
			currentPath = ""
		}
	}
	return path.Join("/", currentPath), nil
}
