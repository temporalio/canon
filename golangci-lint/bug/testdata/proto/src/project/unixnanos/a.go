package unixnanos

import (
	"time"

	v1 "project/api/types/v1"
)

type local struct{ SavedTime int64 }

func f(s *v1.Status, t time.Time, l local, m map[int]int, err error) {
	_ = time.Unix(0, s.SavedTime)
	_ = time.Unix(0, s.GetSavedTime())
	_ = time.Unix(s.SavedTime, 0)   // want "proto time fields hold nanoseconds since the epoch"
	_ = time.Unix(1, s.SavedTime)   // want "proto time fields hold nanoseconds since the epoch"
	_ = time.UnixMilli(s.SavedTime) // want "proto time fields hold nanoseconds since the epoch"
	_ = time.UnixMicro(1)
	_ = time.Unix(1, 2)
	_ = time.Unix(int64(len(m)), int64(s.UpdatedAt))
	_ = time.Unix(l.SavedTime, 0)
	_ = time.Unix(s.Count, 0)
	_ = time.Unix(s.Other(), 0)
	_ = s.GetName()
	s.SavedTime = t.UnixNano()
	s.SavedTime = t.Unix()           // want "proto time fields hold nanoseconds; use t.UnixNano"
	s.JobStarted = t.UnixMicro() // want "use t.UnixNano"
	s.SavedTime = 5
	s.SavedTime = int64(t.Second())
	x := s.SavedTime
	_ = x
	a, ok := m[1]
	_, _ = a, ok
	_ = &v1.Status{SavedTime: t.UnixMilli()} // want "use t.UnixNano"
	_ = &v1.Status{SavedTime: t.UnixNano(), Name: "x", UpdatedAt: 1}
	_ = v1.Pair{1, 2}
	_ = []int{1}
	_ = err.Error()
	fn := func() int64 { return 0 }
	_ = time.Unix(fn(), 0)
}
