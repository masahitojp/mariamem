package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__220__shared_ptr_emplaceI7SessionNS_9allocatorIS1_EEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8965652)
	return l0
}
func F__ZNSt3__220__throw_system_errorEiPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18128732)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = l0
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v12
	v14 = m.G0
	v16 = v14 - v6
	m.G0 = v16
	v19 = F___cxa_allocate_exception(m, v6)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v21
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v23
		v25 = F__ZNSt3__212system_errorC2ENS_10error_codeEPKc(m, v19, v16, l1)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			v27 = int32(m.ExcTag)
			v28 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v16
			F___cxa_free_exception(m, v19)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
			} else {
				{
					m.ExcTag = uint32(v27)
					m.ExcVals[0] = uint64(v28)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F___cxa_throw(m, v19, int32(8964484), int32(85))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
