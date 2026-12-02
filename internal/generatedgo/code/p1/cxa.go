package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxa_call_terminate(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = F___cxa_begin_catch(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		F__ZSt9terminatev(m)
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F___cxa_current_primary_exception(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v5 = m.G1
	v7 = v5 + int32(348)
	v11 = int32(0)
	if v7 == v11 {
		v36 = v11
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		if v14 == int32(0) {
			v36 = v11
		} else {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8)))
			if v17&int64(-256) != int64(4849336966747728640) {
				v36 = v11
			} else {
				if v17&int64(255) == int64(1) {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
					v29 = v26 - int32(80)
				} else {
					v29 = v14
				}
				v32 = base.AtomicRmwAdd32(m, v29, int32(44), int32(1))
				v36 = v29 + int32(80)
			}
		}
	}
	return v36
}
