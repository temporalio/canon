package placement

import "testing"

func (testCarrier) Carry() {}

func TestShipment(t *testing.T) {
	mockShipment(1)
	mockShipment(2)
	_, _, _ = testWeight(5), testCapacity, testShipmentCount
	TestPreparation(t)
	sharedSetup()
	localAndRemoteSetup()
	usedByBoth()
	usedByTests()
	testReceiver{}.report()
	_ = testCarrier{}
}
