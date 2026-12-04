package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v205 int32
	_ = v205
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = l1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v19 == int32(64) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(48)
	return
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v42 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v39, v16+int32(40), l2)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L13
	}
L4:
	;
	v27 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v22, v16+int32(8), v16+int32(16))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v36 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v31, v16+int32(8), v16+int32(16))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	if v27 == int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	if v36 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L3
L12:
	;
	v233 = int32(base.Ui32(v230) >> (uint(int32(3)) % 32))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	if base.Ui32(v234) <= base.Ui32(v233) {
		goto L56
	} else {
		goto L57
	}
L13:
	;
	if v42 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	v230 = v47
	goto L12
L15:
	;
	goto L16
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(24))), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(36))), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v62 = v58&int32(-8) + int32(8)
	v63 = v57 + v62
	if base.Ui32(v54) < base.Ui32(v63) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v67 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v50, v58+int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L7
	} else {
		goto L20
	}
L18:
	;
	v73 = v51
	v74 = v57
	v75 = v63
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(36))), 0, 4))) = v75
	v79 = v73 + v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v81 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(36))), 0, 4)))
	v73 = v67
	v74 = v71
	v75 = v71 + v62
	goto L19
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	base.MemoryCopy(m, v79, v82, v81)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v84
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v79)), 0, 1))) = uint8(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v49
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v95 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v90, v16+int32(40), v16+int32(28))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v98 = v16 + int32(28)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	if base.Ui32(v100) < base.Ui32(v101) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v230 = v49
	goto L12
L26:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v103
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v100 + int32(12)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v111 = v100 - v110
	v113 = base.I32_div_s(v111, int32(12))
	v115 = v113 + int32(1)
	if base.Ui32(v115) < base.Ui32(int32(357913942)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v121 = base.I32_div_s(v101-v110, int32(12))
	v123 = v121 << (uint(int32(1)) % 32)
	if base.Ui32(v115) < base.Ui32(v123) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L55
	}
L32:
	;
	v125 = v123
	goto L34
L33:
	;
	v125 = v115
	goto L34
L34:
	;
	if base.Ui32(int32(178956970)) <= base.Ui32(v121) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v128 = int32(357913941)
	goto L37
L36:
	;
	v128 = v125
	goto L37
L37:
	;
	if v128 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v129 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L7
	} else {
		goto L41
	}
L39:
	;
	v132 = int32(0)
	goto L40
L40:
	;
	v133 = v132 + v111
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v134
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8))) = v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v142 = base.I32_div_s(v138-v139, int32(-12))
	v143 = int32(12)
	v145 = v133 + v142*v143
	v147 = v133 + v143
	if v139 != v138 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v132 = v129
	goto L40
L42:
	;
	v154 = v145
	v156 = v139
	goto L45
L43:
	;
	v179 = v139
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v132 + v128*v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v145
	if v179 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = v165
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v167
	v169 = int32(12)
	v172 = v156 + v169
	if v172 != v138 {
		v154 = v154 + v169
		v156 = v172
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v179 = v174
	goto L44
L47:
	;
	goto L46
L48:
	;
	if v179 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v147
	goto L25
L51:
	;
	goto L50
L52:
	;
	F_dlfree(m, v179)
	mBase = m.M
	goto L51
L53:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v194 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v198 = F_malloc_usable_size(m, v179)
	mBase = m.M
	v201 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v198))
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	v240 = v234
	goto L59
L57:
	;
	goto L58
L58:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	v307 = v306 + v233
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	v313 = v308 | int32(1)<<(uint(v230&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v313)
	goto L1
L59:
	;
	if base.Ui32(v240) <= base.Ui32(v233) {
		v240 = v240 << (uint(int32(1)) % 32)
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(24))), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(36))), 0, 4)))
	v264 = (v240 + int32(7)) & int32(-8)
	v265 = v260 + v264
	if base.Ui32(v257) < base.Ui32(v265) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L60
L62:
	;
	if v240 != 0 {
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v268 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v253, v240)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L7
	} else {
		goto L66
	}
L64:
	;
	v276 = v260
	v277 = v254
	v278 = v265
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(36))), 0, 4))) = v278
	v286 = v276 + v277
	goto L62
L66:
	;
	if v268 == int32(0) {
		v286 = int32(0)
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(36))), 0, 4)))
	v276 = v274
	v277 = v268
	v278 = v274 + v264
	goto L65
L68:
	;
	base.MemoryFill(m, v286, int32(0), v240)
	goto L70
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v286
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	if v290 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	base.MemoryCopy(m, v286, v236, v290)
	goto L73
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v240
	goto L58
}
func F__ZL30get_next_partition_via_walkingP17st_partition_iter(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v61 int64
	_ = v61
	var v69 int32
	_ = v69
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v10 != v11 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v69
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = v10
	goto L5
L3:
	;
	goto L4
L4:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v61
	v69 = int32(-1)
	goto L1
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v19 + int64(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int64, int32) int32)(m, v15, v19, int32(base.Ui32(v24&int32(32))>>(uint(int32(5))%32)))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 320, 4)))
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v53 != v54 {
		v19 = v53
		goto L5
	} else {
		goto L18
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v69 = v52
	goto L1
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v35, v8+int32(12), v8)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	v45 = v35
	goto L13
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32) int32)(m, v45, v8+int32(12), v8)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	if v40 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v45 = v44
	goto L13
