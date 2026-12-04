package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v13 = base.B2i32(v11 < int32(0))
	if v11 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l3 != 0 {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v38 = int32(42)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v38)
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v40)
	return
L3:
	;
	v14 = v10
	goto L5
L4:
	;
	v14 = v11
	goto L5
L5:
	;
	if v14 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v11 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
	if v23 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v18 = v17
	goto L11
L10:
	;
	v18 = l1
	goto L11
L11:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v19 == int32(42) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v26 = v22
	goto L15
L14:
	;
	v26 = v23
	goto L15
L15:
	;
	if v26 != int32(1) {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v23 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v32 = v29
	goto L19
L18:
	;
	v32 = l2
	goto L19
L19:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v33 != int32(42) {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L2
L21:
	;
	v91 = int32(42)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v91)
	v93 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v93)
	return
L22:
	;
	if v14 != v26 {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if int32(0) <= v11 {
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v11 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v46 = v43
	goto L28
L27:
	;
	v46 = l1
	goto L28
L28:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v23 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v50 = v47
	goto L31
L30:
	;
	v50 = l2
	goto L31
L31:
	;
	v51 = int32(0)
	if v14 == v51 {
		v75 = v51
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v75 != 0 {
		goto L21
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	v56 = v46
	v57 = v50
	v58 = v14
	goto L35
L35:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v62 == v63 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v75 = v62 - v63
	goto L33
L37:
	;
	v65 = int32(1)
	v70 = v58 - v65
	if v70 != 0 {
		v56 = v56 + v65
		v57 = v57 + v65
		v58 = v70
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v75 = v51
	goto L33
L41:
	;
	goto L24
L42:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v80
	v82 = int32(8)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 0, 4))) = v86
	return
L43:
	;
	goto L44
L44:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, l0, v88, v10)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return
L46:
	;
	return
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v109 float32
	_ = v109
	var v111 int32
	_ = v111
	var v114 float32
	_ = v114
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 float32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v280 int32
	_ = v280
	v4 = int32(0)
	v13 = m.G0
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v15 = base.I32_wrap_i64(v14)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if v17 == v4 {
		v91 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v269
	return
L2:
	;
	v98 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v22 = int32(1)
	v25 = base.I32_popcnt(v17)
	if base.Ui32(v25) <= base.Ui32(v22) {
		v30 = (v17 - v22) & v15
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v30<<(uint(int32(2))%32))), 0, 4)))
	if v34 == int32(0) {
		v91 = v30
		goto L2
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(v15) < base.Ui32(v17) {
		v30 = v15
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v29 = base.I32_rem_u_s(v15, v17)
	v30 = v29
	goto L4
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v37 == int32(0) {
		v91 = v30
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v25) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v45 = v37
	goto L12
L10:
	;
	goto L11
L11:
	;
	v65 = v37
	goto L21
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v15 != v56 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v91 = v30
	goto L2
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v63 != 0 {
		v45 = v63
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if v56&(v17-int32(1)) != v30 {
		v91 = v30
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
	if v60 != v14 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v269 = v45
	v280 = int32(0)
	goto L1
L20:
	;
	goto L13
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v15 != v76 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v91 = v30
	goto L2
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v85 != 0 {
		v65 = v85
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v17) <= base.Ui32(v76) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 8)))
	if v82 != v14 {
		goto L23
	} else {
		goto L31
	}
L27:
	;
	v79 = base.I32_rem_u_s(v76, v17)
	v80 = v79
	goto L29
L28:
	;
	v80 = v76
	goto L29
L29:
	;
	if v80 != v30 {
		v91 = v30
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v269 = v65
	v280 = int32(0)
	goto L1
L32:
	;
	goto L22
L33:
	;
	return
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v15
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v101
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8))) = v104
	v109 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, 27587224, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587220, 0, 4)))
	v114 = base.F32_convert_i32_u(v111 + int32(1))
	if v17 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v220 = v217 << (uint(int32(2)) % 32)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v222)), 0, 4)))
	if v224 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L36:
	;
	if base.F32_lt(base.F32_mul(v109, base.F32_convert_i32_u(v17)), v114) == int32(0) {
		v216 = v17
		v217 = v91
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L41
L39:
	;
	goto L38
L40:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	v209 = v207 - int32(1)
	if v207&v209 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L41:
	;
	v121 = int32(1)
	v131 = base.B2i32(v17&(v17-v121) != int32(0)) | base.B2i32(base.Ui32(v17) < base.Ui32(int32(3))) | v17<<(uint(v121)%32)
	v134 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v114, v109)))
	if base.Ui32(v134) < base.Ui32(v131) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L40
