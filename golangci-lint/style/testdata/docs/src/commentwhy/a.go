package commentwhy

func computeTotal(count int) int { return count }

func retry() {}

func f(count int) int {
	_ = 0 // want +1 "comment restates the code; say why instead"
	// compute total count
	totalCount := computeTotal(count)
	_ = 0 // want +1 "comment restates the code"
	// user names
	userName := "x"
	// Set the user name.
	userName = "y"
	// retry because the server drops idle connections
	retry()
	x := 1 // total count
	totalCount = x

	// the count
	count++

	// count total

	totalCount = count
	_ = userName
	return totalCount
}

func handle(task string, respond func(reply string) string) string { return respond(task) }

func rejectUpdate(update string) string { return update }

func callbacks(task string) {
	// Reject update from workflow.
	_ = handle(task, func(workflow string) string {
		return rejectUpdate(workflow)
	})
	_ = 0 // want +1 "comment restates the code"
	// handle task
	_ = handle(task, func(reply string) string { return reply })
}