L16:
	;
	if v49 != 0 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	goto L6
}
func F__ZL30hton_ext_based_table_discoveryP10handlertonPK25st_mysql_const_lex_stringP9st_my_dirPNS_15discovered_listE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE(m, l2, v6, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZL30mach_read_next_much_compressedPPKh(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if int32(0) <= v8 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(1)
		return base.I64_extend_i32_u(v8) & int64(255)
	} else {
		if base.Ui32(v8) <= base.Ui32(int32(-65)) {
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(2)
			v24 = int32(8)
			return base.I64_extend_i32_u(v20<<(uint(v24)%32)|int32(base.Ui32(v20)>>(uint(v24)%32))) & int64(16383)
		} else {
			if base.Ui32(v8) <= base.Ui32(int32(-33)) {
				v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(2))), 0, 1))))
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(3)
				return v37 | base.I64_extend_i32_u(v38|v38<<(uint(int32(16))%32))&int64(2096896)
			} else {
				if base.Ui32(v8) <= base.Ui32(int32(-17)) {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(4)
					v57 = v52 & int32(-241)
					v63 = int32(8)
					return base.I64_extend_i32_u(int32(base.Ui32((v52^base.I32_rotr(v57, int32(16)))&int32(-16711936))>>(uint(v63)%32)) ^ base.I32_rotr(v57, v63))
				} else {
					if v8 == int32(-16) {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(5)
						v81 = int32(8)
						return base.I64_extend_i32_u(int32(base.Ui32((v72^base.I32_rotr(v72, int32(16)))&int32(-16711936))>>(uint(v81)%32)) ^ base.I32_rotr(v72, v81))
					} else {
						v89 = v7 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
						v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
						if int32(0) <= v91 {
							v151 = int32(1)
							v152 = v91 & int32(255)
						} else {
							if base.Ui32(v91) <= base.Ui32(int32(-65)) {
								v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))))
								v101 = int32(8)
								v151 = int32(2)
								v152 = (v100<<(uint(v101)%32) | int32(base.Ui32(v100)>>(uint(v101)%32))) & int32(16383)
							} else {
								if base.Ui32(v91) <= base.Ui32(int32(-33)) {
									v110 = int32(3)
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v110)), 0, 1))))
									v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 2))))
									v151 = v110
									v152 = v113 | (v114<<(uint(int32(16))%32)|v114)&int32(2096896)
								} else {
									if base.Ui32(v91) <= base.Ui32(int32(-17)) {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										v126 = v124 & int32(-241)
										v132 = int32(8)
										v151 = int32(4)
										v152 = int32(base.Ui32((v124^base.I32_rotr(v126, int32(16)))&int32(-16711936))>>(uint(v132)%32)) ^ base.I32_rotr(v126, v132)
									} else {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 4)))
										v144 = int32(8)
										v151 = int32(5)
										v152 = int32(base.Ui32((v138^base.I32_rotr(v138, int32(16)))&int32(-16711936))>>(uint(v144)%32)) ^ base.I32_rotr(v138, v144)
									}
								}
							}
						}
						v153 = v89 + v151
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v153
						v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
						if int32(0) <= v158 {
							v217 = int32(1)
							v218 = v158 & int32(255)
						} else {
							if base.Ui32(v158) <= base.Ui32(int32(-65)) {
								v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
								v168 = int32(8)
								v217 = int32(2)
								v218 = (v167<<(uint(v168)%32) | int32(base.Ui32(v167)>>(uint(v168)%32))) & int32(16383)
							} else {
								if base.Ui32(v158) <= base.Ui32(int32(-33)) {
									v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(2))), 0, 1))))
									v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
									v217 = int32(3)
									v218 = v180 | (v181<<(uint(int32(16))%32)|v181)&int32(2096896)
								} else {
									if base.Ui32(v158) <= base.Ui32(int32(-17)) {
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
										v193 = v191 & int32(-241)
										v199 = int32(8)
										v217 = int32(4)
										v218 = int32(base.Ui32((v191^base.I32_rotr(v193, int32(16)))&int32(-16711936))>>(uint(v199)%32)) ^ base.I32_rotr(v193, v199)
									} else {
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 1, 4)))
										v211 = int32(8)
										v217 = int32(5)
										v218 = int32(base.Ui32((v205^base.I32_rotr(v205, int32(16)))&int32(-16711936))>>(uint(v211)%32)) ^ base.I32_rotr(v205, v211)
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v153 + v217
						return base.I64_extend_i32_u(v152)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v218)
					}
				}
			}
		}
	}
}
func F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v102 int32
	_ = v102
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v263, v263__h uint64
	_, _ = v263, v263__h
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v273, v273__h uint64
	_, _ = v273, v273__h
	var v277 int32
	_ = v277
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v531 int32
	_ = v531
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v614 int32
	_ = v614
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if l3 != int32(base.Ui32(v25)>>(uint(int32(20))%32))&int32(1023) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	switch l5 - int32(1) {
	case 0:
		v171 = l0
		goto L22
	case 1:
		goto L24
	case 2:
		goto L23
	default:
		goto L25
	}
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v40 = int32(1023)
	v41 = int32(base.Ui32(v37)>>(uint(int32(10))%32)) & v40
	v43 = v37 & v40
	if base.Ui32(l3) < base.Ui32(v43) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
	v157 = v156
	goto L1
L5:
	;
	v157 = int32(base.Ui32(v146+int32(7)) >> (uint(int32(3)) % 32))
	goto L1
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v46 = v43 - l3
	if base.Ui32(int32(5)) <= base.Ui32(v46) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v146 = v41
	goto L8
L8:
	;
	goto L5
L9:
	;
	v56 = v46 & int32(3)
	if v56 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v112 = l3
	v113 = v41
	goto L11
L11:
	;
	v123 = v45 + v112*int32(12)
	v125 = v113
	v126 = v43 - v112
	goto L18
L12:
	;
	v58 = v56
	goto L14
L13:
	;
	v58 = int32(4)
	goto L14
L14:
	;
	v63 = v45 + l3*int32(12)
	v65 = v58 + l3 - v43
	v67, v67__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v41)
	goto L15
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(24))), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(12))), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v81 = int32(0)
	v98, v98__h = base.Simd_p_fx181(m, v80, v79, v76, v73, v67, v67__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v102 = v65 + int32(4)
	if v102 != 0 {
		v63 = v63 + int32(48)
		v65 = v102
		v67, v67__h = v98, v98__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v105, v105__h = base.Simd_p_fx96(m, v98, v98__h)
	v112 = l3 + (v46 - v58)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v105, v105__h)
	v113 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	goto L11
L17:
	;
	goto L16
L18:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v135 = int32(1)
	v139 = v125 + int32(base.Ui32(v132)>>(uint(int32(8))%32))&v135 - v135
	v143 = v126 - v135
	if v143 != 0 {
		v123 = v123 + int32(12)
		v125 = v139
		v126 = v143
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v146 = v139
	goto L8
L20:
	;
	goto L19
L21:
	;
	v410 = int32(1)
	v411 = v404 - v410
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v416 = int32(0)
	v423 = l4 - l3<<(uint(int32(3))%32)
	v426 = l2 + int32(6)
	v427 = v416
	v429 = v416
	v430 = v416
	v431 = v411 - v387
	v432 = v410
	v435 = int32(0)
	v437 = v411
	goto L45
L22:
	;
	v175 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171-int32(1))), 0, 1))))
	v177 = v175 & int32(255)
	if v175 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v171 = l0 - int32(5)
	goto L22
L24:
	;
	v385 = int32(2)
	v387 = v157
	v394 = l3
	v404 = l0 - int32(5)
	goto L21
L25:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 36, 4)))
	v385 = v161 << (uint(int32(1)) % 32) & int32(2)
	v387 = v157
	v394 = l3
	v404 = l0
	goto L21
L26:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171-int32(2))), 0, 1))))
	v189 = v177&int32(127) | v184<<(uint(int32(7))%32)
	v190 = int32(-2)
	goto L28
L27:
	;
	v189 = v177
	v190 = int32(-1)
	goto L28
L28:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v194 = int32(1023)
	v195 = int32(base.Ui32(v191)>>(uint(int32(10))%32)) & v194
	v196 = l3 + v189
	v198 = v196 + int32(1)
	v200 = v191 & v194
	if base.Ui32(v198) < base.Ui32(v200) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v205 = v200 + (v196 ^ int32(-1))
	if base.Ui32(v205) < base.Ui32(int32(5)) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v358 = v195
	goto L31
