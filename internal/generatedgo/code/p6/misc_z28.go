package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	v7 = m.G0
	v9 = v7 - int32(768)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 756, 8))) = int64(0)
	v13, v13__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v9, int32(740), v13, v13__h)
	base.Simd_p_v128_store(m, v9, int32(724), v13, v13__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 4))) = int32(0)
	v21 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 720, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = v9 + int32(112)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v27&int32(16) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v55 = l0 | int32(7)
	if v53 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v30 = int32(0)
	F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m, v9, v30, v9+int32(720), l1, v30)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v51 = F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t(m, l2, l3, int32(2), v9+int32(720), l4)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v39 = v9 + int32(720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4))) = v9
	v46 = F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m, v39, int32(0), l3, int32(14), l4, int32(12), l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v53 = v46
	goto L1
L8:
	;
	v53 = v51
	goto L1
L9:
	;
	v68 = int32(0)
	v70 = F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, v55, v9+int32(720), v9+int32(108), v9+int32(712), l3, v9+int32(716), v9+int32(764), v68, v68, l4)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	v72 = v53
	goto L11
L11:
	;
	if v72 == int32(1000) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v72 = v70
	goto L11
L13:
	;
	v85 = int32(0)
	v87 = F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, v55, v9+int32(720), v9+int32(108), v9+int32(712), l3, v9+int32(716), v9+int32(764), v85, v85, l4)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	v89 = v72
	goto L15
L15:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 4)))
	if v90 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v89 = v87
	goto L15
L17:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v111&int32(16) != 0 {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	if v93 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v99 = v93
	goto L20
L20:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v90, v99)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	if v102 != 0 {
		v99 = v102
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v9, int32(1))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L5
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	m.G0 = v9 + int32(768)
	return v89
L27:
	;
	goto L26
}
func F__Z28dict_foreigns_has_s_base_colRKNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEEEPK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v305 int32
	_ = v305
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v16 == v3 {
		v305 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v305
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = l0 + int32(4)
	if v19 == v21 {
		v305 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = v19
	goto L4
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))))
	if v35&int32(15360) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v305 = v3
	goto L1
L6:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v260 != 0 {
		goto L57
	} else {
		goto L58
	}
L7:
	;
	if v35&int32(1023) == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v49 = v35
	v54 = int32(0)
	goto L10
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v61 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L6
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v54<<(uint(int32(2))%32))), 0, 4)))
	v70 = v61
	goto L15
L13:
	;
	v233 = v49
	goto L14
L14:
	;
	v245 = v54 + int32(1)
	if base.Ui32(v245) < base.Ui32(v233&int32(1023)) {
		v49 = v233
		v54 = v245
		goto L10
	} else {
		goto L55
	}
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	if v78 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))))
	v233 = v232
	goto L14
L17:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v231 != 0 {
		v70 = v231
		goto L15
	} else {
		goto L54
	}
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v82 = v81
	v90 = v78
	goto L19
L19:
	;
	v94 = v14 + int32(8)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v102 = v95 + v97&int32(1023)*int32(20)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	if v107&int32(32) != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v305 = int32(1)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v187 == int32(0) {
		v210 = v186
		v211 = v187
		goto L45
	} else {
		goto L46
	}
L23:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v110 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v146 = base.I32_div_s(v102-v143, int32(20))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if v147 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = int64(0)
	goto L22
L27:
	;
	goto L28
L28:
	;
	v115 = F_strlen(m, v110)
	mBase = m.M
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v116 != v102 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v124 = v110
	v125 = v115
	v126 = (v102 - v116) >> (uint(int32(5)) % 32)
	goto L32
L30:
	;
	v137 = v110
	v138 = v115
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4))) = v138
	goto L22
L32:
	;
	v129 = int32(1)
	v130 = v124 + v125 + v129
	v131 = F_strlen(m, v130)
	mBase = m.M
	v133 = v126 - v129
	if v133 != 0 {
		v124 = v130
		v125 = v131
		v126 = v133
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v137 = v130
	v138 = v131
	goto L31
L34:
	;
	goto L33
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = int64(0)
	goto L22
L36:
	;
	goto L37
L37:
	;
	v152 = F_strlen(m, v147)
	mBase = m.M
	if v102 != v143 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v157 = v147
	v158 = v152
	v159 = v146
	goto L41
L39:
	;
	v170 = v147
	v171 = v152
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4))) = v171
	goto L22
L41:
	;
	v162 = int32(1)
	v163 = v157 + v158 + v162
	v164 = F_strlen(m, v163)
	mBase = m.M
	v166 = v159 - v162
	if v166 != 0 {
		v157 = v163
		v158 = v164
		v159 = v166
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v170 = v163
	v171 = v164
	goto L40
L43:
	;
	goto L42
L44:
	;
	if v211-v210 == int32(0) {
		goto L21
	} else {
		goto L52
	}
L45:
	;
	goto L44
L46:
	;
	if v186 != v187 {
		v210 = v186
		v211 = v187
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v191 = int32(1)
	v195 = v66 + v191
	v196 = v183 + v191
	goto L48
L48:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	if v200 == int32(0) {
		v210 = v199
		v211 = v200
		goto L45
	} else {
		goto L50
	}
L49:
	;
	v210 = v199
	v211 = v200
	goto L45
L50:
	;
	v203 = int32(1)
	if v199 == v200 {
		v195 = v195 + v203
		v196 = v196 + v203
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v218 = v90 - int32(1)
	if v218 != 0 {
		v82 = v82 + int32(4)
		v90 = v218
		goto L19
	} else {
		goto L53
	}
L53:
	;
	goto L17
L54:
	;
	goto L16
L55:
	;
	goto L11
L56:
	;
	if v289 != v21 {
		v25 = v289
		goto L4
	} else {
		goto L66
	}
L57:
	;
	v261 = v260
	goto L60
L58:
	;
	goto L59
L59:
	;
	v275 = v25
	goto L63
L60:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	if v272 != 0 {
		v261 = v272
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v289 = v261
	goto L56
L63:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 8, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v275 != v285 {
		v275 = v284
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v289 = v284
	goto L56
L65:
	;
	goto L64
L66:
	;
	goto L5
}
func F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	var v5 int32
	_ = v5
	F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm(m, l0, l1, int32(0))
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if base.Ui32(int32(-5)) <= base.Ui32(l0) {
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(1))%32)+int32(16770554))), 0, 2))))
		v9 = int32(0)
		F_my_error(m, v8, v9, v9)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__Z28ha_commit_checkpoint_requestPvPFvS_E(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(272)
	m.G0 = v9
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v9+int32(16), v154)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L24
	} else {
		goto L49
	}
L2:
	;
	v16 = v3
	v17 = int32(-256)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v89 = v3
	v90 = int32(-256)
	goto L28
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(27458336))), 0, 4)))
	if v20 == int32(0) {
		v81 = v16
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v154 = v81
	goto L1
L7:
	;
	v83 = v17 + int32(4)
	if v83 != 0 {
		v16 = v81
		v17 = v83
		goto L5
	} else {
		goto L27
	}
L8:
	;
	v23 = int32(16)
	v32 = m.G0
	v34 = v32 - v23
	m.G0 = v34
	v37 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v38 + int32(1)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	if v42&int32(8) != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v23+v16<<(uint(int32(2))%32))), 0, 4))) = v55
	if v55 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(15))), 0, 1))) = uint8(v56)
	v59 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v34 + int32(16)
	goto L9
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v55 = int32(0)
	v56 = base.B2i32(v42 == int32(8))
	goto L10
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v46 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v20
	goto L16
L15:
	;
	goto L16
L16:
	;
	v55 = v20
	v56 = int32(0)
	goto L10
L17:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
	if v66 == int32(0) {
		v81 = v16
		goto L7
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(36))), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 76, 4)))
	if v72 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v154 = v16
	goto L1
L21:
	;
	m.T0[l1].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v81 = v16 + int32(1)
	goto L7
L24:
	;
	return
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 76, 4)))
	m.T0[v75].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	goto L6
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(27458336))), 0, 4)))
	if v93 == int32(0) {
		v147 = v89
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v154 = v147
	goto L1
L30:
	;
	v149 = v90 + int32(4)
	if v149 != 0 {
		v89 = v147
		v90 = v149
		goto L28
	} else {
		goto L48
	}
L31:
	;
	v96 = int32(16)
	v105 = m.G0
	v107 = v105 - v96
	m.G0 = v107
	v110 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4))) = v111 + int32(1)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4)))
	if v115&int32(8) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v96+v89<<(uint(int32(2))%32))), 0, 4))) = v128
	if v128 != 0 {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(15))), 0, 1))) = uint8(v129)
	v132 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v107 + int32(16)
	goto L32
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	if v118 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v128 = int32(0)
	v129 = base.B2i32(v115 == int32(8))
	goto L33
