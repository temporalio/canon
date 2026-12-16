package siblings

func Start() { first(); second() }

func Pause() {}

func first() {} // want "helper first belongs directly after Start"

func second() {} // want "helper second belongs directly after first"