L31:
	;
	v385 = l5
	v387 = int32(base.Ui32(v358+int32(7)) >> (uint(int32(3)) % 32))
	v394 = v198
	v404 = v171 + v190
	goto L21
L32:
	;
	v320 = v202 + v298*int32(12)
	v321 = v293
	v323 = v200 - v298
	goto L42
L33:
	;
	v293 = v195
	v298 = v198
	goto L32
L34:
	;
	goto L35
L35:
	;
	v217 = v205 & int32(3)
	if v217 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v219 = v217
	goto L38
L37:
	;
	v219 = int32(4)
	goto L38
L38:
	;
	v220 = v205 - v219
	v228 = v196*int32(12) + v202 + int32(48)
	v229 = v220
	v235, v235__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v195)
	goto L39
L39:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228-int32(12))), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228-int32(24))), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228-int32(36))), 0, 4)))
	v256 = int32(0)
	v273, v273__h = base.Simd_p_fx181(m, v255, v252, v249, v246, v235, v235__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v277 = v229 - int32(4)
	if v277 != 0 {
		v228 = v228 + int32(48)
		v229 = v277
		v235, v235__h = v273, v273__h
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v280, v280__h = base.Simd_p_fx96(m, v273, v273__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v280, v280__h)
	v293 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	v298 = v198 + v220
	goto L32
L41:
	;
	goto L40
L42:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v342 = int32(1)
	v346 = v321 + int32(base.Ui32(v339)>>(uint(int32(8))%32))&v342 - v342
	v350 = v323 - v342
	if v350 != 0 {
		v320 = v320 + int32(12)
		v321 = v346
		v323 = v350
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v358 = v346
	goto L31
L44:
	;
	goto L43
L45:
	;
	if base.Ui32(v394) <= base.Ui32(v427) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v614 = v591 | (v589 ^ int32(-1) + l0) | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v614)
	return
L47:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 2))) = uint16(v586)
	v606 = v427 + int32(1)
	v607 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v606) < base.Ui32(v607) {
		v423 = v423 + int32(8)
		v426 = v426 + int32(2)
		v427 = v606
		v429 = v429 + int32(12)
		v430 = v588
		v431 = v589
		v432 = v590
		v435 = v591
		v437 = v593
		goto L45
	} else {
		goto L85
	}
L48:
	;
	if l4 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	v462 = v429 + v413
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4)))
	if v464&int32(256) != 0 {
		v485 = v432
		v486 = v437
		goto L57
	} else {
		goto L58
	}
L51:
	;
	v586 = v430 | int32(-16384)
	v588 = v430
	v589 = v431
	v590 = v432
	v591 = v435 | int32(8192)
	v593 = v437
	goto L47
L52:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	if v445 != 0 {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v429)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 12, 4)))
	if v453 != 0 {
		goto L51
	} else {
		goto L56
	}
L55:
	;
	v586 = v430&int32(16383) | int32(-32768)
	v588 = v430
	v589 = v431
	v590 = v432
	v591 = v435
	v593 = v437
	goto L47
L56:
	;
	v586 = v430&int32(16383) | int32(-32768)
	v588 = v430
	v589 = v431
	v590 = v432
	v591 = v435
	v593 = v437
	goto L47
L57:
	;
	v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+int32(8))), 0, 2))))
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+int32(10))), 0, 1))))
	v495 = v489 | v492<<(uint(int32(16))%32)
	if v495&int32(4190208) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	if v432&int32(255) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v472 = v437
	v473 = v432
	goto L61
L60:
	;
	v469 = int32(1)
	v472 = v437 - v469
	v473 = v469
	goto L61
L61:
	;
	v475 = v473 << (uint(int32(1)) % 32)
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	if v473&v476 == int32(0) {
		v485 = v475
		v486 = v472
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v586 = v430&int32(16383) | int32(-32768)
	v588 = v430
	v589 = v431
	v590 = v475
	v591 = v435
	v593 = v472
	goto L47
L63:
	;
	v585 = v579 + v430
	v586 = v585
	v588 = v585
	v589 = v578
	v590 = v485
	v591 = v435
	v593 = v486
	goto L47
L64:
	;
	v578 = v431
	v579 = int32(base.Ui32(v495)>>(uint(int32(12))%32)) & int32(1023)
	goto L63
L65:
	;
	v544 = v431 - int32(1)
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
	v547 = v545 & int32(255)
	if int32(0) <= v545 {
		v578 = v544
		v579 = v547
		goto L63
	} else {
		goto L82
	}
L66:
	;
	if base.Ui32(v410) < base.Ui32(v385) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+int32(4))), 0, 4)))
	v504 = v502 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v504) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v510 != 0 {
		goto L64
	} else {
		goto L81
	}
L69:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L79
	} else {
		goto L80
	}
L70:
	;
	v510 = int32(base.Ui32(v502)>>(uint(int32(8))%32)) & int32(65535)
	v512 = int32(1) << (uint(v504) % 32)
	if v512&int32(1868) != 0 {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	if v512&int32(22578) != 0 {
		goto L65
	} else {
		goto L72
	}
L72:
	;
	if v504 != int32(13) {
		goto L69
	} else {
		goto L73
	}
L73:
	;
	if v510 == int32(0) {
		goto L65
	} else {
		goto L74
	}
L74:
	;
	if v464&int32(1024) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v531 = int32(0)
	goto L77
L76:
	;
	v531 = (int32(base.Ui32(v502)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v502)>>(uint(int32(27))%32))) & int32(7)
	goto L77
L77:
	;
	if v531 != 0 {
		goto L65
	} else {
		goto L78
	}
L78:
	;
	goto L64
L79:
	;
	return
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	goto L65
L82:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 4, 4)))
	if v550&int32(16711680) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 1))))
	v559 = v547 << (uint(int32(8)) % 32)
	v563 = v557 | v559&int32(16128) + v430
	v565 = v559 & int32(16384)
	v586 = v563 | v565
	v588 = v563
	v589 = v431 - int32(2)
	v590 = v485
	v591 = v565 | v435
	v593 = v486
	goto L47
L84:
	;
	switch v550&int32(255) - int32(5) {
	case 0, 9:
		goto L83
	default:
		v578 = v544
		v579 = v547
		goto L63
	}
L85:
	;
	goto L46
}
func F__ZL30row_log_table_apply_delete_lowP10btr_pcur_tPKtP16mem_block_info_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(1), v14, v17, l1, int32(0), v12+int32(8), l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v25 = int32(0)
	goto L3
L3:
	;
	v28 = int32(0)
	v31 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v12+int32(12), v28, l0, int32(16), v28, l3)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L6
	}
L4:
	;
	return int32(0)
L5:
	;
	v25 = v21
	goto L3
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	m.G0 = v12 + int32(16)
	return v154
