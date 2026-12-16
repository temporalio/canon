package placement

func (Parcel[T, U]) PackSlow() {} // want "method Parcel.PackSlow belongs in parcel.go"
