package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK27Type_handler_decimal_result12is_supertypeERK19Type_std_attributesRK21Type_extra_attributesPK12Type_handlerS2_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	v7 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v10 != v16 {
				v35 = v7
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
				if v19 == int32(1) {
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
					if v22 != int32(1) {
						v35 = v7
					} else {
						v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
						v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))))
						if base.Ui32(v25) < base.Ui32(v26) {
							v35 = v7
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
							v35 = base.B2i32(base.Ui32(v28) <= base.Ui32(v29-base.B2i32(v19 != v30)))
						}
					}
				} else {
					v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
					v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))))
					if base.Ui32(v25) < base.Ui32(v26) {
						v35 = v7
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
						v35 = base.B2i32(base.Ui32(v28) <= base.Ui32(v29-base.B2i32(v19 != v30)))
					}
				}
			}
			return v35
		}
	}
}
func F__ZNK27Type_handler_decimal_result25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v6 + int32(-36)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 220, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, l2, v6+int32(-56))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v23&int32(1) != 0 {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v26 == int32(1) {
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v29)
				v47 = v29
				m.G0 = v8 - int32(-64)
				return v47
			} else {
				v32 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v32)
				v36 = l1 + v32
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
				v43 = F__ZNK10my_decimal9to_binaryEPhitj(m, v19, v36, v37-base.B2i32(v38 != int32(0)), v38, int32(30))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					v47 = v45
					m.G0 = v8 - int32(-64)
					return v47
				}
			}
		} else {
			v36 = l1
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
			v43 = F__ZNK10my_decimal9to_binaryEPhitj(m, v19, v36, v37-base.B2i32(v38 != int32(0)), v38, int32(30))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				v47 = v45
				m.G0 = v8 - int32(-64)
				return v47
			}
		}
	}
}
func F__ZNK27Type_handler_decimal_result30Item_val_int_unsigned_typecastEP4Item(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	v10 = F__ZN4VDecC2EP4Item(m, v4+int32(-60), l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		if v14 != 0 {
			v16 = F__ZNK10my_decimal11to_longlongEb(m, v14, int32(1))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int64(0)
			} else {
				v19 = v16
				m.G0 = v6 - int32(-64)
				return v19
			}
		} else {
			v19 = int64(0)
			m.G0 = v6 - int32(-64)
			return v19
		}
	}
}
func F__ZNK27Type_handler_decimal_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v191 int32
	_ = v191
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	if l6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v258)
	v267 = int32(65)
	v269 = v258 & int32(65535)
	v270 = v265 + v269
	if base.Ui32(v267) <= base.Ui32(v270) {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	v10 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(l6) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18522012)
	v251 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(v251)
	v253 = int32(0)
	v257 = v253
	v258 = v253
	v265 = v253
	goto L1
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18522012)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(base.B2i32(v93 == l6))
	v107 = l5
	v108 = l6
	v110 = int32(0)
	goto L16
L6:
	;
	v15 = l6 & int32(-4)
	v16 = l5
	v18 = v15
	v23, v23__h = 0x0, 0x0
	goto L9
L7:
	;
	v64 = v10
	v65 = v10
	goto L8
L8:
	;
	v75 = l5 + v65<<(uint(int32(2))%32)
	v76 = l6 - v65
	v77 = v64
	goto L13
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(12))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4)))
	v31 = int32(4)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v35 = int32(10)
	v36, v36__h = base.Simd_p_v128_load8_splat(m, v34, v35)
	v39, v39__h = base.Simd_p_v128_load8_lane(m, v33, v35, int32(1), v36, v36__h)
	v42, v42__h = base.Simd_p_v128_load8_lane(m, v30, v35, int32(2), v39, v39__h)
	v45, v45__h = base.Simd_p_v128_load8_lane(m, v27, v35, int32(3), v42, v42__h)
	v48, v48__h = base.Simd_p_fx201(m, v23, v23__h, v45, v45__h)
	v52 = v18 - v31
	if v52 != 0 {
		v16 = v16 + int32(16)
		v18 = v52
		v23, v23__h = v48, v48__h
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v55, v55__h = base.Simd_p_fx96(m, v48, v48__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v55, v55__h)
	v60 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v15 == l6 {
		v93 = v60
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	v64 = v60
	v65 = v15
	goto L8
L13:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 10, 1))))
	v86 = v77 + v85
	v90 = v76 - int32(1)
	if v90 != 0 {
		v75 = v75 + int32(4)
		v76 = v90
		v77 = v86
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v93 = v86
	goto L5
L15:
	;
	goto L14
L16:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v118)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if base.Ui32(int32(4)) <= base.Ui32(l6) {
		goto L32
	} else {
		goto L33
	}