L8:
	;
	F__ZN5mtr_t6commitEv(m, l3)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L32
	}
L9:
	;
	F__ZN5mtr_t6commitEv(m, l3)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	if v36 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v45 = v36
	goto L12
L12:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 25, 1))))
	if v50&int32(8) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L7
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v57 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v25, v55, v45, l2, int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
	if v133 != 0 {
		v45 = v133
		goto L12
	} else {
		goto L31
	}
L17:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 688, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 160, 4))) = v59
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 712, 4))) = v59
	v76 = l3 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 176, 4))) = v76
	v79 = l3 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 164, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 172, 4))) = v76
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v85 = v83 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v85)
	goto L18
L18:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v88
	goto L21
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(17179869187)
	v100 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, l0, v57, int32(4), int32(42), l3)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v100
	if v100 != 0 {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	switch v103&(v105-int32(1)) - int32(99) {
	case 0, 2:
		goto L25
	default:
		goto L26
	}
L24:
	;
	v124 = int32(0)
	v127 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v12+int32(12), v124, l0, int32(16), v124, l3)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L4
	} else {
		goto L29
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(52)
	F__ZN5mtr_t6commitEv(m, l3)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L28
	}
L26:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 2))))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
	if base.Ui32(int32(base.Ui32(v112)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v111) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L7
L29:
	;
	F__ZN5mtr_t6commitEv(m, l3)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	goto L16
L31:
	;
	goto L13
L32:
	;
	goto L7
}
func F__ZL30row_log_table_apply_insert_lowP9que_thr_tPK8dtuple_tP16mem_block_info_tS5_P15row_merge_dup_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	v6 = int32(0)
	v10 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, l1, v6, l4, l3, v6)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = int32(10)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	v22 = F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t(m, int32(23), v15, l4, int32(base.Ui32(v16)>>(uint(v15)%32))&int32(1023), v10, int32(0), l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	return v82
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	if v25 == int32(0) {
		v82 = v6
		goto L3
	} else {
		goto L7
	}
L5:
	;
	return v22
L6:
	;
	switch v22 {
	case 0:
		goto L4
	default:
		goto L5
	case 9:
		v82 = v6
		goto L3
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v37 = base.B2i32(v28&int32(16320) != int32(64))
	v38 = v25
	goto L8
L8:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 25, 1))))
	if v40&int32(8) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v82 = int32(0)
	goto L3
L10:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	if v74 != 0 {
		v37 = v37 + int32(1)
		v38 = v74
		goto L8
	} else {
		goto L16
	}
L11:
	;
	v45 = int32(0)
	v47 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, l1, v45, v38, l3, v45)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v49 = int32(40)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v49)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v49)), 0, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 72, 8)))
	v56 = F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t(m, int32(23), int32(74), v38, l2, l3, v47, v55, l0)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v56 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v56 != int32(17) {
		v82 = v56
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v62 = int32(40)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1504, 4))) = v37
	return int32(17)
L16:
	;
	goto L9
}
func F__ZL31ddl_log_increment_phase_no_lockj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v19 = F_my_pread(m, v11, v13, v15, base.I64_extend_i32_u(l0*v15), int32(20))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
			if v25 != int32(2) {
				v68 = v2
				m.G0 = v8 + int32(16)
				return v68
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
				if base.Ui32(int32(17)) < base.Ui32(v28) {
					v68 = v2
					m.G0 = v8 + int32(16)
					return v68
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))))
					v34 = v32 + int32(1)
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16839824, 1))))
					if v35 <= base.I32_extend8_s(v34) {
						v38 = int32(-1)
					} else {
						v38 = v34
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))) = uint8(v38)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v38)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
					v54 = F_my_pwrite(m, v43, v8+int32(15), int32(1), base.I64_extend_i32_u(v48*l0+int32(2)), int32(20))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							v68 = int32(1)
							m.G0 = v8 + int32(16)
							return v68
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
							v59 = F_my_sync(m, v57, int32(16))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v59 != 0 {
									v68 = int32(1)
								} else {
									v68 = int32(0)
								}
								m.G0 = v8 + int32(16)
								return v68
							}
						}
					}
				}
			}
		} else {
			F__Z15sql_print_errorPKcz(m, int32(8452076), int32(0))
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				v68 = int32(1)
				m.G0 = v8 + int32(16)
				return v68
			}
		}
	}
}
func F__ZL31sequence_update_optimizer_costsP15OPTIMIZER_COSTS(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6, v6__h uint64
	_, _ = v6, v6__h
	v3, v3__h = 0x3eda2b3d55366c06, 0x3eda2b3d55366c06
	base.Simd_p_v128_store(m, l0, int32(56), v3, v3__h)
	v6, v6__h = 0x3eda2b3d55366c06, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v6, v6__h)
	base.Simd_p_v128_store(m, l0, int32(24), v3, v3__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(4528979917697084422)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
}
func F__ZL31substitute_for_best_equal_fieldP3THDP13st_join_tableP4ItemP10COND_EQUALPvb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int64
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v378 int32
	_ = v378
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v378
L2:
	;
	return int32(0)
L3:
	;
	if v20 == int32(11) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = l2 + int32(132)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 872, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 112, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L2
	} else {
		goto L85
	}
L7:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	if v128 != 0 {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	if v30 != int32(12) {
		v117 = l3
		goto L7
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	if v36 == int32(18586424) {
		v73 = v27
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v93 = l2 + int32(152)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v94 == int32(0) {
		v117 = v93
		goto L7
	} else {
		goto L18
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v73
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v86 = v78
	goto L10
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	if v36 == v39 {
		v73 = v27
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v48 = v36
	v50 = int32(1)
	goto L14
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v50
	if v55 == int32(18586424) {
		v86 = v39
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v73 = v48
	goto L11
L16:
	;
	if v55 != v39 {
		v48 = v55
		v50 = v50 + int32(1)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v103 = v94
	v104 = v86
	goto L19
L19:
	;
	F__ZN10Item_equal4sortEPFiP4ItemS1_PvES2_(m, v103, l4)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	v117 = v93
	goto L7
L21:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	if v113 != 0 {
		v103 = v113
		v104 = v112
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v137 = v128
	v138 = v127
	v142 = v127 + int32(4)
	goto L26
L24:
	;
	goto L25
L25:
	;
	if v30 != int32(12) {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	v144 = F__ZL31substitute_for_best_equal_fieldP3THDP13st_join_tableP4ItemP10COND_EQUALPvb(m, l0, l1, v137, v117, l4, l5)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L2
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	if v153 != 0 {
		v137 = v153
		v138 = v150
		v142 = v150 + int32(4)
		goto L26
	} else {
		goto L32
	}
L29:
	;
	if v144 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v137 == v144 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v144
	goto L28
L32:
	;
	goto L27
L33:
	;
	v378 = l2
	goto L1
L34:
	;
	goto L35
L35:
	;
	v169 = int32(0)
	v171 = v117 + int32(8)
	v174 = v169
	v179 = v169
	v181 = v171
	goto L37
L36:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v250 == int32(18586424) {
		goto L74
	} else {
		goto L75
	}
L37:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v187 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v179 != 0 {
		goto L53
	} else {
		goto L54
	}
L39:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 248, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32) int32)(m, v187)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L2
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	if v190 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 72, 2))))
	if v194&int32(960) == int32(256) {
		v181 = v186
		goto L37
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v200 = F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal(m, l0, v179, v199, v187)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L2
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	if v200 == int32(0) {
		goto L36
	} else {
		goto L48
	}
L48:
	;
	v204 = int32(1)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 364, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32) int32)(m, v200)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	if v207 == int32(0) {
		v174 = v204
		v179 = v200
		v181 = v186
		goto L37
	} else {
		goto L50
	}
L50:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 172, 4)))
	v213 = m.T0[v212].(func(*base.Module, int32) int32)(m, v200)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	if v213 != 0 {
		v174 = v204
		v179 = v200
		v181 = v186
		goto L37
	} else {
		goto L52
	}
