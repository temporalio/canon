package whitebox

func chainMiddle() int { return Exported() }

func chainEnd() int { return chainMiddle() }
