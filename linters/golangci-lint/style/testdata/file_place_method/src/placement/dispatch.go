package placement

func (*Parcel[T, U]) Ship() {} // want "method Parcel.Ship belongs in parcel.go"

func (parcelLabel) Print() {} // want "method Label.Print belongs in parcel.go"

func (GeneratedLabel) Read() {}

func Dispatch() {}

func (Label) Affix() // want "method Label.Affix belongs in parcel.go"
