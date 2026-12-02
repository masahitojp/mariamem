package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK32Type_handler_general_purpose_int18max_display_lengthEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 764, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 4)))
		return v9
	}
}
func F__ZNK32Type_handler_interval_DDhhmmssff20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int64
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67, v67__h uint64
	_, _ = v67, v67__h
	v6 = m.G0
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	if base.Ui64(int64(7)) <= base.Ui64(v7) {
		F__ZL21wrong_precision_errorjP4Itemj(m, int32(1426), l2, int32(6))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v20 = F_alloc_root(m, v18, int32(184))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v20 == int32(0) {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				v33 = F__ZN4ItemC2EP3THD(m, v20, l1)
				mBase = m.M
				v34 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 1))) = uint8(v34)
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4))) = v33 + int32(88)
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
				v52 = v50 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v52)
				v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 148, 4))) = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 136, 4))) = int32(18519836)
				if v32 != 0 {
					v61 = int32(18)
				} else {
					v61 = int32(17)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4))) = v32 + v61
				v64 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4))) = v64
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 70, 2))) = uint16(v54)
				v67, v67__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v33, int32(152), v67, v67__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 2))) = uint16(v64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 172, 1))) = uint8(v64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 176, 4))) = v32
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16956400)
				return v33
			}
		}
	}
}
