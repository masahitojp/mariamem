package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Field_bit10update_minEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 116, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if l2 == int32(0) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, l1)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 <= v7 {
					v33 = int32(0)
					return v33
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v20 != 0 {
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
						v25 = v21 & (v22 ^ int32(-1))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
					} else {
					}
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
					v30 = m.T0[v29].(func(*base.Module, int32, int64, int32) int32)(m, l1, v7, int32(0))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v33 = int32(1)
						return v33
					}
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v20 != 0 {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
				v25 = v21 & (v22 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
			} else {
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32, int64, int32) int32)(m, l1, v7, int32(0))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v33 = int32(1)
				return v33
			}
		}
	}
}
func F__ZN9Field_bit11set_defaultEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v9 == int32(0) {
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 288, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
		v18 = v12 + (v15 - v16)
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		v21 = v9 + v20
		v23 = base.B2i32(base.Ui32(v21) < base.Ui32(int32(9)))
		if v23 == int32(0) {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
			v30 = v26<<(uint(int32(8))%32) | v19
		} else {
			v30 = v19
		}
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
		v32 = int32(-1)
		v35 = v32<<(uint(v9)%32) ^ v32
		v41 = int32(base.Ui32(v30)>>(uint(v20)%32)) & v35
		v43 = v31&(v35<<(uint(v20)%32)^v32) | v41<<(uint(v20)%32)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v43)
		if base.Ui32(v21) < base.Ui32(int32(9)) {
		} else {
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
			v47 = int32(8)
			v56 = v45&(int32(-1)<<(uint(v21-v47)%32)) | int32(base.Ui32(v41&int32(255))>>(uint(v47-v20)%32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))) = uint8(v56)
		}
	}
	v65 = F__ZN5Field11set_defaultEv(m, l0)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		return int32(0)
	} else {
		return v65
	}
}
func F__ZN9Field_bit13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v116 int64
	_ = v116
	var v127 int64
	_ = v127
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v150 int64
	_ = v150
	var v158 int64
	_ = v158
	var v164 int64
	_ = v164
	var v171 int32
	_ = v171
	var v175 int64
	_ = v175
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v211 int64
	_ = v211
	var v214 int64
	_ = v214
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v14 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v44 = v17
		v48 = int64(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
		v21 = int32(-1)
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		if base.Ui32(int32(9)) <= base.Ui32(v14+v25) {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
			v33 = v29<<(uint(int32(8))%32) | v20
		} else {
			v33 = v20
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v44 = v39
		v48 = base.I64_extend_i32_u((v21<<(uint(v14)%32)^v21)&int32(base.Ui32(v33)>>(uint(v25)%32))&int32(255)) << (uint(base.I64_extend_i32_u(v39<<(uint(int32(3))%32))) % 64)
	}
	switch v44 {
	case 0:
		v211 = v48
		v214 = v211
	case 1:
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v50 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
		v214 = v48 | v50
	case 2:
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v53 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
		v56 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
		v214 = v53<<(uint(int64(8))%64) | v56 | v48
	case 3:
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
		v63 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))))
		v65 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
		v214 = v60<<(uint(int64(8))%64) | v63 | v65<<(uint(int64(16))%64) | v48
	case 4:
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2, 1))))
		v74 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 3, 1))))
		v76 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 1))))
		v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
		v214 = v71<<(uint(int64(8))%64) | v74 | v76<<(uint(int64(16))%64) | v80<<(uint(int64(24))%64) | v48
	case 5:
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v86 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(1))), 0, 4)))
		v97 = int32(8)
		v214 = v86<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v91^base.I32_rotr(v91, int32(16)))&int32(-16711936))>>(uint(v97)%32))^base.I32_rotr(v91, v97)) | v48
	case 6:
		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v106 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))))
		v116 = int64(8)
		v127 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(4))), 0, 2))))
		v214 = v48 | (v106<<(uint(int64(40))%64)&int64(280375465082880) | v106<<(uint(int64(24))%64)&int64(1095216660480) | (v106<<(uint(v116)%64)&int64(4278190080) | int64(base.Ui64(v106)>>(uint(v116)%64))&int64(16711680) | (v127<<(uint(v116)%64)&int64(65280) | int64(base.Ui64(v127<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	case 7:
		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))))
		v150 = int64(16)
		v158 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 2))))
		v164 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 6, 1))))
		v214 = v48 | (v141<<(uint(int64(48))%64)&int64(71776119061217280) | (v141<<(uint(int64(32))%64)&int64(280375465082880) | v141<<(uint(v150)%64)&int64(1095216660480)) | (v141&int64(4278190080) | v158<<(uint(v150)%64)&int64(16711680) | (v164 | v158&int64(65280))))
	default:
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v44-int32(8))), 0, 8)))
		v176 = int64(56)
		v178 = int64(65280)
		v180 = int64(40)
		v183 = int64(16711680)
		v185 = int64(24)
		v187 = int64(4278190080)
		v189 = int64(8)
		v211 = v175<<(uint(v176)%64) | v175&v178<<(uint(v180)%64) | (v175&v183<<(uint(v185)%64) | v175&v187<<(uint(v189)%64)) | (int64(base.Ui64(v175)>>(uint(v189)%64))&v187 | int64(base.Ui64(v175)>>(uint(v185)%64))&v183 | (int64(base.Ui64(v175)>>(uint(v180)%64))&v178 | int64(base.Ui64(v175)>>(uint(v176)%64))))
		v214 = v211
	}
	v234 = base.I32_wrap_i64(v214)
	v243 = int32(8)
	v250 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v214) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v214)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v214)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v214)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v234)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v234)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v234)>>(uint(v243)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v234)
	base.Simd_p_v128_store64_lane(m, v7, v243, v250, __sv1, __sv1__h)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 36, 4)))
	m.T0[v258].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v7+v243, v243)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		return
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ZN9Field_bit17cmp_binary_offsetEj(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 276, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN9Field_bit17store_field_valueEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int64, int32) int32)(m, l0, v4, int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__ZN9Field_int11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v130 int64
	_ = v130
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v170 int64
	_ = v170
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v209 int32
	_ = v209
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v241 int64
	_ = v241
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int64
	_ = v288
	var v295 int32
	_ = v295
	var v299 int64
	_ = v299
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int64
	_ = v322
	var v325 int64
	_ = v325
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v341 int64
	_ = v341
	var v342 int32
	_ = v342
	var v347 int64
	_ = v347
	var v349 int64
	_ = v349
	var v350 int64
	_ = v350
	var v352 int64
	_ = v352
	var v358 int64
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v373 int64
	_ = v373
	var v380 int64
	_ = v380
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int64
	_ = v389
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v413 int64
	_ = v413
	var v420 int32
	_ = v420
	var v424 int64
	_ = v424
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v449 int64
	_ = v449
	var v452 int64
	_ = v452
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v467 int64
	_ = v467
	var v469 int32
	_ = v469
	var v474 int64
	_ = v474
	var v476 int64
	_ = v476
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v485 int64
	_ = v485
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v514 int64
	_ = v514
	var v522 int64
	_ = v522
	var v525 int64
	_ = v525
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 116, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v10 != 0 {
			v11 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v11)
			if v6 != int64(0) {
				v21 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v6) {
					v27 = v21
					v28 = v6
					for {
						v33 = base.I64_div_u_s(v28, int64(1000000000))
						v35 = v27 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v28) {
							v27 = v35
							v28 = v33
							continue
						} else {
							break
						}
						break
					}
					v41 = v35
					v42 = v33
				} else {
					v41 = v21
					v42 = v6
				}
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v46 < v41 {
					v49 = v46
					v50 = int32(2)
				} else {
					v49 = v41
					v50 = v11
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v53 = int32(9)
				v56 = v49*v53 - v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v56
				if v42 != int64(0) {
					v62 = v56
					v64 = v42
					for {
						v69 = v62 + int32(1)
						v73 = base.I64_div_u_s(v64, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v64) {
							v62 = v69
							v64 = v73
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
				} else {
				}
				if v49 == int32(0) {
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v88 = v85 + v49<<(uint(int32(2))%32)
					if v49&int32(1) == int32(0) {
						v103 = v88
						v104 = v6
						v105 = v49
					} else {
						v94 = v88 - int32(4)
						v96 = base.I64_div_u_s(v6, int64(1000000000))
						v99 = v96*int64(3294967296) + v6
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = uint32(v99)
						v103 = v94
						v104 = v96
						v105 = v49 - int32(1)
					}
					if v49 == int32(1) {
					} else {
						v112 = v103 - int32(8)
						v114 = v104
						v115 = v105
						for {
							v119 = base.I64_div_u_s(v114, int64(1000000000))
							v121 = base.I64_div_u_s(v114, int64(1000000000000000000))
							v122 = int64(3294967296)
							v124 = v119 + v121*v122
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = uint32(v124)
							v130 = v119*v122 + v114
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(4))), 0, 4))) = uint32(v130)
							v135 = v115 - int32(2)
							if v135 != 0 {
								v112 = v112 - int32(8)
								v114 = v121
								v115 = v135
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v160 = v50
			} else {
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v145 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v145
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v145)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v160 = v145
			}
			v538 = v160
		} else {
			v161 = int32(0)
			v170 = int64(base.Ui64(v6) >> (uint(int64(63)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v170)
			if v6 < int64(0) {
				if v6 == int64(-9223372036854775807-1) {
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v177 <= int32(2) {
						v181 = v177
						v182 = int32(2)
					} else {
						v181 = int32(3)
						v182 = v161
					}
					v183 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v183
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v181*int32(9) - int32(8)
					if v181 == v183 {
						v498 = v182
						v537 = v498
					} else {
						v193 = v181 << (uint(int32(2)) % 32)
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v181 == int32(1) {
							v511 = v194 + v193
							v514 = int64(-9223372036854775807 - 1)
							v522 = base.I64_div_u_s(v514, int64(1000000000))
							v525 = v522*int64(3294967296) + v514
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511-int32(4))), 0, 4))) = uint32(v525)
							v537 = v182
						} else {
							v209 = v194 + v193 - int32(8)
							v212 = int64(-9223372036854775807 - 1)
							v213 = v181 & int32(-2)
							for {
								v218 = base.I64_div_u_s(v212, int64(1000000000000000000))
								v219 = int64(3294967296)
								v222 = base.I64_div_u_s(v212, int64(1000000000))
								v223 = v218*v219 + v222
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = uint32(v223)
								v229 = v212 + v222*v219
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(4))), 0, 4))) = uint32(v229)
								v232 = v209 - int32(8)
								v234 = v213 - int32(2)
								if v234 != 0 {
									v209 = v232
									v212 = v218
									v213 = v234
									continue
								} else {
									break
								}
								break
							}
							if v181&int32(1) == int32(0) {
								v498 = v182
								v537 = v498
							} else {
								v511 = v232 + int32(8)
								v514 = v218
								v522 = base.I64_div_u_s(v514, int64(1000000000))
								v525 = v522*int64(3294967296) + v514
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511-int32(4))), 0, 4))) = uint32(v525)
								v537 = v182
							}
						}
					}
				} else {
					v239 = int32(1)
					v241 = int64(0) - v6
					if base.Ui64(int64(1000000000)) <= base.Ui64(v241) {
						v247 = v239
						v248 = v241
						for {
							v255 = base.I64_div_u_s(v248, int64(1000000000))
							v257 = v247 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v248) {
								v247 = v257
								v248 = v255
								continue
							} else {
								break
							}
							break
						}
						v263 = v257
						v264 = v255
					} else {
						v263 = v239
						v264 = v241
					}
					v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v270 < v263 {
						v273 = v270
						v274 = int32(2)
					} else {
						v273 = v263
						v274 = v161
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v277 = int32(9)
					v280 = v273*v277 - v277
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v280
					if v264 != int64(0) {
						v286 = v280
						v288 = v264
						for {
							v295 = v286 + int32(1)
							v299 = base.I64_div_u_s(v288, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v288) {
								v286 = v295
								v288 = v299
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v295
					} else {
					}
					if v273 == int32(0) {
						v498 = v274
					} else {
						v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v316 = v313 + v273<<(uint(int32(2))%32)
						if v273&int32(1) != 0 {
							v320 = v316 - int32(4)
							v322 = base.I64_div_u_s(v241, int64(1000000000))
							v325 = v322*int64(3294967296) - v6
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = uint32(v325)
							v329 = v320
							v330 = v322
							v331 = v273 - int32(1)
						} else {
							v329 = v316
							v330 = v241
							v331 = v273
						}
						if v273 == int32(1) {
							v498 = v274
						} else {
							v338 = v329 - int32(8)
							v341 = v330
							v342 = v331
							for {
								v347 = base.I64_div_u_s(v341, int64(1000000000))
								v349 = base.I64_div_u_s(v341, int64(1000000000000000000))
								v350 = int64(3294967296)
								v352 = v347 + v349*v350
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = uint32(v352)
								v358 = v347*v350 + v341
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(4))), 0, 4))) = uint32(v358)
								v363 = v342 - int32(2)
								if v363 != 0 {
									v338 = v338 - int32(8)
									v341 = v349
									v342 = v363
									continue
								} else {
									break
								}
								break
							}
							v498 = v274
						}
					}
					v537 = v498
				}
			} else {
				if v6 == int64(0) {
					v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v502 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4))) = v502
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v502)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v537 = v502
				} else {
					v366 = int32(1)
					if base.Ui64(int64(1000000000)) <= base.Ui64(v6) {
						v372 = v366
						v373 = v6
						for {
							v380 = base.I64_div_u_s(v373, int64(1000000000))
							v382 = v372 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v373) {
								v372 = v382
								v373 = v380
								continue
							} else {
								break
							}
							break
						}
						v388 = v382
						v389 = v380
					} else {
						v388 = v366
						v389 = v6
					}
					v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v395 < v388 {
						v398 = v395
						v399 = int32(2)
					} else {
						v398 = v388
						v399 = v161
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v402 = int32(9)
					v405 = v398*v402 - v402
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v405
					if v389 != int64(0) {
						v411 = v405
						v413 = v389
						for {
							v420 = v411 + int32(1)
							v424 = base.I64_div_u_s(v413, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v413) {
								v411 = v420
								v413 = v424
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v420
					} else {
					}
					if v398 == int32(0) {
						v498 = v399
					} else {
						v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v441 = v438 + v398<<(uint(int32(2))%32)
						if v398&int32(1) == int32(0) {
							v456 = v441
							v457 = v6
							v458 = v398
						} else {
							v447 = v441 - int32(4)
							v449 = base.I64_div_u_s(v6, int64(1000000000))
							v452 = v449*int64(3294967296) + v6
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = uint32(v452)
							v456 = v447
							v457 = v449
							v458 = v398 - int32(1)
						}
						if v398 == int32(1) {
							v498 = v399
						} else {
							v465 = v456 - int32(8)
							v467 = v457
							v469 = v458
							for {
								v474 = base.I64_div_u_s(v467, int64(1000000000))
								v476 = base.I64_div_u_s(v467, int64(1000000000000000000))
								v477 = int64(3294967296)
								v479 = v474 + v476*v477
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4))) = uint32(v479)
								v485 = v474*v477 + v467
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465+int32(4))), 0, 4))) = uint32(v485)
								v490 = v469 - int32(2)
								if v490 != 0 {
									v465 = v465 - int32(8)
									v467 = v476
									v469 = v490
									continue
								} else {
									break
								}
								break
							}
							v498 = v399
						}
					}
					v537 = v498
				}
			}
			v538 = v537
		}
		if v538&int32(30) != 0 {
			v543 = F__Z25decimal_operation_resultsiPKcS0_(m, v538, int32(8953159), int32(8763149))
			mBase = m.M
			v544 = m.ExcPending
			if v544 != 0 {
				return int32(0)
			} else {
				return l1
			}
		} else {
			return l1
		}
	}
}
func F__ZN9Field_int13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	v12 = F__ZN5Field24convert_decimal2longlongEPK10my_decimalbPi(m, l0, l1, v9, v7+int32(12))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int64, int32) int32)(m, l0, v12, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v20|v16 != int32(0))
		}
	}
}
func F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	v9 = m.G0
	v11 = v9 - int32(576)
	m.G0 = v11
	if l2 != 0 {
		v14 = v11 + int32(52)
		v16 = int32(512)
		base.MemoryFill(m, v14, int32(0), v16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(16060348)
		v24 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v14, v16, l4, l5, l3)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v28 == int32(0) {
				v31 = m.G1
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(372))), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v35 != 0 {
					v39 = v35
					v40 = v34
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 352, 4)))
					if v42 != 0 {
						v44 = v42
					} else {
						v44 = int32(8953159)
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4)))
					if v45 != 0 {
						v47 = v45
					} else {
						v47 = int32(8953159)
					}
					v49 = v44
					v50 = v40
					v51 = v47
				} else {
					v36 = int32(8953159)
					v49 = v36
					v50 = v34
					v51 = v36
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
				v39 = v28
				v40 = v38
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 352, 4)))
				if v42 != 0 {
					v44 = v42
				} else {
					v44 = int32(8953159)
				}
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4)))
				if v45 != 0 {
					v47 = v45
				} else {
					v47 = int32(8953159)
				}
				v49 = v44
				v50 = v40
				v51 = v47
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2516, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1464, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16248, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 688, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
			v69 = int32(1)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v50, v69, int32(1366), v54, v11)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v118 = v69
				m.G0 = v11 + int32(576)
				return v118
			}
		}
	} else {
		v74 = l4 + l5
		if l3 != int32(18521900) {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 84, 4)))
			v80 = m.T0[v79].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, l6, v74, int32(2))
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				return int32(0)
			} else {
				v83 = v80 + l6
				if base.Ui32(v74) <= base.Ui32(v83) {
					v118 = int32(0)
					m.G0 = v11 + int32(576)
					return v118
				} else {
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v86 != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
						v92 = v87
					} else {
						v88 = m.G1
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(372))), 0, 4)))
						v92 = v91
					}
					v93 = int32(2)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4)))
					if v94 < v93 {
						v118 = v93
						m.G0 = v11 + int32(576)
						return v118
					} else {
						v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10072, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10072, 8))) = v97 + int64(1)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2516, 4)))
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1060, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16248, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 688, 4)))
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v107
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v104
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v92, int32(1), int32(1265), v103, v11+int32(32))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return int32(0)
						} else {
							v118 = v93
							m.G0 = v11 + int32(576)
							return v118
						}
					}
				}
			}
		} else {
			v83 = l6
			if base.Ui32(v74) <= base.Ui32(v83) {
				v118 = int32(0)
				m.G0 = v11 + int32(576)
				return v118
			} else {
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v86 != 0 {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
					v92 = v87
				} else {
					v88 = m.G1
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(372))), 0, 4)))
					v92 = v91
				}
				v93 = int32(2)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4)))
				if v94 < v93 {
					v118 = v93
					m.G0 = v11 + int32(576)
					return v118
				} else {
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10072, 8))) = v97 + int64(1)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2516, 4)))
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1060, 4)))
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16248, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 688, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v107
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v104
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v92, int32(1), int32(1265), v103, v11+int32(32))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						v118 = v93
						m.G0 = v11 + int32(576)
						return v118
					}
				}
			}
		}
	}
}
func F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48 int64
	_ = v48
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96 int32
	_ = v96
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v301 int32
	_ = v301
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4)))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v301
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(18586424)
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v21
	v24 = v16 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v24
	v26 = int32(1)
	v29 = m.G0
	v31 = v29 - int32(4864)
	m.G0 = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4852, 4))) = v21
	v36 = v31 + int32(4816)
	v37, v37__h = 0x0, 0x0
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8))) = v38
	v40 = int32(220)
	v44 = int32(204)
	base.Simd_p_fx143(m, l1, v36)
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 8))) = v48
	base.Simd_p_v128_store(m, l1, v40, v37, v37__h)
	base.Simd_p_v128_store(m, l1, v44, v37, v37__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4))) = v26
	goto L5
