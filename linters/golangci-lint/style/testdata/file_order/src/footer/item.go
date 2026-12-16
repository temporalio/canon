package footer

var first = 1

var second = 2 // want "var block belongs in the single var declaration"

func Exported() {} // want "exported function Exported belongs after the type blocks"

type Item int

//go:generate echo ${GOLINE}
