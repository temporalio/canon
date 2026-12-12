package fx

type Option interface{}

func Provide(constructors ...any) Option          { return nil }
func Annotate(target any, annotations ...any) any { return target }
