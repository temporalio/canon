package references

func Divider() {}

func cycleB() { cycleA() }

func cycleA() { cycleB() }
