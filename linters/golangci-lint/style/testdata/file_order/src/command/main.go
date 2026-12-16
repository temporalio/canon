package main

func Exported() {}

func main() {} // want "entry point main belongs after the type blocks and before the other functions"

func init() {} // want "entry point init belongs after the type blocks and before the other functions"
