package distinctdep

// Shown is an exported interface whose implementations are not flagged.
type Shown interface {
	Show(a, b int) // want "adjacent parameters of Show have the same type int"
}

// hidden is unexported, so packages importing this one cannot name it.
type hidden interface {
	Hide(a, b int)
}
