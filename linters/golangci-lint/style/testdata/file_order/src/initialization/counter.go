package initialization

type Counter int

var member = Counter(next())

var sequence = next() // want "var block belongs at the top"

func next() int { return 0 }
