package placement

type Parcel[T, U any] struct{}

func (Parcel[T, U]) Pack() {}

type Label struct{}

type parcelLabel = Label