L52:
	;
	v378 = v200
	goto L1
L53:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 112, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v179)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L2
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v174&int32(1) != 0 {
		goto L36
	} else {
		goto L73
	}
L56:
	;
	if v217 == int32(11) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 132, 4)))
	if v221 == int32(18586424) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v236 == int32(18586424) {
		v378 = v179
		goto L1
	} else {
		goto L66
	}
L60:
	;
	v378 = l2
	goto L1
L61:
	;
	goto L62
L62:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 136, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v225 == int32(18586424) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v224
	goto L65
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v225
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v232 + v233
	v378 = l2
	goto L1
L66:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 364, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32) int32)(m, v179)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L2
	} else {
		goto L67
	}
L67:
	;
	if v241 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v378 = l2
	goto L1
L69:
	;
	goto L70
L70:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v244 = F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m, v27, v179, v243)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	if v244&v174 != 0 {
		goto L36
	} else {
		goto L72
	}
L72:
	;
	v378 = l2
	goto L1
L73:
	;
	v378 = l2
	goto L1
L74:
	;
	v378 = l2
	goto L1
L75:
	;
	goto L76
L76:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v253 == int32(18586424) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
	if v256 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = v250
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v265
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v267 + v268
	v378 = l2
	goto L1
L80:
	;
	v261 = v260
	goto L82
L81:
	;
	v261 = v27
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v261
	v378 = l2
	goto L1
L83:
	;
	v378 = int32(0)
	goto L1
L84:
	;
	if l3 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L85:
	;
	if v273 != int32(1) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 872, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L2
	} else {
		goto L87
	}
L87:
	;
	if v279 != int32(17) {
		goto L84
	} else {
		goto L88
	}
L88:
	;
	F__ZN10Item_equal4sortEPFiP4ItemS1_PvES2_(m, l2, l4)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L2
	} else {
		goto L89
	}
L89:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v285 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 248, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L2
	} else {
		goto L95
	}
L91:
	;
	v293 = int32(0)
	goto L90
L92:
	;
	goto L93
L93:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4)))
	if v290 != l2 {
		v293 = v285
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	v293 = v292
	goto L90
L95:
	;
	if v296 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))))
	if v300&int32(960) == int32(256) {
		goto L83
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v306 = F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal(m, l0, int32(0), v293, l2)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L2
	} else {
		goto L100
	}
L99:
	;
	goto L98
L100:
	;
	if v306 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v308 = v306
	goto L103
L102:
	;
	v308 = l2
	goto L103
L103:
	;
	v378 = v308
	goto L1
L104:
	;
	v378 = l2
	goto L1
L105:
	;
	goto L106
L106:
	;
	if l5 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v378 = l2
	goto L1
L108:
	;
	goto L109
L109:
	;
	v316 = l3
	v319 = l2
	goto L110
L110:
	;
	v334 = v319
	v335 = v316 + int32(8)
	goto L112
L111:
	;
	v378 = v334
	goto L1
L112:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	if v342 != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	if v357 != 0 {
		v316 = v357
		v319 = v334
		goto L110
	} else {
		goto L119
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v342
	v345 = int64(4294967964)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 412, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v345
	v355 = m.T0[v348].(func(*base.Module, int32, int32, int32, int32) int32)(m, v334, l0, v16+int32(8), v16+int32(24))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L2
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	goto L113
L117:
	;
	if v355 != 0 {
		v334 = v355
		v335 = v341
		goto L112
	} else {
		goto L118
	}
L118:
	;
	goto L83
L119:
	;
	goto L111
}
func F__ZL33get_next_subpartition_via_walkingP17st_partition_iter(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v9 == v10 {
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v12
		v43 = int32(-1)
		m.G0 = v7 + int32(16)
		return v43
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v9 + int64(1)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int64, int32) int32)(m, v17, v9, int32(base.Ui32(v21&int32(32))>>(uint(int32(5))%32)))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v32, v7+int32(12))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				if v36 != 0 {
					v40 = int32(-1)
				} else {
					v40 = v39
				}
				v43 = v40
				m.G0 = v7 + int32(16)
				return v43
			}
		}
	}
}
func F__ZL33innodb_ft_total_cache_size_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27570320), int32(0), 4))), uint32(v6))
	return
}
func F__ZL34copy_to_binlog_expire_logs_secondsP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v9 float64
	_ = v9
	v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27398384, 0, 8)))
	v9 = float64(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398392, 0, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(v6, float64(24)), v9), v9))
	return int32(0)
}
func F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	if v5 != 0 {
		v6 = v5
		v7 = v4
		for {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4)))
			if v9 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
			} else {
			}
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 600, 4)))
			if v12 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
				if v16 != 0 {
					v17 = v16
					v18 = v15
					for {
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
						if v20 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(0)
						} else {
						}
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 600, 4)))
						if v23 != 0 {
							F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE(m, v23)
							mBase = m.M
						} else {
						}
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
						if v26 != 0 {
							v17 = v26
							v18 = v25
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
			} else {
			}
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			if v31 != 0 {
				v6 = v31
				v7 = v30
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZL36row_upd_check_references_constraintsP10upd_node_tP10btr_pcur_tP12dict_table_tP12dict_index_tPtP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v548 int32
	_ = v548
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v707 int32
	_ = v707
	var v725 int32
	_ = v725
	var v745 int32
	_ = v745
	var v752 int32
	_ = v752
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v817 int32
	_ = v817
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v28 = int32(0)
	v32 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v28, int32(500), v28)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v32
	goto L8
L7:
	;
	goto L8
L8:
	;
	v44 = F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m, v27, l3, l4, v32)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	F__ZN5mtr_t6commitEv(m, l6)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 688, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 160, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 2))) = uint16(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 712, 4))) = v48
	v65 = l6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 176, 4))) = v65
	v68 = l6 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 164, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 172, 4))) = v65
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v74 = v72 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v74)
	goto L11
