package sendercloses

func consume(jobs chan int) {
	for range jobs {
	}
	close(jobs) // want "jobs is received from here; only its sender should close it"
}

func produce(jobs chan int) {
	jobs <- 1
	close(jobs)
}

func drain(jobs <-chan int) { <-jobs }

func finish(done chan<- struct{}) { close(done) }

func signal(done chan struct{}) { close(done) }

func read(jobs chan int) {
	<-jobs
	_ = len(jobs)
}

func count(n int) {}

func both(first, second chan int) {
	<-first
	close(first) // want "first is received from here"
	close(second)
}
