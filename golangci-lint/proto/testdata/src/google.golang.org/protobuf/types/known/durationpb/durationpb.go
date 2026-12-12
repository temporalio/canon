package durationpb

import "time"

type Duration struct{ Seconds int64 }

func (*Duration) ProtoReflect() any { return nil }

func (d *Duration) AsDuration() time.Duration { return time.Duration(d.Seconds) * time.Second }
