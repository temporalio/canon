package main

import "testing"

func Helper() {} // want `nothing outside the package uses Helper; unexport it`

func TestX(t *testing.T) {}

type Fixture struct{}

func helper() {}
