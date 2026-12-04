package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18QUICK_RANGE_SELECT11get_explainEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(44))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = v16
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(0)
			v20 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(4294967295)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v6 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj(m, v6+int32(4), l1, v39+v40*int32(120), v44)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				return v6
			}
		} else {
			return v6
		}
	}
}
func F__ZN18QUICK_RANGE_SELECT12make_reverseEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	v5 = m.G0
	v7 = F__Znwm(m, int32(240))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		v11 = int32(0)
		v12 = int32(m.ExcTag)
		v13 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		if v11 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v19 == int32(0) {
			} else {
				v23 = F_malloc_usable_size(m, v11)
				mBase = m.M
				v26 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v23))
			}
		}
		F_dlfree(m, v11)
		mBase = m.M
		{
			m.ExcTag = uint32(v12)
			m.ExcVals[0] = uint64(v13)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v9 = F__ZN17QUICK_SELECT_DESCC2EP18QUICK_RANGE_SELECTj(m, v7, l0, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			v11 = v7
			v12 = int32(m.ExcTag)
			v13 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			if v11 == int32(0) {
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v19 == int32(0) {
				} else {
					v23 = F_malloc_usable_size(m, v11)
					mBase = m.M
					v26 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v23))
				}
			}
			F_dlfree(m, v11)
			mBase = m.M
			{
				m.ExcTag = uint32(v12)
				m.ExcVals[0] = uint64(v13)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			return v9
		}
	}
}
