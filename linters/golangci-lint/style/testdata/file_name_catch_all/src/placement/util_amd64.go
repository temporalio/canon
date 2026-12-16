package placement

type util struct{} // want "type util gives util_amd64.go a catch-all name"

func (util) prepare() {}