L37:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4))) = v119 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4))) = v93
	goto L39
L38:
	;
	goto L39
L39:
	;
	v128 = v93
	v129 = int32(0)
	goto L33
L40:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(36))), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 76, 4)))
	if v140 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
	if v145 != 0 {
		v154 = v89
		goto L1
	} else {
		goto L47
	}
L43:
	;
	m.T0[v140].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L24
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v147 = v89 + int32(1)
	goto L30
L46:
	;
	goto L45
L47:
	;
	v147 = v89
	goto L30
L48:
	;
	goto L29
L49:
	;
	m.G0 = v9 + int32(272)
	return
}
func F__Z28ha_commit_or_rollback_by_xidP5xid_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	v8 = m.G0
	v10 = v8 - int32(272)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l0
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v159 = int32(-256)
	v162 = int32(0)
	goto L42
L2:
	;
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L7
L3:
	;
	goto L4
L4:
	;
	v80 = m.G1
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(372))), 0, 4)))
	goto L24
L5:
	;
	v154 = int32(3296)
	goto L1
L6:
	;
	v40 = v18 + int32(7552)
	v41 = int32(27468872)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v43 = int32(5)
	v45 = v40 + v42<<(uint(v43)%32)
	v46 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 1))) = uint8(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4))) = v41
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v56 = v40 + v53<<(uint(v43)%32)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 1))))
	v59 = v57 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 1))) = uint8(v59)
	v61 = F__ZN3THD21binlog_setup_trx_dataEv(m, v18)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L16
	} else {
		goto L20
	}
L7:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1906, 1))))
	if v19&int32(4) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v23 != int32(1) {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10676, 4)))
	if v26 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	v30 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(88), 4)))))
	if v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v31 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v26, v18)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	if v33 == int32(0) {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	return
L17:
	;
	goto L5
L18:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, v18)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	goto L5
L20:
	;
	v65 = F__Z13binlog_commitP3THDbb(m, v18, int32(1), int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v71 = v40 + v68<<(uint(int32(5))%32)
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 1))) = uint8(v72)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8))) = int64(0)
	goto L5
L22:
	;
	v154 = int32(3297)
	goto L1
L23:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16248, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 556, 4)))
	if v105 == int32(5) {
		goto L36
	} else {
		goto L37
	}
L24:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1906, 1))))
	if v84&int32(4) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v88 != int32(1) {
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 10676, 4)))
	if v91 == int32(0) {
		goto L22
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	v95 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v91, int32(88), 4)))))
	if v95 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v96 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v91, v83)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L16
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 96, 4)))
	if v98 == int32(0) {
		goto L22
	} else {
		goto L34
	}
L33:
	;
	goto L22
L34:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, v83)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L35
	}
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 96, 4)))
	goto L22
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	if v108 == int32(1402) {
		goto L22
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v112 = v83 + int32(7552)
	v113 = int32(27468872)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v115 = int32(5)
	v117 = v112 + v114<<(uint(v115)%32)
	v118 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = v118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 1))) = uint8(v118)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v113
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v128 = v112 + v125<<(uint(v115)%32)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 1))))
	v131 = v129 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 1))) = uint8(v131)
	v133 = F__ZN3THD21binlog_setup_trx_dataEv(m, v83)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L16
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v136 = F__Z15binlog_rollbackP3THDb(m, v83, int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L16
	} else {
		goto L41
	}
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v142 = v112 + v139<<(uint(int32(5))%32)
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 24, 1))) = uint8(v143)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 8))) = int64(0)
	goto L22
L42:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(27458336))), 0, 4)))
	if v165 == int32(0) {
		v225 = v162
		goto L45
	} else {
		goto L46
	}
L43:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v10+int32(16), v230)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L16
	} else {
		goto L62
	}
L44:
	;
	goto L43
L45:
	;
	v227 = v159 + int32(4)
	if v227 != 0 {
		v159 = v227
		v162 = v225
		goto L42
	} else {
		goto L61
	}
L46:
	;
	v168 = int32(16)
	v177 = m.G0
	v179 = v177 - v168
	m.G0 = v179
	v182 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 32, 4))) = v183 + int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 24, 4)))
	if v187&int32(8) != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v168+v162<<(uint(int32(2))%32))), 0, 4))) = v200
	if v200 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(15))), 0, 1))) = uint8(v201)
	v204 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	m.G0 = v179 + int32(16)
	goto L47
L49:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	if v190 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v200 = int32(0)
	v201 = base.B2i32(v187 == int32(8))
	goto L48
L52:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 28, 4))) = v191 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 12, 4))) = v165
	goto L54
L53:
	;
	goto L54
L54:
	;
	v200 = v165
	v201 = int32(0)
	goto L48
L55:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
	if v211 == int32(0) {
		v225 = v162
		goto L45
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v215 = v162 + int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
	v222 = m.T0[v154].(func(*base.Module, int32, int32, int32) int32)(m, int32(0), v219, v10+int32(4))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L16
	} else {
		goto L59
	}
L58:
	;
	v230 = v162
	goto L44
L59:
	;
	if v222 != 0 {
		v230 = v215
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v225 = v215
	goto L45
L61:
	;
	v230 = v225
	goto L44
L62:
	;
	if l1 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	m.G0 = v10 + int32(272)
	return
L64:
	;
	F__Z25binlog_post_commit_by_xidP5xid_t(m, l0)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L16
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	F__Z25binlog_post_commit_by_xidP5xid_t(m, l0)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L16
	} else {
		goto L68
	}
L67:
	;
	goto L63
L68:
	;
	goto L63
}
func F__Z28innodb_binlog_get_init_stateP21rpl_binlog_state_base(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	v10 = v7 + int32(24)
	v12 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v12
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v14
	v16, v16__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(16), v16, v16__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4))) = int32(27587392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 34, 1))) = uint8(v2)
	v32 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 2))) = uint16(v32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v36 = F___wrap_malloc(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		v64 = int32(m.ExcTag)
		v65 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZN19binlog_chunk_readerD2Ev(m, v10)
		mBase = m.M
		v71 = m.ExcPending
		if v71 != 0 {
		} else {
			{
				m.ExcTag = uint32(v64)
				m.ExcVals[0] = uint64(v65)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		if v36 == int32(0) {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v42
			F_my_error(m, int32(1037), int32(0), v7)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN19binlog_chunk_readerD2Ev(m, v10)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v88 = int32(1)
				F__ZN19binlog_chunk_readerD2Ev(m, v10)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(112)
					return v88
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v36
			v50 = F___pthread_mutex_lock(m, int32(27612396))
			mBase = m.M
			v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
			v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4))))
			F__ZN19binlog_chunk_reader4seekEyy(m, v10, v52, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN19binlog_chunk_readerD2Ev(m, v10)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v59 = F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m, v10, l0, v7+int32(16))
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN19binlog_chunk_readerD2Ev(m, v10)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v62 = F___pthread_mutex_unlock(m, int32(27612396))
					mBase = m.M
					if v36 == int32(0) {
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v76 == int32(0) {
						} else {
							v80 = F_malloc_usable_size(m, v36)
							mBase = m.M
							v83 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v80))
						}
					}
					F_dlfree(m, v36)
					mBase = m.M
					v88 = base.B2i32(v59 != int32(1))
					F__ZN19binlog_chunk_readerD2Ev(m, v10)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(112)
						return v88
					}
				}
			}
		}
	}
}
func F__Z28mysql_create_or_drop_triggerP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v159 int64
	_ = v159
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int64
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621, v621__h uint64
	_, _ = v621, v621__h
	var v624 int32
	_ = v624
	var v633 int32
	_ = v633
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v713, v713__h uint64
	_, _ = v713, v713__h
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int64
	_ = v731
	var v733 int64
	_ = v733
	var v736 int32
	_ = v736
	var v737 int64
	_ = v737
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v774 int32
	_ = v774
	var v787 int32
	_ = v787
	var v794 int32
	_ = v794
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v875 int32
	_ = v875
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v938 int64
	_ = v938
	var v940 int64
	_ = v940
	var v942 int64
	_ = v942
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1059 int32
	_ = v1059
	var v1062, v1062__h uint64
	_, _ = v1062, v1062__h
	var v1065 int32
	_ = v1065
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int64
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1102 int64
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1114 int32
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1127 int64
	_ = v1127
	var v1136, v1136__h uint64
	_, _ = v1136, v1136__h
	var v1151 int32
	_ = v1151
	var v1155 int64
	_ = v1155
	var v1156 int64
	_ = v1156
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1178 int32
	_ = v1178
	var v1179 int64
	_ = v1179
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1188 int64
	_ = v1188
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int64
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1209 int64
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int64
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1217 int64
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int64
	_ = v1222
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1294 int64
	_ = v1294
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1307 int32
	_ = v1307
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1331 int32
	_ = v1331
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1351 int32
	_ = v1351
	var v1353 int32
	_ = v1353
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1388 int32
	_ = v1388
	var v1396 int32
	_ = v1396
	var v1420 int32
	_ = v1420
	var v1421 int64
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1437 int32
	_ = v1437
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1476 int32
	_ = v1476
	var v1489 int32
	_ = v1489
	var v1501 int32
	_ = v1501
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1514 int32
	_ = v1514
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1539 int32
	_ = v1539
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1559 int32
	_ = v1559
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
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
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1579 int32
	_ = v1579
	var v1588 int64
	_ = v1588
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1611 int32
	_ = v1611
	var v1616 int32
	_ = v1616
	var v1619 int64
	_ = v1619
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1635 int32
	_ = v1635
	var v1638 int64
	_ = v1638
	var v1640 int32
	_ = v1640
	var v1643 int32
	_ = v1643
	var v1644 int64
	_ = v1644
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1670 int32
	_ = v1670
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1678 int64
	_ = v1678
	var v1680 int64
	_ = v1680
	var v1685 int32
	_ = v1685
	var v1697 int32
	_ = v1697
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1718 int32
	_ = v1718
	var v1727 int32
	_ = v1727
	var v1732 int32
	_ = v1732
	var v1738 int32
	_ = v1738
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1750 int32
	_ = v1750
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1760 int64
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1793 int32
	_ = v1793
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1806 int32
	_ = v1806
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1811 int32
	_ = v1811
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1823 int32
	_ = v1823
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1832 int32
	_ = v1832
	var v1837 int64
	_ = v1837
	var v1841 int32
	_ = v1841
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int64
	_ = v1846
	var v1849 int32
	_ = v1849
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1871 int32
	_ = v1871
	var v1900 int32
	_ = v1900
	var v1901 int64
	_ = v1901
	var v1904 int32
	_ = v1904
	var v1907 int32
	_ = v1907
	var v1909 int32
	_ = v1909
	var v1911 int32
	_ = v1911
	var v1919 int32
	_ = v1919
	var v1921 int32
	_ = v1921
	var v1944 int32
	_ = v1944
	var v1947 int32
	_ = v1947
	var v1949 int32
	_ = v1949
	var v1951 int32
	_ = v1951
	var v1957 int32
	_ = v1957
	v4 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(1760)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1756, 4))) = l1
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 2))) = uint16(v4)
	v31, v31__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(1736), v31, v31__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1324, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1308, 4))) = int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1304, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1292, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1280, 4))) = v26 + int32(1276)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1272, 8))) = int64(0)
	base.Simd_p_v128_store(m, v26, int32(1176), v31, v31__h)
	base.Simd_p_v128_store(m, v26, int32(1160), v31, v31__h)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1732, 4))) = v54
	goto L2
