package fx

type Option interface{}

func Options(...Option) Option        { return nil }
func Module(string, ...Option) Option { return nil }
func Provide(...any) Option           { return nil }
func Invoke(...any) Option            { return nil }
func Supply(...any) Option            { return nil }
func Decorate(...any) Option          { return nil }
func Replace(...any) Option           { return nil }
func WithLogger(any) Option           { return nil }
func Populate(...any) Option          { return nil }
