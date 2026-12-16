package hidden

func Exported() {}

const height = 1 // want "const block belongs at the top"
