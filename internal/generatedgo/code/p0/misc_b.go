package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___block_all_sigs(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	v1 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4))) = int32(1)
	v5 = base.AtomicFence(m)
	F___wasi_callback_signal(m, int32(8688298))
	mBase = m.M
	return
}
