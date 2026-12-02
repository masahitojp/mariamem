package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Field_bit13set_key_imageEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = F__ZN9Field_bit5storeEPKcmPK15charset_info_st(m, l0, l1, l2, l2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZN9Field_bit17move_field_offsetEl(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4 + l1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1 + v7
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v10 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = l1 + v10
	} else {
	}
	return
}
func F__ZN9Field_bit5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v4 = int32(0)
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v28 = base.I32_wrap_i64(l1)
	v37 = int32(8)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v28)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v28)>>(uint(v6)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v28)>>(uint(v37)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v28)
	base.Simd_p_v128_store64_lane(m, v7, v37, v4, __sv1, __sv1__h)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v7+v37, v37, v4)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v52
	}
}
func F__ZN9Field_int8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 116, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v4 != int64(0))
	}
}
func F__ZN9Field_set5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int64
	_ = v67
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int64(-1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))))
	if base.Ui64(int64(63)) < base.Ui64(v15) {
		v21 = v12
	} else {
		v21 = v12<<(uint(v15)%64) ^ v12
	}
	if base.Ui64(l1) <= base.Ui64(v21) {
		v55 = l1
		v57 = int32(0)
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		switch v60 - int32(1) {
		case 0:
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v55)
		case 1:
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
		case 2:
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
			v67 = int64(base.Ui64(v55) >> (uint(int64(16)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v67)
		case 3:
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = uint32(v55)
		default:
		case 7:
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v55
		}
		m.G0 = v10 + int32(16)
		return v57
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v23 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			v29 = v24
		} else {
			v25 = m.G1
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
			v29 = v28
		}
		v30 = l1 & v21
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10364, 4)))
		if v31 < int32(2) {
			v55 = v30
			v57 = int32(1)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			switch v60 - int32(1) {
			case 0:
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v55)
			case 1:
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
			case 2:
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
				v67 = int64(base.Ui64(v55) >> (uint(int64(16)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v67)
			case 3:
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = uint32(v55)
			default:
			case 7:
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v55
			}
			m.G0 = v10 + int32(16)
			return v57
		} else {
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10072, 8))) = v35 + int64(1)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2516, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1060, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16248, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 688, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v42
			v48 = int32(1)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v29, v48, int32(1265), v41, v10)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				v55 = v30
				v57 = v48
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				switch v60 - int32(1) {
				case 0:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v55)
				case 1:
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
				case 2:
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))) = uint16(v55)
					v67 = int64(base.Ui64(v55) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v67)
				case 3:
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = uint32(v55)
				default:
				case 7:
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v55
				}
				m.G0 = v10 + int32(16)
				return v57
			}
		}
	}
}