L11:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	v78 = l2 + int32(196)
	if v76 == v78 {
		v725 = v28
		goto L13
	} else {
		goto L14
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825208), int32(8705655), int32(1579))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L4
	} else {
		goto L134
	}
L13:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	if v745 != 0 {
		goto L127
	} else {
		goto L128
	}
L14:
	;
	v86 = v76
	goto L15
L15:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 48, 4)))
	if v102 != l3 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v725 = int32(0)
	goto L13
L17:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v654 != 0 {
		goto L117
	} else {
		goto L118
	}
L18:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v104 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
	if v616 != 0 {
		goto L105
	} else {
		goto L106
	}
L20:
	;
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))))
	v107 = v105 & int32(1023)
	if v107 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 92, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 28, 4)))
	v116 = int32(base.Ui32(v112)>>(uint(int32(20))%32)) & int32(1023)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(12))), 0, 4)))
	if v121 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v116 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if v116 != 0 {
		goto L72
	} else {
		goto L73
	}
L25:
	;
	v125 = v107 & int32(3)
	v126 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v107) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 40, 4)))
	v248 = int32(0)
	goto L43
L28:
	;
	v137 = v117 + int32(44)
	v140 = v126
	goto L31
L29:
	;
	v186 = v126
	goto L30
L30:
	;
	v206 = v125
	v209 = v117 + v186*int32(12) + int32(8)
	goto L39
L31:
	;
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(36))), 0, 2))))
	if v156&int32(4095) != 0 {
		goto L12
	} else {
		goto L33
	}
L32:
	;
	if v125 == int32(0) {
		goto L17
	} else {
		goto L38
	}
L33:
	;
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(24))), 0, 2))))
	if v161&int32(4095) != 0 {
		goto L12
	} else {
		goto L34
	}
L34:
	;
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(12))), 0, 2))))
	if v166&int32(4095) != 0 {
		goto L12
	} else {
		goto L35
	}
L35:
	;
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 2))))
	if v169&int32(4095) != 0 {
		goto L12
	} else {
		goto L36
	}
L36:
	;
	v175 = v140 + int32(4)
	if v107&int32(1020) != v175 {
		v137 = v137 + int32(48)
		v140 = v175
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	v186 = v175
	goto L30
L39:
	;
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 2))))
	if v226&int32(4095) != 0 {
		goto L12
	} else {
		goto L41
	}
L40:
	;
	goto L17
L41:
	;
	v232 = v206 - int32(1)
	if v232 != 0 {
		v206 = v232
		v209 = v209 + int32(12)
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v258 = v117 + v248*int32(12)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v262 = int32(0)
	v265 = v233
	goto L46
L44:
	;
	goto L17
L45:
	;
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 8, 2))))
	if v299&int32(4095) != 0 {
		goto L12
	} else {
		goto L53
	}
L46:
	;
	v284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 2))))
	if v284&int32(4095) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v297 = int32(-1)
	goto L45
L48:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v289 == v259 {
		v297 = v262
		goto L45
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v294 = v262 + int32(1)
	if v116 != v294 {
		v262 = v294
		v265 = v265 + int32(12)
		goto L46
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	goto L47
L53:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
	v307 = v302
	v310 = v121
	goto L54
L54:
	;
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 2))))
	if v297 != v324 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v375 = v248 + int32(1)
	if v375 != v107 {
		v248 = v375
		goto L43
	} else {
		goto L71
	}
L56:
	;
	v373 = v310 - int32(1)
	if v373 != 0 {
		v307 = v307 + int32(32)
		v310 = v373
		goto L54
	} else {
		goto L70
	}
L57:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v329 = v326 + v248*int32(20)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 8, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(16))), 0, 4)))
	if v330 != v333 {
		goto L19
	} else {
		goto L58
	}
L58:
	;
	if v330 == int32(-1) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(8))), 0, 4)))
	v341 = int32(0)
	if v330 == v341 {
		v365 = v341
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v365 != 0 {
		goto L19
	} else {
		goto L69
	}
L61:
	;
	goto L60
L62:
	;
	v346 = v337
	v347 = v340
	v348 = v330
	goto L63
L63:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	if v352 == v353 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v365 = v352 - v353
	goto L61
L65:
	;
	v355 = int32(1)
	v360 = v348 - v355
	if v360 != 0 {
		v346 = v346 + v355
		v347 = v347 + v355
		v348 = v360
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v365 = v341
	goto L61
L69:
	;
	goto L56
L70:
	;
	goto L55
L71:
	;
	goto L44
L72:
	;
	v378 = v107 & int32(3)
	v379 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v107) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v487 = v107 & int32(3)
	v488 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v107) {
		goto L90
	} else {
		goto L91
	}
L75:
	;
	v390 = v117 + int32(44)
	v393 = v379
	goto L78
L76:
	;
	v439 = v379
	goto L77
L77:
	;
	v459 = v378
	v462 = v117 + v439*int32(12) + int32(8)
	goto L86
L78:
	;
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390-int32(36))), 0, 2))))
	if v409&int32(4095) != 0 {
		goto L12
	} else {
		goto L80
	}
L79:
	;
	if v378 == int32(0) {
		goto L17
	} else {
		goto L85
	}
L80:
	;
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390-int32(24))), 0, 2))))
	if v414&int32(4095) != 0 {
		goto L12
	} else {
		goto L81
	}
L81:
	;
	v419 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390-int32(12))), 0, 2))))
	if v419&int32(4095) != 0 {
		goto L12
	} else {
		goto L82
	}
L82:
	;
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 2))))
	if v422&int32(4095) != 0 {
		goto L12
	} else {
		goto L83
	}
L83:
	;
	v428 = v393 + int32(4)
	if v107&int32(1020) != v428 {
		v390 = v390 + int32(48)
		v393 = v428
		goto L78
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	v439 = v428
	goto L77
L86:
	;
	v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))))
	if v479&int32(4095) != 0 {
		goto L12
	} else {
		goto L88
	}
L87:
	;
	goto L17
L88:
	;
	v485 = v459 - int32(1)
	if v485 != 0 {
		v459 = v485
		v462 = v462 + int32(12)
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v499 = v117 + int32(44)
	v502 = v488
	goto L93
L91:
	;
	v548 = v488
	goto L92
L92:
	;
	v568 = v487
	v571 = v117 + v548*int32(12) + int32(8)
	goto L101
L93:
	;
	v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499-int32(36))), 0, 2))))
	if v518&int32(4095) != 0 {
		goto L12
	} else {
		goto L95
	}
L94:
	;
	if v487 == int32(0) {
		goto L17
	} else {
		goto L100
	}
L95:
	;
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499-int32(24))), 0, 2))))
	if v523&int32(4095) != 0 {
		goto L12
	} else {
		goto L96
	}
