package placement

type warmTone struct{}

type coolTone struct{} // want "tones.go declares several types with methods .warmTone, coolTone."

type neutralTone = coolTone

func (warmTone) Tint() {}

func (coolTone) Tint() {}
