package placement

type Shade int

const (
	_ Shade = iota
	Light
	Dark
)

func NewShade() Shade { return Light }

func MustShade() (*Shade, error) { return nil, nil }

var defaultShade, darkestShade = Light, Dark

func (Shade) Display() {}

func adjust() {}

func (*Shade) adjust() {}

type crateAlias = Crate

type Crate struct{}

// This comment belongs with capacity.
var capacity int // want "declaration capacity interrupts the members of Crate; move it before type Crate or after its last member"

func (crateAlias) Pack() {}

func (Other) display() {} // want "declaration display interrupts the members of Crate; move it before type Crate or after its last member"

func (*crateAlias) Unpack() {}

type Other struct{}

type Cursor struct{}

func ResetCursor() {} // want "declaration ResetCursor interrupts the members of Cursor; move it before type Cursor or after its last member"

func MustCursor() *Cursor { return nil }

type Speed int

func Calibrate() {} // want "declaration Calibrate interrupts the members of Speed; move it before type Speed or after its last member"

const FullSpeed Speed = 1
