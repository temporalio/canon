package smallinterfacesconfig

type two interface { // want "interface two has 2 members"
	A()
	B()
}

type one interface{ A() }
