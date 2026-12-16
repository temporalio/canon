package suite_test

func (suite) second() {} // want "helper second belongs directly after Check"

func (s suite) Check() { s.second() }
