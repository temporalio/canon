package helpertag

type reporter struct{}

func Latest() {
	checkTests()
	_ = testValue
	var _ testType
	var r reporter
	r.testReport()
}