L3:
	;
	goto L4
L4:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 124, 1))))
	if v276 != 0 {
		v301 = int32(0)
		goto L1
	} else {
		goto L55
	}
L5:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v60 = F__ZN3LEXC2Ev(m, v31+int32(8))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v64 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4804, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4792, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4800, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16770108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4796, 4))) = v60 + int32(4792)
	goto L8
L8:
	;
	F__ZN3LEX5startEP3THD(m, v60, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4057, 1))) = uint8(v84)
	v86 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4162, 1))) = uint8(v86)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4396, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4444, 4))) = v90
	v92 = int32(4492)
	v96 = int32(4476)
	v97, v97__h = base.Simd_p_fx144(m, v57, v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v60
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4824, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = v99
	base.Simd_p_v128_store(m, v60, v96, v97, v97__h)
	goto L13
L10:
	;
	v77 = int32(m.ExcTag)
	v78 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v31
	v81 = F__ZN3LEXD2Ev(m, v60)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	{
		m.ExcTag = uint32(v77)
		m.ExcVals[0] = uint64(v78)
		m.ExcPending = 1
	}
	goto L6
L13:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 132, 4)))
	v104 = int32(0)
	v110 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v103, l1, v18, v104, v104, int32(6), int32(3), v104, v104)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L15
	} else {
		goto L18
	}
