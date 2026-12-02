package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_datetime07val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144, v144__h uint64
	_, _ = v144, v144__h
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v10 = v8 + int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v11 != 0 {
		v14 = base.B2i32(base.Ui32(v10) <= base.Ui32(v11))
	} else {
		v14 = int32(0)
	}
	if v14 != 0 {
		v22 = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v22
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v27 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 19, 1))) = uint8(v27)
		v29 = int32(58)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 1))) = uint8(v29)
		v32 = base.I64_div_u_s(v25, int64(1000000))
		v36 = base.I32_wrap_i64(v25 + v32*int64(4293967296))
		v37 = int32(10)
		v38 = base.I32_div_s(v36, v37)
		v40 = base.I32_rem_s(v38, v37)
		v41 = int32(48)
		v42 = v40 + v41
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 17, 1))) = uint8(v42)
		v48 = v36 - v38*v37 + v41
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18, 1))) = uint8(v48)
		v51 = base.I32_wrap_i64(v32)
		v53 = base.I32_div_s(v51, int32(10000000))
		v59 = base.I32_div_s(v51, int32(1000000))
		v62 = base.I32_rem_s(base.I32_extend16_s(v59), v37)
		v67 = int32(100000)
		v68 = base.I32_div_s(v51, v67)
		v71 = base.I32_rem_s(base.I32_extend16_s(v68), v37)
		v76 = int32(10000)
		v77 = base.I32_div_s(v51, v76)
		v79 = base.I32_rem_s(v77, v37)
		v84 = int32(1000)
		v85 = base.I32_div_s(v51, v84)
		v87 = base.I32_rem_s(v85, v37)
		v92 = int32(100)
		v93 = base.I32_div_s(v51, v92)
		v95 = base.I32_rem_s(v93, v37)
		v101 = base.I32_div_s(v51, v37)
		v103 = base.I32_rem_s(v101, v37)
		v116 = base.I32_div_s(v36, v67)
		v122 = base.I32_div_s(v36, v76)
		v124 = base.I32_rem_s(v122, v37)
		v130 = base.I32_div_s(v36, v84)
		v132 = base.I32_rem_s(v130, v37)
		v138 = base.I32_div_s(v36, v92)
		v140 = base.I32_rem_s(v138, v37)
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(0x2d00002d00000000, 0x3a0000200000, v27, v53+v41)
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(1), v62+v41)
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(2), v71+v41)
		__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(3), v79+v41)
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(5), v87+v41)
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(6), v95+v41)
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(8), v103+v41)
		__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(9), v51-v101*v37+v41)
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(11), v116+v41)
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(12), v124+v41)
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), v132+v41)
		v144, v144__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), v140+v41)
		base.Simd_p_v128_store(m, v26, v27, v144, v144__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
		return l1
	} else {
		v17 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v10)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v22 = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v22
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 19, 1))) = uint8(v27)
			v29 = int32(58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 1))) = uint8(v29)
			v32 = base.I64_div_u_s(v25, int64(1000000))
			v36 = base.I32_wrap_i64(v25 + v32*int64(4293967296))
			v37 = int32(10)
			v38 = base.I32_div_s(v36, v37)
			v40 = base.I32_rem_s(v38, v37)
			v41 = int32(48)
			v42 = v40 + v41
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 17, 1))) = uint8(v42)
			v48 = v36 - v38*v37 + v41
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18, 1))) = uint8(v48)
			v51 = base.I32_wrap_i64(v32)
			v53 = base.I32_div_s(v51, int32(10000000))
			v59 = base.I32_div_s(v51, int32(1000000))
			v62 = base.I32_rem_s(base.I32_extend16_s(v59), v37)
			v67 = int32(100000)
			v68 = base.I32_div_s(v51, v67)
			v71 = base.I32_rem_s(base.I32_extend16_s(v68), v37)
			v76 = int32(10000)
			v77 = base.I32_div_s(v51, v76)
			v79 = base.I32_rem_s(v77, v37)
			v84 = int32(1000)
			v85 = base.I32_div_s(v51, v84)
			v87 = base.I32_rem_s(v85, v37)
			v92 = int32(100)
			v93 = base.I32_div_s(v51, v92)
			v95 = base.I32_rem_s(v93, v37)
			v101 = base.I32_div_s(v51, v37)
			v103 = base.I32_rem_s(v101, v37)
			v116 = base.I32_div_s(v36, v67)
			v122 = base.I32_div_s(v36, v76)
			v124 = base.I32_rem_s(v122, v37)
			v130 = base.I32_div_s(v36, v84)
			v132 = base.I32_rem_s(v130, v37)
			v138 = base.I32_div_s(v36, v92)
			v140 = base.I32_rem_s(v138, v37)
			__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(0x2d00002d00000000, 0x3a0000200000, v27, v53+v41)
			__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(1), v62+v41)
			__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(2), v71+v41)
			__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(3), v79+v41)
			__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(5), v87+v41)
			__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(6), v95+v41)
			__sv16, __sv16__h = base.Simd_p_i8x16_replace_lane(__sv17, __sv17__h, int32(8), v103+v41)
			__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(9), v51-v101*v37+v41)
			__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(11), v116+v41)
			__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(12), v124+v41)
			__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(14), v132+v41)
			v144, v144__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(15), v140+v41)
			base.Simd_p_v128_store(m, v26, v27, v144, v144__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			return l1
		}
	}
}
func F__ZN15Field_timestamp18load_data_set_nullEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v3 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v16 == int32(0) {
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
				v21 = v19 | v20
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v21)
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 352, 4)))
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
			v31 = v25 + int32(base.Ui32(v26)>>(uint(int32(3))%32))&int32(8184)
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32 | int64(1)<<(uint(base.I64_extend_i32_u(v26))%64)
			return int32(0)
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 484, 4)))
		if v5 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v16 == int32(0) {
				} else {
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v21 = v19 | v20
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v21)
				}
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 352, 4)))
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v31 = v25 + int32(base.Ui32(v26)>>(uint(int32(3))%32))&int32(8184)
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32 | int64(1)<<(uint(base.I64_extend_i32_u(v26))%64)
				return int32(0)
			}
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 468, 4)))
			v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 352, 4)))
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v31 = v25 + int32(base.Ui32(v26)>>(uint(int32(3))%32))&int32(8184)
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32 | int64(1)<<(uint(base.I64_extend_i32_u(v26))%64)
				return int32(0)
			}
		}
	}
}
func F__ZN15Field_timestamp7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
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
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v15 = l1 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v18 = v16 + int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v19 != 0 {
		v22 = base.B2i32(base.Ui32(v18) <= base.Ui32(v19))
	} else {
		v22 = int32(0)
	}
	if v22 != 0 {
		v28 = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v33 != 0 {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
			v39 = v34
		} else {
			v35 = m.G1
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
			v39 = v38
		}
		v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1884, 1))))
		if v42&int32(4) != 0 {
			v45 = int32(64)
		} else {
			v45 = int32(32)
		}
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 428, 4)))
		v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, l0, v12+int32(12), v45|int32(16777216))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			if v50 != 0 {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
				if v53 == int32(1) {
					v56 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v56)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					F_my_free(m, v58)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8820904)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
						v262 = l2
						m.G0 = v12 + int32(48)
						return v262
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8820904)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
					v262 = l2
					m.G0 = v12 + int32(48)
					return v262
				}
			} else {
				v68 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v68)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v72 = base.I32_div_u_s(v70, int32(1000))
				v74 = int32(246)
				v77 = base.I32_div_u_s(v70, int32(100))
				v83 = v77*int32(-100) + v70
				v84 = int32(10)
				v85 = base.I32_div_u_s(v83, v84)
				v95 = int32(0)
				__sv5, __sv5__h = base.Simd_p_i8x16_splat(v72)
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), v72*v74+v77)
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), v85)
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), v85*v74+v83)
				__sv1, __sv1__h = base.Simd_p_i8x16_add(__sv2, __sv2__h, 0x3030303030303030, 0x3030303030303030)
				base.Simd_p_v128_store32_lane(m, v30, v95, v95, __sv1, __sv1__h)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 7, 1))) = uint8(v68)
				v102 = base.I32_div_u_s(v98, v84)
				v103 = int32(48)
				v104 = v102 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))) = uint8(v104)
				v110 = v98 + v102*v74 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 1))) = uint8(v110)
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
				v113 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 1))) = uint8(v113)
				v116 = base.I32_div_u_s(v112, v84)
				v118 = v116 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 1))) = uint8(v118)
				v124 = v112 + v116*v74 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 9, 1))) = uint8(v124)
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
				v127 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 13, 1))) = uint8(v127)
				v130 = base.I32_div_u_s(v126, v84)
				v132 = v130 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 11, 1))) = uint8(v132)
				v138 = v126 + v130*v74 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))) = uint8(v138)
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
				v144 = base.I32_div_u_s(v140, v84)
				v146 = v144 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 14, 1))) = uint8(v146)
				v152 = v140 + v144*v74 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 15, 1))) = uint8(v152)
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 19, 1))) = uint8(v95)
				v158 = base.I32_div_u_s(v154, v84)
				v160 = v158 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 17, 1))) = uint8(v160)
				v166 = v154 + v158*v74 + v103
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 18, 1))) = uint8(v166)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 304, 4)))
				v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v173 = m.ExcPending
				if v173 != 0 {
					return int32(0)
				} else {
					if v172 != 0 {
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
						v176 = v174 + int32(19)
						v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))))
						v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v172)<<(uint(int32(3))%32))), 18548192, 8)))
						v183 = base.I64_div_s(v177, v182)
						v184 = base.I32_wrap_i64(v183)
						if v172&int32(1) == int32(0) {
							v200 = v184
							v201 = v172
						} else {
							v190 = int32(10)
							v191 = base.I32_div_u_s(v184, v190)
							v196 = v184 - v191*v190 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 0, 1))) = uint8(v196)
							v200 = v191
							v201 = v172 - int32(1)
						}
						if v172 != int32(1) {
							v204 = v200
							v207 = v201
							for {
								v213 = v207 + v174
								v216 = int32(10)
								v217 = base.I32_div_u_s(v204, v216)
								v219 = base.I32_rem_u_s(v217, v216)
								v220 = int32(48)
								v221 = v219 | v220
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(18))), 0, 1))) = uint8(v221)
								v229 = v204 - v217*v216 | v220
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(19))), 0, 1))) = uint8(v229)
								v232 = base.I32_div_u_s(v204, int32(100))
								v233 = int32(2)
								if v233 < v207 {
									v204 = v232
									v207 = v207 - v233
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v246 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v246)
						v249 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 1, 1))) = uint8(v249)
					} else {
					}
					v262 = l1
					m.G0 = v12 + int32(48)
					return v262
				}
			}
		}
	} else {
		v23 = F__ZN13Binary_string10real_allocEm(m, v15, v18)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v28 = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v33 != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
				v39 = v34
			} else {
				v35 = m.G1
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
				v39 = v38
			}
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1884, 1))))
			if v42&int32(4) != 0 {
				v45 = int32(64)
			} else {
				v45 = int32(32)
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 428, 4)))
			v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, l0, v12+int32(12), v45|int32(16777216))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				if v50 != 0 {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
					if v53 == int32(1) {
						v56 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v56)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						F_my_free(m, v58)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8820904)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
							v262 = l2
							m.G0 = v12 + int32(48)
							return v262
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8820904)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
						v262 = l2
						m.G0 = v12 + int32(48)
						return v262
					}
				} else {
					v68 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v68)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v72 = base.I32_div_u_s(v70, int32(1000))
					v74 = int32(246)
					v77 = base.I32_div_u_s(v70, int32(100))
					v83 = v77*int32(-100) + v70
					v84 = int32(10)
					v85 = base.I32_div_u_s(v83, v84)
					v95 = int32(0)
					__sv10, __sv10__h = base.Simd_p_i8x16_splat(v72)
					__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(1), v72*v74+v77)
					__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), v85)
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), v85*v74+v83)
					__sv6, __sv6__h = base.Simd_p_i8x16_add(__sv7, __sv7__h, 0x3030303030303030, 0x3030303030303030)
					base.Simd_p_v128_store32_lane(m, v30, v95, v95, __sv6, __sv6__h)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 7, 1))) = uint8(v68)
					v102 = base.I32_div_u_s(v98, v84)
					v103 = int32(48)
					v104 = v102 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))) = uint8(v104)
					v110 = v98 + v102*v74 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 1))) = uint8(v110)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
					v113 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 1))) = uint8(v113)
					v116 = base.I32_div_u_s(v112, v84)
					v118 = v116 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 1))) = uint8(v118)
					v124 = v112 + v116*v74 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 9, 1))) = uint8(v124)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v127 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 13, 1))) = uint8(v127)
					v130 = base.I32_div_u_s(v126, v84)
					v132 = v130 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 11, 1))) = uint8(v132)
					v138 = v126 + v130*v74 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))) = uint8(v138)
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
					v144 = base.I32_div_u_s(v140, v84)
					v146 = v144 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 14, 1))) = uint8(v146)
					v152 = v140 + v144*v74 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 15, 1))) = uint8(v152)
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 19, 1))) = uint8(v95)
					v158 = base.I32_div_u_s(v154, v84)
					v160 = v158 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 17, 1))) = uint8(v160)
					v166 = v154 + v158*v74 + v103
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 18, 1))) = uint8(v166)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 304, 4)))
					v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v173 = m.ExcPending
					if v173 != 0 {
						return int32(0)
					} else {
						if v172 != 0 {
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							v176 = v174 + int32(19)
							v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))))
							v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v172)<<(uint(int32(3))%32))), 18548192, 8)))
							v183 = base.I64_div_s(v177, v182)
							v184 = base.I32_wrap_i64(v183)
							if v172&int32(1) == int32(0) {
								v200 = v184
								v201 = v172
							} else {
								v190 = int32(10)
								v191 = base.I32_div_u_s(v184, v190)
								v196 = v184 - v191*v190 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 0, 1))) = uint8(v196)
								v200 = v191
								v201 = v172 - int32(1)
							}
							if v172 != int32(1) {
								v204 = v200
								v207 = v201
								for {
									v213 = v207 + v174
									v216 = int32(10)
									v217 = base.I32_div_u_s(v204, v216)
									v219 = base.I32_rem_u_s(v217, v216)
									v220 = int32(48)
									v221 = v219 | v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(18))), 0, 1))) = uint8(v221)
									v229 = v204 - v217*v216 | v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(19))), 0, 1))) = uint8(v229)
									v232 = base.I32_div_u_s(v204, int32(100))
									v233 = int32(2)
									if v233 < v207 {
										v204 = v232
										v207 = v207 - v233
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v246 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v246)
							v249 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 1, 1))) = uint8(v249)
						} else {
						}
						v262 = l1
						m.G0 = v12 + int32(48)
						return v262
					}
				}
			}
		}
	}
}
func F__ZN15Field_varstring15print_key_valueEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 444, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 == int32(18519724) {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			if v11 == int32(1) {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
				v17 = v15
			} else {
				v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
				v17 = v16
			}
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 444, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				F__ZN6String15append_semi_hexEPKcjPK15charset_info_st(m, l1, v10+v11, v17, v20)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l1)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN15Field_varstring7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v7 == int32(1) {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v12 = v10
	} else {
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
		v12 = v11
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
	if v14 == int32(1) {
		v17 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v17)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		F_my_free(m, v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v6 + v7
			return l2
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v6 + v7
		return l2
	}
}
