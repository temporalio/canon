package order

func Publish() {
	render()
	_ = notify
	render()
}

func render() { layout() }

func layout() { _ = func() { layout() } }

// This comment belongs with notify.
func notify() {}

func Survey() { record() }

func Summarize() {}

func ExportResults() {}

func record() {} // want "helper record is used only by Survey; place it directly after Survey"

func First() { shared() }

func Second() { shared() }

func NoHelpers() {}

func shared() {}

func unused() { unused() }

func Handle() {
	// The local function has the same name as the package helper.
	record := func() {}
	record()
}