L14:
	;
	v262 = F__ZN3LEXD2Ev(m, v60)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L6
	} else {
		goto L52
	}
L15:
	;
	v255 = int32(m.ExcTag)
	v256 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v31
	v259 = F__ZN3LEXD2Ev(m, v60)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L6
	} else {
		goto L51
	}
L16:
	;
	v231 = F__ZN18st_select_lex_unit7cleanupEv(m, v60+int32(120))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L15
	} else {
		goto L48
	}
L17:
	;
	v222 = int32(1)
	goto L16
L18:
	;
	if v110 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 4)))
	if v114|v115 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v121 = int32(1)
	goto L22
L21:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
	v121 = base.B2i32(v118 != int32(0))
	goto L22
L22:
	;
	v122 = F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m, l1, v110, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	if v122 != 0 {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 148, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 116, 4)))
	v134 = int32(1)
	v137 = v126
	goto L25
L25:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v141 == int32(0) {
		v222 = v134
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 28, 4)))
	v147 = F_strmake_root(m, v144, v145, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 24, 4))) = v147
	v151 = int32(1)
	if v147 == int32(0) {
		v222 = v151
		goto L16
	} else {
		goto L29
	}
L29:
	;
	goto L30
L30:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v156 = F_alloc_root(m, v154, int32(136))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v156 == int32(0) {
		v222 = v151
		goto L16
	} else {
		goto L35
	}
L32:
	;
	m.ExcPending = 0
	m.G0 = v31
	F__ZSt9terminatev(m)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L15
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v168 = F__ZN17Column_definitionC2EP3THDP5FieldS3_(m, v156, l1, v166, int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v170 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 116, 8))) = v170
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 8))) = v170
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 124, 1))) = uint8(v174)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 24, 4))) = v145
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v178 & int32(-2)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v183 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v168, l1, v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	if v183 != 0 {
		v222 = v151
		goto L16
	} else {
		goto L38
	}
L38:
	;
	goto L39
L39:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v187 = F_alloc_root(m, v185, int32(8))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v187 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	m.ExcPending = 0
	m.G0 = v31
	F__ZSt9terminatev(m)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L15
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v134 = int32(0)
	v137 = v137 + int32(4)
	goto L25
L45:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = int32(18586424)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v187
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v208 + int32(1)
	goto L44
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(0)
	v235 = F__Z19close_thread_tablesP3THD(m, l1)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L15
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v57
	F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l1, v31+int32(4816))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L15
	} else {
		goto L50
	}
L50:
	;
	goto L14
L51:
	;
	{
		m.ExcTag = uint32(v255)
		m.ExcVals[0] = uint64(v256)
		m.ExcPending = 1
	}
	goto L6
L52:
	;
	m.G0 = v31 + int32(4864)
	if v222&int32(1) != 0 {
		v301 = v26
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v271 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v16+int32(4))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v271
	v301 = base.B2i32(v271 == int32(0))
	goto L1
L55:
	;
	v277 = int32(1)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	if v278 == int32(0) {
		v301 = v277
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	if v281 != v283 {
		v301 = v277
		goto L1
	} else {
		goto L57
	}
L57:
	;
	v285 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v278)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L6
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v285
	v301 = base.B2i32(v285 == int32(0))
	goto L1
}
func F__ZN9Field_row21make_item_field_spvarEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(192))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v19 = int32(0)
		if v9 == v19 {
			v41 = v19
			return v41
		} else {
			v22 = F__ZN10Item_fieldC2EP3THDP5Field(m, v9, l1, l0)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 188, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4))) = int32(16896168)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16895280)
				v32 = F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m, l0, l1, l2)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 != 0 {
						v41 = v19
						return v41
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						if v34 != 0 {
							v37 = F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table(m, v22+int32(176), l1, v34)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								if v37 != 0 {
									v41 = v19
								} else {
									v41 = v22
								}
								return v41
							}
						} else {
							v41 = v22
							return v41
						}
					}
				}
			}
		}
	}
}
func F__ZN9Field_rowD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	v2 = int32(0)
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4)))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 1))))
	if v62 != int32(1) {
		goto L1
	} else {
		goto L22
	}
L6:
	;
	v16 = v2
	v18 = v2
	goto L9
L7:
	;
	v49 = v11
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 588, 4))) = int32(0)
	goto L5
L9:
	;
	goto L11
L10:
	;
	v49 = v45
	goto L8
L11:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v16)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 372, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v16)), 0, 4)))
	if v36 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	return int32(0)
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	m.T0[v38].(func(*base.Module, int32))(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v44 = v18 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 588, 4)))
	if base.Ui32(v44) < base.Ui32(v46) {
		v16 = v16 + int32(4)
		v18 = v44
		goto L9
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L10
L22:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 1))) = uint8(v65)
	goto L23
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	F_my_free(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L1
L25:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN9Field_str16eq_cmp_as_binaryEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	return int32(base.Ui32(v2) >> (uint(int32(7)) % 32))
}
func F__ZN9field_str3addEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v451 int32
	_ = v451
	var v462 int32
	_ = v462
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v584 int64
	_ = v584
	var v587 int64
	_ = v587
	var v593 int64
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v627 int32
	_ = v627
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v669 int64
	_ = v669
	var v677 int64
	_ = v677
	var v683 int64
	_ = v683
	var v696 int64
	_ = v696
	var v705 int64
	_ = v705
	var v717 int64
	_ = v717
	var v719 int32
	_ = v719
	var v752 int64
	_ = v752
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v806 int32
	_ = v806
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v863 int32
	_ = v863
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v883 int32
	_ = v883
	var v891 int32
	_ = v891
	var v898 int32
	_ = v898
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v925 int32
	_ = v925
	var v931 int32
	_ = v931
	var v948 int32
	_ = v948
	var v959 int32
	_ = v959
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1081 int64
	_ = v1081
	var v1084 int64
	_ = v1084
	var v1090 int64
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1124 int32
	_ = v1124
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1166 int64
	_ = v1166
	var v1174 int64
	_ = v1174
	var v1180 int64
	_ = v1180
	var v1193 int64
	_ = v1193
	var v1202 int64
	_ = v1202
	var v1214 int64
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1249 int64
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1270 int32
	_ = v1270
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1297 int32
	_ = v1297
	var v1303 int32
	_ = v1303
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1338 float64
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1359 int32
	_ = v1359
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1381 int32
	_ = v1381
	var v1403 int32
	_ = v1403
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1436 int32
	_ = v1436
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1457 int32
	_ = v1457
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1476 int32
	_ = v1476
	var v1488 int32
	_ = v1488
	var v1490 int32
	_ = v1490
	var v1496 int32
	_ = v1496
	var v1501 int32
	_ = v1501
	var v1514 int32
	_ = v1514
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1534 int32
	_ = v1534
	var v1542 int32
	_ = v1542
	var v1549 int32
	_ = v1549
	var v1556 int32
	_ = v1556
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1576 int32
	_ = v1576
	var v1582 int32
	_ = v1582
	var v1599 int32
	_ = v1599
	var v1610 int32
	_ = v1610
	var v1621 int32
	_ = v1621
	var v1625 int32
	_ = v1625
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1655 int32
	_ = v1655
	var v1659 int32
	_ = v1659
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1693 int32
	_ = v1693
	var v1697 int32
	_ = v1697
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1710 int32
	_ = v1710
	var v1715 int32
	_ = v1715
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1723 int32
	_ = v1723
	var v1725 int32
	_ = v1725
	var v1732 int64
	_ = v1732
	var v1735 int64
	_ = v1735
	var v1741 int64
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1744 int32
	_ = v1744
	var v1749 int32
	_ = v1749
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1775 int32
	_ = v1775
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1817 int64
	_ = v1817
	var v1825 int64
	_ = v1825
	var v1831 int64
	_ = v1831
	var v1844 int64
	_ = v1844
	var v1853 int64
	_ = v1853
	var v1865 int64
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1900 int64
	_ = v1900
	var v1907 int32
	_ = v1907
	var v1928 int32
	_ = v1928
	var v1930 int32
	_ = v1930
	var v1933, v1933__h uint64
	_, _ = v1933, v1933__h
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1947 int32
	_ = v1947
	var v1950 int32
	_ = v1950
	var v1953 int64
	_ = v1953
	var v1956 float64
	_ = v1956
	var v1957 float64
	_ = v1957
	var v1961 float64
	_ = v1961
	var v1963 int64
	_ = v1963
	var v1965 int64
	_ = v1965
	var v1966 int64
	_ = v1966
	var v1968 int64
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1975 int32
	_ = v1975
	var v1978 int32
	_ = v1978
	var v1981 int32
	_ = v1981
	var v1996 int32
	_ = v1996
	var v1999 int32
	_ = v1999
	var v2002 int32
	_ = v2002
	var v2011 int32
	_ = v2011
	var v2027 int32
	_ = v2027
	var v2032 int32
	_ = v2032
	var v2033 int32
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2048 int32
	_ = v2048
	var v2050 int32
	_ = v2050
	var v2053 int32
	_ = v2053
	var v2096 int64
	_ = v2096
	var v2097 int64
	_ = v2097
	var v2099 int64
	_ = v2099
	var v2101 float64
	_ = v2101
	var v2102 float64
	_ = v2102
	var v2104 float64
	_ = v2104
	var v2127 int32
	_ = v2127
	var v2149 int32
	_ = v2149
	var v2171 int32
	_ = v2171
	var v2173 int32
	_ = v2173
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2211 int64
	_ = v2211
	var v2215 int32
	_ = v2215
	var v2218 int32
	_ = v2218
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2225 int32
	_ = v2225
	var v2226 int32
	_ = v2226
	var v2229 int32
	_ = v2229
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2236 int32
	_ = v2236
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2241 int32
	_ = v2241
	var v2243 int32
	_ = v2243
	var v2244 int32
	_ = v2244
	var v2265 int32
	_ = v2265
	var v2269 int32
	_ = v2269
	var v2273 int32
	_ = v2273
	var v2275 int32
	_ = v2275
	var v2276 int32
	_ = v2276
	var v2278 int32
	_ = v2278
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2283 int32
	_ = v2283
	var v2285 int32
	_ = v2285
	var v2289 int32
	_ = v2289
	var v2290 int32
	_ = v2290
	var v2291 int32
	_ = v2291
	var v2294 int32
	_ = v2294
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2300 int32
	_ = v2300
	var v2304, v2304__h uint64
	_, _ = v2304, v2304__h
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2310 int32
	_ = v2310
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2335 int32
	_ = v2335
	var v2336 int64
	_ = v2336
	var v2339 int32
	_ = v2339
	var v2342 int32
	_ = v2342
	var v2344 int32
	_ = v2344
	var v2346 int32
	_ = v2346
	var v2352 int32
	_ = v2352
	var v2357 int32
	_ = v2357
	var v2360 int32
	_ = v2360
	var v2361 int32
	_ = v2361
	var v2363 int32
	_ = v2363
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2369 int32
	_ = v2369
	var v2391 int32
	_ = v2391
	var v2394 int32
	_ = v2394
	var v2396 int32
	_ = v2396
	var v2398 int32
	_ = v2398
	var v2404 int32
	_ = v2404
	v2 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(800)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v23 + int32(32)
	goto L3
