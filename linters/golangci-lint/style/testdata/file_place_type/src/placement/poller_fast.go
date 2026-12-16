//go:build !ignore || fast

package placement

type Poller struct{}

func (Poller) Poll() {}
