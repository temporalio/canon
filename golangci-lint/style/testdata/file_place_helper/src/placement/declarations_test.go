package placement

import "testing"

func mockShipment(n int) { // want "function mockShipment.*shipment_test.go"
	if n > 0 {
		mockShipment(n - 1)
	}
}

type testWeight int // want "type testWeight.*shipment_test.go"

const testCapacity = 10 // want "constant testCapacity.*shipment_test.go"

var testShipmentCount int // want "variable testShipmentCount.*shipment_test.go"

func sharedSetup() {}

func unusedSetup() {}

func localSetup() {}

var _ = localSetup

func localAndRemoteSetup() {}

var _ = localAndRemoteSetup

func TestPreparation(t *testing.T) {}

type testCarrier struct{}

func (testReceiver) report() {}

func init() {}
