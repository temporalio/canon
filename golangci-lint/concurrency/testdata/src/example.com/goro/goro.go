package goro

type Pool struct{}

func NewPool(max int, name string, metrics any) *Pool { return &Pool{} }

func (p *Pool) Submit(work func()) {}
