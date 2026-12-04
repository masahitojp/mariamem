package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL25create_func_string_lengthP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v67 int64
	_ = v67
	var v72 int64
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	v4 = int32(0)
	v7 = m.G0
	if l2 != 0 {
		v10 = l1
	} else {
		v10 = l0 + int32(60)
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v11 == int32(0) {
		v81 = v4
		return v81
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v17 = F_alloc_root(m, v15, int32(152))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v17 == int32(0) {
				v81 = v4
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = F__ZN4ItemC2EP3THD(m, v17, v29)
				mBase = m.M
				v31 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v31
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v33
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 1))) = uint8(v31)
				v37 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 8))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))) = v11
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4))) = v30 + int32(88)
				v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))))
				v49 = v47 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))) = uint16(v49)
				v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16363304)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))) = uint16(v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 4))) = int32(18521900)
				v61, v61__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v30, int32(132), v61, v61__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 2))) = uint16(v33)
				v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16399896)
				v72 = v67 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v72)>>(uint(int64(32))%64))) != 0 {
					v77 = int32(-1)
				} else {
					v77 = base.I32_wrap_i64(v72)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v77
				v81 = v30
			}
			return v81
		}
	}
}
func F__ZL25create_json_schema_ex_minP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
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
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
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
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749332)
		} else {
		}
		return v7
	}
}
