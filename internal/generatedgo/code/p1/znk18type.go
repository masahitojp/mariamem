package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK18Type_handler_float14Item_get_cacheEP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(120))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(18769836)
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16303096)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 8))) = v20
			v26 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))) = uint8(v26)
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 1))) = uint8(v28)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))) = uint8(v28)
			v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v32&int32(65530) | v28
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16303156, 0, 4)))
			m.T0[v39].(func(*base.Module, int32))(m, v17)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v42 = int32(m.ExcTag)
				v43 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v4
				v46 = F__ZN16Item_basic_valueD2Ev(m, v17)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
				} else {
					{
						m.ExcTag = uint32(v42)
						m.ExcVals[0] = uint64(v43)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16311556)
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZNK18Type_handler_float35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 884, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v12 != 0 {
			v20 = int32(0)
			return v20
		} else {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			v18 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l2, base.F64_promote_f32(base.F32_demote_f64(v7)), v15, int32(18522012), int32(0))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = l2
				return v20
			}
		}
	}
}
func F__ZNK18Type_handler_int2415type_limits_intEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	v4 = base.AtomicLoad32_8u(m, int32(27751648), int32(0))
	if v4&int32(1) != 0 {
		return int32(27751616)
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27751648))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(27751616)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751640, 0, 8))) = int64(34359738375)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751632, 0, 8))) = int64(16777215)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751624, 0, 8))) = int64(8388607)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751616, 0, 8))) = int64(-8388608)
				F___cxa_guard_release(m, int32(27751648))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return int32(27751616)
				}
			}
		}
	}
}
