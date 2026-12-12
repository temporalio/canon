package style

// complexityID is the rule ID.
const complexityID = "nesting-weighted-length"

const idiomsSource = "moshez/stolid's weighted line length"

// defaultBudget is the default weighted length a function may have,
// calibrated for Go. moshez/stolid, the Python linter this check is ported
// from, uses a budget of 30 for Python. Gofmt'd Go spends about half again
// as many lines as Python on the same logic, mostly on error checks, so 50
// corresponds to its 30.
const defaultBudget = 50

// complexitySettings configures nesting-weighted-length.
type complexitySettings struct {
	// Budget is the largest weighted length a function may have.
	Budget float64 `json:"budget"`
}

// complexityDoc documents nesting-weighted-length.
const complexityDoc = "every function fits a weighted-line budget in which nested lines cost more\n\n" +
	"Follows the weighted line length of moshez/stolid. Each line from a function's first statement to the end of its last " +
	"costs 1.3^(indent + max(0, brackets - 1)), where indent counts levels of indentation past the " +
	"first statement (a tab or four spaces per level) and brackets is the deepest stack of (, [ and { " +
	"opened on that line itself. Blank lines and lines holding only closing brackets cost nothing, and " +
	"comment-only lines cost 1. Function literals are measured on their own and also count toward the " +
	"function that contains them. A function is flagged when the sum exceeds the budget, by default 50: " +
	"see the package's calibration notes for why 50 in Go matches the original's 30 for Python."
