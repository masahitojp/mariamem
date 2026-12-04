package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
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
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int64
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v228 int32
	_ = v228
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l0
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v24 = int32(base.Ui32(v20)>>(uint(int32(20))%32)) & int32(1023)
	if v24 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893017), int32(8704083), int32(2172))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L26
	} else {
		goto L54
	}
L2:
	;
	m.G0 = v16 + int32(16)
	return v212
L3:
	;
	if v113&int32(16384) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	v113 = v27
	goto L3
L5:
	;
	goto L6
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	if v30&int32(32) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = int32(3072)
	goto L9
L8:
	;
	v33 = int32(767)
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if l2 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	F__Z19dict_mem_index_freeP12dict_index_t(m, l0)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L26
	} else {
		goto L27
	}
L11:
	;
	v62 = l2
	v65 = v24
	v66 = v34 + int32(8)
	goto L19
L12:
	;
	goto L11
L13:
	;
	goto L14
L14:
	;
	v41 = v34 + int32(8)
	v44 = v24
	goto L15
L15:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
	if base.Ui32(v33) < base.Ui32(v52&int32(4095)) {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	v113 = v30
	goto L3
L17:
	;
	v59 = v44 - int32(1)
	if v59 != 0 {
		v41 = v41 + int32(12)
		v44 = v59
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))))
	v76 = v74 & int32(4095)
	if base.Ui32(v76) < base.Ui32(v73) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v113 = v30
	goto L3
L21:
	;
	v78 = v73
	goto L23
L22:
	;
	v78 = v76
	goto L23
L23:
	;
	if base.Ui32(v33) < base.Ui32(v78) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v85 = v65 - int32(1)
	if v85 != 0 {
		v62 = v62 + int32(4)
		v65 = v85
		v66 = v66 + int32(12)
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	return int32(0)
L27:
	;
	v212 = int32(51)
	goto L2
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8420350)
	v123 = int32(0)
	v126 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v123, int32(512), v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v176 = int32(0)
	F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj(m, l1, v176, l0, v176)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L26
	} else {
		goto L48
	}
L31:
	;
	if v126 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v126
	goto L34
L33:
	;
	goto L34
L34:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v138 = F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t(m, l0, v136, v126, l3, l4, int32(0))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L26
	} else {
		goto L35
	}
L35:
	;
	v141 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v138, l1, v126, int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L26
	} else {
		goto L36
	}
L36:
	;
	v144 = v141 + int32(4)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 44, 4))) = int32(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	if v150 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v150 != v141 {
		goto L1
	} else {
		goto L41
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 44, 4))) = int32(1)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 52, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4))) = v150
	goto L40
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	F__Z15que_run_threadsP9que_thr_t(m, v141)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L26
	} else {
		goto L42
	}
L42:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 36, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	F__Z14que_graph_freeP10que_fork_t(m, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L26
	} else {
		goto L43
	}
L43:
	;
	if v160 != 0 {
		v173 = v160
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8953159)
	v212 = v173
	goto L2
L45:
	;
	v164 = int32(0)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 25, 1))))
	if v165&int32(8) == v164 {
		v173 = v164
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v171 = F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty(m, l1, v159, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	v173 = v171
	goto L44
L48:
	;
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v180
	v186 = F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t(m, v16+int32(12), int32(-1), int32(0))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L26
	} else {
		goto L49
	}
L49:
	;
	if v186 != 0 {
		v212 = v186
		goto L2
	} else {
		goto L50
	}
L50:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 32, 4)))
	v197 = int32(base.Ui32(int32(base.Ui32(v189)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 36, 1))) = uint8(v197)
	v200 = F__Z29dict_create_index_tree_in_memP12dict_index_tP5trx_t(m, v188, l1)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L26
	} else {
		goto L51
	}
L51:
	;
	if v200 == int32(0) {
		v212 = int32(0)
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m, v19, v204)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L26
	} else {
		goto L53
	}
L53:
	;
	v212 = v200
	goto L2
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v152 int32
	_ = v152
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v175 int32
	_ = v175
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = l4
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
	v25, v25__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(8), v25, v25__h)
	goto L2
L2:
	;
	v29 = v16 + int32(24)
	v34 = F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m, v22, l2, v29, v16+int32(28), v16+int32(8))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v166 = int32(m.ExcTag)
	v167 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN11ib_vcol_rowD2Ev(m, v16+int32(8))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L40
	} else {
		goto L41
	}
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v38 = v36
	goto L8
L7:
	;
	v38 = int32(0)
	goto L8
L8:
	;
	goto L9
L9:
	;
	v46 = int32(0)
	goto L12
L11:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L4
	} else {
		goto L39
	}
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 4)))
	v60 = base.B2i32(base.Ui32(v57&int32(1023)) <= base.Ui32(v46))
	if v60 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v46 = v46 + int32(1)
	goto L12
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(40))), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v46*int32(12))), 0, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))))
	if v68&int32(32) == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	if v84 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L18:
	;
	goto L19
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v74 = int32(0)
	v78 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, l0, v67, l1, v29, l3, v74, v73, v38, v74, v74, v74)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v78 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L4
L22:
	;
	goto L20
L23:
	;
	goto L24
L24:
	;
	F__Z37innobase_report_computed_value_failedP8dtuple_t(m, l0)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L17
L26:
	;
	goto L4
L27:
	;
	goto L25
L28:
	;
	m.G0 = v16 + int32(32)
	return v60
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v87 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m, v16+int32(8))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L11
	} else {
		goto L33
	}
L31:
	;
	v93 = v84
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	if v94 == int32(0) {
		goto L28
	} else {
		goto L34
	}
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v93 = v92
	goto L32
L34:
	;
	v99 = v94
	goto L35
L35:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v93, v99)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L11
	} else {
		goto L37
	}
L36:
	;
	goto L28
L37:
	;
	if v110 != 0 {
		v99 = v110
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	return int32(0)
L41:
	;
	{
		m.ExcTag = uint32(v166)
		m.ExcVals[0] = uint64(v167)
		m.ExcPending = 1
	}
	goto L40
}
