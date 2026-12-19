//go:build !midnight

package moonlight

import (
	"os"

	"github.com/arnodel/golua/lib"
	"github.com/arnodel/golua/lib/debuglib"
	rt "github.com/arnodel/golua/runtime"
)

type Runtime struct {
	rt *rt.Runtime
	// curCont is the GoCont of the Go function currently executing. Each
	// GoFunction invocation gets its own shallow copy of Runtime with the
	// right curCont, so concurrent Lua execution (pipeline goroutines, timers,
	// background jobs) never shares or clobbers it.
	curCont *rt.GoCont
}

func NewRuntime() *Runtime {
	r := rt.New(os.Stdout)
	r.PushContext(rt.RuntimeContextDef{
		MessageHandler: debuglib.Traceback,
	})
	lib.LoadAll(r)
	installBytecodeCacheHooks(r)

	return specificRuntimeToGeneric(r)
}

func specificRuntimeToGeneric(rtm *rt.Runtime) *Runtime {
	rr := Runtime{
		rt: rtm,
	}

	return &rr
}

func (mlr *Runtime) UnderlyingRuntime() *rt.Runtime {
	return mlr.rt
}

func (mlr *Runtime) PushNext1(v Value) {
	mlr.curCont.Next().Push(mlr.rt, v)
}

func (mlr *Runtime) PushNext(args ...Value) {
	mlr.curCont.PushingNext(mlr.rt, args...)
}

func (mlr *Runtime) Call1(val Value, args ...Value) (Value, error) {
	return rt.Call1(rt.NewThread(mlr.rt), val, args...)
}

func (mlr *Runtime) Call(f Value, args ...Value) ([]Value, error) {
	t := rt.NewThread(mlr.rt)
	term := rt.NewTerminationWith(nil, 0, true)

	if err := rt.Call(t, f, args, term); err != nil {
		return nil, err
	}

	return term.Etc(), nil
}

func (mlr *Runtime) Registry(key Value) Value {
	return mlr.rt.Registry(key)
}

func (mlr *Runtime) SetRegistry(key, value Value) {
	mlr.rt.SetRegistry(key, value)
}