L1:
	;
	v2391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))))
	if v2391 == int32(1) {
		goto L475
	} else {
		goto L476
	}
L2:
	;
	v2357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
	if v2357 == int32(1) {
		goto L469
	} else {
		goto L470
	}
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, v23+int32(8))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	v2335 = int32(m.ExcTag)
	v2336 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v2339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))))
	if v2339 == int32(1) {
		goto L459
	} else {
		goto L460
	}
L6:
	;
	if v41 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v45 + int32(1)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v50 = v41 + int32(4)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v51 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))))
	if v67 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v54 + int32(1)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v51-int32(1))), 0, 1))))
	if v62 != int32(32) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v65 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 1))) = uint8(v65)
	goto L10
L15:
	;
	v2265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v2265 == int32(0) {
		goto L2
	} else {
		goto L444
	}
L16:
	;
	if v51 == int32(0) {
		goto L15
	} else {
		goto L429
	}
L17:
	;
	v2171 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v2171)
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v2173
	v2177 = F__ZN13Binary_string4copyERKS_(m, l0+int32(388), v50)
	mBase = m.M
	v2178 = m.ExcPending
	if v2178 != 0 {
		goto L5
	} else {
		goto L427
	}
L18:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v70 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8))) = int64(0)
	v75, v75__h = 0x0, 0x0
	v76 = int32(448)
	base.Simd_p_v128_store(m, l0, v76, v75, v75__h)
	v79 = l0 + v76
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v81 = m.G0
	v83 = v81 - int32(16)
	m.G0 = v83
	if v51 == int32(0) {
		v1907 = v2
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L16
L22:
	;
	m.G0 = v83 + int32(16)
	if v1907 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L23:
	;
	v87 = v51 + v80
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 4)))
	v96 = v51
	v99 = v80
	goto L25
L24:
	;
	if v113 == int32(45) {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(1)+v113)), 0, 1))))
	if v115&int32(8) == int32(0) {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v1907 = int32(0)
	goto L22
L27:
	;
	v120 = int32(1)
	v123 = v96 - v120
	if v123 != 0 {
		v96 = v123
		v99 = v99 + v120
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	if v140 == v87 {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v127 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v127)
	v129 = int32(0)
	if v96 == v127 {
		v1907 = v129
		goto L22
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v137)
	v140 = v99
	goto L29
L33:
	;
	v133 = v99 + int32(1)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v134 != int32(48) {
		v140 = v133
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v1907 = v129
	goto L22
L35:
	;
	if (v237|int32(32))&int32(255) != int32(101) {
		goto L258
	} else {
		goto L259
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v87
	v757 = v83 + int32(12)
	v759 = v83 + int32(8)
	v772 = m.G0
	v774 = v772 - int32(16)
	if v757 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L37:
	;
	v245 = int32(0)
	v247 = v237 & int32(255)
	if v247 == int32(46) {
		goto L52
	} else {
		goto L53
	}
L38:
	;
	if v206&int32(255) != 0 {
		goto L36
	} else {
		goto L51
	}
L39:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
	v206 = v142
	goto L38
L40:
	;
	goto L41
L41:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v148 = v140
	v159 = v144
	goto L42
L42:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4)))
	v167 = v165 + int32(1)
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v168)), 0, 1))))
	if v170&int32(4) == int32(0) {
		v228 = v148
		v237 = v168
		goto L37
	} else {
		goto L44
	}
L43:
	;
	v206 = v197
	goto L38
L44:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
	if v168 != int32(48) {
		v195 = v159
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v196 = int32(1)
	v197 = v175 + v196
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))) = uint8(v197)
	v200 = v148 + v196
	if v200 != v87 {
		v148 = v200
		v159 = v195
		goto L42
	} else {
		goto L50
	}
L46:
	;
	if v175&int32(255) != 0 {
		v195 = v159
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v181 = v148 + int32(1)
	if v181 == v87 {
		v195 = v159
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v183)), 0, 1))))
	if v185&int32(4) == int32(0) {
		v195 = v159
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v190 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 1))) = uint8(v190)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v195 = v193
	goto L45
L50:
	;
	goto L43
L51:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v228 = v87
	v237 = v224
	goto L37
L52:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 1))))
	if v254 != 0 {
		v1907 = v245
		goto L22
	} else {
		goto L56
	}
L53:
	;
	if v247 == int32(101) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if v247 != int32(69) {
		v1907 = v245
		goto L22
	} else {
		goto L55
	}
L55:
	;
	goto L52
L56:
	;
	v256 = v228 + int32(1)
	if v256 != v87 {
		goto L35
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v228
	v260 = v83 + int32(12)
	v262 = v83 + int32(8)
	v275 = m.G0
	v277 = v275 - int32(16)
	if v260 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v752
	v1907 = int32(1)
	goto L22
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v140
	v752 = int64(0)
	goto L58
L60:
	;
	if v379&int32(255) == int32(45) {
		goto L79
	} else {
		goto L80
	}
L61:
	;
	v372 = v277 + int32(12)
	v374 = v294
	v376 = v296
	v379 = v299
	v386 = v294 + int32(65535)
	goto L60
L62:
	;
	v281 = v277 + int32(12)
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v282 == int32(0) {
		v719 = v281
		goto L59
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if base.Ui32(v319) <= base.Ui32(v140) {
		v353 = v140
		goto L70
	} else {
		goto L71
	}
L65:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v294 = v140
	v296 = v140 + int32(65535)
	v299 = v282
	goto L66
L66:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(1)+v299&int32(255))), 0, 1))))
	if v309&int32(8) == int32(0) {
		goto L61
	} else {
		goto L68
	}
L67:
	;
	v719 = v281
	goto L59
L68:
	;
	v314 = int32(1)
	v317 = v294 + v314
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	if v318 != 0 {
		v294 = v317
		v296 = v296 + v314
		v299 = v318
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	if v353 == v319 {
		v719 = v260
		goto L59
	} else {
		goto L76
	}
L71:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v328 = v140
	goto L72
L72:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(1)+v340)), 0, 1))))
	if v342&int32(8) == int32(0) {
		v353 = v328
		goto L70
	} else {
		goto L74
	}
L73:
	;
	v353 = v319
	goto L70
L74:
	;
	v348 = v328 + int32(1)
	if v348 != v319 {
		v328 = v348
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
	v372 = v260
	v374 = v353
	v376 = v319
	v379 = v366
	v386 = v319
	goto L60
L77:
	;
	if v420&int32(255) == int32(48) {
		goto L92
	} else {
		goto L93
	}
L78:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	v419 = v413
	v420 = v418
	v421 = v415
	v422 = v417
	v423 = v416
	goto L77
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = int32(-1)
	v394 = v374 + int32(1)
	if v394 == v386 {
		v719 = v372
		goto L59
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = int32(0)
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	if v401 != int32(43) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v413 = v394
	v415 = int32(368547758)
	v416 = int32(8)
	v417 = int32(92233720)
	goto L78
L83:
	;
	v419 = v374
	v420 = v401
	v421 = int32(737095516)
	v422 = int32(184467440)
	v423 = int32(15)
	goto L77
L84:
	;
	goto L85
L85:
	;
	v408 = v374 + int32(1)
	if v408 == v386 {
		v719 = v372
		goto L59
	} else {
		goto L86
	}
L86:
	;
	v413 = v408
	v415 = int32(737095516)
	v416 = int32(15)
	v417 = int32(184467440)
	goto L78
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = int32(34)
	if v379&int32(255) == int32(45) {
		goto L153
	} else {
		goto L154
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v603
	v696 = base.I64_extend_i32_u(v567)*int64(10) + base.I64_extend_i32_u(v524)*int64(10000000000) + base.I64_extend_i32_u(v596)&int64(255)
	if v379&int32(255) == int32(45) {
		goto L149
	} else {
		goto L150
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v570
	v677 = base.I64_extend_i32_u(v567) + base.I64_extend_i32_u(v524)*int64(1000000000)
	if v379&int32(255) == int32(45) {
		goto L146
	} else {
		goto L147
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v650
	if v379&int32(255) == int32(45) {
		goto L143
	} else {
		goto L144
	}
L91:
	;
	if base.Ui32(v386) < base.Ui32(v473) {
		goto L103
	} else {
		goto L104
	}
L92:
	;
	v428 = int32(0)
	if v419+int32(1) == v386 {
		v649 = v428
		v650 = v376
		goto L90
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v462 = v420 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v462&int32(255)) {
		v719 = v372
		goto L59
	} else {
		goto L102
	}
L95:
	;
	v434 = v419 + int32(10)
	goto L96
L96:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434-int32(9))), 0, 1))))
	if v451 == int32(48) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v473 = v434
	v477 = v428
	v488 = v434 - int32(9)
	goto L91
