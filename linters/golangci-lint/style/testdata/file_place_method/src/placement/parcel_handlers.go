//go:build go1.18

package placement

func (Parcel[T, U]) Handle() {} // want "method Parcel.Handle belongs in parcel.go"