L1:
	;
	v1944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))))
	if v1944 == int32(1) {
		goto L431
	} else {
		goto L432
	}
L2:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4400, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v58 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v1921 = int32(0)
	goto L1
L4:
	;
	v1900 = int32(m.ExcTag)
	v1901 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))))
	if v1904 == int32(1) {
		goto L422
	} else {
		goto L423
	}
L5:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395752, 0, 1))))
	if v95 != 0 {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8)))
	v72 = int64(32)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v69, base.I32_wrap_i64(v70), base.I32_wrap_i64(int64(base.Ui64(v70)>>(uint(v72)%64))), base.I32_wrap_i64(v76), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(v72)%64))), int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L13
	}
L7:
	;
	if l2 == int32(0) {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v63 = int32(0)
	F_my_error(m, int32(1046), v63, v63)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v61 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v1921 = int32(1)
	goto L1
L13:
	;
	if v84 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v87 = int32(0)
	F_my_error(m, int32(1465), v87, v87)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v1921 = int32(1)
	goto L1
L16:
	;
	if l2 != 0 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v97 == int32(1) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1697, 1))))
	if v101&int32(128) != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v105 = int32(0)
	F_my_error(m, int32(1419), v105, v105)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v1921 = int32(1)
	goto L1
L21:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v26+int32(1308), int32(6), v121, v122, int32(9), int32(2), int32(8703284), int32(503))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L4
	} else {
		goto L25
	}
L22:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4400, 4)))
	v119 = v114
	v120 = l1 + int32(20)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4400, 4)))
	v119 = v118
	v120 = v118
	goto L21
L25:
	;
	v130 = l0 + int32(296)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v135 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v130, v26+int32(1308), base.F64_convert_i32_u(v133))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L4
	} else {
		goto L28
	}
L26:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v26+int32(1176))
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L4
	} else {
		goto L366
	}
L27:
	;
	v1710 = int32(0)
	v1713 = int32(1)
	v1715 = v1710
	v1716 = v1710
	v1718 = v4
	v1727 = v4
	v1732 = v4
	goto L26
L28:
	;
	if v135 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if l2 != 0 {
		v406 = l1
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v1697 = int32(1)
	v1713 = v1697
	v1715 = int32(0)
	v1716 = v1697
	v1718 = v4
	v1727 = v4
	v1732 = v4
	goto L26
L31:
	;
	v1644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v1644
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v26+int32(1176), v1644)
	mBase = m.M
	v1649 = m.ExcPending
	if v1649 != 0 {
		goto L4
	} else {
		goto L357
	}
L32:
	;
	v1619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v1623 = v1599
	v1624 = v1600
	v1635 = v1611
	v1638 = v1619
	v1640 = v1616
	v1643 = v1599
	goto L31
L33:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 4)))
	v417 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 4))) = v417
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 16, 4))) = v416
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 20, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 44, 4)))
	v428 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v26+int32(112), int32(512), v424, v425, int32(8571306), v417)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L4
	} else {
		goto L98
	}
L34:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 3528, 4)))
	v140 = v26 + int32(1192)
	base.MemoryCopy(m, v140, v137+int32(4), int32(80))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 80, 4))) = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 92, 4)))
	if v146 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4))) = v180
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v183 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v153 = v150
	goto L38
L37:
	;
	v153 = v26 + int32(1276)
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 88, 4))) = v153
	base.Simd_p_fx575(m, v137, v140)
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 109, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 105, 8))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4))) = v137 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 8))) = int64(162)
	v168 = int32(0)
	base.MemoryFill(m, v137+int32(16), v168, int32(76))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 108, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 100, 4))) = v168
	v176 = v137 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 4))) = v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 92, 4))) = v176
	goto L35
L39:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4400, 4)))
	v201 = int32(0)
	v204 = v26 + int32(1756)
	v205 = m.G0
	v207 = v205 + int32(-64)
	m.G0 = v207
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v211 = v26 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 36, 4))) = v211
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	v218 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v211, int32(511), v214, v215, int32(8749693), v201)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L4
	} else {
		goto L47
	}
L40:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v186 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if v183 != int32(3) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1696, 8)))
	if v190&int64(8589934592) != int64(0) {
		goto L39
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	F__Z23mariadb_error_read_onlyv(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L4
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	goto L30
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 40, 4))) = v218
	if v218 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	m.G0 = v207 - int32(-64)
	if v378 != 0 {
		goto L30
	} else {
		goto L92
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 48, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 44, 4))) = int32(16840616)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 52, 4))) = v205 + int32(-8)
	v248 = int32(1)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v253 = F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m, v205+int32(-28), v251, v248)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L4
	} else {
		goto L60
	}
L50:
	;
	v222 = F_access(m, v211, int32(0))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L4
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if v138&int32(64) != v201 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	if v222 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v226 = int32(0)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1440, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, v226, int32(1360), v231)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L4
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v237 = int32(0)
	F_my_error(m, int32(1360), v237, v237)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L4
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(0)
	v378 = v226
	goto L48
L59:
	;
	v378 = int32(1)
	goto L48
L60:
	;
	if v253 == int32(0) {
		v378 = v248
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v257 = int32(16840520)
	v259 = v253 + int32(8)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16840520, 4, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	if v262 == v263 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v270 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16840520, 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v267 = F_strncmp(m, v265, v266, v262)
	mBase = m.M
	v270 = base.B2i32(v267 == int32(0))
	goto L65
L64:
	;
	v270 = int32(0)
	goto L65
L65:
	;
	goto L62
L66:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 4))) = int32(8778683)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4))) = int32(8749694)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v273
	F_my_error(m, int32(1347), int32(0), v207)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v290 = F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m, v253, v205+int32(-8), v285, int32(18629184), int32(1), v205+int32(-20))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L70
	}
L69:
	;
	v378 = v248
	goto L48
L70:
	;
	if v290 != 0 {
		v378 = v248
		goto L48
	} else {
		goto L71
	}
