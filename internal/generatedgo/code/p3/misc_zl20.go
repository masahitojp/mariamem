package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZL20assoc_array_tree_cmpPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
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
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 240, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(15) {
			if l1 != 0 {
				v15 = l1 + int32(4)
			} else {
				v15 = int32(0)
			}
			if l2 != 0 {
				v19 = l2 + int32(4)
			} else {
				v19 = int32(0)
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 444, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v15, v19, v22)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return v24
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 268, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, l0, v27, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				return v31
			}
		}
	}
}
func F__ZL20calc_distance_cosinePfS_m(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 float64
	_ = v22
	var v23 float64
	_ = v23
	var v24 float64
	_ = v24
	var v30 float32
	_ = v30
	var v31 float32
	_ = v31
	var v35 int32
	_ = v35
	var v37 float32
	_ = v37
	var v40 float32
	_ = v40
	var v43 float64
	_ = v43
	var v49 float64
	_ = v49
	var v55 float64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 float64
	_ = v67
	var v68 float64
	_ = v68
	var v69 float64
	_ = v69
	var v75 float32
	_ = v75
	var v76 float32
	_ = v76
	var v89 float64
	_ = v89
	var v90 float64
	_ = v90
	var v91 float64
	_ = v91
	var v112 float64
	_ = v112
	v4 = float64(0)
	if l2 != 0 {
		if l2 == int32(1) {
			v64 = l0
			v65 = l1
			v67 = v4
			v68 = v4
			v69 = v4
			v75 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
			v76 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
			v89 = base.F64_add(v67, base.F64_promote_f32(base.F32_mul(v76, v76)))
			v90 = base.F64_add(v68, base.F64_promote_f32(base.F32_mul(v75, v75)))
			v91 = base.F64_add(v69, base.F64_promote_f32(base.F32_mul(v75, v76)))
		} else {
			v19 = l0
			v20 = l1
			v21 = l2 & int32(-2)
			v22 = v4
			v23 = v4
			v24 = v4
			for {
				v30 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v31 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v35 = int32(4)
				v37 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v35)), 0, 4)))
				v40 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v35)), 0, 4)))
				v43 = base.F64_add(base.F64_add(v24, base.F64_promote_f32(base.F32_mul(v30, v31))), base.F64_promote_f32(base.F32_mul(v37, v40)))
				v49 = base.F64_add(base.F64_add(v22, base.F64_promote_f32(base.F32_mul(v31, v31))), base.F64_promote_f32(base.F32_mul(v40, v40)))
				v55 = base.F64_add(base.F64_add(v23, base.F64_promote_f32(base.F32_mul(v30, v30))), base.F64_promote_f32(base.F32_mul(v37, v37)))
				v56 = int32(8)
				v57 = v20 + v56
				v59 = v19 + v56
				v61 = v21 - int32(2)
				if v61 != 0 {
					v19 = v59
					v20 = v57
					v21 = v61
					v22 = v49
					v23 = v55
					v24 = v43
					continue
				} else {
					break
				}
				break
			}
			if l2&int32(1) == int32(0) {
				v89 = v49
				v90 = v55
				v91 = v43
			} else {
				v64 = v59
				v65 = v57
				v67 = v49
				v68 = v55
				v69 = v43
				v75 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
				v76 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				v89 = base.F64_add(v67, base.F64_promote_f32(base.F32_mul(v76, v76)))
				v90 = base.F64_add(v68, base.F64_promote_f32(base.F32_mul(v75, v75)))
				v91 = base.F64_add(v69, base.F64_promote_f32(base.F32_mul(v75, v76)))
			}
		}
		v112 = base.F64_div(v91, base.F64_sqrt(base.F64_mul(v90, v89)))
	} else {
		v112 = math.Float64frombits(uint64(0x7ff8000000000000))
	}
	return base.F64_sub(float64(1), v112)
}
func F__ZL20check_directed_cycleP3THDP9table_posS2_jj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	v9 = m.G0
	v11 = v9 - int32(352)
	m.G0 = v11
	v14 = F__Z19check_stack_overrunP3THDlPh(m, l0, int32(16000))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(352)
	return v48
L2:
	;
	return int32(0)
L3:
	;
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v48 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v20 = l3 + int32(1)
	if base.Ui32(l4) <= base.Ui32(v20) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v48 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v25 = l1 + int32(8)
	goto L10
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v35 = base.B2i32(v33 != int32(0))
	if l2 == v33 {
		v48 = v35
		goto L1
	} else {
		goto L12
	}
