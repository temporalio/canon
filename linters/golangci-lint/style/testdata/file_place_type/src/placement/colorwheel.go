package placement

type ColorWheel struct{} // want "type ColorWheel belongs in color_wheel.go"

type wheelAlias = ColorWheel

func (wheelAlias) Spin() {}
