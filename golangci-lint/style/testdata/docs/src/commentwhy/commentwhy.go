package commentwhy

func pageSize(limit func() int, size int) int { return min(size, limit()) }

func numbers(limit func() int) {
	// page size > 1000 => max page size = 1000
	_ = pageSize(limit, 1001)
	_ = 0 // want +1 "comment restates the code"
	// page size 10
	_ = pageSize(limit, 10)
	// page size 1.5
	_ = pageSize(limit, 1)
}