L11:
	;
	v48 = v35
	goto L1
L12:
	;
	if v33 == int32(0) {
		v48 = v35
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v39 = F__ZL20check_directed_cycleP3THDP9table_posS2_jj(m, l0, v33, l2, v20, l4)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	if v39 == int32(0) {
		v25 = v32
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
}
func F__ZL20check_list_constantsP3THDP14partition_info(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v186 int64
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v316 int32
	_ = v316
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v3
	v17 = l1 + int32(16)
	v20 = v3
	v21 = v3
	v22 = v3
	v23 = v17
	goto L4
L1:
	;
	return v316
L2:
	;
	v316 = int32(1)
	goto L1
L3:
	;
	v289 = int32(0)
	F_my_error(m, int32(1495), v289, v289)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L14
	} else {
		goto L61
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 90, 1))))
	if v33 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v54 = v52 * int32(20)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 1))))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	if v22&int32(1) != 0 {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	v42 = v22
	goto L8
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	v44 = v21 + v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v44
	v47 = v20 + int32(1)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v47) < base.Ui32(v48) {
		v20 = v47
		v21 = v44
		v22 = v42
		v23 = v31
		goto L4
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 356, 4))) = v20
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 383, 1))) = uint8(v39)
	v42 = v39
	goto L8
L10:
	;
	goto L5
L11:
	;
	v57 = v54
	goto L13
L12:
	;
	v57 = int32(16)
	goto L13
L13:
	;
	v60 = v57 * (v44 + int32(1))
	v61 = F_alloc_root(m, v51, v60)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v61 == int32(0) {
		v316 = int32(1)
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v60 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	base.MemoryFill(m, v61, int32(0), v60)
	goto L19
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v61
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 1))))
	if v70 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v232 = int32(0)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v233 == v232 {
		v316 = v232
		goto L1
	} else {
		goto L50
	}
L21:
	;
	v77 = v61
	v78 = int32(0)
	v81 = v17
	goto L24
L22:
	;
	goto L23
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 10, 1))))
	v141 = int32(0)
	v147 = v141
	v149 = v141
	v150 = v17
	goto L39
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 92, 1))))
	if v89 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v231 = int32(10972)
	goto L20
L26:
	;
	v133 = v78 + int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v133) < base.Ui32(v134) {
		v77 = v122
		v78 = v133
		v81 = v87
		goto L24
	} else {
		goto L38
	}
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v92 - int32(1)
	v122 = v77
	goto L26
L28:
	;
	goto L29
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
	v99 = v96
	v100 = v77
	goto L30
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v110 == int32(0) {
		v122 = v100
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
	v114 = F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj(m, l1, l0, v110, v78)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	if v114 != 0 {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	if v57 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	base.MemoryCopy(m, v100, v113, v57)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v99 = v118
	v100 = v100 + v54
	goto L30
L38:
	;
	goto L25
L39:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 1))))
	if v158 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v231 = int32(10973)
	goto L20
L41:
	;
	v214 = v147 + int32(1)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v214) < base.Ui32(v215) {
		v147 = v214
		v149 = v206
		v150 = v156
		goto L39
	} else {
		goto L49
	}
L42:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v161 - int32(1)
	v206 = v149
	goto L41
L43:
	;
	goto L44
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4)))
	if v166 == int32(0) {
		v206 = v149
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v173 = v149 << (uint(int32(4)) % 32)
	v174 = v166
	v176 = v165
	v177 = v149
	goto L46
L46:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v173)), 0, 8))) = v186 ^ v138<<(uint(int64(63))%64)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v173+int32(8))), 0, 4))) = v147
	v197 = v177 + int32(1)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	if v199 != 0 {
		v173 = v173 + int32(16)
		v174 = v199
		v176 = v198
		v177 = v197
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v206 = v197
	goto L41
L48:
	;
	goto L47
L49:
	;
	goto L40
L50:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	F_my_qsort(m, v236, v233, v57, v231)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L14
	} else {
		goto L51
	}
L51:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if base.Ui32(v239) < base.Ui32(int32(2)) {
		v316 = v232
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v244 = v52 * int32(20)
	v249 = v244
	v250 = v242
	v252 = int32(16)
	v253 = int32(1)
	goto L53
L53:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 1))))
	if v261 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v316 = v232
	goto L1