L96:
	;
	v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499-int32(12))), 0, 2))))
	if v528&int32(4095) != 0 {
		goto L12
	} else {
		goto L97
	}
L97:
	;
	v531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 2))))
	if v531&int32(4095) != 0 {
		goto L12
	} else {
		goto L98
	}
L98:
	;
	v537 = v502 + int32(4)
	if v107&int32(1020) != v537 {
		v499 = v499 + int32(48)
		v502 = v537
		goto L93
	} else {
		goto L99
	}
L99:
	;
	goto L94
L100:
	;
	v548 = v537
	goto L92
L101:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 2))))
	if v588&int32(4095) != 0 {
		goto L12
	} else {
		goto L103
	}
L102:
	;
	goto L17
L103:
	;
	v594 = v568 - int32(1)
	if v594 != 0 {
		v568 = v594
		v571 = v571 + int32(12)
		goto L101
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	v618 = F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m, int32(0), v101, v44, l5)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L4
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	v623 = int32(0)
	v625 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v622, v623, v623)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L4
	} else {
		goto L110
	}
L108:
	;
	if v618 == int32(0) {
		goto L17
	} else {
		goto L109
	}
L109:
	;
	v725 = v618
	goto L13
L110:
	;
	v628 = F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m, int32(0), v101, v44, l5)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L4
	} else {
		goto L111
	}
L111:
	;
	if v625 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v632 = base.AtomicRmwSub32(m, v625, int32(352), int32(1))
	goto L114
L113:
	;
	goto L114
L114:
	;
	if v628 != 0 {
		v725 = v628
		goto L13
	} else {
		goto L115
	}
L115:
	;
	goto L17
L116:
	;
	if v707 != v78 {
		v86 = v707
		goto L15
	} else {
		goto L126
	}
L117:
	;
	v659 = v654
	goto L120
L118:
	;
	goto L119
L119:
	;
	v683 = v86
	goto L123
L120:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	if v676 != 0 {
		v659 = v676
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v707 = v659
	goto L116
L123:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 8, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
	if v683 != v699 {
		v683 = v698
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v707 = v698
	goto L116
L125:
	;
	goto L124
L126:
	;
	goto L16
L127:
	;
	v752 = v745
	goto L130
L128:
	;
	goto L129
L129:
	;
	return v725
L130:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v32, v752)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L4
	} else {
		goto L132
	}
L131:
	;
	goto L129
L132:
	;
	if v767 != 0 {
		v752 = v767
		goto L130
	} else {
		goto L133
	}
L133:
	;
	goto L131
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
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
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int64
	_ = v222
	var v224 int32
	_ = v224
	var v230 int64
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int64
	_ = v238
	var v240 int32
	_ = v240
	var v244 int64
	_ = v244
	var v246 int32
	_ = v246
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v256 int64
	_ = v256
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v286 int32
	_ = v286
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v292 int64
	_ = v292
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v365 int64
	_ = v365
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int64
	_ = v446
	var v448 int32
	_ = v448
	var v452 int64
	_ = v452
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int64
	_ = v495
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(752)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v16) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(752)
	return
L2:
	;
	goto L85
L3:
	;
	if base.Ui32(int32(5)) < base.Ui32(v16) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(37))), 0, 1))))
	if v28&int32(28) != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v21&int32(64) == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v31&int32(28) != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	if v35 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v39 = v13 + int32(32)
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 688, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 4))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v13 + int32(64)
	v54 = v13 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 176, 4))) = v54
	v57 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 164, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v54
	goto L14
L12:
	;
	F__ZN5mtr_tD2Ev(m, v39)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L82
	} else {
		goto L84
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L82
	} else {
		goto L83
	}
L14:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 688, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 4))) = v61
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))) = uint16(v61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 712, 4))) = v61
	v78 = v13 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 176, 4))) = v78
	v81 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 164, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v78
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
	v87 = v85 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))) = uint8(v87)
	goto L15
L15:
	;
	v90 = l1 + int32(160)
	v91 = m.G1
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(4))), 0, 4)))
	goto L17
L16:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	if base.Ui32(v113) <= base.Ui32(v112) {
		goto L25
	} else {
		goto L26
	}
L17:
	;
	v96 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v94 == v96 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v98 + int32(65536)
	goto L16
L19:
	;
	goto L20
L20:
	;
	v102 = int32(0)
	v105 = base.AtomicRmwCmpxchg32(m, v90, v102, v102, int32(3))
	if v105 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v90)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v94))
	goto L16
L24:
	;
	goto L23
L25:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v13+int32(52), v13+int32(64), int32(8))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L13
	} else {
		goto L28
	}
L26:
	;
	v123 = v112
	goto L27
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v127 = v124 + v123<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v90
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))) = v131 + int32(1)
	v138 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l1, int32(4), v39, v13+int32(28))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L13
	} else {
		goto L30
	}
L28:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v123 = v122
	goto L27
L29:
	;
	F__ZN5mtr_t6commitEv(m, v39)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L13
	} else {
		goto L81
	}
L30:
	;
	if v138 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v144 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v142, int32(168), 8)))))
	if v144 == int64(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 28, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v39, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L13
	} else {
		goto L36
	}
L33:
	;
	v148 = int32(0)
	v150 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v148, v144, v148)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L34
	}
L34:
	;
	if v150 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(9)
	goto L29
L36:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 168, 4)))
	v165 = F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m, v138, v160+int32(74), v13+int32(20), v39)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L37
	}
L37:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 168, 4)))
	v172 = F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m, v138, v167+int32(84), v13+int32(24), v39)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L13
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v165 + v172
	F__ZN5mtr_t6commitEv(m, v39)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L13
	} else {
		goto L39
	}
L39:
	;
	v178 = int32(1)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if base.Ui32(v179) <= base.Ui32(v178) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v182 = v178
	goto L42
L41:
	;
	v182 = v179
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 38, 1))))
	if v185&int32(128) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	F__ZN5mtr_tD2Ev(m, v39)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L13
	} else {
		goto L80
	}
L44:
	;
	F__ZL41btr_estimate_number_of_different_key_valsP12dict_index_ty(m, v13+int32(8), l1, v144)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L13
	} else {
		goto L45
	}
L45:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v192 != v193 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v192 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L47:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	F__ZN12dict_table_t16stats_mutex_lockEv(m, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L13
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v192 == int32(0) {
		goto L43
	} else {
		goto L75
	}
L50:
	;
	v198 = v193 - v192
	v199 = int32(24)
	v200 = base.I32_div_s(v198, v199)
	if v198 != v199 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L59
L52:
	;
	v208 = v192
	v210 = int32(8)
	v214 = v3
	goto L55
L53:
	;
	v273 = v3
	goto L54
L54:
	;
	v278 = v273 << (uint(int32(3)) % 32)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v283 = v192 + v273*int32(24)
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v279)), 0, 8))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+v278)), 0, 8))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v278)), 0, 8))) = v292
	goto L51
