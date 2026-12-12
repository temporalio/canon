package main

func Exported() {} // want `nothing outside the package uses Exported; unexport it`

type Thing struct{} // want `nothing outside the package uses Thing; unexport it`

func (Thing) Method() {}

var lower = 1

func main() {}
