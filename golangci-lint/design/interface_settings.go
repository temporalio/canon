package design

const bourgonSource = "Peter Bourgon"

const idSmallInterfaces = "small-consumer-interfaces"

const defaultMaxMethods = 5

// interfaceSettings configures the small-interface rule.
type interfaceSettings struct {
	// MaxMethods is the most methods an interface may have.
	MaxMethods int `json:"maxMethods"`
}