L18:
	;
	return int32(0)
L19:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 2))))
	if v125 != int32(39) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v129 = v125
	goto L22
L21:
	;
	v129 = int32(0)
	goto L22
L22:
	;
	if base.Ui32(v110&int32(65535)) < base.Ui32((v121-v129)&int32(65535)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	v146 = v110
	goto L25
L25:
	;
	v150 = v108 - int32(1)
	if v150 != 0 {
		v107 = v107 + int32(4)
		v108 = v150
		v110 = v146
		goto L16
	} else {
		goto L30
	}
L26:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 2))))
	if v139 != int32(39) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v143 = v139
	goto L29
L28:
	;
	v143 = int32(0)
	goto L29
L29:
	;
	v146 = v137 - v143
	goto L25
L30:
	;
	goto L17
L31:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))))
	v257 = v242 ^ int32(1)
	v258 = v235
	v265 = v146 & int32(65535)
	goto L1
L32:
	;
	v156 = l6 & int32(-4)
	v157 = l5
	v159 = v156
	v164, v164__h = 0x0, 0x0
	goto L35
L33:
	;
	v203 = int32(0)
	v209 = int32(0)
	goto L34
L34:
	;
	v214 = l5 + v209<<(uint(int32(2))%32)
	v215 = l6 - v209
	v216 = v203
	goto L39
L35:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(12))), 0, 4)))
	v169 = int32(8)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v169)), 0, 4)))
	v172 = int32(4)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v172)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v177, v177__h = base.Simd_p_v128_load16_splat(m, v175, v169)
	v180, v180__h = base.Simd_p_v128_load16_lane(m, v174, v169, int32(1), v177, v177__h)
	v183, v183__h = base.Simd_p_v128_load16_lane(m, v171, v169, int32(2), v180, v180__h)
	v186, v186__h = base.Simd_p_v128_load16_lane(m, v168, v169, int32(3), v183, v183__h)
	v187, v187__h = base.Simd_p_i16x8_max_u(v164, v164__h, v186, v186__h)
	v191 = v159 - v172
	if v191 != 0 {
		v157 = v157 + int32(16)
		v159 = v191
		v164, v164__h = v187, v187__h
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v194, v194__h = base.Simd_p_fx606(m, v187, v187__h)
	__sv2, __sv2__h = base.Simd_p_fx607(m, v194, v194__h)
	v199 = base.Simd_p_i16x8_extract_lane_u(__sv2, __sv2__h, int32(0))
	if l6 == v156 {
		v235 = v199
		goto L31
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v203 = v199
	v209 = v156
	goto L34
L39:
	;
	v224 = v216 & int32(65535)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 2))))
	if base.Ui32(v226) < base.Ui32(v224) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v235 = v228
	goto L31
L41:
	;
	v228 = v224
	goto L43
L42:
	;
	v228 = v226
	goto L43
L43:
	;
	v232 = v215 - int32(1)
	if v232 != 0 {
		v214 = v214 + int32(4)
		v215 = v232
		v216 = v228
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	v273 = v267
	goto L47
L46:
	;
	v273 = v270
	goto L47
L47:
	;
	v274 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v273 + base.B2i32(v269 != v274) + v257&base.B2i32(v270 != v274)
	return v274
}
