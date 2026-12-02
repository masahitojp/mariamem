package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Field_datetimef16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v3)
	v5 = int32(4609)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(8589934592)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v11)
	return
}
func F__ZNK15Field_datetimef25pack_length_from_metadataEj(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = int32(1)
	return int32(base.Ui32(l1+v3)>>(uint(v3)%32)) + int32(5)
}
func F__ZNK15Field_datetimef8get_TIMEEP13st_mysql_timePKh11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
	v18 = int32(8)
	v24 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v29 = base.I64_extend_i32_u(int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v18)%32))^base.I32_rotr(v12, v18)) | v24<<(uint(int64(32))%64) - int64(549755813888)
	if base.Ui32(v6) <= base.Ui32(int32(6)) {
		if int32(1)<<(uint(v6)%32)&int32(6) != 0 {
			v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
			v78 = v45 * int32(10000)
			v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
		} else {
			v37 = int32(1) << (uint(v6) % 32)
			if v37&int32(24) != 0 {
				v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 2))))
				v49 = int32(8)
				v78 = base.I32_extend16_s(v48<<(uint(v49)%32)|int32(base.Ui32(v48)>>(uint(v49)%32))) * int32(100)
				v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
			} else {
				if v37&int32(96) != 0 {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
					v59 = v57 << (uint(int32(8)) % 32)
					v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
					v64 = v60 & int32(255) << (uint(int32(16)) % 32)
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
					if v60 < int32(0) {
						v78 = v65 | v59 | v64 | int32(-16777216)
					} else {
						v78 = v65 | v64 | v59
					}
					v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
				} else {
					v87 = v29 << (uint(int64(24)) % 64)
				}
			}
		}
	} else {
		v87 = v29 << (uint(int64(24)) % 64)
	}
	v90 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v90
	v92 = int64(63)
	v93 = int64(base.Ui64(v87) >> (uint(v92) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v93)
	v96 = v87 >> (uint(v92) % 64)
	v98 = v87 ^ v96 - v96
	v100 = base.I64_div_u_s(v98, int64(914793674309632))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v100)
	v102 = base.I32_wrap_i64(v98)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v102 & int32(16777215)
	v110 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(46))%64))), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(int64(base.Ui64(v98) >> (uint(int64(41)) % 64))))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v90, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(36))%64))))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(30))%64))))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v102)>>(uint(int32(24))%32)))
	base.Simd_p_fx279(m, l1, __sv1, __sv1__h, 0x1f0000001f, 0x3f0000003f)
	if v87 == int64(0) {
		return int32(base.Ui32(l3&int32(16777216)) >> (uint(int32(24)) % 32))
	} else {
		v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v141 != 0 {
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v143 != 0 {
				v148 = int32(0)
			} else {
				v148 = int32(base.Ui32(l3&int32(8388608)) >> (uint(int32(23)) % 32))
			}
		} else {
			v148 = int32(base.Ui32(l3&int32(8388608)) >> (uint(int32(23)) % 32))
		}
		return v148
	}
}
func F__ZNK15Field_datetimef8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458000, 0, 4)))
	if v21 != 0 {
		v22 = int32(8825483)
	} else {
		v22 = int32(8951523)
	}
	if v21 != 0 {
		v25 = int32(8929314)
	} else {
		v25 = int32(8951523)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457996, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767836, 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18767832, 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 104, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	if v37 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-8))), 0, 4))) = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-12))), 0, 4))) = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-16))), 0, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v31
		v54 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v34, v29, v28, int32(8505560), v14+int32(-32))
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return
		} else {
			v69 = v54
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v69
			m.G0 = v16 - int32(-64)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-44))), 0, 4))) = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-48))), 0, 4))) = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v31
		v67 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v34, v29, v28, int32(8505547), v16)
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return
		} else {
			v69 = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v69
			m.G0 = v16 - int32(-64)
			return
		}
	}
}
func F__ZNK15Field_varstring11pack_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	return v2 + v3
}
func F__ZNK15Field_varstring12type_handlerEv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8 = int32(18768208)
		} else {
			v8 = int32(18767888)
		}
		return v8
	}
}
