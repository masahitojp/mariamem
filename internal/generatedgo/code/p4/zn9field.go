package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Field_bit10cmp_offsetEl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v78
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if base.Ui32(v7+v10) <= base.Ui32(int32(8)) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v51 = int32(0)
	if v50 == v51 {
		v75 = v51
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v37 = int32(255)
	v43 = v35&v37 - v34&int32(base.Ui32(v36)>>(uint(v10)%32))&v37
	if v43 != 0 {
		v78 = v43
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v14 = int32(-1)
	v17 = v14<<(uint(v7)%32) ^ v14
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8)), 0, 1))))
	v34 = v17
	v35 = v17 & int32(base.Ui32(v9)>>(uint(v10)%32))
	v36 = v21
	goto L5
L7:
	;
	goto L8
L8:
	;
	v22 = int32(-1)
	v25 = v22<<(uint(v7)%32) ^ v22
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8)), 0, 2))))
	v34 = v25
	v35 = v25 & int32(base.Ui32(v26<<(uint(int32(8))%32)|v9)>>(uint(v10)%32))
	v36 = v33
	goto L5
L9:
	;
	goto L4
L10:
	;
	v78 = v75
	goto L1
L11:
	;
	goto L10
L12:
	;
	v56 = v48
	v57 = l1 + v48
	v58 = v50
	goto L13
L13:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v62 == v63 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v75 = v62 - v63
	goto L11
