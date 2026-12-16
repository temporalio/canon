package references

var size = localSize()

func Size() int { return localSize() + externalSize() }

func ExportedSize() {}

func localSize() int { return 1 }

func externalSize() int { return 2 }
