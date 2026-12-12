package errors

func Wrap(err error, message string) error { return err }

func WithStack(err error) error { return err }
