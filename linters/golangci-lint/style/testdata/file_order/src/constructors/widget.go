package constructors

type WIDGET int

func NewWiDgEtService() Service { return nil } // want "constructor NewWiDgEtService belongs after type Service"

type WidgetService int
type WIDGETSERVICE int
type Service interface{ Run() }

func NewWidget() any { return Widget(0) } // want "constructor NewWidget belongs after type Widget"

type Widget int

func NewWiDgEt() any { return nil }