L98:
	;
	if v434-int32(8) != v386 {
		v434 = v434 + int32(1)
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	v649 = v428
	v650 = v376
	goto L90
L102:
	;
	v473 = v419 + int32(9)
	v477 = v462 & int32(255)
	v488 = v419 + int32(1)
	goto L91
L103:
	;
	v490 = v386
	goto L105
L104:
	;
	v490 = v473
	goto L105
L105:
	;
	if v488 != v490 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v496 = v477
	v497 = v488
	goto L109
L107:
	;
	v524 = v477
	v525 = v488
	goto L108
L108:
	;
	if v525 == v386 {
		v649 = v524
		v650 = v525
		goto L90
	} else {
		goto L113
	}
L109:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))))
	v511 = (v507 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v511) {
		v649 = v496
		v650 = v497
		goto L90
	} else {
		goto L111
	}
L110:
	;
	v524 = v516
	v525 = v518
	goto L108
L111:
	;
	v516 = v496*int32(10) + v511
	v518 = v497 + int32(1)
	if v518 != v490 {
		v496 = v516
		v497 = v518
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	v537 = v525 + int32(9)
	if base.Ui32(v386) < base.Ui32(v537) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v539 = v386
	goto L116
L115:
	;
	v539 = v537
	goto L116
L116:
	;
	v540 = int32(0)
	v545 = v540
	v549 = v540
	goto L119
L117:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 1))))
	v596 = v594 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v596&int32(255)) {
		goto L89
	} else {
		goto L128
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v575
	v584 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v575-v525)<<(uint(int32(2))%32))), 8966064, 4))))
	v587 = base.I64_extend_i32_u(v577) + v584*base.I64_extend_i32_u(v524)
	if v379&int32(255) == int32(45) {
		goto L125
	} else {
		goto L126
	}
L119:
	;
	v557 = v545 + v525
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))))
	v562 = (v558 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v562) {
		v575 = v557
		v577 = v549
		goto L118
	} else {
		goto L121
	}
L120:
	;
	if v386 != v539 {
		goto L117
	} else {
		goto L123
	}
L121:
	;
	v567 = v549*int32(10) + v562
	v569 = v545 + int32(1)
	v570 = v525 + v569
	if v570 != v539 {
		v545 = v569
		v549 = v567
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	if v569 == int32(9) {
		goto L89
	} else {
		goto L124
	}
L124:
	;
	v575 = v570
	v577 = v567
	goto L118
L125:
	;
	v593 = int64(0) - v587
	goto L127
L126:
	;
	v593 = v587
	goto L127
L127:
	;
	v752 = v593
	goto L58
L128:
	;
	v601 = v569 + v525
	v603 = v601 + int32(1)
	if v603 == v386 {
		goto L88
	} else {
		goto L129
	}
L129:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 1))))
	v607 = v605 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v607&int32(255)) {
		goto L88
	} else {
		goto L130
	}
L130:
	;
	v613 = v601 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v613
	if v613 != v386 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v627 = v607 + v596*int32(10)
	if v524 != v422 {
		goto L138
	} else {
		goto L139
	}
L132:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if base.Ui32((v616-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L87
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if base.Ui32(v422) < base.Ui32(v524) {
		goto L87
	} else {
		goto L137
	}
L135:
	;
	if base.Ui32(v524) <= base.Ui32(v422) {
		goto L131
	} else {
		goto L136
	}
L136:
	;
	goto L87
L137:
	;
	goto L131
L138:
	;
	v752 = base.I64_extend_i32_u(v567)*int64(100) + base.I64_extend_i32_u(v524)*int64(100000000000) + base.I64_extend_i32_u(v627)&int64(255)
	goto L58
L139:
	;
	if base.Ui32(v421) < base.Ui32(v567) {
		goto L87
	} else {
		goto L140
	}
L140:
	;
	if v567 != v421 {
		goto L138
	} else {
		goto L141
	}
L141:
	;
	if base.Ui32(v423) < base.Ui32(v627&int32(255)) {
		goto L87
	} else {
		goto L142
	}
L142:
	;
	goto L138
L143:
	;
	v669 = base.I64_extend_i32_s(int32(0) - v649)
	goto L145
L144:
	;
	v669 = base.I64_extend_i32_u(v649)
	goto L145
L145:
	;
	v752 = v669
	goto L58
L146:
	;
	v683 = int64(0) - v677
	goto L148
L147:
	;
	v683 = v677
	goto L148
L148:
	;
	v752 = v683
	goto L58
L149:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v696) {
		goto L87
	} else {
		goto L152
	}
L150:
	;
	v705 = v696
	goto L151
L151:
	;
	v752 = v705
	goto L58
L152:
	;
	v705 = int64(0) - v696
	goto L151
L153:
	;
	v717 = int64(-9223372036854775807 - 1)
	goto L155
L154:
	;
	v717 = int64(-1)
	goto L155
L155:
	;
	v752 = v717
	goto L58
L156:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v1249
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
	if v1251 != int32(1) {
		goto L254
	} else {
		goto L255
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 4))) = v140
	v1249 = int64(0)
	goto L156
L158:
	;
	if v876&int32(255) == int32(45) {
		goto L177
	} else {
		goto L178
	}
L159:
	;
	v869 = v774 + int32(12)
	v871 = v791
	v873 = v793
	v876 = v796
	v883 = v791 + int32(65535)
	goto L158
L160:
	;
	v778 = v774 + int32(12)
	v779 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v779 == int32(0) {
		v1216 = v778
		goto L157
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4)))
	if base.Ui32(v816) <= base.Ui32(v140) {
		v850 = v140
		goto L168
	} else {
		goto L169
	}
L163:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v791 = v140
	v793 = v140 + int32(65535)
	v796 = v779
	goto L164
L164:
	;
	v806 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785+int32(1)+v796&int32(255))), 0, 1))))
	if v806&int32(8) == int32(0) {
		goto L159
	} else {
		goto L166
	}
L165:
	;
	v1216 = v778
	goto L157
L166:
	;
	v811 = int32(1)
	v814 = v791 + v811
	v815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 1))))
	if v815 != 0 {
		v791 = v814
		v793 = v793 + v811
		v796 = v815
		goto L164
	} else {
		goto L167
	}
L167:
	;
	goto L165
L168:
	;
	if v850 == v816 {
		v1216 = v757
		goto L157
	} else {
		goto L174
	}
L169:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v825 = v140
	goto L170
L170:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 1))))
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+int32(1)+v837)), 0, 1))))
	if v839&int32(8) == int32(0) {
		v850 = v825
		goto L168
	} else {
		goto L172
	}
L171:
	;
	v850 = v816
	goto L168
L172:
	;
	v845 = v825 + int32(1)
	if v845 != v816 {
		v825 = v845
		goto L170
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 1))))
	v869 = v757
	v871 = v850
	v873 = v816
	v876 = v863
	v883 = v816
	goto L158
L175:
	;
	if v917&int32(255) == int32(48) {
		goto L190
	} else {
		goto L191
	}
L176:
	;
	v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	v916 = v910
	v917 = v915
	v918 = v912
	v919 = v914
	v920 = v913
	goto L175
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = int32(-1)
	v891 = v871 + int32(1)
	if v891 == v883 {
		v1216 = v869
		goto L157
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = int32(0)
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 1))))
	if v898 != int32(43) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v910 = v891
	v912 = int32(368547758)
	v913 = int32(8)
	v914 = int32(92233720)
	goto L176
L181:
	;
	v916 = v871
	v917 = v898
	v918 = int32(737095516)
	v919 = int32(184467440)
	v920 = int32(15)
	goto L175
L182:
	;
	goto L183
L183:
	;
	v905 = v871 + int32(1)
	if v905 == v883 {
		v1216 = v869
		goto L157
	} else {
		goto L184
	}
L184:
	;
	v910 = v905
	v912 = int32(737095516)
	v913 = int32(15)
	v914 = int32(184467440)
	goto L176
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = int32(34)
	if v876&int32(255) == int32(45) {
		goto L251
	} else {
		goto L252
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4))) = v1100
	v1193 = base.I64_extend_i32_u(v1064)*int64(10) + base.I64_extend_i32_u(v1021)*int64(10000000000) + base.I64_extend_i32_u(v1093)&int64(255)
	if v876&int32(255) == int32(45) {
		goto L247
	} else {
		goto L248
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4))) = v1067
	v1174 = base.I64_extend_i32_u(v1064) + base.I64_extend_i32_u(v1021)*int64(1000000000)
	if v876&int32(255) == int32(45) {
		goto L244
	} else {
		goto L245
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4))) = v1147
	if v876&int32(255) == int32(45) {
		goto L241
	} else {
		goto L242
	}
L189:
	;
	if base.Ui32(v883) < base.Ui32(v970) {
		goto L201
	} else {
		goto L202
	}
L190:
	;
	v925 = int32(0)
	if v916+int32(1) == v883 {
		v1146 = v925
		v1147 = v873
		goto L188
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v959 = v917 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v959&int32(255)) {
		v1216 = v869
		goto L157
	} else {
		goto L200
	}
L193:
	;
	v931 = v916 + int32(10)
	goto L194
L194:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931-int32(9))), 0, 1))))
	if v948 == int32(48) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v970 = v931
	v974 = v925
	v985 = v931 - int32(9)
	goto L189
