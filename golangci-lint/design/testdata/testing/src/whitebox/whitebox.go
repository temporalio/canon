package whitebox

type Counter struct{ count int }

func (c *Counter) Add() { c.count++ }

func helper() int { return 1 }

func Exported() int { return helper() }