L55:
	;
	v262 = v249
	goto L57
L56:
	;
	v262 = v252
	goto L57
L57:
	;
	v263 = v260 + v262
	v264 = m.T0[v231].(func(*base.Module, int32, int32) int32)(m, v263, v250)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L14
	} else {
		goto L58
	}
L58:
	;
	if v264 == int32(0) {
		goto L3
	} else {
		goto L59
	}
L59:
	;
	v272 = v253 + int32(1)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if base.Ui32(v272) < base.Ui32(v273) {
		v249 = v249 + v244
		v250 = v263
		v252 = v252 + int32(16)
		v253 = v272
		goto L53
	} else {
		goto L60
	}
L60:
	;
	goto L54
L61:
	;
	goto L2
}
func F__ZL20evaluate_join_recordP4JOINP13st_join_tablei(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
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
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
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
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v245 int64
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252, v252__h uint64
	_, _ = v252, v252__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v288 int32
	_ = v288
	if int32(0) < l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16248, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4)))
	if v16 == int32(5) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(-1)
L5:
	;
	goto L6
L6:
	;
	if l2 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 543, 1))))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10404, 4)))
	if v28 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	return v288
L11:
	;
	v288 = int32(0)
	goto L10
L12:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16248, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 688, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 64, 4))) = v269 + int32(1)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	m.T0[v273].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L20
	} else {
		goto L85
	}
L13:
	;
	v251 = int32(10096)
	base.Simd_p_fx578(m, v48, 0x1, 0x1)
	goto L12
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10632, 4)))
	if v31 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	F__ZN3THD17send_kill_messageEv(m, v14)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L20
	} else {
		goto L84
	}
L17:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v14+int32(10624), int32(0))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = v40 + int64(1)
	if v25 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	return int32(0)
L21:
	;
	goto L19
L22:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 8))) = v60 + int64(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v65 == int32(0) {
		v179 = int32(1)
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16248, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 556, 4)))
	if v50 == int32(5) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(-1)
L27:
	;
	goto L28
L28:
	;
	if v46 == int32(0) {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	goto L24
L30:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	v183 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 720, 1))) = uint8(v183)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 684, 4)))
	if v185 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L31:
	;
	v73 = v65
	goto L32
L32:
	;
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 48, 1))) = uint8(v77)
	if base.Ui32(v73) <= base.Ui32(l1) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v179 = v159
	goto L30
L34:
	;
	v85 = v73
	v87 = v77
	goto L37
L35:
	;
	v159 = v77
	goto L36
L36:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4)))
	if v162 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L37:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 557, 1))))
	if v91 != int32(1) {
		v113 = v91
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v159 = v149
	goto L36
L39:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 20, 4)))
	if v119 == int32(0) {
		v149 = v87
		goto L46
	} else {
		goto L47
	}
L40:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4)))
	if v94 == int32(0) {
		v113 = v91
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v99 = v94
	goto L42
L42:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 48, 1))))
	if v106 != int32(1) {
		v113 = v106
		goto L39
	} else {
		goto L44
	}
L43:
	;
	v113 = v106
	goto L39
L44:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 56, 4)))
	if v109 != 0 {
		v99 = v109
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v151 = v85 + int32(824)
	if base.Ui32(v151) <= base.Ui32(l1) {
		v85 = v151
		v87 = v149
		goto L37
	} else {
		goto L57
	}
L47:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32) int32)(m, v119)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L20
	} else {
		goto L48
	}
L48:
	;
	v126 = int32(0)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16248, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 556, 4)))
	if base.B2i32(v124 == v126)&base.B2i32(v130 != int32(5)) == v126 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v130 != int32(5) {
		v149 = v87
		goto L46
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if l1 == v85 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	return int32(-1)
L53:
	;
	v141 = int32(0)
	if v113 == v141 {
		v149 = v141
		goto L46
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v85
	return v113
L56:
	;
	return int32(1)
L57:
	;
	goto L38
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = int32(0)
	v179 = v159
	goto L30
L59:
	;
	goto L60
L60:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 52, 4)))
	v169 = base.B2i32(v168 == l1)
	if v168 == l1 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v170 = v162
	goto L63
L62:
	;
	v170 = int32(0)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v170
	if v169&v159 != 0 {
		v73 = v162
		goto L32
	} else {
		goto L64
	}
L64:
	;
	goto L33
