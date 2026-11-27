//go:build android

package snapshot

import (
	"os"
	"syscall"

	"github.com/pkg/errors"
)

func (lm *localMounter) Mount() (string, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.target != "" {
		return lm.target, nil
	}

	mounts := lm.mounts
	var release func() error
	if mounts == nil && lm.mountable != nil {
		var err error
		mounts, release, err = lm.mountable.Mount()
		if err != nil {
			return "", err
		}
	}

	if len(mounts) == 0 {
		dest, err := os.MkdirTemp("", "buildkit-mount")
		if err != nil {
			if release != nil {
				_ = release()
			}
			return "", errors.Wrap(err, "failed to create temp dir")
		}
		if lm.mounts == nil {
			lm.mounts = mounts
			lm.release = release
		}
		lm.target = dest
		return dest, nil
	}

	if len(mounts) == 1 && (mounts[0].Type == "bind" || mounts[0].Type == "rbind") {
		if lm.mounts == nil {
			lm.mounts = mounts
			lm.release = release
		}
		return mounts[0].Source, nil
	}
	if release != nil {
		_ = release()
	}
	return "", errors.Wrapf(syscall.EPERM, "host mounting %+v is not supported on android", mounts)
}

func (lm *localMounter) Unmount() error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.target != "" {
		_ = os.RemoveAll(lm.target)
		lm.target = ""
	}
	if lm.mountable != nil {
		lm.mounts = nil
	}
	if lm.release != nil {
		release := lm.release
		lm.release = nil
		return release()
	}
	return nil
}
