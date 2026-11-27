//go:build android

package snapshot

import (
	"syscall"

	"github.com/pkg/errors"
)

func (lm *localMounter) Mount() (string, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.target != "" {
		return lm.target, nil
	}

	if lm.mounts == nil && lm.mountable != nil {
		mounts, release, err := lm.mountable.Mount()
		if err != nil {
			return "", err
		}
		lm.mounts = mounts
		lm.release = release
	}

	if len(lm.mounts) == 1 && (lm.mounts[0].Type == "bind" || lm.mounts[0].Type == "rbind") {
		return lm.mounts[0].Source, nil
	}
	return "", errors.Wrapf(syscall.EPERM, "host mounting %+v is not supported on android", lm.mounts)
}

func (lm *localMounter) Unmount() error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.release != nil {
		release := lm.release
		lm.release = nil
		return release()
	}
	return nil
}
