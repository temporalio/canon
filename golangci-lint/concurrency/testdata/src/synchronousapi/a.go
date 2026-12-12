package synchronousapi

type Server struct{}

type server struct{}

func Start() { // exported
	go func() {}() // want "exported Start starts a goroutine; leave concurrency to the caller"
}

func (Server) Run() {
	go func() {}() // want "exported Run starts a goroutine"
}

func (server) Run() {
	go func() {}()
}

func start() {
	go func() {}()
}

func Sync() {}
