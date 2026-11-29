package runtime

import (
	"github.com/gowok/fp/some"
)

type Hooks struct {
	init       some.Some[func()]
	onStarting some.Some[func()]
	onStarted  some.Some[func()]
	onStopped  some.Some[func()]
}

func (h *Hooks) SetInit(hook func()) {
	h.init = some.Of(hook)
}

func (h *Hooks) SetOnStarting(hook func()) {
	h.onStarting = some.Of(hook)
}

func (h *Hooks) SetOnStarted(hook func()) {
	h.onStarted = some.Of(hook)
}

func (h *Hooks) SetOnStopped(hook func()) {
	h.onStopped = some.Of(hook)
}

func (h *Hooks) Init() func() {
	return h.init.UnwrapOr(func() {})
}

func (h *Hooks) OnStarting() func() {
	return h.onStarting.UnwrapOr(func() {})
}

func (h *Hooks) OnStarted() func() {
	return h.onStarted.UnwrapOr(func() {})
}

func (h *Hooks) OnStopped() func() {
	return h.onStopped.UnwrapOr(func() {})
}
