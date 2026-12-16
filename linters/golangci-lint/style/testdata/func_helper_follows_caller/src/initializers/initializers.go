package initializers

import "unsafe"

const size = unsafe.Sizeof(constValue())

type Buffer [unsafe.Sizeof(typeValue())]byte

type Report struct{}

var (
	started  = start()
	ready    = prepare()
	write    = Report{}.write
	external = remoteValue()
)

func Run() { prepare() }

func Reset() {}

func constValue() int { return 1 }

func typeValue() int { return 1 }

func start() bool { return true }

func prepare() bool { return true }

func (Report) write() {}