L71:
	;
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 24, 8))) = v292
	v295 = v205 + int32(-40)
	v296 = int32(0)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v300 = F_alloc_root(m, v298, int32(1304))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L4
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v373
	v378 = base.B2i32(v373 == int32(0))
	goto L48
L73:
	;
	if v300 == int32(0) {
		v373 = v296
		goto L72
	} else {
		goto L74
	}
L74:
	;
	base.MemoryFill(m, v300, int32(0), int32(1304))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	v310 = F_strmake_root(m, v307, v308, v309)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L4
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 20, 4))) = v310
	if v310 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v314 = v309
	goto L78
L77:
	;
	v314 = int32(0)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 24, 4))) = v314
	if v310 == int32(0) {
		v366 = v296
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v373 = v366
	goto L72
L80:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	v321 = F_strmake_root(m, v318, v319, v320)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4))) = v321
	if v321 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v325 = v320
	goto L84
L83:
	;
	v325 = int32(0)
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 32, 4))) = v325
	if v321 == int32(0) {
		v366 = v296
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	v332 = F_strmake_root(m, v329, v330, v331)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L4
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 44, 4))) = v332
	if v332 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v336 = v331
	goto L89
L88:
	;
	v336 = int32(0)
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4))) = v336
	if v332 == int32(0) {
		v366 = v296
		goto L79
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 556, 4))) = int32(-1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2320, 4)))
	v343 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 613, 1))) = uint8(v343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 240, 4))) = v342
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 20, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v300+int32(756), int32(2), v349, v350, int32(7), v343, int32(8705699), int32(3977))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L4
	} else {
		goto L91
	}
L91:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 4))) = v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 12, 4))) = v300 + int32(4)
	v366 = v300
	goto L79
L92:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1756, 4)))
	if v387 != 0 {
		v406 = v387
		goto L33
	} else {
		goto L93
	}
L93:
	;
	v388 = int32(1)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))))
	if v394 == v388 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v397 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))) = uint8(v397)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4)))
	F_my_free(m, v399)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L4
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1744, 4))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1740, 4))) = v392
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1732, 4))) = v391
	v1599 = int32(0)
	v1600 = v388
	v1611 = v4
	v1616 = v4
	goto L32
L97:
	;
	goto L96
L98:
	;
	v430 = int32(0)
	v435 = F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m, v430, v26+int32(112), v430, v430)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L4
	} else {
		goto L99
	}
L99:
	;
	v438 = l2 ^ int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 624, 4))) = v435
	if v435 != int32(2) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v1713 = int32(1)
	v1715 = int32(0)
	v1716 = v438
	v1718 = v4
	v1727 = v4
	v1732 = v4
	goto L26
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 616, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 624, 4))) = int32(1)
	F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m, l0, v406)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L4
	} else {
		goto L126
	}
L102:
	;
	if l2 == int32(0) {
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v513
	F_my_error(m, int32(1361), int32(0), v26)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L4
	} else {
		goto L125
	}
L105:
	;
	v447 = m.G0
	v449 = v447 - int32(400)
	m.G0 = v449
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 244, 4)))
	if v453 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v504 == int32(0) {
		goto L101
	} else {
		goto L124
	}
L107:
	;
	v454 = int32(388)
	goto L109
L108:
	;
	v454 = int32(28)
	goto L109
L109:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v454)), 0, 4)))
	if v453 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v459 = int32(380)
	goto L112
L111:
	;
	v459 = int32(20)
	goto L112
L112:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v459)), 0, 4)))
	v462 = int32(192)
	v463 = F_strmake(m, v449, v461, v462)
	mBase = m.M
	v464 = int32(1)
	v467 = F_strmake(m, v463+v464, v456, v462)
	mBase = m.M
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+v464)), 0, 4))) = v470
	v474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(5))), 0, 4))) = uint32(v474)
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v476 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	m.G0 = v449 + int32(400)
	goto L106
L114:
	;
	v504 = int32(0)
	goto L113
L115:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if v479 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v484 = v467 - v449 + int32(9)
	v486 = v479
	goto L117
L117:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 848, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 340, 4)))
	if v484 == v491 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L114
L119:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 336, 4)))
	v494 = F_memcmp(m, v493, v449, v484)
	mBase = m.M
	if v494 == int32(0) {
		v504 = v486
		goto L113
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	if v490 != 0 {
		v486 = v490
		goto L117
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	goto L118
L124:
	;
	goto L104
L125:
	;
	goto L100
L126:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v525 != 0 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v1548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1548)), 4400, 4)))
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 8, 4)))
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v1551
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v1550
	F_my_error(m, int32(4181), int32(2048), v26+int32(16))
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L4
	} else {
		goto L348
	}
L128:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 664, 4)))
	v591 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, v588, int32(42))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L4
	} else {
		goto L147
	}
L129:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 20, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 28, 4)))
	v529 = F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m, l0, v526, v527, int32(0))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L4
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = int32(16768944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 624, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 556, 4))) = int32(6)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4)))
	v541 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4))) = v541
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v550 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v543+int32(3528), v406, v541, v541, v26+int32(36))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L4
	} else {
		goto L135
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4))) = v529
	if v529 == int32(0) {
		goto L100
	} else {
		goto L133
	}
L133:
	;
	goto L128
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4))) = v561
	if v561 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	if v550 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4))) = v540
	v561 = v554
	goto L134
L137:
	;
	goto L138
L138:
	;
	v556 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4))) = v556
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4))) = v540
	v561 = v556
	goto L134
L139:
	;
	if l2 != 0 {
		goto L27
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	v574 = v572 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 340, 4))) = v574
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 336, 4))) = v574
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 4, 4)))
	if v577 == int32(0) {
		goto L128
	} else {
		goto L145
	}
L142:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
	if v566 != int32(1146) {
		goto L30
	} else {
		goto L143
	}
L143:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L4
	} else {
		goto L144
	}
L144:
	;
	v1545 = v4
	v1546 = v4
	v1547 = int32(0)
	goto L127
L145:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 120, 4)))
	m.T0[v582].(func(*base.Module, int32, int32))(m, v577, int32(0))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L4
	} else {
		goto L146
	}
L146:
	;
	goto L128
L147:
	;
	if v591 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v594 = int32(0)
	v1713 = int32(1)
	v1715 = v594
	v1716 = v438
	v1718 = v594
	v1727 = v588
	v1732 = v589
	goto L26
L149:
	;
	goto L150
L150:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 140, 4)))
	if v596 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1524)), 4400, 4)))
	v1532 = F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state(m, v596, l0, v406, v1525+int32(8), v26+int32(1732), v26+int32(1176))
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L4
	} else {
		goto L343
	}
L152:
	;
	v695 = v26 + int32(1732)
	v697 = v26 + int32(1176)
	v699 = v26 + int32(1160)
	v700 = m.G0
	v702 = v700 - int32(2352)
	m.G0 = v702
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 148, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v706 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 156, 4))) = v706
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 152, 4))) = v702 + int32(816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 104, 4))) = int32(18519724)
	v713, v713__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v702, int32(108), v713, v713__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 124, 2))) = uint16(v706)
	v718 = int32(1)
	goto L169
L153:
	;
	if l2 == int32(0) {
		v1545 = v588
		v1546 = v589
		v1547 = int32(1)
		goto L127
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	if l2 == int32(0) {
		goto L151
	} else {
		goto L165
	}
L156:
	;
	goto L157
L157:
	;
	v605 = F_alloc_root(m, v588+int32(560), int32(668))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if v605 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L4
	} else {
		goto L161
	}
L160:
	;
	goto L158
L161:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L162:
	;
	v615 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 140, 4))) = v615
	v618 = int32(1)
	v1713 = v618
	v1715 = v618
	v1716 = v615
	v1718 = v615
	v1727 = v588
	v1732 = v589
	goto L26
L163:
	;
	goto L164
L164:
	;
	v621, v621__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v605, int32(24), v621, v621__h)
	v624 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 580, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 568, 4))) = v624
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 52, 1))) = uint8(v624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 48, 4))) = v588
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 592, 4))) = v624
	v633 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 572, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 604, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 584, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 616, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 596, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 628, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 608, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 576, 4))) = v605 + int32(572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 588, 4))) = v605 + int32(584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 600, 4))) = v605 + int32(596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 612, 4))) = v605 + int32(608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 640, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 624, 4))) = v605 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 620, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 652, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 636, 4))) = v605 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 632, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 664, 4))) = v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 648, 4))) = v605 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 644, 4))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 660, 4))) = v605 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 656, 4))) = v633
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v605, v624, v621, v621__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 140, 4))) = v605
	v693 = v605
	goto L152
L165:
	;
	v693 = v596
	goto L152
L166:
	;
	v1501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 124, 1))))
	if v1501 == int32(1) {
		goto L334
	} else {
		goto L335
	}
