//go:build !android

package file

import "github.com/moby/buildkit/solver/llbsolver/ops/fileoptypes"

func androidBackend() fileoptypes.Backend { return nil }
