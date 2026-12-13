package noinit

type command struct {
	name string
	run  func() string
}

var (
	commands []command
	aliases  []command
	registry handlers
)

// Declaring commands with this value is an initialization cycle: help reads
// commands.
func init() {
	commands = []command{{name: "help", run: help}, {name: "version", run: version}}
}

func help() string {
	out := ""
	for _, c := range commands {
		out += c.name + "\n"
	}
	return out
}

func version() string { return "1.0" }

// No cycle: version does not read aliases.
func init() { // want `init only assigns package-level variables; initialize them in their declarations`
	aliases = []command{{name: "v", run: version}}
}

type handlers map[string]func() int

func (h handlers) count() int { return len(registry) }

// The cycle runs through a method value.
func init() {
	registry = handlers{"count": handlers(nil).count}
}
