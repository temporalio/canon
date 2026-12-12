package unusedinterface

type unused interface{ M() } // want "interface unused is never used"

type used interface{ M() }

func f(u used) {}

type Exported interface{ M() }

type renamed used
