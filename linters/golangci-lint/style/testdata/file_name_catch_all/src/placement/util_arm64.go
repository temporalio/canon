package placement

type util struct{} // want "type util gives util_arm64.go a catch-all name"

func (util) prepare() {}
