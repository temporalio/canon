package order

func Walk() { descend(false) }

func Ascend() {}

func descend(again bool) { // want "helper descend is used only by Walk; place it directly after Walk"
	if again {
		descend(false)
	}
}

func left() {
	right()
	release()
}

func Center() {}

func right() { left() }

func release() {} // want "helper release is used only by left; place it directly after left"

func Enter() { forward() }

func forward() { backward() }

func Sideways() {}

func backward() { forward() }

func cycleFirst() { cycleSecond() }

func cycleSecond() { cycleThird() }

func Break() {}

func cycleThird() { cycleFirst() }
