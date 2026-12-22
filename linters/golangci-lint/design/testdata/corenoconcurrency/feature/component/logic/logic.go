package logic

func Run() {
	go func() {}() // want "starts a goroutine"
}
