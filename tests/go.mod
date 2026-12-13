module github.com/temporalio/canon/tests

go 1.27.4

require (
	fillmore-labs.com/errortype v0.0.7
	github.com/goccy/go-yaml v1.18.0
	github.com/temporalio/canon v0.0.0
	go.temporal.io/sdk/contrib/tools/workflowcheck v0.6.1-0.20261207193001-420b55e54cd6
	go.temporal.io/testx v0.0.0-20261206073458-c973d3f23eac
	go.uber.org/nilaway v0.0.0-20260717164209-b48ebb193579
	golang.org/x/tools v0.50.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/klauspost/compress v1.18.7 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	golang.org/x/exp v0.0.0-20251009144603-d2f985daa21b // indirect
	golang.org/x/exp/typeparams v0.0.0-20260611194520-c48552f49976 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/temporalio/canon => ../
