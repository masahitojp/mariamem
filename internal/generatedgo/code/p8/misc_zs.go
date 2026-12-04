package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZSt15get_new_handlerv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	v3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, int32(18890344), int32(0), 4)))))
	return v3
}
