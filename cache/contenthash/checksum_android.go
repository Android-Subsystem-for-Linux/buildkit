//go:build android

package contenthash

import (
	"context"
	"sync"

	"github.com/moby/buildkit/cache"
	"github.com/moby/buildkit/session"
	digest "github.com/opencontainers/go-digest"
)

type ChecksumFunc func(ctx context.Context, ref cache.ImmutableRef, p string, opts ChecksumOpts, s session.Group) (digest.Digest, error)

var (
	androidChecksummerMu  sync.RWMutex
	registeredChecksummer ChecksumFunc
)

// SetChecksummer registers the embedder's content hasher on Android so cache
// keys can hash layered snapshots without host mount(2).
func SetChecksummer(fn ChecksumFunc) {
	androidChecksummerMu.Lock()
	registeredChecksummer = fn
	androidChecksummerMu.Unlock()
}

func androidChecksummer() ChecksumFunc {
	androidChecksummerMu.RLock()
	defer androidChecksummerMu.RUnlock()
	return registeredChecksummer
}
