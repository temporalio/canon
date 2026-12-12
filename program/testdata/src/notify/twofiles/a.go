package main

import "net"

func main() { // want "handle termination with signal.NotifyContext in main or run"
	_, _ = net.Listen("tcp", ":0")
}
