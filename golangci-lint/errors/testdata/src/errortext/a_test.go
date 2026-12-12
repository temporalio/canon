package errortext

func check(err error) bool { return err.Error() == "x" }
