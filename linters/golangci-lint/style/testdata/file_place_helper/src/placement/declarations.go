package placement

func tally(n int) int { // want "function tally.*shipment.go"
	if n == 0 {
		return 0
	}
	return 1 + tally(n-1)
}

type weight int // want "type weight.*shipment.go"

const capacity = 10 // want "constant capacity.*shipment.go"

var shipmentCount int // want "variable shipmentCount.*shipment.go"

type direction int // want "type direction.*shipment.go"

const (
	north direction = iota
	south
)

type season int

const (
	summer season = iota
	winter
)

func Exported() {}

func unused() {}

func init() {}

func usedLocally() {}

func useLocally() { usedLocally() }

func usedHereAndAway() {}

var _ = usedHereAndAway

func usedByMany() {}

func usedByTests() {}

func usedByBoth() {}

type sizeAlias = int

type carrier struct{}

func (carrier) Carry() {}

type shippingContract interface {
	Carry()
}

type delegatedCarrier struct{ carrier } // want "type delegatedCarrier.*shipment.go"

type testReceiver struct{}

type trackedCarrier struct{}

func buildSpecific() {}

func generatedUser() {}

func generatedAndHandwritten() {}

var fallbackDirection direction
