package domainish

import "sync"

var _ sync.Mutex

func Run(ch chan int) {
	go func() { ch <- 1 }()
}