L196:
	;
	if v931-int32(8) != v883 {
		v931 = v931 + int32(1)
		goto L194
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	goto L195
L199:
	;
	v1146 = v925
	v1147 = v873
	goto L188
L200:
	;
	v970 = v916 + int32(9)
	v974 = v959 & int32(255)
	v985 = v916 + int32(1)
	goto L189
L201:
	;
	v987 = v883
	goto L203
L202:
	;
	v987 = v970
	goto L203
L203:
	;
	if v985 != v987 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v993 = v974
	v994 = v985
	goto L207
L205:
	;
	v1021 = v974
	v1022 = v985
	goto L206
L206:
	;
	if v1022 == v883 {
		v1146 = v1021
		v1147 = v1022
		goto L188
	} else {
		goto L211
	}
L207:
	;
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 1))))
	v1008 = (v1004 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1008) {
		v1146 = v993
		v1147 = v994
		goto L188
	} else {
		goto L209
	}
L208:
	;
	v1021 = v1013
	v1022 = v1015
	goto L206
L209:
	;
	v1013 = v993*int32(10) + v1008
	v1015 = v994 + int32(1)
	if v1015 != v987 {
		v993 = v1013
		v994 = v1015
		goto L207
	} else {
		goto L210
	}
L210:
	;
	goto L208
L211:
	;
	v1034 = v1022 + int32(9)
	if base.Ui32(v883) < base.Ui32(v1034) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1036 = v883
	goto L214
L213:
	;
	v1036 = v1034
	goto L214
L214:
	;
	v1037 = int32(0)
	v1042 = v1037
	v1046 = v1037
	goto L217
L215:
	;
	v1091 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 1))))
	v1093 = v1091 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1093&int32(255)) {
		goto L187
	} else {
		goto L226
	}
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4))) = v1072
	v1081 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1072-v1022)<<(uint(int32(2))%32))), 8966064, 4))))
	v1084 = base.I64_extend_i32_u(v1074) + v1081*base.I64_extend_i32_u(v1021)
	if v876&int32(255) == int32(45) {
		goto L223
	} else {
		goto L224
	}
L217:
	;
	v1054 = v1042 + v1022
	v1055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 1))))
	v1059 = (v1055 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1059) {
		v1072 = v1054
		v1074 = v1046
		goto L216
	} else {
		goto L219
	}
L218:
	;
	if v883 != v1036 {
		goto L215
	} else {
		goto L221
	}
L219:
	;
	v1064 = v1046*int32(10) + v1059
	v1066 = v1042 + int32(1)
	v1067 = v1022 + v1066
	if v1067 != v1036 {
		v1042 = v1066
		v1046 = v1064
		goto L217
	} else {
		goto L220
	}
L220:
	;
	goto L218
L221:
	;
	if v1066 == int32(9) {
		goto L187
	} else {
		goto L222
	}
L222:
	;
	v1072 = v1067
	v1074 = v1064
	goto L216
L223:
	;
	v1090 = int64(0) - v1084
	goto L225
L224:
	;
	v1090 = v1084
	goto L225
L225:
	;
	v1249 = v1090
	goto L156
L226:
	;
	v1098 = v1066 + v1022
	v1100 = v1098 + int32(1)
	if v1100 == v883 {
		goto L186
	} else {
		goto L227
	}
L227:
	;
	v1102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 1))))
	v1104 = v1102 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1104&int32(255)) {
		goto L186
	} else {
		goto L228
	}
L228:
	;
	v1110 = v1098 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4))) = v1110
	if v1110 != v883 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	v1124 = v1104 + v1093*int32(10)
	if v1021 != v919 {
		goto L236
	} else {
		goto L237
	}
L230:
	;
	v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 1))))
	if base.Ui32((v1113-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L185
	} else {
		goto L233
	}
L231:
	;
	goto L232
L232:
	;
	if base.Ui32(v919) < base.Ui32(v1021) {
		goto L185
	} else {
		goto L235
	}
L233:
	;
	if base.Ui32(v1021) <= base.Ui32(v919) {
		goto L229
	} else {
		goto L234
	}
L234:
	;
	goto L185
L235:
	;
	goto L229
L236:
	;
	v1249 = base.I64_extend_i32_u(v1064)*int64(100) + base.I64_extend_i32_u(v1021)*int64(100000000000) + base.I64_extend_i32_u(v1124)&int64(255)
	goto L156
L237:
	;
	if base.Ui32(v918) < base.Ui32(v1064) {
		goto L185
	} else {
		goto L238
	}
L238:
	;
	if v1064 != v918 {
		goto L236
	} else {
		goto L239
	}
L239:
	;
	if base.Ui32(v920) < base.Ui32(v1124&int32(255)) {
		goto L185
	} else {
		goto L240
	}
L240:
	;
	goto L236
L241:
	;
	v1166 = base.I64_extend_i32_s(int32(0) - v1146)
	goto L243
L242:
	;
	v1166 = base.I64_extend_i32_u(v1146)
	goto L243
L243:
	;
	v1249 = v1166
	goto L156
L244:
	;
	v1180 = int64(0) - v1174
	goto L246
L245:
	;
	v1180 = v1174
	goto L246
L246:
	;
	v1249 = v1180
	goto L156
L247:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1193) {
		goto L185
	} else {
		goto L250
	}
L248:
	;
	v1202 = v1193
	goto L249
L249:
	;
	v1249 = v1202
	goto L156
L250:
	;
	v1202 = int64(0) - v1193
	goto L249
L251:
	;
	v1214 = int64(-9223372036854775807 - 1)
	goto L253
L252:
	;
	v1214 = int64(-1)
	goto L253
L253:
	;
	v1249 = v1214
	goto L156
L254:
	;
	v1254 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3, 1))) = uint8(v1254)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v1907 = base.B2i32(v1251 != int32(1))
	goto L22
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v256
	v1408 = v83 + int32(12)
	v1410 = v83 + int32(8)
	v1423 = m.G0
	v1425 = v1423 - int32(16)
	if v1408 == int32(0) {
		goto L282
	} else {
		goto L283
	}
L258:
	;
	v1270 = v51 + v80 + int32(1)
	goto L261
L259:
	;
	goto L260
L260:
	;
	v1342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	switch v1342 - int32(43) {
	case 0, 2:
		goto L270
	default:
		v1907 = v245
		goto L22
	}
L261:
	;
	v1290 = v1270 - int32(1)
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1270-int32(2))), 0, 1))))
	if v1291 == int32(48) {
		v1270 = v1290
		goto L261
	} else {
		goto L263
	}
L262:
	;
	if v256 == v1290 {
		goto L257
	} else {
		goto L264
	}
L263:
	;
	goto L262
L264:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v1303 = v256
	goto L265
L265:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1297)), 40, 4)))
	v1319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 0, 1))))
	v1321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318+v1319)), 1, 1))))
	if v1321&int32(4) == int32(0) {
		v1907 = int32(0)
		goto L22
	} else {
		goto L267
	}
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v1290
	v1338 = F_my_strtod(m, v140, v83+int32(8), v83+int32(12))
	mBase = m.M
	v1339 = m.ExcPending
	if v1339 != 0 {
		goto L5
	} else {
		goto L269
	}
L267:
	;
	v1326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 1))))
	v1327 = int32(1)
	v1328 = v1326 + v1327
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 1))) = uint8(v1328)
	v1331 = v1303 + v1327
	if v1290 != v1331 {
		v1303 = v1331
		goto L265
	} else {
		goto L268
	}
L268:
	;
	goto L266
L269:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8))) = v1338
	v1907 = int32(1)
	goto L22
L270:
	;
	v1346 = v228 + int32(2)
	if v87 != v1346 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 40, 4)))
	v1359 = v1346
	goto L274
L272:
	;
	goto L273
L273:
	;
	v1403 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 1))) = uint8(v1403)
	v1907 = v1403
	goto L22
L274:
	;
	v1373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 0, 1))))
	v1375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350+int32(1)+v1373)), 0, 1))))
	if v1375&int32(4) == int32(0) {
		v1907 = v245
		goto L22
	} else {
		goto L276
	}
L275:
	;
	goto L273
L276:
	;
	v1381 = v1359 + int32(1)
	if v1381 != v87 {
		v1359 = v1381
		goto L274
	} else {
		goto L277
	}
L277:
	;
	goto L275
L278:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v1900
	v1907 = int32(1)
	goto L22
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 0, 4))) = v140
	v1900 = int64(0)
	goto L278
L280:
	;
	if v1527&int32(255) == int32(45) {
		goto L299
	} else {
		goto L300
	}
L281:
	;
	v1520 = v1425 + int32(12)
	v1522 = v1442
	v1524 = v1444
	v1527 = v1447
	v1534 = v1442 + int32(65535)
	goto L280
L282:
	;
	v1429 = v1425 + int32(12)
	v1430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v1430 == int32(0) {
		v1867 = v1429
		goto L279
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 0, 4)))
	if base.Ui32(v1467) <= base.Ui32(v140) {
		v1501 = v140
		goto L290
	} else {
		goto L291
	}
L285:
	;
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v1442 = v140
	v1444 = v140 + int32(65535)
	v1447 = v1430
	goto L286
L286:
	;
	v1457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1436+int32(1)+v1447&int32(255))), 0, 1))))
	if v1457&int32(8) == int32(0) {
		goto L281
	} else {
		goto L288
	}
L287:
	;
	v1867 = v1429
	goto L279
L288:
	;
	v1462 = int32(1)
	v1465 = v1442 + v1462
	v1466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 0, 1))))
	if v1466 != 0 {
		v1442 = v1465
		v1444 = v1444 + v1462
		v1447 = v1466
		goto L286
	} else {
		goto L289
	}
L289:
	;
	goto L287
L290:
	;
	if v1501 == v1467 {
		v1867 = v1408
		goto L279
	} else {
		goto L296
	}
L291:
	;
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v1476 = v140
	goto L292
L292:
	;
	v1488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 1))))
	v1490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+int32(1)+v1488)), 0, 1))))
	if v1490&int32(8) == int32(0) {
		v1501 = v1476
		goto L290
	} else {
		goto L294
	}
L293:
	;
	v1501 = v1467
	goto L290
L294:
	;
	v1496 = v1476 + int32(1)
	if v1496 != v1467 {
		v1476 = v1496
		goto L292
	} else {
		goto L295
	}
