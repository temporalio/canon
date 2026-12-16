package negative

var flags int

const limit = 20 // want "const block belongs at the top of the file"

var defaults = readDefaults() // want "var block belongs in the single var declaration"

func readDefaults() int { return 4 } // want "shared helper readDefaults belongs at the end of the file"

type note int // want "type declaration note belongs after the Invoice type block"

type ( // want "split this type declaration"
	Invoice struct{}
	Address struct{}
)

var initial Invoice

func (Invoice) Save() {}

func openInvoice() Invoice { return Invoice{} }

func NewInvoice() Invoice { return openInvoice() } // want "constructor NewInvoice belongs after type Invoice"

func (i Invoice) Renew() { i.reprice() }

func (i Invoice) reprice() { i.calculate() }

func (Invoice) calculate() {}

var _ saver = Invoice{} // want "var block belongs in the single member var declaration for type Invoice"

type saver interface{ Save() }

type state int

const shipped state = 1

const refunded state = 2 // want "const block belongs in the single member const declaration for type state"

func Start() { write(); audit() }

func tail() {}

func write() { tail() } // want "helper write belongs directly after Start"

func audit() {}
