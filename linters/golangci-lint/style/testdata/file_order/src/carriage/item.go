package carriage

func Exported() {} // want "exported function Exported belongs after the type blocks"

type Item int // last comment
