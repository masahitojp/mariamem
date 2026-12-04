package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Field_double11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v46 int64
	_ = v46
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	if base.F64_eq(v9, float64(0)) != 0 {
		v12 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v12
		v14 = int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v14)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	} else {
		v18 = base.I64_reinterpret_f64(v9)
		v19 = int64(56)
		v21 = int64(65280)
		v23 = int64(40)
		v26 = int64(16711680)
		v28 = int64(24)
		v30 = int64(4278190080)
		v32 = int64(8)
		v46 = int64(base.Ui64(v18) >> (uint(v19) % 64))
		v53 = v18<<(uint(v19)%64) | v18&v21<<(uint(v23)%64) | (v18&v26<<(uint(v28)%64) | v18&v30<<(uint(v32)%64)) | (int64(base.Ui64(v18)>>(uint(v32)%64))&v30 | int64(base.Ui64(v18)>>(uint(v28)%64))&v26 | (v46 | int64(base.Ui64(v18)>>(uint(v23)%64))&v21))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v53
		v56 = int64(base.Ui64(v53) >> (uint(v32) % 64))
		v58 = base.I32_extend8_s(base.I32_wrap_i64(v46))
		if v58 < int32(0) {
			v61 = int32(-1)
			v62 = v58 ^ v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v62)
			v68 = base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(56))%64))) ^ v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v68)
			v74 = base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(48))%64))) ^ v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v74)
			v80 = base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(40))%64))) ^ v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v80)
			v84 = base.I32_wrap_i64(v53)
			v87 = int32(1)
			v100 = int32(0)
			__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(v56))
			__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v87, int32(base.Ui32(v84)>>(uint(int32(16))%32)))
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v84)>>(uint(int32(24))%32)))
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(32))%64))))
			__sv1, __sv1__h = base.Simd_p_v128_not(__sv2, __sv2__h)
			base.Simd_p_v128_store32_lane(m, l1, v87, v100, __sv1, __sv1__h)
		} else {
			v106 = int32(8)
			v110 = base.I32_wrap_i64(v56)&int32(255) | base.I32_wrap_i64(v53)<<(uint(v106)%32) - int32(32752)
			v117 = v110<<(uint(v106)%32) | int32(base.Ui32(v110&int32(65280))>>(uint(v106)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v117)
		}
	}
	return
}
func F__ZN12Field_double8val_uintEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 float64
	_ = v4
	var v5 float64
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8)))
	v5 = base.F64_nearest(v4)
	if base.F64_lt(v5, float64(0)) != 0 {
		return int64(0)
	} else {
		if base.F64_ge(v5, float64(1.8446744073709552e+19)) != 0 {
			return int64(-1)
		} else {
			return base.I64_trunc_sat_f64_u(v5)
		}
	}
}
func F__ZN12Field_string7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v26 = v14
		v27 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v19 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
			v26 = v18
			v27 = v20
		} else {
			v21 = m.G1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
			v26 = v18
			v27 = v24
		}
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1883, 1))))
	if v31&int32(128) != 0 {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
		v36 = base.I32_div_u_s(v28, v35)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 104, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
		v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32) int32)(m, v29, v30, v30+v28, v36)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int64(0)
		} else {
			v47 = v39
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10447, 1))))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v52 = v11 + int32(16)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 64, 4)))
			v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v49, v30, v47, int32(10), v52, v52|int32(4))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int64(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v59
				if v48 != 0 {
					v66 = int32(0)
				} else {
					v66 = int32(256)
				}
				if v49 == int32(18521900) {
					v70 = v66
				} else {
					v70 = int32(0)
				}
				v71 = v48 ^ int32(1) | v70
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 46, 2))) = uint16(v71)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v71)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
				v79 = base.B2i32(v30 == v74) | base.B2i32(v76 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v79)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v11+int32(16), v26, v11+int32(14), int32(8744448), v49, v30, v47)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int64(0)
				} else {
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
					m.G0 = v11 + int32(48)
					return v88
				}
			}
		}
	} else {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 104, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
		v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, v29, v30, v28)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int64(0)
		} else {
			v47 = v45
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10447, 1))))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v52 = v11 + int32(16)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 64, 4)))
			v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v49, v30, v47, int32(10), v52, v52|int32(4))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int64(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v59
				if v48 != 0 {
					v66 = int32(0)
				} else {
					v66 = int32(256)
				}
				if v49 == int32(18521900) {
					v70 = v66
				} else {
					v70 = int32(0)
				}
				v71 = v48 ^ int32(1) | v70
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 46, 2))) = uint16(v71)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v71)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
				v79 = base.B2i32(v30 == v74) | base.B2i32(v76 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v79)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v11+int32(16), v26, v11+int32(14), int32(8744448), v49, v30, v47)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int64(0)
				} else {
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
					m.G0 = v11 + int32(48)
					return v88
				}
			}
		}
	}
}
