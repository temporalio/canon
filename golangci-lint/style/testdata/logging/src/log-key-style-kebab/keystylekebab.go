package keystylekebab

import "go.uber.org/zap"

// Temporal's keys, such as wf-id and logging-call-at, are kebab-case.
func a() {
	_ = zap.String("wf-namespace", "x")
	_ = zap.String("logging-call-at", "x")
	_ = zap.String("id", "x")
	_ = zap.String("wf_id", "x")  // want `log key "wf_id" is snake case but this package uses kebab case`
	_ = zap.String("wfId", "x")   // want `log key "wfId" is camel case but this package uses kebab case`
	_ = zap.String("wf--id", "x") // want `log key "wf--id" is not snake_case, camelCase or kebab-case`
}
