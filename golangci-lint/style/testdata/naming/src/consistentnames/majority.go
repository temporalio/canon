package consistentnames

// The package's most common name for a concept is the reference, even when
// a rarer spelling comes first: only the minority is flagged.
type Request struct{}

func key(req *Request) {} // want `parameter of type consistentnames.Request is named req here but request in admit, as 2 of the package's 4 such parameters are; use one name for one concept`

func admit(request *Request) {}

func reject(request *Request) {}

func retry(r *Request) {} // want "named r here but request in admit"

// A role-qualified spelling of the majority name is the same concept, and is
// not measured against a minority spelling it differs from.
type ActivityInfo struct{}

func start(ai *ActivityInfo) {} // want "named ai here but activityInfo in finish, as 2 of"

func finish(activityInfo *ActivityInfo) {}

func cancel(activityInfo *ActivityInfo) {}

func timeout(pendingActivityInfo *ActivityInfo) {}

// Names in function literals, interface methods and function types count
// towards the majority.
type Task struct{}

type Spooler interface {
	Spool(taskInfo *Task)
	Drop(*Task)
	Pair(left, right *Task)
}

type spoolFunc func(taskInfo *Task)

type hooks struct {
	onSpool func(taskInfo *Task)
	a, b    func(t *Task)
}

func spool(t *Task) { // want "named t here but taskInfo in Spool, as 4 of the package's 5 such parameters are"
	_ = func(taskInfo *Task) {}
}

// The reference names a function declaration that uses the name, if one
// does.
type Shard struct{}

type ShardOwner interface {
	Own(shardInfo *Shard)
}

func acquire(shard *Shard) {} // want "named shard here but shardInfo in release, as 3 of"

func release(shardInfo *Shard) {}

func renew(shardInfo *Shard) {}

// A spelling only function literals use is not a reference, however
// common: functional options name their short-lived parameter briefly.
type Settings struct{ dir string }

type Option func(*Settings)

func WithDir(dir string) Option { return func(s *Settings) { s.dir = dir } }

func WithNoDir() Option { return func(s *Settings) { s.dir = "" } }

func analyze(chosen Settings) {}
