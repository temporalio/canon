package timeinterfaces

import "time"

type MutableState interface {
	Now() time.Time
	ToPhysicalTimeWithCurrentTimeSkippingOffset(logicalTime time.Time) time.Time
}

type ShardContext interface {
	Now() time.Time
}

func mix(ms MutableState, shard ShardContext) bool {
	return ms.Now().Before(shard.Now()) // want `combines a logical timestamp with a physical one`
}

// generic uses a type parameter that a logical type constrains.
func generic[M MutableState](ms M, shard ShardContext) bool {
	return ms.Now().Before(shard.Now()) // want `combines a logical timestamp with a physical one`
}

// converted converts with Temporal's own conversion.
func converted(ms MutableState, shard ShardContext, deadline time.Time) bool {
	return ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(deadline).Before(shard.Now())
}