L167:
	;
	v1463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 92, 1))))
	if v1463 == int32(1) {
		goto L326
	} else {
		goto L327
	}
L168:
	;
	v1489 = int32(1)
	goto L166
L169:
	;
	v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 52, 1))))
	if v719 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L168
L171:
	;
	v1420 = int32(m.ExcTag)
	v1421 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v702
	v1424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 124, 1))))
	if v1424 == int32(1) {
		goto L318
	} else {
		goto L319
	}
L172:
	;
	F_my_message(m, int32(1064), v693+int32(53), int32(0))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L171
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	v731 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 344, 8)))
	v733 = int64(32)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 8)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 108, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 4, 4)))
	v745 = m.T0[v744].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v729, base.I32_wrap_i64(v731), base.I32_wrap_i64(int64(base.Ui64(v731)>>(uint(v733)%64))), base.I32_wrap_i64(v737), base.I32_wrap_i64(int64(base.Ui64(v737)>>(uint(v733)%64))), int32(0))
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L171
	} else {
		goto L176
	}
L175:
	;
	v1489 = v718
	goto L166
L176:
	;
	if v745 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v748 = int32(0)
	F_my_error(m, int32(1435), v748, v748)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L171
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 4)))
	v755 = F__Z23error_if_mysql50_prefixPKcj(m, v753, int32(1458))
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L171
	} else {
		goto L181
	}
L180:
	;
	goto L168
L181:
	;
	if v755 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L182
	}
L182:
	;
	v757 = F__Z18sp_process_definerP3THD(m, l0)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L171
	} else {
		goto L183
	}
L183:
	;
	if v757 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L184
	}
L184:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 44, 4))) = v759
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 40, 4))) = v759
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4396, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 2492, 4)))
	if v763 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v774 = v763
	goto L188
L186:
	;
	goto L187
L187:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4476, 4)))
	if v850 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L188:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 4, 4)))
	v794 = v787
	goto L190
L189:
	;
	goto L187
L190:
	;
	F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m, v794, l0, v704, int32(0))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L171
	} else {
		goto L192
	}
L191:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 4, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 188, 4)))
	if v826 != 0 {
		v774 = v826
		goto L188
	} else {
		goto L199
	}
L192:
	;
	v814 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 68, 1))))
	if v814&int32(4) == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 44, 4)))
	v822 = m.T0[v821].(func(*base.Module, int32, int32, int32) int32)(m, v794, l0, int32(0))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L171
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 184, 4)))
	if v824 != 0 {
		v794 = v824
		goto L190
	} else {
		goto L198
	}
L196:
	;
	if v822 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L197
	}
L197:
	;
	goto L195
L198:
	;
	goto L191
L199:
	;
	goto L189
L200:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 20, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 28, 4)))
	v886 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v702+int32(1840), int32(511), v882, v883, int32(8766166), int32(0))
	mBase = m.M
	v887 = m.ExcPending
	if v887 != 0 {
		goto L171
	} else {
		goto L208
	}
L201:
	;
	v854 = v705 + int32(4480)
	v856 = F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m, v693, v854, int32(0))
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L171
	} else {
		goto L203
	}
L202:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 64, 4))) = v868
	F_my_error(m, int32(4031), int32(0), v702-int32(-64))
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L171
	} else {
		goto L207
	}
L203:
	;
	if v856 == int32(0) {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4492, 1))))
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 160, 1))))
	if v860&v861 != v860 {
		goto L202
	} else {
		goto L205
	}
L205:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 164, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4488, 4)))
	if v864 == v865 {
		goto L200
	} else {
		goto L206
	}
L206:
	;
	goto L202
L207:
	;
	v1489 = v718
	goto L166
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 148, 4))) = v886
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 144, 4))) = v702 + int32(1840)
	v896 = v406 + int32(20)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 8, 4)))
	v902 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v702+int32(1328), int32(511), v897, v899, int32(8749693), int32(0))
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L171
	} else {
		goto L209
	}
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 140, 4))) = v902
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 136, 4))) = v702 + int32(1328)
	if v902 == int32(0) {
		v1489 = v718
		goto L166
	} else {
		goto L210
	}
L210:
	;
	v911 = v406 + int32(28)
	v915 = F_access(m, v702+int32(1328), int32(0))
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L171
	} else {
		goto L211
	}
L211:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	if v915 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 140, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 568, 4)))
	v925 = base.B2i32(v921 != int32(0))
	goto L214
L213:
	;
	v925 = int32(1)
	goto L214
L214:
	;
	v926 = m.G0
	v928 = v926 - int32(128)
	m.G0 = v928
	base.MemoryFill(m, v928+int32(16), int32(0), int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 120, 4))) = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 124, 1))) = uint8(v925)
	v938 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 8))) = v938
	v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 8))) = v940
	v942 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 56, 8))) = v942
	v946 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, v697, v928+int32(8))
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L171
	} else {
		goto L215
	}
L215:
	;
	m.G0 = v928 + int32(128)
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 140, 4)))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 568, 4)))
	if v952 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v957 = F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_(m, v702+int32(144), v702+int32(152))
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		goto L171
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	if v915 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L219:
	;
	if v957 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L220
	}
L220:
	;
	v961 = F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_(m, v699, v702+int32(152), v697)
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L171
	} else {
		goto L221
	}
L221:
	;
	if v961 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L222
	}
L222:
	;
	goto L218
L223:
	;
	v1340 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 24, 4))) = v1340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 20, 4))) = v993
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 16, 4))) = int32(8861934)
	v1346 = v702 + int32(1328)
	v1348 = int32(16)
	v1351 = m.G0
	v1353 = v1351 - v1348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 12, 4))) = v702 + v1348
	if v991 == v1340 {
		v1383 = v1346
		goto L304
	} else {
		goto L305
	}
L224:
	;
	v1102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 128, 8))) = v1102
	goto L268
L225:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 3528, 4)))
	if v965&int32(16) != 0 {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 140, 4)))
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 568, 4)))
	if v1095 == int32(0) {
		goto L224
	} else {
		goto L266
	}
L228:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 4400, 4)))
	v974 = F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_(m, v702+int32(136), v702+int32(152))
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L171
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 4)))
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 8, 4)))
	if v965&int32(2) == int32(0) {
		goto L223
	} else {
		goto L238
	}
L231:
	;
	if v974 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L232
	}
L232:
	;
	v978 = F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_(m, v699, v702+int32(152), v697)
	mBase = m.M
	v979 = m.ExcPending
	if v979 != 0 {
		goto L171
	} else {
		goto L233
	}
L233:
	;
	if v978 != 0 {
		v1489 = v718
		goto L166
	} else {
		goto L234
	}
L234:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, v697, int32(2))
	mBase = m.M
	v982 = m.ExcPending
	if v982 != 0 {
		goto L171
	} else {
		goto L235
	}
L235:
	;
	v985 = int32(0)
	v987 = F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state(m, v693, l0, v406, v969+int32(8), v985, v985)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L171
	} else {
		goto L236
	}
L236:
	;
	if v987 == int32(0) {
		goto L224
	} else {
		goto L237
	}
L237:
	;
	v1489 = v718
	goto L166
L238:
	;
	v998 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 56, 4))) = v998
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 52, 4))) = v993
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 48, 4))) = int32(8861934)
	v1004 = v702 + int32(1328)
	v1009 = m.G0
	v1011 = v1009 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 12, 4))) = v702 + int32(48)
	if v991 == v998 {
		v1041 = v1004
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 1436, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 32, 4))) = v702 + int32(1328)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1359), v1050, v702+int32(32))
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L171
	} else {
		goto L253
	}
L240:
	;
	v1046 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 1))) = uint8(v1046)
	goto L239
L241:
	;
	v1015 = v702 + int32(1839)
	v1016 = v1004
	v1018 = v991
	goto L242
L242:
	;
	if v1016 == v1015 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	v1041 = v1022
	goto L240
L244:
	;
	v1041 = v1015
	goto L240
L245:
	;
	goto L246
L246:
	;
	v1022 = v1016
	v1024 = v1018
	goto L248
L247:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 12, 4))) = v1036 + int32(4)
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 4)))
	if v1040 != 0 {
		v1016 = v1022
		v1018 = v1040
		goto L242
	} else {
		goto L252
	}
L248:
	;
	v1027 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 1))) = uint8(v1027)
	if v1027 == int32(0) {
		goto L247
	} else {
		goto L250
	}
L249:
	;
	v1041 = v1015
	goto L240
L250:
	;
	v1031 = int32(1)
	v1034 = v1022 + v1031
	if v1034 != v1015 {
		v1022 = v1034
		v1024 = v1024 + v1031
		goto L248
	} else {
		goto L251
	}
L251:
	;
	goto L249
