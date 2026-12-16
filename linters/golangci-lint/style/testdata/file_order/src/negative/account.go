package negative

func Export() {} // want "exported function Export belongs after the type blocks"

type Account int

func (Account) Open() {}

const active Account = 1 // want "member const block belongs after type Account"

var enabled = true // want "var block belongs at the top of the file"
