package entity

import "errors"

// ErrInvalidChainState is the isolated error dependency required by ranker.
// The production project defines it in its shared domain-error package.
var ErrInvalidChainState = errors.New("invalid chain state")
