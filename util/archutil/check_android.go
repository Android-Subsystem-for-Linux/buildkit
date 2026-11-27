//go:build android

package archutil

import (
	"errors"
	"sync"

	ocispecs "github.com/opencontainers/image-spec/specs-go/v1"
)

var (
	androidMu        sync.RWMutex
	androidPlatforms []ocispecs.Platform
)

// SetSupportedPlatforms registers the OCI platforms supported by the embedder
// on Android, avoiding host chroot+exec binfmt probes.
func SetSupportedPlatforms(p []ocispecs.Platform) {
	androidMu.Lock()
	androidPlatforms = append([]ocispecs.Platform(nil), p...)
	androidMu.Unlock()

	mu.Lock()
	arr = nil
	mu.Unlock()
}

func check(arch, _ string) (string, error) {
	androidMu.RLock()
	defer androidMu.RUnlock()
	for _, p := range androidPlatforms {
		if p.OS == "linux" && p.Architecture == arch {
			return p.Variant, nil
		}
	}
	return "", errors.New("host binfmt probing is disabled on android")
}