L43:
	;
	v187 = int32(m.ExcTag)
	v188 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	if v98 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if base.Ui32(v146) <= base.Ui32(v148) {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	v136 = v131
	goto L47
L46:
	;
	v136 = v134
	goto L47
L47:
	;
	if v136 == int32(1) {
		v146 = int32(2)
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v136&(v136-int32(1)) == int32(0) {
		v146 = v136
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v144 = F__ZNSt3__212__next_primeEm(m, v136)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v146 = v144
	goto L44
L51:
	;
	if base.Ui32(v148) <= base.Ui32(v146) {
		goto L40
	} else {
		goto L54
	}
L52:
	;
	v180 = v146
	goto L53
L53:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm(m, v180)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L43
	} else {
		goto L67
	}
L54:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587220, 0, 4)))
	v155 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, 27587224, 0, 4)))
	v158 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v152), v155)))
	if base.Ui32(v148) < base.Ui32(int32(3)) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32(v176) < base.Ui32(v146) {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v174 = F__ZNSt3__212__next_primeEm(m, v158)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L43
	} else {
		goto L62
	}
L57:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v148)) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v164 = int32(1)
	if base.Ui32(v158) < base.Ui32(int32(2)) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v173 = v158
	goto L61
L60:
	;
	v173 = v164 << (uint(int32(32)-base.I32_clz(v158-v164)) % 32)
	goto L61
L61:
	;
	v176 = v173
	goto L55
L62:
	;
	v176 = v174
	goto L55
L63:
	;
	v178 = v146
	goto L65
L64:
	;
	v178 = v176
	goto L65
L65:
	;
	if base.Ui32(v148) <= base.Ui32(v178) {
		goto L40
	} else {
		goto L66
	}
L66:
	;
	v180 = v178
	goto L53
L67:
	;
	goto L42
L68:
	;
	{
		m.ExcTag = uint32(v187)
		m.ExcVals[0] = uint64(v188)
		m.ExcPending = 1
	}
	goto L33
L69:
	;
	F_dlfree(m, v98)
	mBase = m.M
	goto L68
L70:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v194 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v198 = F_malloc_usable_size(m, v98)
	mBase = m.M
	v201 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v198))
	goto L69
L72:
	;
	v216 = v207
	v217 = v15 & v209
	goto L35
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v15) < base.Ui32(v207) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v216 = v207
	v217 = v15
	goto L35
L76:
	;
	goto L77
L77:
	;
	v215 = base.I32_rem_u_s(v15, v207)
	v216 = v207
	v217 = v215
	goto L35
L78:
	;
	v261 = int32(27587220)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587220, 0, 4)))
	v264 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587220, 0, 4))) = v263 + v264
	v269 = v98
	v280 = v264
	goto L1
L79:
	;
	v227 = int32(27587216)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587216, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587216, 0, 4))) = v98
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v220)), 0, 4))) = v227
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v237 == int32(0) {
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v98
	goto L78
L82:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v242 = v216 - int32(1)
	if v216&v242 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v249<<(uint(int32(2))%32))), 0, 4))) = v98
	goto L78
L84:
	;
	v249 = v240 & v242
	goto L83
L85:
	;
	goto L86
L86:
	;
	if base.Ui32(v240) < base.Ui32(v216) {
		v249 = v240
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v248 = base.I32_rem_u_s(v240, v216)
	v249 = v248
	goto L83
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v141 float32
	_ = v141
	var v142 int32
	_ = v142
	var v145 float32
	_ = v145
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 float32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int64
	_ = v230
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	v5 = int32(0)
	v14 = m.G0
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v17 = int32(1540483477)
	v18 = base.I32_wrap_i64(v15) * v17
	v19 = int32(24)
	v32 = base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(int64(32))%64))) * v17
	v38 = ((int32(base.Ui32(v18)>>(uint(v19)%32))^v18)*v17^int32(-561034072))*v17 ^ (int32(base.Ui32(v32)>>(uint(v19)%32))^v32)*v17
	v43 = (int32(base.Ui32(v38)>>(uint(int32(13))%32)) ^ v38) * v17
	v46 = int32(base.Ui32(v43)>>(uint(int32(15))%32)) ^ v43
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v47 == v5 {
		v124 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v291
	return
L2:
	;
	v131 = F__Znwm(m, int32(24))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v51 = int32(1)
	v54 = base.I32_popcnt(v47)
	if base.Ui32(v54) <= base.Ui32(v51) {
		v59 = v46 & (v47 - v51)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v59<<(uint(int32(2))%32))), 0, 4)))
	if v63 == int32(0) {
		v124 = v59
		goto L2
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(v46) < base.Ui32(v47) {
		v59 = v46
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v58 = base.I32_rem_u_s(v46, v47)
	v59 = v58
	goto L4
L7:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v66 == int32(0) {
		v124 = v59
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v54) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v75 = v66
	goto L12
L10:
	;
	goto L11
L11:
	;
	v96 = v66
	goto L21
L12:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v46 != v86 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v124 = v59
	goto L2
L14:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v93 != 0 {
		v75 = v93
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if v86&(v47-int32(1)) != v59 {
		v124 = v59
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
	if v90 != v15 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v291 = v75
	v302 = int32(0)
	goto L1
L20:
	;
	goto L13
L21:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v46 != v107 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v124 = v59
	goto L2
L23:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v116 != 0 {
		v96 = v116
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v47) <= base.Ui32(v107) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 8)))
	if v113 != v15 {
		goto L23
	} else {
		goto L31
	}
L27:
	;
	v110 = base.I32_rem_u_s(v107, v47)
	v111 = v110
	goto L29
L28:
	;
	v111 = v107
	goto L29
L29:
	;
	if v111 != v59 {
		v124 = v59
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v291 = v96
	v302 = int32(0)
	goto L1
L32:
	;
	goto L22
L33:
	;
	return
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8))) = v137
	v141 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v145 = base.F32_convert_i32_u(v142 + int32(1))
	if v47 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v251 = v248 + v247<<(uint(int32(2))%32)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v252 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L36:
	;
	if base.F32_lt(base.F32_mul(v141, base.F32_convert_i32_u(v47)), v145) == int32(0) {
		v245 = v47
		v247 = v124
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L41
L39:
	;
	goto L38
L40:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v237 = v235 - int32(1)
	if v235&v237 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L41:
	;
	v152 = int32(1)
	v162 = base.B2i32(v47&(v47-v152) != int32(0)) | base.B2i32(base.Ui32(v47) < base.Ui32(int32(3))) | v47<<(uint(v152)%32)
	v165 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v145, v141)))
	if base.Ui32(v165) < base.Ui32(v162) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L40