L252:
	;
	goto L243
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 72, 4))) = int32(18519724)
	v1062, v1062__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v702, int32(76), v1062, v1062__h)
	v1065 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 92, 2))) = uint16(v1065)
	goto L254
L254:
	;
	F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc(m, l0, v695, v702+int32(72), v702+int32(96), v702+int32(160))
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1075 = int32(m.ExcTag)
	v1076 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v702
	v1079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 92, 1))))
	if v1079 == int32(1) {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	goto L167
L258:
	;
	v1082 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 92, 1))) = uint8(v1082)
	goto L261
L259:
	;
	goto L260
L260:
	;
	{
		m.ExcTag = uint32(v1075)
		m.ExcVals[0] = uint64(v1076)
		m.ExcPending = 1
	}
	goto L171
L261:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 76, 4)))
	F_my_free(m, v1084)
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	goto L260
L263:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1092 = m.ExcPending
	if v1092 != 0 {
		goto L171
	} else {
		goto L265
	}
L264:
	;
	goto L262
L265:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L266:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, v697, int32(2))
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L171
	} else {
		goto L267
	}
L267:
	;
	goto L224
L268:
	;
	v1107 = F_alloc_root(m, v704+int32(560), int32(184))
	mBase = m.M
	v1108 = m.ExcPending
	if v1108 != 0 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	if v1107 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L270:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1114 = m.ExcPending
	if v1114 != 0 {
		goto L171
	} else {
		goto L272
	}
L271:
	;
	goto L269
L272:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L273:
	;
	v1336 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v697)
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L171
	} else {
		goto L301
	}
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 164, 4))) = int32(2)
	v1119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 160, 1))) = uint8(v1119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 156, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 152, 4))) = int32(8951523)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 144, 8))) = int64(-1)
	v1127 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 136, 8))) = v1127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 24, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 4, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 0, 4))) = v693
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 80, 8))) = v1127
	v1136, v1136__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1107, int32(88), v1136, v1136__h)
	base.Simd_p_v128_store(m, v1107, int32(104), v1136, v1136__h)
	base.Simd_p_v128_store(m, v1107, int32(120), v1136, v1136__h)
	base.Simd_p_v128_store(m, v1107, int32(8), v1136, v1136__h)
	base.Simd_p_v128_store(m, v1107, int32(168), v1136, v1136__h)
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v1151 | int32(4)
	v1155 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4))))
	v1156 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 144, 8))) = v1155 + v1156*int64(1000000)
	v1168 = F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m, v1119, v702+int32(136), int32(16840520), v702+int32(128), int32(18629184))
	mBase = m.M
	v1169 = m.ExcPending
	if v1169 != 0 {
		goto L171
	} else {
		goto L275
	}
L275:
	;
	if v1168 != 0 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	goto L279
L277:
	;
	goto L278
L278:
	;
	v1179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 136, 8))) = v1179
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m, v702+int32(160), l0+int32(2648), v1185)
	mBase = m.M
	v1187 = m.ExcPending
	if v1187 != 0 {
		goto L171
	} else {
		goto L284
	}
L279:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v1170)
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1178 = m.ExcPending
	if v1178 != 0 {
		goto L171
	} else {
		goto L283
	}
L282:
	;
	goto L273
L283:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L284:
	;
	v1188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 152, 8))) = v1188
	F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc(m, l0, v695, v702+int32(104), v1107+int32(44), v702+int32(160))
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L171
	} else {
		goto L285
	}
L285:
	;
	v1200 = F__ZN13Binary_string5c_ptrEv(m, v702+int32(108))
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L171
	} else {
		goto L286
	}
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 36, 4))) = v1200
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 40, 4))) = v1203
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v1206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 52, 8))) = v1206
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v1209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 60, 8))) = v1209
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 4)))
	v1212 = F__Z24get_default_db_collationP3THDPKc(m, l0, v1211)
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L171
	} else {
		goto L287
	}
L287:
	;
	v1214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 68, 8))) = v1214
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4400, 4)))
	v1217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 20, 8))) = v1217
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4476, 4)))
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4488, 4)))
	v1221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4492, 1))))
	v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4480, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 72, 8))) = v1222
	F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger(m, v693, v1221, v1220, v1219, v702+int32(72), v1107)
	mBase = m.M
	v1227 = m.ExcPending
	if v1227 != 0 {
		goto L171
	} else {
		goto L288
	}
L288:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1229 = m.G0
	v1231 = v1229 - int32(32)
	m.G0 = v1231
	v1233 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 592, 4))) = v1233
	v1235 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 572, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 580, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 664, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 584, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 656, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 616, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 628, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 608, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 640, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 620, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 652, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 632, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 576, 4))) = v693 + int32(572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 588, 4))) = v693 + int32(584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 660, 4))) = v693 + int32(656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 612, 4))) = v693 + int32(608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 624, 4))) = v693 + int32(620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 636, 4))) = v693 + int32(632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 648, 4))) = v693 + int32(644)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 644, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 604, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 596, 4))) = v1235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 600, 4))) = v693 + int32(596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 28, 4))) = v1228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 24, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 20, 4))) = int32(11643)
	v1294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 8, 8))) = v1294
	v1300 = F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m, v693, v1231+int32(8), v1231+int32(28))
	mBase = m.M
	v1301 = m.ExcPending
	if v1301 != 0 {
		goto L171
	} else {
		goto L289
	}
L289:
	;
	m.G0 = v1231 + int32(32)
	if v1300 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1307 = int32(0)
	v1313 = F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m, v1307, v702+int32(144), int32(16840528), v693, int32(18629216))
	mBase = m.M
	v1314 = m.ExcPending
	if v1314 != 0 {
		goto L171
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	v1321 = F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m, v693, v1107+int32(20), int32(1))
	mBase = m.M
	v1322 = m.ExcPending
	if v1322 != 0 {
		goto L171
	} else {
		goto L295
	}
L293:
	;
	if v1313 == int32(0) {
		v1489 = v1307
		goto L166
	} else {
		goto L294
	}
L294:
	;
	goto L292
L295:
	;
	goto L296
L296:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 4, 4)))
	F__ZN7sp_head7destroyEPS_(m, v1323)
	mBase = m.M
	v1325 = m.ExcPending
	if v1325 != 0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L273
L298:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		goto L171
	} else {
		goto L300
	}
L299:
	;
	goto L297
L300:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L301:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v699)
	mBase = m.M
	v1339 = m.ExcPending
	if v1339 != 0 {
		goto L171
	} else {
		goto L302
	}
L302:
	;
	goto L168
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v702 + int32(1328)
	F_my_error(m, int32(1359), int32(0), v702)
	mBase = m.M
	v1396 = m.ExcPending
	if v1396 != 0 {
		goto L171
	} else {
		goto L317
	}
L304:
	;
	v1388 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 1))) = uint8(v1388)
	goto L303
L305:
	;
	v1357 = v702 + int32(1839)
	v1358 = v1346
	v1360 = v991
	goto L306
L306:
	;
	if v1358 == v1357 {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v1383 = v1364
	goto L304
L308:
	;
	v1383 = v1357
	goto L304
L309:
	;
	goto L310
L310:
	;
	v1364 = v1358
	v1366 = v1360
	goto L312
L311:
	;
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 12, 4))) = v1378 + int32(4)
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 0, 4)))
	if v1382 != 0 {
		v1358 = v1364
		v1360 = v1382
		goto L306
	} else {
		goto L316
	}
L312:
	;
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 1))) = uint8(v1369)
	if v1369 == int32(0) {
		goto L311
	} else {
		goto L314
	}
L313:
	;
	v1383 = v1357
	goto L304
L314:
	;
	v1373 = int32(1)
	v1376 = v1364 + v1373
	if v1376 != v1357 {
		v1364 = v1376
		v1366 = v1366 + v1373
		goto L312
	} else {
		goto L315
	}
L315:
	;
	goto L313
L316:
	;
	goto L307
L317:
	;
	goto L170
L318:
	;
	v1427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 124, 1))) = uint8(v1427)
	goto L321
L319:
	;
	goto L320
L320:
	;
	{
		m.ExcTag = uint32(v1420)
		m.ExcVals[0] = uint64(v1421)
		m.ExcPending = 1
	}
	goto L4
L321:
	;
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 108, 4)))
	F_my_free(m, v1429)
	mBase = m.M
	v1431 = m.ExcPending
	if v1431 != 0 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	goto L320
L323:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1437 = m.ExcPending
	if v1437 != 0 {
		goto L4
	} else {
		goto L325
	}
L324:
	;
	goto L322
L325:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L326:
	;
	v1466 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 92, 1))) = uint8(v1466)
	goto L329
L327:
	;
	goto L328
L328:
	;
	v1489 = int32(0)
	goto L166