L55:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v220 = int32(8)
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v210-v220)), 0, 8))) = v222
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v220)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v210-v220)), 0, 8))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v236 = int32(16)
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v236)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v210-v220)), 0, 8))) = v238
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(24))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v210)), 0, 8))) = v244
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v210)), 0, 8))) = v250
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(40))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v210)), 0, 8))) = v256
	v263 = v214 + int32(2)
	if v200&int32(-2) != v263 {
		v208 = v208 + int32(48)
		v210 = v210 + v236
		v214 = v263
		goto L55
	} else {
		goto L57
	}
L56:
	;
	if v200&int32(1) == int32(0) {
		goto L51
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v273 = v263
	goto L54
L59:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v306 = v304 + int32(280)
	goto L63
L62:
	;
	goto L46
L63:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v318 = int32(1)
	v322 = v317 & int32(2147483647)
	if v322 != v318 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v329 != 0 {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v325 = v317 - v318
	goto L67
L66:
	;
	v325 = int32(0)
	goto L67
L67:
	;
	if v322 != int32(2147483647) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v329 = v325
	goto L70
L69:
	;
	v329 = int32(0)
	goto L70
L70:
	;
	v331 = base.AtomicRmwCmpxchg32(m, v306, int32(0), v317, v329)
	if v331 != v317 {
		goto L63
	} else {
		goto L71
	}
L71:
	;
	goto L64
L72:
	;
	goto L62
L73:
	;
	v333 = int32(0)
	if base.B2i32(v316 == v333)&base.B2i32(v333 <= v317) != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	F___wasilibc_futex_wake_wasix(m, v306, v322)
	mBase = m.M
	goto L72
L75:
	;
	goto L46
L76:
	;
	goto L43
L77:
	;
	F_dlfree(m, v192)
	mBase = m.M
	goto L76
L78:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v358 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v362 = F_malloc_usable_size(m, v192)
	mBase = m.M
	v365 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v362))
	goto L77
L80:
	;
	goto L1
L81:
	;
	goto L12
L82:
	;
	return
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	goto L2
L85:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v406 = v404 + int32(280)
	v408 = int32(0)
	v412 = base.AtomicRmwCmpxchg32(m, v406, v408, v408, int32(2147483647))
	goto L89
L86:
	;
	if v412 != 0 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	goto L86
L89:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v406)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L82
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v421 = int32(base.Ui32(v419) >> (uint(int32(10)) % 32))
	v423 = v421 & int32(1023)
	if v423 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L94
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = int64(4294967297)
	goto L105
L97:
	;
	v426 = int32(0)
	if v423 != int32(1) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v432 = v426
	v434 = int32(8)
	goto L101
L99:
	;
	v481 = v426
	goto L100
L100:
	;
	v492 = v481 << (uint(int32(3)) % 32)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v495 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+v493)), 0, 8))) = v495
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497+v492)), 0, 8))) = int64(1)
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+v492)), 0, 8))) = v495
	goto L96
L101:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v444 = int32(8)
	v446 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+v434-v444)), 0, 8))) = v446
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v452 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v434-v444)), 0, 8))) = v452
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v434-v444)), 0, 8))) = v446
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+v434)), 0, 8))) = v446
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+v434)), 0, 8))) = v452
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+v434)), 0, 8))) = v446
	v475 = v432 + int32(2)
	if v421&int32(1022) != v475 {
		v432 = v475
		v434 = v434 + int32(16)
		goto L101
	} else {
		goto L103
	}
L102:
	;
	if v419&int32(1024) == int32(0) {
		goto L96
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	v481 = v475
	goto L100
L105:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v519 = v517 + int32(280)
	goto L109
L106:
	;
	goto L1
L108:
	;
	goto L106
L109:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 4, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	v531 = int32(1)
	v535 = v530 & int32(2147483647)
	if v535 != v531 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v542 != 0 {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	v538 = v530 - v531
	goto L113
L112:
	;
	v538 = int32(0)
	goto L113
L113:
	;
	if v535 != int32(2147483647) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v542 = v538
	goto L116
L115:
	;
	v542 = int32(0)
	goto L116
L116:
	;
	v544 = base.AtomicRmwCmpxchg32(m, v519, int32(0), v530, v542)
	if v544 != v530 {
		goto L109
	} else {
		goto L117
	}
L117:
	;
	goto L110
L118:
	;
	goto L108
L119:
	;
	v546 = int32(0)
	if base.B2i32(v529 == v546)&base.B2i32(v546 <= v530) != 0 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	F___wasilibc_futex_wake_wasix(m, v519, v535)
	mBase = m.M
	goto L118
}
func F__ZL37innodb_max_dirty_pages_pct_lwm_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 float64
	_ = v12
	var v14 float64
	_ = v14
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 float64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
	if base.F64_gt(v12, v14) != 0 {
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8832738), int32(0))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v14
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8609301), v9)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v28 = v14
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621344, 0, 8))) = v28
				v31 = F___pthread_mutex_unlock(m, int32(27406416))
				mBase = m.M
				v32 = int32(18742528)
				v33 = F___pthread_mutex_lock(m, v32)
				mBase = m.M
				F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					v37 = F___pthread_mutex_unlock(m, v32)
					mBase = m.M
					v39 = F___pthread_mutex_lock(m, int32(27406416))
					mBase = m.M
					m.G0 = v9 + int32(16)
					return
				}
			}
		}
	} else {
		v28 = v12
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621344, 0, 8))) = v28
		v31 = F___pthread_mutex_unlock(m, int32(27406416))
		mBase = m.M
		v32 = int32(18742528)
		v33 = F___pthread_mutex_lock(m, v32)
		mBase = m.M
		F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			v37 = F___pthread_mutex_unlock(m, v32)
			mBase = m.M
			v39 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			m.G0 = v9 + int32(16)
			return
		}
	}
}
func F__ZL39innodb_adaptive_hash_index_cells_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	v6 = m.G0
	goto L1
L1:
	;
	v8 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v10 = F__ZN7btr_sea16disable_and_lockEv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L19
	} else {
		goto L20
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v16 = int32(18673728)
	v19 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	if v10 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	F__ZN7btr_sea9partition5clearEv(m, v16)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v25 = v19 + int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v25) < base.Ui32(v27) {
		v16 = v16 + int32(128)
		v19 = v25
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	F__ZN7btr_sea6unlockEv(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L18
	}
L13:
	;
	v35 = F__ZN7btr_sea5allocEm(m, v9)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673668, 0, 4))) = v9
	goto L12
L16:
	;
	v37 = int32(0)
	base.AtomicStore32_8(m, int32(18673664), v37, v35)
	v41 = base.AtomicLoad32_8u(m, int32(18673664), v37)
	if v41 != int32(1) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v49 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	goto L2
L19:
	;
	return
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
