package lifecyclector

import "context"

type comp struct {
	lifecycleCtx context.Context
}

type fakeContext struct{}

func NewComp(lifecycleCtx context.Context, name string) *comp { return nil }

func NewBad(name string) *comp { return nil } // want "NewBad must take lifecycleCtx context.Context as its first parameter"

func NewWrongName(ctx context.Context) *comp { return nil } // want "NewWrongName must take"

func NewWrongType(lifecycleCtx int) *comp { return nil } // want "NewWrongType must take"

func NewFake(lifecycleCtx fakeContext) *comp { return nil } // want "NewFake must take"

func NewCancel(lifecycleCtx context.CancelFunc) *comp { return nil } // want "NewCancel must take"

func NewError(lifecycleCtx error) *comp { return nil } // want "NewError must take"

func NewEmpty() *comp { return nil } // want "NewEmpty must take"

func NewUnnamed(context.Context) *comp { return nil } // want "NewUnnamed must take"

func NewPlain() int { return 0 }

func NewNothing() {}

func build() *comp { return nil }

func (c *comp) NewMethod() *comp { return nil }