L15:
	;
	v65 = int32(1)
	v70 = v58 - v65
	if v70 != 0 {
		v56 = v56 + v65
		v57 = v57 + v65
		v58 = v70
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v75 = v51
	goto L11
}
func F__ZN9Field_bit13new_key_fieldEP11st_mem_rootP5TABLEPhjS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	v7 = l6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 376, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, base.B2i32(v8 == l2))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
		} else {
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = l3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 102, 1))) = uint8(v7)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l3
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			if v24 == v18 {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l3 + int32(1)
			}
		}
		return v12
	}
}
func F__ZN9Field_bit7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v27 int32
	_ = v27
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if base.Ui32(v13) <= base.Ui32(int32(7)) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = v21
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, l0)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v47 = base.I32_wrap_i64(v26)
					v56 = int32(8)
					v63 = int32(0)
					__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(56)) % 64))))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(48))%64))))
					__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(40))%64))))
					__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(32))%64))))
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v47)>>(uint(int32(24))%32)))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v47)>>(uint(int32(16))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v47)>>(uint(v56)%32)))
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v47)
					base.Simd_p_v128_store64_lane(m, v8, v56, v63, __sv1, __sv1__h)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v65 != 0 {
						v68 = base.B2i32(base.Ui32(v23) <= base.Ui32(v65))
					} else {
						v68 = v63
					}
					if v68 == int32(0) {
						v73 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v23)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v23 != 0 {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								base.MemoryCopy(m, v75, v8-v23+int32(16), v23)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v23
							m.G0 = v8 + int32(16)
							return l1
						}
					} else {
						if v23 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							base.MemoryCopy(m, v75, v8-v23+int32(16), v23)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v23
						m.G0 = v8 + int32(16)
						return l1
					}
				}
			}
		} else {
			v23 = int32(8)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, l0)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v47 = base.I32_wrap_i64(v26)
				v56 = int32(8)
				v63 = int32(0)
				__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(56)) % 64))))
				__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(48))%64))))
				__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(40))%64))))
				__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(32))%64))))
				__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v47)>>(uint(int32(24))%32)))
				__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v47)>>(uint(int32(16))%32)))
				__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v47)>>(uint(v56)%32)))
				__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v47)
				base.Simd_p_v128_store64_lane(m, v8, v56, v63, __sv9, __sv9__h)
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v65 != 0 {
					v68 = base.B2i32(base.Ui32(v23) <= base.Ui32(v65))
				} else {
					v68 = v63
				}
				if v68 == int32(0) {
					v73 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v23)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v23 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							base.MemoryCopy(m, v75, v8-v23+int32(16), v23)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v23
						m.G0 = v8 + int32(16)
						return l1
					}
				} else {
					if v23 != 0 {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						base.MemoryCopy(m, v75, v8-v23+int32(16), v23)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v23
					m.G0 = v8 + int32(16)
					return l1
				}
			}
		}
	}
}
func F__ZN9Field_int17val_str_from_longEP6Stringjil(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v10 = v8 + int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4)))
	v13 = v12 * l2
	if base.Ui32(v13) < base.Ui32(v10) {
		v15 = v10
	} else {
		v15 = v13
	}
	v17 = l1 + int32(4)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v15) <= base.Ui32(v18) {
		v21 = v18
	} else {
		v21 = int32(0)
	}
	if v21 == int32(0) {
		v24 = F__ZN13Binary_string10real_allocEm(m, v17, v15)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v29, v15, l3, l4)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v33
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v36 != int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v40 = v39 - v33
					if v40 <= int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					} else {
						v45 = F__ZN13Binary_string11realloc_rawEm(m, v17, v39+int32(1))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != 0 {
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v49 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39)), 0, 1))) = uint8(v49)
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v53 = v51 + v52
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v55 = v51 + v54
								if v54 == v49 {
								} else {
									if base.Ui32(v54) < base.Ui32(int32(16)) {
										v97 = v53
										v98 = v55
										v102 = v54
										v108 = v102 & int32(3)
										if v108 != 0 {
											v111 = v97
											v112 = v98
											v114 = v108
											for {
												v119 = int32(1)
												v120 = v111 - v119
												v122 = v112 - v119
												v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
												v126 = v114 - v119
												if v126 != 0 {
													v111 = v120
													v112 = v122
													v114 = v126
													continue
												} else {
													break
												}
												break
											}
											v127 = v120
											v128 = v122
											v132 = v102 & int32(-4)
										} else {
											v127 = v97
											v128 = v98
											v132 = v102
										}
										if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v137 = int32(4)
											v144 = v127 - v137
											v145 = v128 - v137
											v146 = v132
											for {
												v149 = int32(3)
												v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
												v155 = int32(2)
												v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
												v161 = int32(1)
												v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
												v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
												v169 = int32(4)
												v174 = v146 - v169
												if v174 != 0 {
													v144 = v144 - v169
													v145 = v145 - v169
													v146 = v174
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v53-v55) {
											v97 = v53
											v98 = v55
											v102 = v54
											v108 = v102 & int32(3)
											if v108 != 0 {
												v111 = v97
												v112 = v98
												v114 = v108
												for {
													v119 = int32(1)
													v120 = v111 - v119
													v122 = v112 - v119
													v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
													v126 = v114 - v119
													if v126 != 0 {
														v111 = v120
														v112 = v122
														v114 = v126
														continue
													} else {
														break
													}
													break
												}
												v127 = v120
												v128 = v122
												v132 = v102 & int32(-4)
											} else {
												v127 = v97
												v128 = v98
												v132 = v102
											}
											if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v137 = int32(4)
												v144 = v127 - v137
												v145 = v128 - v137
												v146 = v132
												for {
													v149 = int32(3)
													v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
													v155 = int32(2)
													v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
													v161 = int32(1)
													v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
													v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
													v169 = int32(4)
													v174 = v146 - v169
													if v174 != 0 {
														v144 = v144 - v169
														v145 = v145 - v169
														v146 = v174
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v68 = int32(16)
											v75 = v54 & int32(-16)
											v81 = v55 - v68
											v82 = v53 - v68
											v85 = v75
											for {
												v86 = int32(0)
												v87, v87__h = base.Simd_p_fx119(m, v81, v86, v82)
												v90 = int32(16)
												v95 = v85 - v90
												if v95 != 0 {
													v81 = v81 - v90
													v82 = v82 - v90
													v85 = v95
													continue
												} else {
													break
												}
												break
											}
											if v54 == v75 {
											} else {
												v97 = v53 - v75
												v98 = v55 - v75
												v102 = v54 & int32(15)
												v108 = v102 & int32(3)
												if v108 != 0 {
													v111 = v97
													v112 = v98
													v114 = v108
													for {
														v119 = int32(1)
														v120 = v111 - v119
														v122 = v112 - v119
														v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
														v126 = v114 - v119
														if v126 != 0 {
															v111 = v120
															v112 = v122
															v114 = v126
															continue
														} else {
															break
														}
														break
													}
													v127 = v120
													v128 = v122
													v132 = v102 & int32(-4)
												} else {
													v127 = v97
													v128 = v98
													v132 = v102
												}
												if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v137 = int32(4)
													v144 = v127 - v137
													v145 = v128 - v137
													v146 = v132
													for {
														v149 = int32(3)
														v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
														v155 = int32(2)
														v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
														v161 = int32(1)
														v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
														v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
														v169 = int32(4)
														v174 = v146 - v169
														if v174 != 0 {
															v144 = v144 - v169
															v145 = v145 - v169
															v146 = v174
															continue
														} else {
															break
														}
														break
													}
												}
											}
										}
									}
								}
								if v40 != 0 {
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryFill(m, v183, int32(48), v40)
								} else {
								}
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v186
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						}
					}
				}
			}
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
		v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v29, v15, l3, l4)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v33
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			if v36 != int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
				return l1
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v40 = v39 - v33
				if v40 <= int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v45 = F__ZN13Binary_string11realloc_rawEm(m, v17, v39+int32(1))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v49 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39)), 0, 1))) = uint8(v49)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v53 = v51 + v52
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v55 = v51 + v54
							if v54 == v49 {
							} else {
								if base.Ui32(v54) < base.Ui32(int32(16)) {
									v97 = v53
									v98 = v55
									v102 = v54
									v108 = v102 & int32(3)
									if v108 != 0 {
										v111 = v97
										v112 = v98
										v114 = v108
										for {
											v119 = int32(1)
											v120 = v111 - v119
											v122 = v112 - v119
											v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
											v126 = v114 - v119
											if v126 != 0 {
												v111 = v120
												v112 = v122
												v114 = v126
												continue
											} else {
												break
											}
											break
										}
										v127 = v120
										v128 = v122
										v132 = v102 & int32(-4)
									} else {
										v127 = v97
										v128 = v98
										v132 = v102
									}
									if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v137 = int32(4)
										v144 = v127 - v137
										v145 = v128 - v137
										v146 = v132
										for {
											v149 = int32(3)
											v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
											v155 = int32(2)
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
											v161 = int32(1)
											v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
											v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
											v169 = int32(4)
											v174 = v146 - v169
											if v174 != 0 {
												v144 = v144 - v169
												v145 = v145 - v169
												v146 = v174
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v53-v55) {
										v97 = v53
										v98 = v55
										v102 = v54
										v108 = v102 & int32(3)
										if v108 != 0 {
											v111 = v97
											v112 = v98
											v114 = v108
											for {
												v119 = int32(1)
												v120 = v111 - v119
												v122 = v112 - v119
												v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
												v126 = v114 - v119
												if v126 != 0 {
													v111 = v120
													v112 = v122
													v114 = v126
													continue
												} else {
													break
												}
												break
											}
											v127 = v120
											v128 = v122
											v132 = v102 & int32(-4)
										} else {
											v127 = v97
											v128 = v98
											v132 = v102
										}
										if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v137 = int32(4)
											v144 = v127 - v137
											v145 = v128 - v137
											v146 = v132
											for {
												v149 = int32(3)
												v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
												v155 = int32(2)
												v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
												v161 = int32(1)
												v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
												v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
												v169 = int32(4)
												v174 = v146 - v169
												if v174 != 0 {
													v144 = v144 - v169
													v145 = v145 - v169
													v146 = v174
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v68 = int32(16)
										v75 = v54 & int32(-16)
										v81 = v55 - v68
										v82 = v53 - v68
										v85 = v75
										for {
											v86 = int32(0)
											v87, v87__h = base.Simd_p_fx119(m, v81, v86, v82)
											v90 = int32(16)
											v95 = v85 - v90
											if v95 != 0 {
												v81 = v81 - v90
												v82 = v82 - v90
												v85 = v95
												continue
											} else {
												break
											}
											break
										}
										if v54 == v75 {
										} else {
											v97 = v53 - v75
											v98 = v55 - v75
											v102 = v54 & int32(15)
											v108 = v102 & int32(3)
											if v108 != 0 {
												v111 = v97
												v112 = v98
												v114 = v108
												for {
													v119 = int32(1)
													v120 = v111 - v119
													v122 = v112 - v119
													v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v123)
													v126 = v114 - v119
													if v126 != 0 {
														v111 = v120
														v112 = v122
														v114 = v126
														continue
													} else {
														break
													}
													break
												}
												v127 = v120
												v128 = v122
												v132 = v102 & int32(-4)
											} else {
												v127 = v97
												v128 = v98
												v132 = v102
											}
											if base.Ui32(v102-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v137 = int32(4)
												v144 = v127 - v137
												v145 = v128 - v137
												v146 = v132
												for {
													v149 = int32(3)
													v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v149)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v149)), 0, 1))) = uint8(v153)
													v155 = int32(2)
													v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v155)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v155)), 0, 1))) = uint8(v159)
													v161 = int32(1)
													v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v161)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v161)), 0, 1))) = uint8(v165)
													v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v167)
													v169 = int32(4)
													v174 = v146 - v169
													if v174 != 0 {
														v144 = v144 - v169
														v145 = v145 - v169
														v146 = v174
														continue
													} else {
														break
													}
													break
												}
											}
										}
									}
								}
							}
							if v40 != 0 {
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								base.MemoryFill(m, v183, int32(48), v40)
							} else {
							}
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v186
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					}
				}
			}
		}
	}
}
func F__ZN9Field_num13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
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
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		m.T0[v4].(func(*base.Module, int32, int32, int32))(m, l1, v5, v8)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN9Field_str15pos_in_intervalEP5FieldS1_(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 float64
	_ = v33
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 584, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return float64(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 444, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return float64(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return float64(0)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return float64(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return float64(0)
					} else {
						v33 = F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j(m, v13, v7+v15, v19, v7+v21, v25, v7+v27, v31)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return float64(0)
						} else {
							return v33
						}
					}
				}
			}
		}
	}
}