L329:
	;
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 76, 4)))
	F_my_free(m, v1468)
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L331
	} else {
		goto L332
	}
L330:
	;
	goto L328
L331:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L4
	} else {
		goto L333
	}
L332:
	;
	goto L330
L333:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L334:
	;
	v1504 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 124, 1))) = uint8(v1504)
	goto L337
L335:
	;
	goto L336
L336:
	;
	m.G0 = v702 + int32(2352)
	v1518 = int32(0)
	v1519 = int32(1)
	if v1489 == v1518 {
		v1599 = v1519
		v1600 = v1518
		v1611 = v588
		v1616 = v589
		goto L32
	} else {
		goto L342
	}
L337:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 108, 4)))
	F_my_free(m, v1506)
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		goto L339
	} else {
		goto L340
	}
L338:
	;
	goto L336
L339:
	;
	m.ExcPending = 0
	m.G0 = v702
	F__ZSt9terminatev(m)
	mBase = m.M
	v1514 = m.ExcPending
	if v1514 != 0 {
		goto L4
	} else {
		goto L341
	}
L340:
	;
	goto L338
L341:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L342:
	;
	v1713 = v1519
	v1715 = v1519
	v1716 = v1518
	v1718 = v1519
	v1727 = v588
	v1732 = v589
	goto L26
L343:
	;
	if v1532 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	v1599 = int32(1)
	v1600 = int32(1)
	v1611 = v588
	v1616 = v589
	goto L32
L345:
	;
	goto L346
L346:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		goto L4
	} else {
		goto L347
	}
L347:
	;
	v1545 = v588
	v1546 = v589
	v1547 = int32(1)
	goto L127
L348:
	;
	v1563 = F_my_delete(m, v26+int32(640), int32(0))
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L4
	} else {
		goto L349
	}
L349:
	;
	v1565 = int32(1)
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 556, 4)))
	v1572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))))
	if v1572 == v1565 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1575 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))) = uint8(v1575)
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4)))
	F_my_free(m, v1577)
	mBase = m.M
	v1579 = m.ExcPending
	if v1579 != 0 {
		goto L4
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1744, 4))) = v1568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1740, 4))) = v1568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4))) = v1569
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1732, 4))) = v1567
	if v1571 == int32(5) {
		goto L354
	} else {
		goto L355
	}
L353:
	;
	goto L352
L354:
	;
	v1713 = int32(1)
	v1715 = v1547
	v1716 = v1565
	v1718 = int32(0)
	v1727 = v1545
	v1732 = v1546
	goto L26
L355:
	;
	goto L356
L356:
	;
	v1588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v1588 | int64(268435456)
	v1623 = v1547
	v1624 = v1565
	v1635 = v1545
	v1638 = v1588
	v1640 = v1546
	v1643 = int32(0)
	goto L31
L357:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4)))
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1740, 4)))
	v1654 = F__Z13write_bin_logP3THDbPKcmb(m, l0, int32(1), v1651, v1652, int32(0))
	mBase = m.M
	v1655 = m.ExcPending
	if v1655 != 0 {
		goto L4
	} else {
		goto L358
	}
L358:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v1638
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	base.MemoryFill(m, v26+int32(44), int32(0), int32(68))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = int32(8744215)
	if l2 != 0 {
		goto L359
	} else {
		goto L360
	}
L359:
	;
	v1670 = int32(6)
	goto L361
L360:
	;
	v1670 = int32(4)
	goto L361
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v1670
	if l2 != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1674 = int32(8774006)
	goto L364
L363:
	;
	v1674 = int32(8747399)
	goto L364
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v1674
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676)), 4400, 4)))
	v1678 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 8))) = v1678
	v1680 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 8))) = v1680
	F__Z14backup_log_ddlPK15backup_log_info(m, v26+int32(36))
	mBase = m.M
	v1685 = m.ExcPending
	if v1685 != 0 {
		goto L4
	} else {
		goto L365
	}
L365:
	;
	v1713 = base.B2i32(v1654 != int32(0))
	v1715 = v1623
	v1716 = v1624
	v1718 = v1643
	v1727 = v1635
	v1732 = v1640
	goto L26
L366:
	;
	v1741 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v26+int32(1160))
	mBase = m.M
	v1742 = m.ExcPending
	if v1742 != 0 {
		goto L4
	} else {
		goto L367
	}
L367:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1324, 4)))
	if v1743 != 0 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v130, v1743)
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L4
	} else {
		goto L371
	}
L369:
	;
	goto L370
L370:
	;
	if v1718 != 0 {
		goto L372
	} else {
		goto L373
	}
L371:
	;
	goto L370
L372:
	;
	v1746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v1746, int32(2), int32(0))
	mBase = m.M
	v1750 = m.ExcPending
	if v1750 != 0 {
		goto L4
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1809 = int32(0)
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1756, 4)))
	if base.B2i32(v1808 != v1809)&base.B2i32(v1811 != v1809)&v1715 != 0 {
		goto L396
	} else {
		goto L397
	}
L375:
	;
	v1754 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, l0+int32(10564), l0, int32(0))
	mBase = m.M
	v1755 = m.ExcPending
	if v1755 != 0 {
		goto L4
	} else {
		goto L376
	}
L376:
	;
	if v1754 != 0 {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 556, 4)))
	if v1757 == int32(5) {
		goto L380
	} else {
		goto L381
	}
L378:
	;
	goto L379
L379:
	;
	v1797 = int32(27471064)
	v1798 = F___pthread_mutex_lock(m, v1797)
	mBase = m.M
	v1799 = int32(18559224)
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4))) = v1801 + int32(1)
	v1806 = F___pthread_mutex_unlock(m, v1797)
	mBase = m.M
	goto L395
L380:
	;
	v1760 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 544, 8))) = v1760
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 8, 8))) = v1760
	v1764 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 17, 2))) = uint16(v1764)
	v1766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 564, 1))))
	if v1766 == v1764 {
		goto L384
	} else {
		goto L385
	}
L381:
	;
	goto L382
L382:
	;
	v1783 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v1783)
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1785 == int32(2) {
		goto L390
	} else {
		goto L391
	}
L383:
	;
	goto L382
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 536, 8))) = int64(0)
	goto L386
L385:
	;
	goto L386
L386:
	;
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 688, 4)))
	v1774 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 80, 4))) = v1774
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 16, 1))) = uint8(v1774)
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 560, 4)))
	v1780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 564, 1))))
	if v1780 != 0 {
		goto L387
	} else {
		goto L388
	}
L387:
	;
	v1781 = v1778
	goto L389
L388:
	;
	v1781 = v1774
	goto L389
L389:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 556, 4))) = v1781
	goto L383
L390:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		goto L4
	} else {
		goto L393
	}
L391:
	;
	goto L392
L392:
	;
	v1790 = m.G1
	v1793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790+int32(368))), 0, 4)))
	goto L394
L393:
	;
	goto L392
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 0, 4))) = int32(0)
	goto L379
L395:
	;
	goto L374
L396:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v1732, int32(8))
	mBase = m.M
	v1818 = m.ExcPending
	if v1818 != 0 {
		goto L4
	} else {
		goto L399
	}
L397:
	;
	goto L398
L398:
	;
	if v1716 != 0 {
		goto L400
	} else {
		goto L401
	}
L399:
	;
	goto L398
L400:
	;
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m, v1819, v26+int32(1192))
	mBase = m.M
	v1823 = m.ExcPending
	if v1823 != 0 {
		goto L4
	} else {
		goto L403
	}
L401:
	;
	goto L402
L402:
	;
	if v1713|v1741 != 0 {
		goto L404
	} else {
		goto L405
	}
L403:
	;
	goto L402
L404:
	;
	v1921 = int32(1)
	goto L1
L405:
	;
	goto L406
L406:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v1829 == int32(0) {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1837 = int64(0)
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 556, 4)))
	switch v1841 - int32(3) {
	case 0:
		goto L414
	default:
		goto L413
	case 2, 3:
		goto L411
	}
L408:
	;
	v1832 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 564, 1))))
	if v1832 == int32(0) {
		goto L407
	} else {
		goto L409
	}
L409:
	;
	v1921 = int32(0)
	goto L1
L410:
	;
	goto L3
L411:
	;
	goto L410
L412:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 544, 8))) = v1837
	goto L420
L413:
	;
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 688, 4)))
	v1853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 552, 4))) = v1853
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 536, 8))) = v1837
	v1858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 564, 1))))
	if v1858 != 0 {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 688, 4)))
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1844)), 60, 4)))
	v1846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 536, 8))) = v1846 + v1837
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 552, 4))) = v1845 + v1849
	goto L412
L415:
	;
	v1859 = int32(3)
	goto L417
