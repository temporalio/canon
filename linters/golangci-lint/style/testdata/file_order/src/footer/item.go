package footer

func Exported() {} // want "exported function Exported belongs after the type blocks"

type Item int

//go:generate echo ${GOLINE}
