package quoteverb

import (
	"fmt"
	"log"
	"strings"
)

func f(s, format string) {
	fmt.Printf("'%s'\n", s)                  // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("\"%v\"", s)             // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("'%v' and \"%s\"", s, s) // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("%q", s)
	fmt.Println("'%s'")
	fmt.Printf(format, "'%s'")
	_ = fmt.Sprintf("%s", s)
	func() func(string, ...any) (int, error) { return fmt.Printf }()("'%s'")
	(fmt.Printf)("'%s'") // want `use %q instead of quoting %s or %v by hand`
	logf := func(format string) {}
	logf("'%s'") // want `use %q instead of quoting %s or %v by hand`
	log := func(format string) {}
	log("'%s'")
}

// Queries quote their string literals in the query language's syntax.
func queries(w *strings.Builder, id, start, end string) {
	_ = fmt.Sprintf("WHERE namespace_id = '%s'", id)
	_ = fmt.Sprintf("StartTime <= '%s'", start)
	_ = fmt.Sprintf("StartTime > '%s'", start)
	_ = fmt.Sprintf("%s between '%s' and '%s'", "StartTime", start, end)
	_ = fmt.Sprintf("ActivityId STARTS_WITH '%s'", id)
	_ = fmt.Sprintf("Name LIKE \"%s\"", id)
	_ = fmt.Sprintf("SELECT name FROM pragma_table_info('%s')", id)
	fmt.Fprintf(w, "WorkflowId = '%s'", id)
	_ = fmt.Appendf(nil, "WorkflowId = '%s'", id)
	_ = fmt.Sprintf("version '%s' is unlike '%s'", start, end) // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Errorf("WorkflowId = '%s' not found", id)          // want `use %q instead of quoting %s or %v by hand`
	fmt.Printf("WHERE '%s'", id)                               // want `use %q instead of quoting %s or %v by hand`
}

// JSON quotes its strings in its own syntax.
func json(w *strings.Builder, id, key string) {
	_ = fmt.Sprintf(`5 WorkflowExecutionFailed {"NewExecutionRunId":"%s"}`, id)
	_ = fmt.Sprintf(`{"RunId": "%s", "WorkflowId" : "%v"}`, id, id)
	_ = fmt.Sprintf(`{"%s": 1, "%v":2}`, key, key)
	fmt.Fprintf(w, `{"AttachedRequestId": "%s"}`, id)
	_ = fmt.Sprintf(`{"RunId":"%s"} for "%s"`, id, key) // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Errorf(`bad {"RunId":"%s"}`, id)            // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf(`["%s"]`, id)                       // want `use %q instead of quoting %s or %v by hand`
}

func convertToTime(string) {}

// Tokens are single-quoted literals of another language, not text for people.
func tokens(w *strings.Builder, id, start string) {
	convertToTime(fmt.Sprintf("'%s'", start))
	_ = fmt.Sprintf("('%s', '%-10v')", id, start)
	_ = fmt.Sprintf("ScheduleId IN ('%s', '%s')", id, start)
	_ = fmt.Sprintf("ScheduleId NOT IN ('%s')", id)
	_ = fmt.Sprintf(`%s in ("%s", "foo")`, id, start)
	_ = fmt.Sprintf("'%s' 100%%", id)
	_ = fmt.Sprintf("'%s': %v", id, start)         // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("'%s' or '%s'", id, start)     // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("'%s': \"%s\"", id, start)     // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("'%s' \"%v\"", id, start)      // want `use %q instead of quoting %s or %v by hand`
	_ = fmt.Sprintf("found in '%s' (cluster)", id) // want `use %q instead of quoting %s or %v by hand`
	fmt.Printf("'%s'", id)                         // want `use %q instead of quoting %s or %v by hand`
}

func joinedQuery(column string, values []string) {
	_ = fmt.Sprintf(`%s : ("%s")`, column, strings.Join(values, `" OR "`))
	_ = fmt.Sprintf(`%s : ("%s"), saw "%s"`, column, strings.Join(values, `" OR "`), column) // want "use %q"
	_ = fmt.Sprintf(`%[2]s : ("%s")`, column, column, strings.Join(values, `" OR "`))
	log.Printf("template is %s", "expected '%s'")
}
