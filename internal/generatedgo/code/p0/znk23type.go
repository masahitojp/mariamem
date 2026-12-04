package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Type_handler_int_result13Item_val_boolEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
	v6 = v4 & int32(65503)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v6)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v4)
		return base.B2i32(v10 != int64(0))
	}
}
func F__ZNK23Type_handler_int_result18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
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
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 212, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v12&int32(1) != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v15 == int32(1) {
				v18 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v18)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				return
			} else {
				v22 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v22)
				v26 = l1 + v22
				v28 = int64(base.Ui64(v9) >> (uint(int64(16)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 1))) = uint8(v28)
				v37 = base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(56))%64))) ^ (v11^int32(-1))<<(uint(int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v37)
				v39 = base.I32_wrap_i64(v9)
				v40 = int32(8)
				v46 = v39<<(uint(v40)%32) | int32(base.Ui32(v39&int32(65280))>>(uint(v40)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 2))) = uint16(v46)
				v55 = int32(1)
				v67 = int32(0)
				__sv4, __sv4__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v9) >> (uint(int64(48)) % 64))))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v55, base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(40))%64))))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(32))%64))))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v39)>>(uint(int32(24))%32)))
				base.Simd_p_v128_store32_lane(m, v26, v55, v67, __sv1, __sv1__h)
				return
			}
		} else {
			v26 = l1
			v28 = int64(base.Ui64(v9) >> (uint(int64(16)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 1))) = uint8(v28)
			v37 = base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(56))%64))) ^ (v11^int32(-1))<<(uint(int32(7))%32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v37)
			v39 = base.I32_wrap_i64(v9)
			v40 = int32(8)
			v46 = v39<<(uint(v40)%32) | int32(base.Ui32(v39&int32(65280))>>(uint(v40)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 2))) = uint16(v46)
			v55 = int32(1)
			v67 = int32(0)
			__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v9) >> (uint(int64(48)) % 64))))
			__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v55, base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(40))%64))))
			__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(32))%64))))
			__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v39)>>(uint(int32(24))%32)))
			base.Simd_p_v128_store32_lane(m, v26, v55, v67, __sv5, __sv5__h)
			return
		}
	}
}
func F__ZNK23Type_handler_int_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32 int32
	_ = v32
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
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v57 int32
	_ = v57
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v174 int32
	_ = v174
	var v178 int64
	_ = v178
	var v183 int32
	_ = v183
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	v12 = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v12
	if l6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 88, 4))))
	v174 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 2))) = uint16(v174)
	v178 = v173 * base.I64_extend_i32_u(v172)
	if base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(int64(32))%64))) != 0 {
		goto L31
	} else {
		goto L32
	}
L2:
	;
	v15 = int32(0)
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
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(v160)
	v163 = v12
	v172 = int32(1)
	goto L1
L5:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))) = uint8(base.B2i32(v97 != v105))
	v110 = v105
	v114 = l5
	v115 = l6
	goto L16
L6:
	;
	v20 = l6 & int32(-4)
	v21 = l5
	v22 = v20
	v28, v28__h = 0x0, 0x0
	goto L9
L7:
	;
	v68 = v15
	v69 = v15
	goto L8
L8:
	;
	v80 = l5 + v69<<(uint(int32(2))%32)
	v81 = v68
	v83 = l6 - v69
	goto L13
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(12))), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	v36 = int32(4)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v36)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v40 = int32(10)
	v41, v41__h = base.Simd_p_v128_load8_splat(m, v39, v40)
	v44, v44__h = base.Simd_p_v128_load8_lane(m, v38, v40, int32(1), v41, v41__h)
	v47, v47__h = base.Simd_p_v128_load8_lane(m, v35, v40, int32(2), v44, v44__h)
	v50, v50__h = base.Simd_p_v128_load8_lane(m, v32, v40, int32(3), v47, v47__h)
	v53, v53__h = base.Simd_p_fx201(m, v28, v28__h, v50, v50__h)
	v57 = v22 - v36
	if v57 != 0 {
		v21 = v21 + int32(16)
		v22 = v57
		v28, v28__h = v53, v53__h
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v60, v60__h = base.Simd_p_fx96(m, v53, v53__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v60, v60__h)
	v65 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v20 == l6 {
		v97 = v65
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	v68 = v65
	v69 = v20
	goto L8
L13:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 10, 1))))
	v91 = v81 + v90
	v95 = v83 - int32(1)
	if v95 != 0 {
		v80 = v80 + int32(4)
		v81 = v91
		v83 = v95
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v97 = v91
	goto L5
L15:
	;
	goto L14
L16:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v120)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))))
	v163 = v153
	v172 = v148&int32(65535) + (v156 ^ int32(1))
	goto L1