L416:
	;
	v1859 = int32(1)
	goto L417
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 556, 4))) = v1859
	if v1858 == int32(0) {
		goto L412
	} else {
		goto L418
	}
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 560, 4))) = int32(3)
	goto L412
L420:
	;
	goto L421
L421:
	;
	v1871 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828+int32(18))), 0, 1))) = uint8(v1871)
	goto L411
L422:
	;
	v1907 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))) = uint8(v1907)
	goto L425
L423:
	;
	goto L424
L424:
	;
	{
		m.ExcTag = uint32(v1900)
		m.ExcVals[0] = uint64(v1901)
		m.ExcPending = 1
	}
	goto L429
L425:
	;
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4)))
	F_my_free(m, v1909)
	mBase = m.M
	v1911 = m.ExcPending
	if v1911 != 0 {
		goto L427
	} else {
		goto L428
	}
L426:
	;
	goto L424
L427:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1919 = m.ExcPending
	if v1919 != 0 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	goto L426
L429:
	;
	return int32(0)
L430:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L431:
	;
	v1947 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1752, 1))) = uint8(v1947)
	goto L434
L432:
	;
	goto L433
L433:
	;
	m.G0 = v26 + int32(1760)
	return v1921
L434:
	;
	v1949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1736, 4)))
	F_my_free(m, v1949)
	mBase = m.M
	v1951 = m.ExcPending
	if v1951 != 0 {
		goto L436
	} else {
		goto L437
	}
L435:
	;
	goto L433
L436:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1957 = m.ExcPending
	if v1957 != 0 {
		goto L429
	} else {
		goto L438
	}
L437:
	;
	goto L435
L438:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v108 int32
	_ = v108
	var v110 int64
	_ = v110
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v139 int64
	_ = v139
	var v147 int32
	_ = v147
	var v149 int64
	_ = v149
	var v153 int64
	_ = v153
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v159 float64
	_ = v159
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v204 int64
	_ = v204
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	var v214 int64
	_ = v214
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v220 int64
	_ = v220
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v230 float64
	_ = v230
	var v235 int32
	_ = v235
	var v237 int64
	_ = v237
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v252 int64
	_ = v252
	var v258 int64
	_ = v258
	var v259 int64
	_ = v259
	var v266 int64
	_ = v266
	var v274 int32
	_ = v274
	var v276 int64
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v303 int64
	_ = v303
	var v307 int64
	_ = v307
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int64
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int64
	_ = v384
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v390 int64
	_ = v390
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(368)
	m.G0 = v10
	if l0 == v2 {
		v428 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(368)
	return v428
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v14 == int32(0) {
		v428 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = l0
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v24 != int32(4) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v428 = int32(0)
	goto L1
L6:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	if v422 != 0 {
		v17 = v17 + int32(56)
		goto L4
	} else {
		goto L83
	}
L7:
	;
	v28 = v10 + int32(288)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v35 = v33 & int32(511)
	if base.Ui32(v35) <= base.Ui32(int32(256)) {
		goto L32
	} else {
		goto L33
	}
L8:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 312, 4)))
	switch v296 - int32(2) {
	case 0:
		goto L50
	default:
		goto L6
	case 2, 4, 6:
		goto L48
	case 7, 8:
		goto L51
	case 10:
		goto L49
	}
L9:
	;
	v280 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v280
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v288 = int32(base.Ui32(v282^int32(-1))>>(uint(int32(11))%32)) & v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v288
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v291&int32(8192) != 0 {
		goto L43
	} else {
		goto L44
	}
L10:
	;
	if v33&int32(32768) != 0 {
		goto L40
	} else {
		goto L41
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(2)
	v266 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = int32(18630892)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v266
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(13)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v250
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v252
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = int64(0)
	v258 = int64(-1)
	v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v258<<(uint(v259)%64) ^ v258
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(12)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v235
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v237
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = int64(0)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = base.I64_extend_i32_u(v243 - int32(1))
	goto L9
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(14)
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v224
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v226
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v228
	v230 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = base.I32_trunc_sat_f64_s(v230)
	goto L9
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(8)
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v214
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v216
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v218
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = uint32(v220)
	goto L9
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(7)
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v204
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v206
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v208
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = uint32(v210)
	goto L9
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(6)
	v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v194
	v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v196
	v198 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v200
	goto L9
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(5)
	v184 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v184
	v186 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v186
	v188 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v190
	goto L9
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(4)
	v174 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v174
	v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v176
	v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v178
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v180
	goto L9
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(3)
	v164 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v164
	v166 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v166
	v168 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v168
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v170
	goto L9
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(14)
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v153
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v155
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v157
	v159 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = base.I32_trunc_sat_f64_s(v159)
	goto L9
L22:
	;
	if v33&int32(32768) != 0 {
		goto L37
	} else {
		goto L38
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(2)
	v139 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = int32(18630892)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v139
	goto L9
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(13)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v123
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = int64(0)
	v131 = int64(-1)
	v132 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v131<<(uint(v132)%64) ^ v131
	goto L9
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(12)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v108
	v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v110
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = int64(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = base.I64_extend_i32_u(v116 - int32(1))
	goto L9
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(8)
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v98
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v100
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v102
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = uint32(v104)
	goto L9
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(7)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v88
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v90
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v92
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = uint32(v94)
	goto L9
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(6)
	v78 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v78
	v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v80
	v82 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v84
	goto L9
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(5)
	v68 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v68
	v70 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v70
	v72 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v74
	goto L9
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(4)
	v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v58
	v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v60
	v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v64
	goto L9
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(3)
	v48 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v48
	v50 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v50
	v52 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 4))) = v54
	goto L9
L32:
	;
	switch v35 - int32(1) {
	case 0:
		goto L23
	case 1:
		goto L31
	case 2:
		goto L29
	case 3:
		goto L27
	case 4:
		goto L22
	case 5:
		goto L25
	case 6:
		goto L24
	case 7:
		goto L21
	default:
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	switch v35 - int32(257) {
	case 0:
		goto L11
	case 1:
		goto L20
	case 2:
		goto L18
	case 3:
		goto L16
	case 4:
		goto L10
	case 5:
		goto L13
	case 6:
		goto L12
	case 7:
		goto L14
	default:
		goto L36
	}
L35:
	;
	switch v35 - int32(130) {
	case 0:
		goto L30
	case 1:
		goto L28
	case 2:
		goto L26
	default:
		goto L9
	}
L36:
	;
	switch v35 - int32(386) {
	case 0:
		goto L19
	case 1:
		goto L17
	case 2:
		goto L15
	default:
		goto L9
	}
L37:
	;
	v147 = int32(10)
	goto L39
L38:
	;
	v147 = int32(9)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v147
	v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v149
	goto L9
L40:
	;
	v274 = int32(10)
	goto L42
L41:
	;
	v274 = int32(9)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v274
	v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v276
	goto L9
L43:
	;
	v294 = int32(1)
	goto L45
L44:
	;
	v294 = v288
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v294
	goto L8
L46:
	;
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v400 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v355
	v397 = base.B2i32(v355 != int32(0))
	goto L46
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v384
	base.Simd_p_fx856(m, v10, v17)
	v390 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 348, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v390
	goto L6
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(2)
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v307
	v309 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v309
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v309)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(1099511627776)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 308, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	goto L52
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(3)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v303
	goto L6
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(1)
	goto L6
L52:
	;
	v325 = v322
	goto L55
L54:
	;
	v361 = int32(m.ExcTag)
	v362 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v365 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if v330 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v355 = F_my_strndup(m, v350, v351-int32(1), int32(16))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L54
	} else {
		goto L64
	}
L57:
	;
	v333 = F_strlen(m, v330)
	mBase = m.M
	v334 = F__ZN6String6appendEPKcm(m, v10+int32(8), v330, v333)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L54
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v336 = int32(0)
	if v334 != 0 {
		v397 = v336
		goto L46
	} else {
		goto L61
	}
L61:
	;
	v337 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 367, 1))) = uint8(v337)
	v344 = F__ZN6String6appendEPKcm(m, v10+int32(8), v10+int32(367), int32(1))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	if v344 == int32(0) {
		v325 = v325 + int32(4)
		goto L55
	} else {
		goto L63
	}
L63:
	;
	v397 = v336
	goto L46
L64:
	;
	goto L47
L65:
	;
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v368)
	goto L68
L66:
	;
	goto L67
L67:
	;
	{
		m.ExcTag = uint32(v361)
		m.ExcVals[0] = uint64(v362)
		m.ExcPending = 1
	}
	goto L72
L68:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v370)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	return int32(0)
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v403 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v403)
	goto L77
L75:
	;
	goto L76
L76:
	;
	if v397 != 0 {
		goto L6
	} else {
		goto L82
	}
L77:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v405)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L72
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	v428 = int32(1)
	goto L1
L83:
	;
	goto L5
}
