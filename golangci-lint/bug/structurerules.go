package bug

// mustDoc explains what func-must-prefix flags.
const mustDoc = "Flags a function named Must or Must followed by an upper-case letter (or must...) whose body " +
	"does nothing that stops the program or the test on failure: it calls none of panic, log's Fatal " +
	"and Panic functions, os.Exit, t.Fatal, t.Fatalf, t.FailNow, t.Skip, testify's require or another " +
	"Must function. Test helpers that stop the test follow the convention too. It also flags a call to " +
	"such a function from inside a function declaration in a file that is not test code, unless the caller is init " +
	"or itself a Must function, or the call takes no input: its arguments, and a method's receiver, are built " +
	"from constants alone, as regexp.MustCompile(`^v\\d+$`) or sp.MustRegister(\"op\", NewProcessor(handler{})) " +
	"on sp := NewServiceProcessor(\"svc\") are. Built from constants alone are a constant, nil or a function; a " +
	"composite literal, or its address, whose elements are; a conversion, or a call of a constructor (a function " +
	"or method whose name starts with New or new, which builds its value from its arguments) whose arguments " +
	"and receiver are, while any other call, such as os.Getenv(\"N\"), may read input of its own; and a local variable that its function assigns at least once, only such values, and whose " +
	"address it never takes. Such a call fails, if ever, on every run, as a programmer error testing finds, " +
	"never on \"things like user input\", which the guide keeps Must functions away from; a parameter or a " +
	"package-level variable may hold input. Test code is a _test.go file or a file that imports testing, testify or " +
	"gomock, such as a package of tests' shared suite code. Calls in package-level variable initializers are allowed. Not Must " +
	"functions: a Must-named function with an empty body, which is a marker method sealing an " +
	"interface (mustImplementResult); a chaining builder method that returns its receiver's " +
	"type, such as a query builder's MustNot; and a predicate, whose only result is a bool, such as " +
	"mustBeFresh() bool, which says whether something must happen. The guide's Must functions return the value " +
	"they made, or nothing, so a bool alone is read as an answer, not a made value."