L43:
	;
	v216 = int32(m.ExcTag)
	v217 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	if v131 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L44:
	;
	if base.Ui32(v179) <= base.Ui32(v178) {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v167 = v162
	goto L47
L46:
	;
	v167 = v165
	goto L47
L47:
	;
	if v167 == int32(1) {
		v178 = v47
		v179 = int32(2)
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v167&(v167-int32(1)) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v178 = v47
	v179 = v167
	goto L44
L50:
	;
	goto L51
L51:
	;
	v175 = F__ZNSt3__212__next_primeEm(m, v167)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v178 = v177
	v179 = v175
	goto L44
L53:
	;
	if base.Ui32(v178) <= base.Ui32(v179) {
		goto L40
	} else {
		goto L56
	}
L54:
	;
	v210 = v179
	goto L55
L55:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m, l1, v210)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L43
	} else {
		goto L69
	}
L56:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v184 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v187 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v182), v184)))
	if base.Ui32(v178) < base.Ui32(int32(3)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if base.Ui32(v205) < base.Ui32(v179) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v203 = F__ZNSt3__212__next_primeEm(m, v187)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L43
	} else {
		goto L64
	}
L59:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v178)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v193 = int32(1)
	if base.Ui32(v187) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v202 = v187
	goto L63
L62:
	;
	v202 = v193 << (uint(int32(32)-base.I32_clz(v187-v193)) % 32)
	goto L63
L63:
	;
	v205 = v202
	goto L57
L64:
	;
	v205 = v203
	goto L57
L65:
	;
	v207 = v179
	goto L67
L66:
	;
	v207 = v205
	goto L67
L67:
	;
	if base.Ui32(v178) <= base.Ui32(v207) {
		goto L40
	} else {
		goto L68
	}
L68:
	;
	v210 = v207
	goto L55
L69:
	;
	goto L42
L70:
	;
	{
		m.ExcTag = uint32(v216)
		m.ExcVals[0] = uint64(v217)
		m.ExcPending = 1
	}
	goto L33
L71:
	;
	F_dlfree(m, v131)
	mBase = m.M
	goto L70
L72:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v223 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v227 = F_malloc_usable_size(m, v131)
	mBase = m.M
	v230 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v227))
	goto L71
L74:
	;
	v245 = v235
	v247 = v46 & v237
	goto L35
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v46) < base.Ui32(v235) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v245 = v235
	v247 = v46
	goto L35
L78:
	;
	goto L79
L79:
	;
	v243 = base.I32_rem_u_s(v46, v235)
	v245 = v235
	v247 = v243
	goto L35
L80:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v285 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v284 + v285
	v291 = v131
	v302 = v285
	goto L1
L81:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v255
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l1 + int32(8)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v261 == int32(0) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v131
	goto L80
L84:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	v266 = v245 - int32(1)
	if v245&v266 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273<<(uint(int32(2))%32))), 0, 4))) = v131
	goto L80
L86:
	;
	v273 = v264 & v266
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v264) < base.Ui32(v245) {
		v273 = v264
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v272 = base.I32_rem_u_s(v264, v245)
	v273 = v272
	goto L85
}