L18:
	;
	return int32(0)
L19:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 2))))
	if v127 != int32(39) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v131 = v127
	goto L22
L21:
	;
	v131 = int32(0)
	goto L22
L22:
	;
	if base.Ui32(v110&int32(65535)) < base.Ui32((v123-v131)&int32(65535)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	v148 = v110
	goto L25
L25:
	;
	v152 = v115 - int32(1)
	if v152 != 0 {
		v110 = v148
		v114 = v114 + int32(4)
		v115 = v152
		goto L16
	} else {
		goto L30
	}
L26:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 2))))
	if v141 != int32(39) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v145 = v141
	goto L29
L28:
	;
	v145 = int32(0)
	goto L29
L29:
	;
	v148 = v139 - v145
	goto L25
L30:
	;
	goto L17
L31:
	;
	v183 = int32(-1)
	goto L33
L32:
	;
	v183 = base.I32_wrap_i64(v178)
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v183
	return int32(0)
}
func F__ZNK23Type_handler_int_result34Item_func_round_fix_length_and_decEP15Item_func_round(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	if v4 != 0 {
		v8 = v4 + int32(4)
	} else {
		v8 = int32(0)
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		F__ZN15Item_func_round11fix_arg_intEPK12Type_handlerPK19Type_std_attributesb(m, l1, l0, v8, base.B2i32(v11 == int32(8)))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK23Type_handler_int_result35Item_func_hybrid_field_type_val_intEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 880, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		return v5
	}
}
func F__ZNK23Type_handler_newdecimal16show_binlog_typeERK11Conv_sourceRK5FieldP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v17 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(base.Ui32(v17) >> (uint(int32(8)) % 32))
	v25 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v14, v13, v12, int32(8883026), v10)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v25
		m.G0 = v10 + int32(16)
		return
	}
}
func F__ZNK23Type_handler_newdecimal25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int64
	_ = v50
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	v9 = m.G0
	v11 = F_alloc_root(m, l2, int32(152))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
			if v23 != 0 {
				v28 = int32(1) << (uint(v25) % 32)
			} else {
				v28 = int32(0)
			}
			v30 = v28 & int32(255)
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 1))))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
			v37 = int32(base.Ui32(v33&int32(4)) >> (uint(int32(2)) % 32))
			v40 = int32(0)
			v41 = base.B2i32(v33&int32(1) == v40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v40
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16040584)
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v50
			v52, v52__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(40), v52, v52__h)
			base.Simd_p_v128_store(m, v11, int32(56), v52, v52__h)
			base.Simd_p_v128_store(m, v11, int32(72), v52, v52__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 103, 1))) = uint8(v40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 102, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 89, 1))) = uint8(v40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v31)
			base.Simd_p_v128_store(m, v11, int32(116), v52, v52__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = v40
			v74 = base.B2i32(v23 == v40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v74
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 139, 1))) = uint8(v41)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 138, 1))) = uint8(v37)
			v78 = int32(38)
			if base.Ui32(v78) <= base.Ui32(v32) {
				v81 = v78
			} else {
				v81 = v32
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 2))) = uint16(v81)
			v83 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v83
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 2))) = uint16(v83)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v83
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(8953159)
			if v37|v41 != 0 {
				if v37 != 0 {
					v96 = v74 | int32(64)
				} else {
					v96 = v74
				}
				if v33&int32(1) == v40 {
					v99 = v96 | int32(32)
				} else {
					v99 = v96
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = v99
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16949432)
			v105 = int32(1)
			v113 = v22&int32(65535) - base.B2i32(v32 != int32(0)) - (v41 ^ v105)
			if v113 <= v105 {
				v116 = v105
			} else {
				v116 = v113
			}
			v118 = v116 & int32(65535)
			if base.Ui32(int32(65)) <= base.Ui32(v118) {
				v121 = int32(65)
			} else {
				v121 = v118
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 2))) = uint16(v121)
			v123 = F_decimal_bin_size(m, v121, v81)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 4))) = v123
		} else {
		}
		return v11
	}
}
