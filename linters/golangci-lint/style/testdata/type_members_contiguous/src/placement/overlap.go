package placement

type Parcel struct{}

func (Parcel) Wrap() {}

type Ticket struct{} // want "declaration Ticket interrupts the members of Parcel; move it before type Parcel or after its last member"

func (*Ticket) Print() {} // want "declaration Print interrupts the members of Parcel; move it before type Parcel or after its last member"

func (Parcel) Ship() {} // want "declaration Ship interrupts the members of Ticket; move it before type Ticket or after its last member"

func (*Ticket) Scan() {}
