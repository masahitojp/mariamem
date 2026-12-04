package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__220__throw_length_errorB8ne200100EPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v4 = m.G0
	v6 = F___cxa_allocate_exception(m, int32(8))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		v12 = int32(0)
		v13 = int32(m.ExcTag)
		v14 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		F___cxa_free_exception(m, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
		} else {
			{
				m.ExcTag = uint32(v13)
				m.ExcVals[0] = uint64(v14)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v8 = F__ZNSt11logic_errorC2EPKc(m, v6, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			v12 = v6
			v13 = int32(m.ExcTag)
			v14 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v4
			F___cxa_free_exception(m, v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
			} else {
				{
					m.ExcTag = uint32(v13)
					m.ExcVals[0] = uint64(v14)
					m.ExcPending = 1
				}
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8963576)
			F___cxa_throw(m, v8, int32(8963588), int32(67))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
