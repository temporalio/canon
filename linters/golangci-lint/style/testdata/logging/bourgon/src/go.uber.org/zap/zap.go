package zap

type Logger struct{}

type SugaredLogger struct{}

func NewProduction() (*Logger, error) { return nil, nil }

func NewDevelopment() (*Logger, error) { return nil, nil }

func NewExample() *Logger { return nil }

func L() *Logger { return nil }

func S() *SugaredLogger { return nil }

func ReplaceGlobals(*Logger) func() { return nil }

func (*Logger) Info(string, ...any) {}

func (*Logger) Sync() error { return nil }

func (*SugaredLogger) Infow(string, ...any) {}

func (*Logger) Debug(string, ...any) {}

func (*Logger) Warn(string, ...any) {}
