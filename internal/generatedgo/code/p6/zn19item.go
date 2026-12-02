package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Item_func_benchmark18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v7 = v5 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v7)
	return int32(0)
}
func F__ZN19Item_func_collation7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v14, v11)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v30 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v24, v25, int32(18519836), v27, v8+int32(12))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return l1
			}
		}
	}
}
func F__ZN19Item_func_dimension7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	v5 = int64(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(0)
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v14, l0+int32(128))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int64(0)
	} else {
		if v19 == int32(0) {
			v46 = v12
			v47 = v5
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v46)
			m.G0 = v8 + int32(32)
			return v47
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 74, 1))))
			if v27 != 0 {
				v46 = v12
				v47 = v5
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v46)
				m.G0 = v8 + int32(32)
				return v47
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
				v32 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v8+int32(16), v30, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int64(0)
				} else {
					if v32 == int32(0) {
						v46 = v12
						v47 = v5
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v46)
						m.G0 = v8 + int32(32)
						return v47
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 44, 4)))
						v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) int32)(m, v32, v8+int32(28), v8+int32(12))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int64(0)
						} else {
							v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))))
							v46 = v42
							v47 = v44
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v46)
							m.G0 = v8 + int32(32)
							return v47
						}
					}
				}
			}
		}
	}
}
func F__ZN19Item_func_inet_ntoa7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v134 int32
	_ = v134
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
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
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, v23)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 74, 1))))
		v35 = base.B2i32(base.Ui64(int64(4294967295)) < base.Ui64(v26)) | v34
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
		v37 = int32(0)
		if v35&int32(1) == v37 {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
			v46 = int32(46)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 15, 1))) = uint8(v46)
			v50 = base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(24)) % 64)))
			v51 = int32(255)
			v53 = int32(100)
			v54 = base.I32_div_u_s(v50&v51, v53)
			v55 = int32(48)
			v56 = v54 | v55
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 1))) = uint8(v56)
			v58 = base.I32_wrap_i64(v26)
			v60 = v58 & v51
			v62 = base.I32_div_u_s(v60, v53)
			v66 = base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(8)) % 64)))
			v68 = v66 & v51
			v70 = base.I32_div_u_s(v68, v53)
			v71 = int32(1)
			v75 = base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(16)) % 64)))
			v77 = v75 & v51
			v79 = base.I32_div_u_s(v77, v53)
			v80 = int32(2)
			v82 = int32(3)
			__sv4, __sv4__h = base.Simd_p_i8x16_splat(v62)
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v71, v70)
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, v80, v79)
			__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, v82, v54)
			__sv8, __sv8__h = base.Simd_p_i32x4_splat(v58)
			__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v71, v66)
			__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v80, v75)
			__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v82, v50)
			v97, v97__h = base.Simd_p_fx852(m, __sv1, __sv1__h, 0xffffff9cffffff9c, 0xffffff9cffffff9c, __sv5, __sv5__h, 0xff000000ff, 0xffffffff000000ff)
			v99 = base.Simd_p_i32x4_extract_lane(v97, v97__h, v82)
			v101 = base.I32_div_u_s(v99, int32(10))
			v103 = v101 + v55
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 13, 1))) = uint8(v103)
			v109 = v101*int32(246) + v99 + v55
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))) = uint8(v109)
			v112 = v20 + int32(16)
			v134 = int32(31)
			__sv12, __sv12__h = base.Simd_p_i32x4_splat(base.B2i32(base.Ui32(v60) < base.Ui32(v53)))
			__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v71, base.B2i32(base.Ui32(v68) < base.Ui32(v53)))
			__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v80, base.B2i32(base.Ui32(v77) < base.Ui32(v53)))
			__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v82, base.B2i32(base.Ui64(v26) < base.Ui64(int64(1677721600))))
			v138, v138__h, v139, v139__h = base.Simd_p_fx853(m, 0x200000002, 0x200000002, 0x300000003, 0x300000003, v97, v97__h, 0xa0000000a, 0xa0000000a, 0x400000004, 0x400000004, __sv9, __sv9__h)
			v146 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+base.Simd_p_i32x4_extract_lane(v139, v139__h, v82), base.Simd_p_i32x4_extract_lane(v138, v138__h, v82), int32(18519836))
			mBase = m.M
			v147 = m.ExcPending
			if v147 != 0 {
				return int32(0)
			} else {
				v148 = int32(2)
				v149 = base.Simd_p_i32x4_extract_lane(v97, v97__h, v148)
				v151 = base.I32_div_u_s(v149, int32(10))
				v155 = int32(48)
				v156 = v151*int32(246) + v149 + v155
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))) = uint8(v156)
				v159 = v151 + v155
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 13, 1))) = uint8(v159)
				v162 = v79 | v155
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 1))) = uint8(v162)
				v170 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+base.Simd_p_i32x4_extract_lane(v139, v139__h, v148), base.Simd_p_i32x4_extract_lane(v138, v138__h, v148), int32(18519836))
				mBase = m.M
				v171 = m.ExcPending
				if v171 != 0 {
					return int32(0)
				} else {
					v172 = int32(1)
					v173 = base.Simd_p_i32x4_extract_lane(v97, v97__h, v172)
					v175 = base.I32_div_u_s(v173, int32(10))
					v179 = int32(48)
					v180 = v175*int32(246) + v173 + v179
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))) = uint8(v180)
					v183 = v175 + v179
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 13, 1))) = uint8(v183)
					v186 = v70 | v179
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 1))) = uint8(v186)
					v194 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+base.Simd_p_i32x4_extract_lane(v139, v139__h, v172), base.Simd_p_i32x4_extract_lane(v138, v138__h, v172), int32(18519836))
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						return int32(0)
					} else {
						v196 = int32(0)
						v197 = base.Simd_p_i32x4_extract_lane(v97, v97__h, v196)
						v199 = base.I32_div_u_s(v197, int32(10))
						v203 = int32(48)
						v204 = v199*int32(246) + v197 + v203
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))) = uint8(v204)
						v207 = v199 + v203
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 13, 1))) = uint8(v207)
						v210 = v62 | v203
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 1))) = uint8(v210)
						v220 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+base.Simd_p_i32x4_extract_lane(v139, v139__h, v196), base.Simd_p_i32x4_extract_lane(v138, v138__h, v196)-int32(1), int32(18519836))
						mBase = m.M
						v221 = m.ExcPending
						if v221 != 0 {
							return int32(0)
						} else {
							v223 = l1
							m.G0 = v20 + int32(16)
							return v223
						}
					}
				}
			}
		} else {
			v223 = v37
			m.G0 = v20 + int32(16)
			return v223
		}
	}
}
func F__ZN19Item_func_to_numberD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16688536)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN19Item_func_xpath_sumD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16701784)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN19Item_str_ascii_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_(m, l0, l1, l0+int32(128))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN19Item_sum_last_valueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	v4 = int32(0)
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 160, 4))) = v6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4))) = v6 + int32(148)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v35 = v33 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v35)
	v37 = int32(0)
	v38 = F__current_thd(m)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2320, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4))) = v41 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4)))
	v46 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4))) = v45 | v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 122, 1))) = uint8(v37)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))))
	v57 = v53&int32(65523) | v46
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(17583560)
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 172, 4))) = int32(18767576)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 2))) = uint16(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 176, 4))) = v66
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(17588456)
	if v75&int32(4096) != 0 {
		v82 = int32(223)
	} else {
		v82 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v82
	return v6
}
