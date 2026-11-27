//go:build !android

package contenthash

import (
	"context"

	"github.com/moby/buildkit/cache"
	"github.com/moby/buildkit/session"
	digest "github.com/opencontainers/go-digest"
)

type ChecksumFunc func(ctx context.Context, ref cache.ImmutableRef, p string, opts ChecksumOpts, s session.Group) (digest.Digest, error)

func androidChecksummer() ChecksumFunc { return nil }
