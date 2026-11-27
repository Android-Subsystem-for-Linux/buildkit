//go:build android

package mounts

import (
	"os"
	"path/filepath"

	"github.com/containerd/containerd/v2/core/mount"
	"github.com/moby/buildkit/identity"
	"github.com/pkg/errors"
)

func (sm *secretMountInstance) Mount() ([]mount.Mount, func() error, error) {
	dir, err := os.MkdirTemp("", "buildkit-secrets")
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to create temp dir")
	}
	cleanup := func() error {
		return os.RemoveAll(dir)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		_ = cleanup()
		return nil, nil, err
	}
	sm.root = dir

	var mountOpts []string
	if sm.sm.mount.SecretOpt.Mode&0o111 == 0 {
		mountOpts = append(mountOpts, "noexec")
	}

	fp := filepath.Join(dir, identity.NewID())
	if err := os.WriteFile(fp, sm.sm.data, 0o600); err != nil {
		_ = cleanup()
		return nil, nil, err
	}
	if err := os.Chmod(fp, os.FileMode(sm.sm.mount.SecretOpt.Mode&0o777)|0o400); err != nil {
		_ = cleanup()
		return nil, nil, err
	}

	return []mount.Mount{{
		Type:    "bind",
		Source:  fp,
		Options: append([]string{"ro", "rbind", "nodev", "nosuid"}, mountOpts...),
	}}, cleanup, nil
}
