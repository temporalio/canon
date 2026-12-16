package placement

type Util struct{} // want "type Util gives util.go a catch-all name. Rename the type"

func (Util) Prepare() {}