L295:
	;
	goto L293
L296:
	;
	v1514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1501)), 0, 1))))
	v1520 = v1408
	v1522 = v1501
	v1524 = v1467
	v1527 = v1514
	v1534 = v1467
	goto L280
L297:
	;
	if v1568&int32(255) == int32(48) {
		goto L312
	} else {
		goto L313
	}
L298:
	;
	v1566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 0, 1))))
	v1567 = v1561
	v1568 = v1566
	v1569 = v1563
	v1570 = v1565
	v1571 = v1564
	goto L297
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 0, 4))) = int32(-1)
	v1542 = v1522 + int32(1)
	if v1542 == v1534 {
		v1867 = v1520
		goto L279
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 0, 4))) = int32(0)
	v1549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 0, 1))))
	if v1549 != int32(43) {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	v1561 = v1542
	v1563 = int32(368547758)
	v1564 = int32(8)
	v1565 = int32(92233720)
	goto L298
L303:
	;
	v1567 = v1522
	v1568 = v1549
	v1569 = int32(737095516)
	v1570 = int32(184467440)
	v1571 = int32(15)
	goto L297
L304:
	;
	goto L305
L305:
	;
	v1556 = v1522 + int32(1)
	if v1556 == v1534 {
		v1867 = v1520
		goto L279
	} else {
		goto L306
	}
L306:
	;
	v1561 = v1556
	v1563 = int32(737095516)
	v1564 = int32(15)
	v1565 = int32(184467440)
	goto L298
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410)), 0, 4))) = int32(34)
	if v1527&int32(255) == int32(45) {
		goto L373
	} else {
		goto L374
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1751
	v1844 = base.I64_extend_i32_u(v1715)*int64(10) + base.I64_extend_i32_u(v1672)*int64(10000000000) + base.I64_extend_i32_u(v1744)&int64(255)
	if v1527&int32(255) == int32(45) {
		goto L369
	} else {
		goto L370
	}
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1718
	v1825 = base.I64_extend_i32_u(v1715) + base.I64_extend_i32_u(v1672)*int64(1000000000)
	if v1527&int32(255) == int32(45) {
		goto L366
	} else {
		goto L367
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1798
	if v1527&int32(255) == int32(45) {
		goto L363
	} else {
		goto L364
	}
L311:
	;
	if base.Ui32(v1534) < base.Ui32(v1621) {
		goto L323
	} else {
		goto L324
	}
L312:
	;
	v1576 = int32(0)
	if v1567+int32(1) == v1534 {
		v1797 = v1576
		v1798 = v1524
		goto L310
	} else {
		goto L315
	}
L313:
	;
	goto L314
L314:
	;
	v1610 = v1568 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1610&int32(255)) {
		v1867 = v1520
		goto L279
	} else {
		goto L322
	}
L315:
	;
	v1582 = v1567 + int32(10)
	goto L316
L316:
	;
	v1599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582-int32(9))), 0, 1))))
	if v1599 == int32(48) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	v1621 = v1582
	v1625 = v1576
	v1636 = v1582 - int32(9)
	goto L311
L318:
	;
	if v1582-int32(8) != v1534 {
		v1582 = v1582 + int32(1)
		goto L316
	} else {
		goto L321
	}
L319:
	;
	goto L320
L320:
	;
	goto L317
L321:
	;
	v1797 = v1576
	v1798 = v1524
	goto L310
L322:
	;
	v1621 = v1567 + int32(9)
	v1625 = v1610 & int32(255)
	v1636 = v1567 + int32(1)
	goto L311
L323:
	;
	v1638 = v1534
	goto L325
L324:
	;
	v1638 = v1621
	goto L325
L325:
	;
	if v1636 != v1638 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1644 = v1625
	v1645 = v1636
	goto L329
L327:
	;
	v1672 = v1625
	v1673 = v1636
	goto L328
L328:
	;
	if v1673 == v1534 {
		v1797 = v1672
		v1798 = v1673
		goto L310
	} else {
		goto L333
	}
L329:
	;
	v1655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 0, 1))))
	v1659 = (v1655 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1659) {
		v1797 = v1644
		v1798 = v1645
		goto L310
	} else {
		goto L331
	}
L330:
	;
	v1672 = v1664
	v1673 = v1666
	goto L328
L331:
	;
	v1664 = v1644*int32(10) + v1659
	v1666 = v1645 + int32(1)
	if v1666 != v1638 {
		v1644 = v1664
		v1645 = v1666
		goto L329
	} else {
		goto L332
	}
L332:
	;
	goto L330
L333:
	;
	v1685 = v1673 + int32(9)
	if base.Ui32(v1534) < base.Ui32(v1685) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1687 = v1534
	goto L336
L335:
	;
	v1687 = v1685
	goto L336
L336:
	;
	v1688 = int32(0)
	v1693 = v1688
	v1697 = v1688
	goto L339
L337:
	;
	v1742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1718)), 0, 1))))
	v1744 = v1742 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1744&int32(255)) {
		goto L309
	} else {
		goto L348
	}
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1723
	v1732 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1723-v1673)<<(uint(int32(2))%32))), 8966064, 4))))
	v1735 = base.I64_extend_i32_u(v1725) + v1732*base.I64_extend_i32_u(v1672)
	if v1527&int32(255) == int32(45) {
		goto L345
	} else {
		goto L346
	}
L339:
	;
	v1705 = v1693 + v1673
	v1706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1705)), 0, 1))))
	v1710 = (v1706 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1710) {
		v1723 = v1705
		v1725 = v1697
		goto L338
	} else {
		goto L341
	}
L340:
	;
	if v1534 != v1687 {
		goto L337
	} else {
		goto L343
	}
L341:
	;
	v1715 = v1697*int32(10) + v1710
	v1717 = v1693 + int32(1)
	v1718 = v1673 + v1717
	if v1718 != v1687 {
		v1693 = v1717
		v1697 = v1715
		goto L339
	} else {
		goto L342
	}
L342:
	;
	goto L340
L343:
	;
	if v1717 == int32(9) {
		goto L309
	} else {
		goto L344
	}
L344:
	;
	v1723 = v1718
	v1725 = v1715
	goto L338
L345:
	;
	v1741 = int64(0) - v1735
	goto L347
L346:
	;
	v1741 = v1735
	goto L347
L347:
	;
	v1900 = v1741
	goto L278
L348:
	;
	v1749 = v1717 + v1673
	v1751 = v1749 + int32(1)
	if v1751 == v1534 {
		goto L308
	} else {
		goto L349
	}
L349:
	;
	v1753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751)), 0, 1))))
	v1755 = v1753 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1755&int32(255)) {
		goto L308
	} else {
		goto L350
	}
L350:
	;
	v1761 = v1749 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1761
	if v1761 != v1534 {
		goto L352
	} else {
		goto L353
	}
L351:
	;
	v1775 = v1755 + v1744*int32(10)
	if v1672 != v1570 {
		goto L358
	} else {
		goto L359
	}
L352:
	;
	v1764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1761)), 0, 1))))
	if base.Ui32((v1764-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L307
	} else {
		goto L355
	}
L353:
	;
	goto L354
L354:
	;
	if base.Ui32(v1570) < base.Ui32(v1672) {
		goto L307
	} else {
		goto L357
	}
L355:
	;
	if base.Ui32(v1672) <= base.Ui32(v1570) {
		goto L351
	} else {
		goto L356
	}
L356:
	;
	goto L307
L357:
	;
	goto L351
L358:
	;
	v1900 = base.I64_extend_i32_u(v1715)*int64(100) + base.I64_extend_i32_u(v1672)*int64(100000000000) + base.I64_extend_i32_u(v1775)&int64(255)
	goto L278
L359:
	;
	if base.Ui32(v1569) < base.Ui32(v1715) {
		goto L307
	} else {
		goto L360
	}
L360:
	;
	if v1715 != v1569 {
		goto L358
	} else {
		goto L361
	}
L361:
	;
	if base.Ui32(v1571) < base.Ui32(v1775&int32(255)) {
		goto L307
	} else {
		goto L362
	}
L362:
	;
	goto L358
L363:
	;
	v1817 = base.I64_extend_i32_s(int32(0) - v1797)
	goto L365
L364:
	;
	v1817 = base.I64_extend_i32_u(v1797)
	goto L365
L365:
	;
	v1900 = v1817
	goto L278
L366:
	;
	v1831 = int64(0) - v1825
	goto L368
L367:
	;
	v1831 = v1825
	goto L368
L368:
	;
	v1900 = v1831
	goto L278
L369:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1844) {
		goto L307
	} else {
		goto L372
	}
L370:
	;
	v1853 = v1844
	goto L371
L371:
	;
	v1900 = v1853
	goto L278
L372:
	;
	v1853 = int64(0) - v1844
	goto L371
L373:
	;
	v1865 = int64(-9223372036854775807 - 1)
	goto L375
L374:
	;
	v1865 = int64(-1)
	goto L375
L375:
	;
	v1900 = v1865
	goto L278
L376:
	;
	v1928 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))) = uint8(v1928)
	goto L378
L377:
	;
	goto L378
L378:
	;
	v1930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v1930 == int32(0) {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	v1947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))))
	if v1947 == int32(1) {
		goto L385
	} else {
		goto L386
	}
L380:
	;
	v1933, v1933__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(488), v1933, v1933__h)
	base.Simd_p_v128_store(m, l0, int32(472), v1933, v1933__h)
	v1939 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 441, 1))) = uint8(v1939)
	goto L379
L381:
	;
	goto L382
L382:
	;
	v1941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
	v1942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 441, 1))))
	if v1941 == v1942 {
		goto L379
	} else {
		goto L383
	}
L383:
	;
	v1944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 442, 1))))
	if v1944 != 0 {
		goto L379
	} else {
		goto L384
	}
L384:
	;
	v1945 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))) = uint8(v1945)
	goto L379
L385:
	;
	v1950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 1))))
	if v1950 == int32(1) {
		goto L391
	} else {
		goto L392
	}
L386:
	;
	goto L387
L387:
	;
	v2149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 451, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 442, 1))) = uint8(v2149)
	if v1930 != 0 {
		goto L16
	} else {
		goto L426
	}