L65:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v205 = int32(10096)
	base.Simd_p_fx578(m, v204, 0x1, 0x1)
	if v203 == int32(0) {
		goto L12
	} else {
		goto L74
	}
L66:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 4)))
	if v198 != 0 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	if v179 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v192 = F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD(m, v185, v191)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L20
	} else {
		goto L69
	}
L69:
	;
	if v192 == int32(-1) {
		v288 = int32(-1)
		goto L10
	} else {
		goto L70
	}
L70:
	;
	v201 = v182
	v203 = base.B2i32(v192 != int32(1))
	goto L65
L71:
	;
	v199 = v198
	goto L73
L72:
	;
	v199 = v182
	goto L73
L73:
	;
	v201 = v199
	v203 = v179
	goto L65
L74:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+int32(824), int32(0))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L20
	} else {
		goto L75
	}
L75:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 16248, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 688, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 64, 4)))
	v223 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 64, 4))) = v222 + v223
	if base.Ui32(v223) < base.Ui32(v217) {
		v288 = v217
		goto L10
	} else {
		goto L76
	}
L76:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	if base.Ui32(v201) < base.Ui32(v228) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v201
	v231 = v201
	goto L79
L78:
	;
	v231 = v228
	goto L79
L79:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 16248, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 556, 4)))
	if v235 == int32(5) {
		v288 = int32(-1)
		goto L10
	} else {
		goto L80
	}
L80:
	;
	if base.Ui32(v231) < base.Ui32(l1) {
		v288 = int32(0)
		goto L10
	} else {
		goto L81
	}
L81:
	;
	v240 = int32(1)
	if v27&v240 == int32(0) {
		goto L11
	} else {
		goto L82
	}
L82:
	;
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	if v26 == v245 {
		goto L11
	} else {
		goto L83
	}
L83:
	;
	v288 = v240
	goto L10
L84:
	;
	return int32(-2)
L85:
	;
	goto L11
}
func F__ZL20fix_net_read_timeoutP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	if l2 != int32(2) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2172, 4)))
		F_my_net_set_read_timeout(m, l1+int32(576), v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL20fts_index_cache_initP10ib_alloc_tP17fts_index_cache_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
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
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v8 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v8
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v11 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759736), int32(8702557), int32(546))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v14 = F__Z16ib_vector_createP10ib_alloc_tmm(m, l0, int32(16), int32(4))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v14
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					if v18 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						if v20 == int32(0) {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
							if v33 != 0 {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
								if v34 != 0 {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
									if v35 != 0 {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
										if v36 != 0 {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
											if v37 != 0 {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
												mBase = m.M
												v53 = m.ExcPending
												if v53 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												if v38 != 0 {
													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
													mBase = m.M
													v47 = m.ExcPending
													if v47 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
													if v39 != 0 {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
														mBase = m.M
														v53 = m.ExcPending
														if v53 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
														if v40 != 0 {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
															mBase = m.M
															v47 = m.ExcPending
															if v47 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
															if v41 != 0 {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759996), int32(8702557), int32(552))
																mBase = m.M
																v53 = m.ExcPending
																if v53 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
																if v42 != 0 {
																	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
																	mBase = m.M
																	v47 = m.ExcPending
																	if v47 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	return
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760030), int32(8702557), int32(553))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759790), int32(8702557), int32(540))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL20show_flushstatustimeP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(3)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	if l4 == int32(2) {
		v13 = int32(27402648)
	} else {
		v13 = l3
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9 - v14
	return int32(0)
}
func F__ZL20xa_trans_rolled_backP17XID_cache_element(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v5 - int32(1205) {
	case 0:
		v14 = int32(1613)
		v15 = int32(0)
		F_my_error(m, v14, v15, v15)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(3)
			return int32(1)
		}
	case 1, 2, 3, 4, 5, 6, 7:
		v14 = int32(1402)
		v15 = int32(0)
		F_my_error(m, v14, v15, v15)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(3)
			return int32(1)
		}
	case 8:
		v14 = int32(1614)
		v15 = int32(0)
		F_my_error(m, v14, v15, v15)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(3)
			return int32(1)
		}
	default:
		if v5 != 0 {
			v14 = int32(1402)
			v15 = int32(0)
			F_my_error(m, v14, v15, v15)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(3)
				return int32(1)
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			return base.B2i32(v8 == int32(3))
		}
	}
}
