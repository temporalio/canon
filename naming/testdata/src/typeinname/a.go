package typeinname

type user struct {
	nameStr string // want "nameStr names its type; name what it holds instead"
}

func f(
	usersMap map[string]int, // want "usersMap names its type"
	idsSlice []int, // want "idsSlice names its type"
	strName string, // want "strName names its type"
	countInt int, // want "countInt names its type"
	okBool bool, // want "okBool names its type"
	userPtr *user, // want "userPtr names its type"
	doneChan chan int, // want "doneChan names its type"
	arrValues [2]int, // want "arrValues names its type"
	listItems []string, // want "listItems names its type"
	mapping map[string]int,
	strings []string,
	Int int,
	label string,
	data struct{},
	fn func(),
	ptrCount int,
	ratioFloat float64,
) {
	totalInt := 0 // want "totalInt names its type"
	_ = totalInt
}
