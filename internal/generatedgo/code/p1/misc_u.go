package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___uflow(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-1)
	v9 = F___toread(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v22 = v8
			m.G0 = v6 + int32(16)
			return v22
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(15), int32(1))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v17 != int32(1) {
					v22 = v8
				} else {
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
					v22 = v21
				}
				m.G0 = v6 + int32(16)
				return v22
			}
		}
	}
}
func F_ullstr(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	v8 = m.G0
	v10 = v8 - int32(80)
	if int64(0) <= l0 {
	} else {
	}
	if l0 != int64(0) {
		v29 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
		v32 = v10 - int32(-64)
		if base.Ui64(int64(2147483648)) <= base.Ui64(l0) {
			v35 = l0
			v38 = v32
			for {
				v43 = v38 - int32(1)
				v45 = base.I64_div_u_s(v35, int64(10))
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
				if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
					v35 = v45
					v38 = v43
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(v35) < base.Ui64(int64(10)) {
				v87 = v43
			} else {
				v56 = v45
				v59 = v43
				v66 = base.I32_wrap_i64(v56)
				v67 = v59
				for {
					v72 = v67 - int32(1)
					v74 = base.I32_div_u_s(v66, int32(10))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
					if base.Ui32(int32(9)) < base.Ui32(v66) {
						v66 = v74
						v67 = v72
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
			}
		} else {
			v56 = l0
			v59 = v32
			v66 = base.I32_wrap_i64(v56)
			v67 = v59
			for {
				v72 = v67 - int32(1)
				v74 = base.I32_div_u_s(v66, int32(10))
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
				if base.Ui32(int32(9)) < base.Ui32(v66) {
					v66 = v74
					v67 = v72
					continue
				} else {
					break
				}
				break
			}
			v87 = v72
		}
		v95 = l1 - int32(1)
		v96 = v87
		for {
			v100 = int32(1)
			v101 = v95 + v100
			v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
			if v102 != 0 {
				v95 = v101
				v96 = v96 + v100
				continue
			} else {
				break
			}
			break
		}
	} else {
		v23 = int32(48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v23)
	}
	return l1
}
func F_update_backward_delete_link_2(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	if l1 != int64(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
		v17 = F__ma_get_block_info(m, l0, v8+int32(8), v16, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17&int32(4) == int32(0) {
				F__ma_set_fatal_error(m, l0, int32(127))
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					v77 = int32(1)
					m.G0 = v8 + int32(80)
					return v77
				}
			} else {
				v32 = int32(1)
				v44 = base.I32_wrap_i64(l2)
				v47 = int32(4)
				v53 = int32(8)
				v59 = int32(0)
				__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(56)) % 64))))
				__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v32, base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(48))%64))))
				__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(40))%64))))
				__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64))))
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v47, int32(base.Ui32(v44)>>(uint(int32(24))%32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v44)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v44)>>(uint(v53)%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v44)
				base.Simd_p_v128_store64_lane(m, v8, v59, v59, __sv1, __sv1__h)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1320, 4)))
				v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8, v53, l1+int64(12), v47)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					if v69 != 0 {
						v77 = v32
					} else {
						v77 = int32(0)
					}
					m.G0 = v8 + int32(80)
					return v77
				}
			}
		}
	} else {
		v77 = int32(0)
		m.G0 = v8 + int32(80)
		return v77
	}
}
