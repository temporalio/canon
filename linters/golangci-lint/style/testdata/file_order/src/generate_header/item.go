//go:generate echo $GOLINE

package generate_header

func Exported() {} // want "exported function Exported belongs after the type blocks"

type Item int
