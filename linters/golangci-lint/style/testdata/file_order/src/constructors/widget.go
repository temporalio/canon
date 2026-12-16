package constructors

type WIDGET int

func NewWidget() any { return Widget(0) } // want "constructor NewWidget belongs after type Widget"

type Widget int

func NewWiDgEt() any { return nil }