L388:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))) = uint8(v2127)
	goto L387
L389:
	;
	v2096 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
	v2097 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8)))
	if base.Ui64(v2097) < base.Ui64(v2096) {
		goto L420
	} else {
		goto L421
	}
L390:
	;
	v2127 = int32(0)
	goto L388
L391:
	;
	v1953 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8)))
	if v1953 < int64(0) {
		goto L390
	} else {
		goto L394
	}
L392:
	;
	goto L393
L393:
	;
	v1972 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
	if v1972 == int32(0) {
		goto L389
	} else {
		goto L401
	}
L394:
	;
	v1956 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
	v1957 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
	if base.F64_lt(v1957, base.F64_neg(v1956)) != 0 {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1961 = v1956
	goto L397
L396:
	;
	v1961 = base.F64_neg(v1957)
	goto L397
L397:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8))) = v1961
	v1963 = int64(0)
	v1965 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
	v1966 = v1963 - v1965
	if base.Ui64(v1966) < base.Ui64(v1953) {
		goto L398
	} else {
		goto L399
	}
L398:
	;
	v1968 = v1953
	goto L400
L399:
	;
	v1968 = v1966
	goto L400
L400:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8))) = v1963 - v1968
	v2127 = int32(1)
	goto L388
L401:
	;
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v1978 = v1972
	v1981 = v1975
	goto L402
L402:
	;
	v1996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1981)), 0, 1))))
	if v1996 == int32(48) {
		goto L404
	} else {
		goto L405
	}
L403:
	;
	if base.Ui32(v1978) < base.Ui32(int32(10)) {
		goto L389
	} else {
		goto L408
	}
L404:
	;
	v1999 = int32(1)
	v2002 = v1978 - v1999
	if v2002 != 0 {
		v1978 = v2002
		v1981 = v1981 + v1999
		goto L402
	} else {
		goto L407
	}
L405:
	;
	goto L406
L406:
	;
	goto L403
L407:
	;
	goto L389
L408:
	;
	if v1978 == int32(10) {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	v2011 = int32(8810721)
	goto L411
L410:
	;
	if base.Ui32(int32(20)) < base.Ui32(v1978) {
		goto L390
	} else {
		goto L412
	}
L411:
	;
	v2027 = v2
	goto L414
L412:
	;
	v2011 = int32(8813647)
	goto L411
L413:
	;
	if v1978 == int32(10) {
		goto L389
	} else {
		goto L418
	}
L414:
	;
	v2032 = v1981 + v2027
	v2033 = v2011 + v2027
	v2034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2033)), 0, 1))))
	if v2034 == int32(0) {
		v2043 = v2033
		v2045 = v2032
		goto L413
	} else {
		goto L416
	}
L415:
	;
	v2043 = v2011 + v2038
	v2045 = v1981 + v2038
	goto L413
L416:
	;
	v2038 = v2027 + int32(1)
	v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 0, 1))))
	if v2034 == v2039 {
		v2027 = v2038
		goto L414
	} else {
		goto L417
	}
L417:
	;
	goto L415
L418:
	;
	v2048 = int32(1)
	v2050 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2045-v2048)), 0, 1))))
	v2053 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2043-v2048)), 0, 1))))
	if base.Ui32(v2050) <= base.Ui32(v2053) {
		goto L389
	} else {
		goto L419
	}
L419:
	;
	goto L390
L420:
	;
	v2099 = v2096
	goto L422
L421:
	;
	v2099 = v2097
	goto L422
L422:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8))) = v2099
	v2101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8)))
	v2102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
	if base.F64_gt(v2101, v2102) != 0 {
		goto L423
	} else {
		goto L424
	}
L423:
	;
	v2104 = v2101
	goto L425
L424:
	;
	v2104 = v2102
	goto L425
L425:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = v2104
	v2127 = int32(1)
	goto L388
L426:
	;
	goto L17
L427:
	;
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4))) = v2179
	v2183 = F__ZN13Binary_string4copyERKS_(m, l0+int32(412), v50)
	mBase = m.M
	v2184 = m.ExcPending
	if v2184 != 0 {
		goto L5
	} else {
		goto L428
	}
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = base.I64_extend_i32_u(v51)
	goto L15
L429:
	;
	v2211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v2211 + base.I64_extend_i32_u(v51)
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v51) < base.Ui32(v2215) {
		goto L430
	} else {
		goto L431
	}
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v51
	goto L432
L431:
	;
	goto L432
L432:
	;
	v2218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v2218) < base.Ui32(v51) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51
	goto L435
L434:
	;
	goto L435
L435:
	;
	v2222 = l0 + int32(388)
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v2224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2223)), 12, 4)))
	v2225 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v50, v2222, v2224)
	mBase = m.M
	v2226 = m.ExcPending
	if v2226 != 0 {
		goto L5
	} else {
		goto L436
	}
L436:
	;
	if v2225 < int32(0) {
		goto L437
	} else {
		goto L438
	}
L437:
	;
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v2229
	v2231 = F__ZN13Binary_string4copyERKS_(m, v2222, v50)
	mBase = m.M
	v2232 = m.ExcPending
	if v2232 != 0 {
		goto L5
	} else {
		goto L440
	}
L438:
	;
	goto L439
L439:
	;
	v2234 = l0 + int32(412)
	v2235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v2236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 12, 4)))
	v2237 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v50, v2234, v2236)
	mBase = m.M
	v2238 = m.ExcPending
	if v2238 != 0 {
		goto L5
	} else {
		goto L441
	}
L440:
	;
	goto L439
L441:
	;
	if v2237 <= int32(0) {
		goto L15
	} else {
		goto L442
	}
L442:
	;
	v2241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4))) = v2241
	v2243 = F__ZN13Binary_string4copyERKS_(m, v2234, v50)
	mBase = m.M
	v2244 = m.ExcPending
	if v2244 != 0 {
		goto L5
	} else {
		goto L443
	}
L443:
	;
	goto L15
L444:
	;
	v2269 = v23 + int32(12)
	if v23+int32(8) != v41 {
		goto L445
	} else {
		goto L446
	}
L445:
	;
	v2273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v2273
	v2275 = F__ZN13Binary_string4copyERKS_(m, v2269, v50)
	mBase = m.M
	v2276 = m.ExcPending
	if v2276 != 0 {
		goto L5
	} else {
		goto L448
	}
L446:
	;
	goto L447
L447:
	;
	v2278 = l0 + int32(36)
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v2282 = F_tree_search(m, v2278, v23+int32(8), v2281)
	mBase = m.M
	v2283 = m.ExcPending
	if v2283 != 0 {
		goto L5
	} else {
		goto L449
	}
L448:
	;
	goto L447
L449:
	;
	if v2282 != 0 {
		goto L2
	} else {
		goto L450
	}
L450:
	;
	F__ZN13Binary_string4copyEv(m, v2269)
	mBase = m.M
	v2285 = m.ExcPending
	if v2285 != 0 {
		goto L5
	} else {
		goto L451
	}
L451:
	;
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v2290 = F_tree_insert(m, v2278, v23+int32(8), int32(0), v2289)
	mBase = m.M
	v2291 = m.ExcPending
	if v2291 != 0 {
		goto L5
	} else {
		goto L452
	}
L452:
	;
	if v2290 == int32(0) {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v2294 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v2294
	v2297 = F_delete_tree(m, v2278, v2294)
	mBase = m.M
	v2298 = m.ExcPending
	if v2298 != 0 {
		goto L5
	} else {
		goto L456
	}
L454:
	;
	goto L455
L455:
	;
	v2299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2300 = v2299 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v2300
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = int64(0)
	v2304, v2304__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(8), v2304, v2304__h)
	v2307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v2308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307)), 112, 4)))
	if base.Ui32(v2300) <= base.Ui32(v2308) {
		goto L2
	} else {
		goto L457
	}
L456:
	;
	goto L2
L457:
	;
	v2310 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v2310
	v2313 = F_delete_tree(m, v2278, v2310)
	mBase = m.M
	v2314 = m.ExcPending
	if v2314 != 0 {
		goto L5
	} else {
		goto L458
	}
L458:
	;
	goto L4
L459:
	;
	v2342 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))) = uint8(v2342)
	goto L462
L460:
	;
	goto L461
L461:
	;
	{
		m.ExcTag = uint32(v2335)
		m.ExcVals[0] = uint64(v2336)
		m.ExcPending = 1
	}
	goto L466
L462:
	;
	v2344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	F_my_free(m, v2344)
	mBase = m.M
	v2346 = m.ExcPending
	if v2346 != 0 {
		goto L464
	} else {
		goto L465
	}
L463:
	;
	goto L461
L464:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v2352 = m.ExcPending
	if v2352 != 0 {
		goto L466
	} else {
		goto L467
	}
L465:
	;
	goto L463
L466:
	;
	return
L467:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L468:
	;
	v2369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))) = uint8(v2369)
	goto L1
L469:
	;
	v2360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v2361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v2360 != v2361 {
		goto L468
	} else {
		goto L472
	}
L470:
	;
	goto L471
L471:
	;
	v2363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 441, 1))))
	if v2363 != int32(1) {
		goto L1
	} else {
		goto L473
	}
L472:
	;
	goto L471
L473:
	;
	v2366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v2366 == v2367 {
		goto L1
	} else {
		goto L474
	}
L474:
	;
	goto L468
L475:
	;
	v2394 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))) = uint8(v2394)
	goto L478
L476:
	;
	goto L477
L477:
	;
	m.G0 = v23 + int32(800)
	return
L478:
	;
	v2396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	F_my_free(m, v2396)
	mBase = m.M
	v2398 = m.ExcPending
	if v2398 != 0 {
		goto L480
	} else {
		goto L481
	}
L479:
	;
	goto L477
L480:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L466
	} else {
		goto L482
	}
L481:
	;
	goto L479
L482:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN9field_str3avgEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v5 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	if v5 == l2 {
		v8 = int32(1)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
		v12 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, float64(0), v8, v10, v8)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return l1
		}
	} else {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
		v26 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, base.F64_div(base.F64_convert_i64_u(v17), base.F64_convert_i64_u(l2-v5)), int32(4), v24, int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			return l1
		}
	}
}
