package wiki

import (
	"fmt"
	"time"

	"karo/internal/core"
)

// Clock supplies revision timestamps.
type Clock interface {
	Now() time.Time
}

// NewRevisionMeta validates explicit revision provenance metadata.
func NewRevisionMeta(createdAt time.Time, actor string) (RevisionMeta, error) {
	meta, err := core.NewRevisionMeta(createdAt, actor)
	if err != nil {
		return RevisionMeta{}, err
	}
	return meta, nil
}

// NewRevisionMetaAt builds revision metadata using clock.Now() and actor.
func NewRevisionMetaAt(clock Clock, actor string) (RevisionMeta, error) {
	if clock == nil {
		return RevisionMeta{}, fmt.Errorf("%w: clock is required", ErrInvalid)
	}
	return NewRevisionMeta(clock.Now(), actor)
}
