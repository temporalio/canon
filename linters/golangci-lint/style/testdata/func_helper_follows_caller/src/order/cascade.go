package order

func Batch() {
	collect()
	send()
}

func collect() { normalize() }

func Review() {}

func normalize() {} // want "helper normalize is used only by collect; place it directly after collect"

func send() {}

func Save() { stage() }

func Cancel() {}

func stage() { flush() } // want "helper stage is used only by Save; place it directly after Save"

func Pause() {}

func flush() {}

func Open() {
	unlock()
	inspect()
}

func inspect() {} // want "helper inspect is used only by Open; place it directly after unlock"

func unlock() {} // want "helper unlock is used only by Open; place it directly after Open"

func Search() {
	find()
	report()
}

func find() { scan() }

func scan() {}

func Stop() {}

func report() {} // want "helper report is used only by Search; place it directly after scan"
