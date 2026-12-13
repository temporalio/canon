package signature

func one(a, b int) {}

func split(
	a int,
	b string,
) {
}

func grouped(
	a, b int,
) {
}

// sameType keeps names that share a type on a line of their own: from, to
// is one parameter's line.
func sameType(
	ctx int,
	from, to string,
	limit int,
) {
}

func sharedTypes( // want `put all parameters on one line or one parameter per line`
	env int,
	tq, source string, target string,
) {
}

func shared(a int, // want `put all parameters on one line or one parameter per line`
	b int, c int) {
}

func oneLineInParens(
	a int, b int,
) {
}

func multiLineType(a func( // want `put all parameters on one line or one parameter per line`
	x int,
), b int) {
}

func singleMultiLineType(a func(
	x int,
)) {
}

func funcTypeOwnLine(
	a func(
		x int,
	),
	b int,
) {
}

func none() {}

var literal = func(a int, b int, // want `put all parameters on one line or one parameter per line`
	c int) {
}

var firstOnOpeningLine = func(a int, // want `put all parameters on one line or one parameter per line`
	b int) {
}

func groupedOnOpeningLine(from, to []byte, // want `put all parameters on one line or one parameter per line`
	low, high *int) {
}

func groupSplit( // want `put all parameters on one line or one parameter per line`
	ms int,
	activityID, activityType,
	taskQueue string,
) {
}

var unnamed = func(
	int,
	string,
) {
}

var unnamedShared = func( // want `put all parameters on one line or one parameter per line`
	int, string,
	bool,
) {
}

var blankMock = func(
	_ int, _ string, _ bool,
	_ []byte, _ error,
) {
}

var mostlyBlank = func( // want `put all parameters on one line or one parameter per line`
	_ int, _ string, b bool,
	_ []byte, _ error,
) {
}

func blankDecl(
	_, _ int, _ string,
	_ bool,
) {
}
