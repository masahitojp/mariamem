package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v14 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v7+int32(12), int32(1), l0, v6, int32(0), l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v14|v18 == int32(0) {
			v23 = F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m, l0, int32(0), l1)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return v18
			}
		} else {
			m.G0 = v7 + int32(16)
			return v18
		}
	}
}
func F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v12 = v10
	goto L3
L2:
	;
	v12 = int32(0)
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 == v13 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v19 = v18
	v20 = v17
	goto L6
L5:
	;
	v19 = v9
	v20 = v8
	goto L6
L6:
	;
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v23
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v29 = v27
	goto L9
L8:
	;
	v29 = v20
	goto L9
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = v30
	goto L13
L11:
	;
	v46 = v29
	goto L12
L12:
	;
	if v46 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 424, 4)))
	if v40 != 0 {
		v34 = v40
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v46 = v41
	goto L12
L15:
	;
	goto L14
L16:
	;
	v52 = v46 + int32(4)
	goto L18
L17:
	;
	v52 = int32(0)
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v54 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = v54
	goto L22
L20:
	;
	v75 = v53
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(0)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v82 != 0 {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 424, 4)))
	v65 = F_my_hash_delete(m, v52+int32(16), v61)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
	v75 = v67
	goto L21
L24:
	;
	return
L25:
	;
	if v64 != 0 {
		v61 = v64
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v86 = v82
	goto L30
L28:
	;
	goto L29
L29:
	;
	v107 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L24
	} else {
		goto L37
	}
L30:
	;
	v90 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 772, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 4))) = v90
	F__ZN10TABLE_LIST13cleanup_itemsEv(m, v86)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	if v96 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(0)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v99 != 0 {
		v86 = v99
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), l2)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L24
	} else {
		goto L38
	}
L38:
	;
	return
}
func F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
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
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v351 int32
	_ = v351
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(864)
	m.G0 = v14
	v19 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v4, int32(1024), v4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v19
	goto L5
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = l2
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v36
	v49 = v4
	goto L8
L6:
	;
	F__ZN2ib5fatalD2Ev(m, v86)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L67
	}
L7:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v320 != 0 {
		goto L60
	} else {
		goto L61
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(3))%32))), 16857492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v53
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v14+int32(8), v14+int32(48), int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v319 = int32(0)
	goto L7
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v66 = F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm(m, v14+int32(48), v64, int32(5))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 2))))
	v72 = v70 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 856, 4))) = v72
	v75 = F_get_charset(m, v72, int32(16))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v75 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v80 = v14 + int32(716)
	base.MemoryFill(m, v80, int32(0), int32(140))
	v86 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v80)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v75 == int32(18519836) {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 860, 4))) = int32(8919445)
	goto L17
L17:
	;
	v92 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v86, v14+int32(860))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5fatalD2Ev(m, v86)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	v96 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v92, v14+int32(856))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L6
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	v109 = int32(1)
	goto L25
L24:
	;
	v109 = int32(12)
	goto L25
L25:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v66, v19, int32(8660565), v109, v111, int32(base.Ui32(v112)>>(uint(int32(27))%32))&int32(7)*int32(84))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v66, v19, int32(8667300), int32(6), int32(768), int32(8))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v66, v19, int32(8667361), int32(6), int32(768), int32(8))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v66, v19, int32(8444464), int32(6), int32(768), int32(4))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v66, v19, int32(8437224), int32(5), int32(4129536), int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m, v66, v19)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v147 = F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m, v66, l0)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	if v66 == int32(0) {
		v319 = int32(1000)
		goto L7
	} else {
		goto L42
	}
L33:
	;
	if v147 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v154 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, v66, int32(8785786), int32(3), int32(2))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L37
	}
L35:
	;
	v228 = v147
	goto L36
L36:
	;
	v230 = F__Z9ut_strerr7dberr_t(m, v228)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L40
	}
L37:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	v157 = int32(-1048576)
	v159 = int32(1072693248)
	v161 = int32(-1072693249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4))) = (v156-v157)&v159 | v156&v161
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 4)))
	v166 = int32(20)
	v168 = int32(1023)
	v170 = int32(12)
	v172 = v165 + int32(base.Ui32(v156)>>(uint(v166)%32))&v168*v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4))) = int32(8660565)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 2))))
	v176 = int32(10)
	v177 = v172 + v176
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v179 = int32(16)
	v182 = int32(12578816)
	v183 = (v175 | v178<<(uint(v179)%32)) & v182
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 2))) = uint16(v183)
	v186 = int32(base.Ui32(v183) >> (uint(v179) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v186)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 4))) = (v188-v157)&v159 | v188&v161
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 4)))
	v204 = v197 + int32(base.Ui32(v188)>>(uint(v166)%32))&v168*v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = int32(8667300)
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 2))))
	v209 = v204 + v176
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	v215 = (v207 | v210<<(uint(v179)%32)) & v182
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 2))) = uint16(v215)
	v218 = int32(base.Ui32(v215) >> (uint(v179) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v218)
	v220 = int32(0)
	v223 = F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m, v154, l0, v220, v220, int32(1))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v223 == int32(0) {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v228 = v223
	goto L36
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(48)
	F__Z17sql_print_warningPKcz(m, int32(8513598), v14)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v319 = int32(1000)
	goto L7
L42:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(40))), 0, 4)))
	v244 = v19 + v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v245 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v288 == v19 {
		goto L55
	} else {
		goto L56
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v244
	v288 = int32(0)
	v289 = v244
	goto L43
L45:
	;
	v251 = v245
	goto L46
L46:
	;
	if base.Ui32(v251) <= base.Ui32(v244) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v269 = v244 - v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v269
	v288 = v251
	v289 = v269
	goto L43
L48:
	;
	goto L47
L49:
	;
	v261 = v251 + int32(36)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	if base.Ui32(v244) <= base.Ui32(v251+v262) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v19, v251)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	if v266 != 0 {
		v251 = v266
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L44
L55:
	;
	v304 = v49 + int32(1)
	if v304 != int32(6) {
		v49 = v304
		goto L8
	} else {
		goto L59
	}
L56:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(40))), 0, 4)))
	if v289 != v299 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v19, v288)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	goto L9
L60:
	;
	v324 = v320
	goto L63
L61:
	;
	goto L62
L62:
	;
	m.G0 = v14 + int32(864)
	return v319
L63:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v19, v324)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L1
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	if v332 != 0 {
		v324 = v332
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z23mariadb_error_read_onlyv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	v3 = m.G0
	v5 = v3 - int32(96)
	m.G0 = v5
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = int32(1)
	goto L3
L2:
	;
	v12 = v8
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(18631216))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v19
	v25 = int32(16)
	v28 = m.G0
	v30 = v28 - v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v5 + v25
	goto L6
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v5 + int32(32)
	F_my_error(m, int32(1290), int32(0), v5)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
	goto L4
L6:
	;
	v34 = v5 + int32(92)
	v35 = v5 + int32(32)
	v37 = int32(8801119)
	goto L7
L7:
	;
	if v35 == v34 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v60 = v41
	goto L5
L9:
	;
	v60 = v34
	goto L5
L10:
	;
	goto L11
L11:
	;
	v41 = v35
	v43 = v37
	goto L13
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v55 + int32(4)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v59 != 0 {
		v35 = v41
		v37 = v59
		goto L7
	} else {
		goto L17
	}
L13:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v46)
	if v46 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v60 = v34
	goto L5
L15:
	;
	v50 = int32(1)
	v53 = v41 + v50
	if v53 != v34 {
		v41 = v53
		v43 = v43 + v50
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	goto L8
L18:
	;
	return
L19:
	;
	m.G0 = v5 + int32(96)
	return
}
func F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v175 int32
	_ = v175
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v232 int32
	_ = v232
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v395 int32
	_ = v395
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v427 int64
	_ = v427
	var v429 int64
	_ = v429
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v508 int64
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v797 int64
	_ = v797
	var v800 int64
	_ = v800
	var v802 int32
	_ = v802
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v948 int32
	_ = v948
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v981 int32
	_ = v981
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1131 int32
	_ = v1131
	var v1152 int32
	_ = v1152
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1172 int32
	_ = v1172
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1225 int32
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1291 int32
	_ = v1291
	var v1311 int32
	_ = v1311
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1363 int32
	_ = v1363
	var v1369 int32
	_ = v1369
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1398 int32
	_ = v1398
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1421 int32
	_ = v1421
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1432 int32
	_ = v1432
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1459 int32
	_ = v1459
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1472 int32
	_ = v1472
	var v1473 int64
	_ = v1473
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1502 int32
	_ = v1502
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1524 int32
	_ = v1524
	var v1541 int32
	_ = v1541
	var v1550 int32
	_ = v1550
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1612 int32
	_ = v1612
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1622 int32
	_ = v1622
	var v1624 int64
	_ = v1624
	var v1626 int64
	_ = v1626
	var v1628 int64
	_ = v1628
	var v1633 int32
	_ = v1633
	var v1640 int32
	_ = v1640
	var v1647 int32
	_ = v1647
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1667 int32
	_ = v1667
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1674 int32
	_ = v1674
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1698 int32
	_ = v1698
	var v1703 int32
	_ = v1703
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1801 int32
	_ = v1801
	var v1805 int32
	_ = v1805
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1829 int32
	_ = v1829
	var v1832 int32
	_ = v1832
	var v1836 int32
	_ = v1836
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1849 int32
	_ = v1849
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1867 int32
	_ = v1867
	var v1872 int32
	_ = v1872
	var v1874 int32
	_ = v1874
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1894 int32
	_ = v1894
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1898 int32
	_ = v1898
	var v1902 int32
	_ = v1902
	var v1903 int32
	_ = v1903
	var v1904 int32
	_ = v1904
	var v1906 int32
	_ = v1906
	var v1907 int32
	_ = v1907
	var v1912 int32
	_ = v1912
	var v1916 int32
	_ = v1916
	var v1918 int32
	_ = v1918
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1938 int32
	_ = v1938
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1955 int32
	_ = v1955
	var v1961 int32
	_ = v1961
	var v1963, v1963__h uint64
	_, _ = v1963, v1963__h
	var v1966 int32
	_ = v1966
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1976 int32
	_ = v1976
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v1982 int32
	_ = v1982
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1997 int32
	_ = v1997
	var v1998 int32
	_ = v1998
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2010 int32
	_ = v2010
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2017 int32
	_ = v2017
	var v2019 int32
	_ = v2019
	var v2020 int32
	_ = v2020
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2031 int32
	_ = v2031
	var v2036 int32
	_ = v2036
	var v2037 int32
	_ = v2037
	var v2038 int32
	_ = v2038
	var v2042 int32
	_ = v2042
	var v2044 int32
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2047 int64
	_ = v2047
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2063 int32
	_ = v2063
	var v2064 int64
	_ = v2064
	var v2067 int32
	_ = v2067
	var v2070 int32
	_ = v2070
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2080 int32
	_ = v2080
	var v2084 int32
	_ = v2084
	var v2087 int32
	_ = v2087
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2097 int32
	_ = v2097
	var v2103 int32
	_ = v2103
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2119 int32
	_ = v2119
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2131 int32
	_ = v2131
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2180 int32
	_ = v2180
	var v2182 int32
	_ = v2182
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2319 int32
	_ = v2319
	var v2320 int32
	_ = v2320
	var v2323 int32
	_ = v2323
	var v2325 int32
	_ = v2325
	var v2327 int32
	_ = v2327
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2337 int32
	_ = v2337
	var v2339 int32
	_ = v2339
	var v2341 int32
	_ = v2341
	var v2347 int32
	_ = v2347
	var v2348 int32
	_ = v2348
	var v2351 int32
	_ = v2351
	var v2353 int32
	_ = v2353
	var v2355 int32
	_ = v2355
	var v2361 int32
	_ = v2361
	var v2362 int32
	_ = v2362
	var v2365 int32
	_ = v2365
	var v2367 int32
	_ = v2367
	var v2369 int32
	_ = v2369
	var v2375 int32
	_ = v2375
	var v2380 int32
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2387 int32
	_ = v2387
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2390 int32
	_ = v2390
	var v2397 int32
	_ = v2397
	var v2398 int32
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2405 int32
	_ = v2405
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2425 int32
	_ = v2425
	var v2426 int32
	_ = v2426
	var v2429 int32
	_ = v2429
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2445 int32
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2449 int32
	_ = v2449
	var v2455 int32
	_ = v2455
	var v2479 int32
	_ = v2479
	var v2481 int32
	_ = v2481
	var v2483 int32
	_ = v2483
	var v2484 int32
	_ = v2484
	var v2487 int32
	_ = v2487
	var v2492 int32
	_ = v2492
	var v2499 int32
	_ = v2499
	var v2543 int32
	_ = v2543
	var v2544 int64
	_ = v2544
	var v2547 int32
	_ = v2547
	var v2550 int32
	_ = v2550
	var v2552 int32
	_ = v2552
	var v2554 int32
	_ = v2554
	var v2562 int32
	_ = v2562
	var v2563 int32
	_ = v2563
	var v2566 int32
	_ = v2566
	var v2568 int32
	_ = v2568
	var v2570 int32
	_ = v2570
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2580 int32
	_ = v2580
	var v2582 int32
	_ = v2582
	var v2584 int32
	_ = v2584
	var v2590 int32
	_ = v2590
	var v2591 int32
	_ = v2591
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2598 int32
	_ = v2598
	var v2604 int32
	_ = v2604
	v11 = int32(0)
	v44 = m.G0
	v46 = v44 - int32(1488)
	m.G0 = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 952, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 780, 8))) = int64(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4))) = v46 + int32(790)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 768, 4))) = v56
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 788, 2))) = uint16(v11)
	v60 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 728, 4))) = v60
	v62, v62__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v46, int32(732), v62, v62__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 748, 2))) = uint16(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 4))) = v60
	base.Simd_p_v128_store(m, v46, int32(708), v62, v62__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 724, 2))) = uint16(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 680, 4))) = v60
	base.Simd_p_v128_store(m, v46, int32(684), v62, v62__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 700, 2))) = uint16(v11)
	if l3 == v11 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v83, v83__h = 0x0, 0x0
	v84 = int32(752)
	base.Simd_p_v128_store(m, v46, v84, v83, v83__h)
	v88 = v46 + v84
	goto L3
L2:
	;
	v88 = l3
	goto L3
L3:
	;
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v93 = v91 + v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
	if v92 == v89 {
		v175 = v91
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if base.Ui32(v93-int32(3)) < base.Ui32(v175) {
		goto L17
	} else {
		goto L18
	}
L5:
	;
	if l4 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v100 = int32(17)
	goto L8
L7:
	;
	v100 = int32(9)
	goto L8
L8:
	;
	v112 = v100
	v119 = v91
	goto L9
L9:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v144)), 0, 1))))
	if v146 != int32(26) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v175 = v155
	goto L4
L11:
	;
	if v112 == int32(0) {
		v175 = v119
		goto L4
	} else {
		goto L14
	}
L12:
	;
	v153 = v112
	goto L13
L13:
	;
	v155 = v119 + int32(1)
	if base.Ui32(v155) < base.Ui32(v93) {
		v112 = v153
		v119 = v155
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v153 = v112 - int32(1)
	goto L13
L15:
	;
	goto L10
L16:
	;
	if l7 != 0 {
		goto L33
	} else {
		goto L34
	}
L17:
	;
	v298 = int32(8951523)
	v306 = v11
	goto L16
L18:
	;
	goto L19
L19:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v204)), 0, 1))))
	if v206 != int32(20) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v298 = int32(8951523)
	v306 = v11
	goto L16
L21:
	;
	goto L22
L22:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 1, 1))))
	if v210 != int32(42) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v298 = int32(8951523)
	v306 = v11
	goto L16
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v93) <= base.Ui32(v175+int32(3)) {
		v298 = v175
		v306 = v11
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v232 = int32(0)
	goto L27
L27:
	;
	v264 = v232 + v175
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(2))), 0, 1))))
	if v267 != int32(42) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v298 = v175
	v306 = v11
	goto L16
L29:
	;
	v278 = v232 + int32(1)
	if v93-v175-int32(3) != v278 {
		v232 = v278
		goto L27
	} else {
		goto L32
	}
L30:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(3))), 0, 1))))
	if v272 != int32(47) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v298 = v175
	v306 = v232 + int32(4)
	goto L16
L32:
	;
	goto L28
L33:
	;
	v325 = int32(16837224)
	goto L35
L34:
	;
	v325 = int32(16837232)
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 728, 4))) = v94
	goto L36
L36:
	;
	if l8 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v2543 = int32(m.ExcTag)
	v2544 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v46
	v2547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 700, 1))))
	if v2547 == int32(1) {
		goto L643
	} else {
		goto L644
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 4))) = v56
	v334 = F__ZN6String6appendEPKcm(m, v46+int32(704), int32(8925152), int32(15))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v368 = v46 + int32(772)
	v371 = l8 ^ int32(1)
	v375 = v46 + int32(84)
	v395 = l1
	v405 = l4
	v407 = v11
	v409 = v11
	v410 = v11
	v413 = v11
	v418 = v11
	goto L50
L42:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if l7 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v341 = int32(8)
	goto L45
L44:
	;
	v341 = int32(5)
	goto L45
L45:
	;
	v342 = F__ZN6String6appendEPKcm(m, v46+int32(704), v338, v341)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	v344 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v344)
	v351 = F__ZN6String6appendEPKcm(m, v46+int32(704), v46+int32(80), int32(1))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v357 = F__ZN6String6appendEPKcm(m, v46+int32(704), int32(8925496), int32(10))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L38
	} else {
		goto L48
	}
L48:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 680, 4))) = v359
	v365 = F__ZN13Binary_string4copyERKS_(m, v46+int32(684), v46+int32(708))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L38
	} else {
		goto L49
	}
L49:
	;
	goto L41
L50:
	;
	if v395 != 0 {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	v2499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v395 = v2499
	v405 = v2479
	v407 = v2481
	v409 = v2483
	v410 = v2484
	v413 = v2487
	v418 = v2492
	goto L50
L53:
	;
	v2442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 644, 1))))
	if v2442 != int32(1) {
		v2479 = v405
		v2481 = v407
		v2483 = v409
		v2484 = v410
		v2487 = v413
		v2492 = v418
		goto L52
	} else {
		goto L637
	}
L54:
	;
	v2416 = F__ZN6String6appendEPKcm(m, v46+int32(768), v445, v444)
	mBase = m.M
	v2417 = m.ExcPending
	if v2417 != 0 {
		goto L38
	} else {
		goto L633
	}
L55:
	;
	v2387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 668, 4)))
	v2388 = F__ZN6String6appendEPKcm(m, v46+int32(768), v2380, v2387)
	mBase = m.M
	v2389 = m.ExcPending
	if v2389 != 0 {
		goto L38
	} else {
		goto L629
	}
L56:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v1801) {
		goto L481
	} else {
		goto L482
	}
L57:
	;
	v531 = int32(1)
	v532 = int32(0)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 616, 4)))
	if v534 == int32(2) {
		v571 = v532
		v574 = v531
		v575 = v532
		goto L89
	} else {
		goto L90
	}
L58:
	;
	v425 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 679, 1))) = uint8(v425)
	v427 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 8))) = v427
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 8))) = v429
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 648, 8))) = int64(0)
	if l7 == v425 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v526 | int32(8)
	v1781 = v405
	v1783 = v407
	v1785 = v409
	v1786 = v410
	goto L56
L61:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4)))
	if v435 == int32(0) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 548, 4)))
	if v439 == int32(2) {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v444 = base.I32_wrap_i64(int64(base.Ui64(v427) >> (uint(int64(32)) % 64)))
	v445 = base.I32_wrap_i64(v427)
	if l4 == int32(0) {
		goto L54
	} else {
		goto L64
	}
L64:
	;
	v448 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 640, 4))) = v448
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 624, 4))) = v451
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 644, 2))) = uint16(v448)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 632, 8))) = int64(2199023255552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4))) = v46 + int32(80)
	goto L65
L65:
	;
	v462 = F__ZN6String6appendEPKcm(m, v46+int32(624), v445, v444)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v507 = int32(m.ExcTag)
	v508 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v46
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 644, 1))))
	if v511 == int32(1) {
		goto L80
	} else {
		goto L81
	}
L68:
	;
	v464 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 616, 1))) = uint8(v464)
	v471 = F__ZN6String6appendEPKcm(m, v46+int32(624), v46+int32(616), int32(1))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 28, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 32, 4)))
	v477 = F__ZN6String6appendEPKcm(m, v46+int32(624), v475, v476)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 12, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 360, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 632, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4)))
	if v483 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 4))) = v496
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(4090), v481, v46-int32(-64))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L67
	} else {
		goto L79
	}
L72:
	;
	v493 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v491)), 0, 1))) = uint8(v493)
	goto L71
L73:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 636, 4)))
	if base.Ui32(v482) < base.Ui32(v484) {
		v491 = v483
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v488 = F__ZN13Binary_string11realloc_rawEm(m, v46+int32(628), v482+int32(1))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L67
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	if v488 != 0 {
		goto L71
	} else {
		goto L78
	}
L78:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4)))
	v491 = v490
	goto L72
L79:
	;
	goto L53
L80:
	;
	v514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 644, 1))) = uint8(v514)
	goto L83
L81:
	;
	goto L82
L82:
	;
	{
		m.ExcTag = uint32(v507)
		m.ExcVals[0] = uint64(v508)
		m.ExcPending = 1
	}
	goto L38
L83:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4)))
	F_my_free(m, v516)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L38
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	v656 = v46 + int32(960)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 652, 4))) = v654 - v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 648, 4))) = v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 636, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 624, 4))) = int32(16767660)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 8))) = int64(0)
	v669 = v46 + int32(624)
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v671 != 0 {
		goto L121
	} else {
		goto L122
	}
L89:
	;
	if l4&l5|v575 == int32(1) {
		goto L100
	} else {
		goto L101
	}
L90:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 244, 4)))
	if v538 != 0 {
		v571 = v532
		v574 = v531
		v575 = int32(0)
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 224, 4)))
	if v540 != 0 {
		v571 = v532
		v574 = v531
		v575 = int32(0)
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v541 = int32(0)
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4)))
	if v542 == v541 {
		v571 = v532
		v574 = v531
		v575 = v541
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v545 = int32(0)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	if v546 == v545 {
		v571 = v532
		v574 = v531
		v575 = v545
		goto L89
	} else {
		goto L94
	}
L94:
	;
	v549 = int32(0)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 552, 4)))
	if v550 == v549 {
		v571 = v532
		v574 = v531
		v575 = v549
		goto L89
	} else {
		goto L95
	}
L95:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 636, 4)))
	v557 = F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m, l0, v542, v46+int32(679), int32(1))
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L38
	} else {
		goto L96
	}
L96:
	;
	if v557 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4))) = int32(0)
	goto L99
L98:
	;
	goto L99
L99:
	;
	v563 = int32(0)
	v565 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7547, 1))) = uint8(v565)
	v571 = base.B2i32(v553 != v563)
	v574 = v563
	v575 = v557 ^ v565
	goto L89
L100:
	;
	if v571&v371 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	if l5 != 0 {
		v2380 = v622
		v2383 = v407
		v2384 = v409
		goto L55
	} else {
		goto L115
	}
L103:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 679, 1))))
	if v586 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v616 = v407
	v617 = v409
	goto L105
L105:
	;
	if v575 != 0 {
		v2479 = v405
		v2481 = v616
		v2483 = v617
		v2484 = v410
		v2487 = v413
		v2492 = v418
		goto L52
	} else {
		goto L113
	}
L106:
	;
	v587 = v46 + int32(704)
	goto L108
L107:
	;
	v587 = v46 + int32(680)
	goto L108
L108:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 668, 4)))
	v590 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v587, v588, v589)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L38
	} else {
		goto L109
	}
L109:
	;
	v592 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v592)
	v597 = F__ZN6String6appendEPKcm(m, v587, v46+int32(80), int32(1))
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L38
	} else {
		goto L110
	}
L110:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 660, 4)))
	v601 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v587, v599, v600)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L38
	} else {
		goto L111
	}
L111:
	;
	v603 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v603)
	v608 = F__ZN6String6appendEPKcm(m, v587, v46+int32(80), int32(1))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L38
	} else {
		goto L112
	}
L112:
	;
	v616 = v586 | v407
	v617 = v586 ^ int32(1) | v409
	goto L105
L113:
	;
	v618 = int32(0)
	if l5 == v618 {
		v651 = v616
		v652 = v617
		v653 = v410
		v654 = v618
		goto L88
	} else {
		goto L114
	}
L114:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v2380 = v621
	v2383 = v616
	v2384 = v617
	goto L55
L115:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v631 == int32(2) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v634 = v395 + int32(44)
	goto L118
L117:
	;
	v634 = v46 + int32(656)
	goto L118
L118:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4)))
	v638 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v46+int32(960), int32(512), v622, v635, int32(27399392), int32(0))
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L38
	} else {
		goto L119
	}
L119:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	v651 = v407
	v652 = v409
	v653 = v410 + int32(1)
	v654 = v46 + int32(960) + v638 - v646
	goto L88
L120:
	;
	v676 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, v395, int32(1), int32(0))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L38
	} else {
		goto L125
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 4, 4))) = v671
	goto L123
L122:
	;
	goto L123
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v669
	goto L120
L124:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v785
	goto L160
L125:
	;
	if v676 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 548, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 432, 4)))
	v680 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v679)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L38
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 636, 4)))
	if v712 <= int32(1346) {
		goto L148
	} else {
		goto L149
	}
L129:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680+int32(36))), 0, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 236, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 240, 4)))
	v688 = F_memdup_root(m, v685, v686, v687)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L38
	} else {
		goto L130
	}
L130:
	;
	if v688 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 240, 4)))
	v693 = v691
	goto L133
L132:
	;
	v693 = int32(0)
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 956, 4))) = v693
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 952, 4))) = v688
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 772, 4)))
	if v696 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 4, 4)))
	v700 = F_strmake_root(m, v697, v698, v699)
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L38
	} else {
		goto L137
	}
L135:
	;
	v706 = int32(0)
	v707 = int32(0)
	goto L136
L136:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 648, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 644, 4)))
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v676)
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L38
	} else {
		goto L141
	}
L137:
	;
	if v700 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v703 = v699
	goto L140
L139:
	;
	v703 = int32(0)
	goto L140
L140:
	;
	v706 = v700
	v707 = v703
	goto L136
L141:
	;
	v778 = v709
	v779 = v684
	v780 = v708
	v781 = v678
	v782 = v706
	v783 = v707
	goto L124
L142:
	;
	v776 = int32(0)
	v778 = v776
	v779 = v772
	v780 = v776
	v781 = v773
	v782 = v774
	v783 = v775
	goto L124
L143:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	v769 = int32(0)
	v772 = v767
	v773 = int32(1)
	v774 = v769
	v775 = v769
	goto L142
L144:
	;
	v763 = int32(0)
	v772 = v763
	v773 = v762
	v774 = v763
	v775 = v763
	goto L142
L145:
	;
	v762 = int32(1)
	goto L144
L146:
	;
	if v712 == int32(1696) {
		goto L143
	} else {
		goto L159
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 620, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 616, 4))) = v46 + int32(80)
	v737 = F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m, l0, v46+int32(960), v46+int32(616), v46+int32(952))
	mBase = m.M
	v738 = m.ExcPending
	if v738 != 0 {
		goto L38
	} else {
		goto L154
	}
L148:
	;
	if v712 == int32(1033) {
		goto L147
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	if v712 != int32(1347) {
		goto L146
	} else {
		goto L153
	}
L151:
	;
	if v712 != int32(1146) {
		goto L145
	} else {
		goto L152
	}
L152:
	;
	v719 = int32(0)
	v772 = v719
	v773 = v719
	v774 = v719
	v775 = v719
	goto L142
L153:
	;
	v762 = int32(3)
	goto L144
L154:
	;
	v739 = int32(0)
	v741 = int32(1)
	if base.Ui32(v741) < base.Ui32(v737-v741) {
		v757 = v739
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v772 = v757
	v773 = v737
	v774 = v739
	v775 = int32(0)
	goto L142
L156:
	;
	v749 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, v46+int32(616), int32(1))
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L38
	} else {
		goto L157
	}
L157:
	;
	if v749 == int32(0) {
		v757 = int32(0)
		goto L155
	} else {
		goto L158
	}
L158:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749+int32(36))), 0, 4)))
	v757 = v755
	goto L155
L159:
	;
	goto L145
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8))) = int64(0)
	if v418 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = v298
	v793 = m.G0
	v795 = v793 - int32(128)
	m.G0 = v795
	v797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v800 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(80))), 0, 8)))
	v802 = v795 + int32(8)
	base.MemoryFill(m, v802, int32(0), int32(120))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 56, 8))) = v800
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 40, 8))) = v797
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 120, 4))) = int32(7)
	v812 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, v88, v802)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L38
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v822 = v418 + int32(1)
	v824 = base.B2i32(v781 != int32(3))
	if v781 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L164:
	;
	m.G0 = v795 + int32(128)
	if v812 != 0 {
		v1781 = v405
		v1783 = v651
		v1785 = v652
		v1786 = v653
		goto L56
	} else {
		goto L165
	}
L165:
	;
	goto L163
L166:
	;
	if v1507 == int32(0) {
		v2479 = v1291
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v413
		v2492 = v822
		goto L52
	} else {
		goto L480
	}
L167:
	;
	if l4 != 0 {
		goto L403
	} else {
		goto L404
	}
L168:
	;
	v1311 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 96, 4))) = v1311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4))) = v46 + int32(102)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 2))) = uint16(v1311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 8))) = int64(2199023255552)
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = v1319
	goto L319
L169:
	;
	v1152 = int32(1)
	if v1119 <= int32(1145) {
		goto L259
	} else {
		goto L260
	}
L170:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v848 - int32(1) {
	case 0, 2:
		goto L183
	default:
		goto L182
	}
L171:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	F__Z16tdc_remove_tableP3THDPKcS2_(m, l0, v835, v836)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L38
	} else {
		goto L175
	}
L172:
	;
	if l6|v824 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	if l7&base.B2i32(v781 != int32(2)) == int32(0) {
		goto L170
	} else {
		goto L174
	}
L174:
	;
	goto L171
L175:
	;
	if v781 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v841 = int32(-1)
	goto L178
L177:
	;
	v841 = int32(44)
	goto L178
L178:
	;
	v842 = int32(0)
	if l7 == v842 {
		v1119 = v841
		v1122 = v842
		v1131 = v405
		goto L169
	} else {
		goto L179
	}
L179:
	;
	if v779 == int32(0) {
		v1119 = v841
		v1122 = v842
		v1131 = v405
		goto L169
	} else {
		goto L180
	}
L180:
	;
	v1279 = v841
	v1280 = int32(1)
	v1282 = v842
	v1291 = v405
	goto L168
L181:
	;
	v867 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))) = uint8(v867)
	if v779 == v867 {
		v879 = v405
		v880 = v371
		goto L188
	} else {
		goto L189
	}
L182:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	F__Z16tdc_remove_tableP3THDPKcS2_(m, l0, v863, v864)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L38
	} else {
		goto L187
	}
L183:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4)))
	v853 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, v851, int32(2))
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L38
	} else {
		goto L184
	}
L184:
	;
	if v853 != 0 {
		v1781 = v405
		v1783 = v651
		v1785 = v652
		v1786 = v653
		goto L56
	} else {
		goto L185
	}
L185:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v856, int32(27), int32(0))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L38
	} else {
		goto L186
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4))) = int32(0)
	goto L181
L187:
	;
	goto L181
L188:
	;
	if v824 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L189:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 9, 1))))
	v874 = int32(base.Ui32(v871)>>(uint(int32(7))%32)) | v405
	if l8 != 0 {
		v879 = v874
		v880 = int32(0)
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 276, 4)))
	v879 = v874
	v880 = base.B2i32(v876 == int32(0))
	goto L188
L191:
	;
	if v899 != 0 {
		v1781 = v879
		v1783 = v651
		v1785 = v652
		v1786 = v653
		goto L56
	} else {
		goto L197
	}
L192:
	;
	v889 = F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_(m, v88, v46+int32(648), v46+int32(664), v46+int32(656))
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L38
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v897 = F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_(m, v88, v779, v46+int32(648), v46+int32(664), v46+int32(656))
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L38
	} else {
		goto L196
	}
L195:
	;
	v899 = v889
	goto L191
L196:
	;
	v899 = v897
	goto L191
L197:
	;
	v900 = int32(-1)
	if base.Ui32(v46+int32(1473)) <= base.Ui32(v654+int32(16)) {
		v981 = v900
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v1018 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v779, v46+int32(960), v46+int32(664), v46+int32(656), v880)
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L38
	} else {
		goto L211
	}
L199:
	;
	v915 = v778
	v916 = v900
	goto L200
L200:
	;
	if base.Ui32(v780) <= base.Ui32(v915) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v948 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))) = uint8(v948)
	v981 = v916
	goto L198
L203:
	;
	goto L204
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4))) = v915
	v955 = F_my_snprintf(m, v654, int32(16), int32(8428829), v46+int32(48))
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L38
	} else {
		goto L205
	}
L205:
	;
	v963 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v779, v46+int32(960), v46+int32(664), v46+int32(656), v880)
	mBase = m.M
	v964 = m.ExcPending
	if v964 != 0 {
		goto L38
	} else {
		goto L206
	}
L206:
	;
	if v963 < v916 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v966 = v916
	goto L209
L208:
	;
	v966 = v963
	goto L209
L209:
	;
	v915 = v915 + int32(1)
	v916 = v966
	goto L200
L210:
	;
	v1065 = F_access(m, v46+int32(960), int32(0))
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L38
	} else {
		goto L236
	}
L211:
	;
	if v1018 < v981 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1021 = v981
	goto L214
L213:
	;
	v1021 = v1018
	goto L214
L214:
	;
	if int32(0) < v1021 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 24, 4)))
	v1026 = m.T0[v1025].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L38
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v1054 = F___stpcpy(m, v654, int32(27399392))
	mBase = m.M
	goto L235
L218:
	;
	if v1026 != 0 {
		v1781 = v879
		v1783 = v651
		v1785 = v652
		v1786 = v653
		goto L56
	} else {
		goto L219
	}
L219:
	;
	v1029 = F___stpcpy(m, v654, int32(27399392))
	mBase = m.M
	goto L220
L220:
	;
	v1031 = int32(1)
	if v1021 <= int32(1145) {
		goto L225
	} else {
		goto L226
	}
L221:
	;
	v1052 = int32(0)
	if v1051 != 0 {
		v1059 = v1052
		v1061 = v1021
		goto L210
	} else {
		goto L234
	}
L222:
	;
	goto L221
L223:
	;
	v1051 = int32(0)
	goto L222
L224:
	;
	if v1021 != int32(6) {
		goto L223
	} else {
		goto L232
	}
L225:
	;
	switch v1021 - int32(29) {
	case 0, 15:
		v1051 = v1031
		goto L222
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L223
	default:
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	if v1021 == int32(1146) {
		v1051 = v1031
		goto L222
	} else {
		goto L229
	}
L228:
	;
	switch v1021 - int32(138) {
	case 0, 17:
		v1051 = v1031
		goto L222
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L223
	default:
		goto L224
	}
L229:
	;
	if v1021 == int32(1347) {
		v1051 = v1031
		goto L222
	} else {
		goto L230
	}
L230:
	;
	if v1021 != int32(1932) {
		goto L223
	} else {
		goto L231
	}
L231:
	;
	v1051 = v1031
	goto L222
L232:
	;
	v1046 = F__my_thread_var(m)
	mBase = m.M
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4)))
	if v1047 == int32(44) {
		v1051 = v1031
		goto L222
	} else {
		goto L233
	}
L233:
	;
	goto L223
L234:
	;
	v1119 = v1021
	v1122 = v1052
	v1131 = v879
	goto L169
L235:
	;
	v1055 = int32(0)
	v1059 = base.B2i32(v1021 == v1055)
	v1061 = v1055
	goto L210
L236:
	;
	if v1065 != 0 {
		v1119 = v1061
		v1122 = v1059
		v1131 = v879
		goto L169
	} else {
		goto L237
	}
L237:
	;
	if v779 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L238:
	;
	v1119 = v1104
	v1122 = v1059 | base.B2i32(v1104 == int32(0))
	v1131 = v879
	goto L169
L239:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 0, 4)))
	v1104 = v1103
	goto L238
L240:
	;
	v1086 = int32(0)
	if v1086 < v1021 {
		goto L249
	} else {
		goto L250
	}
L241:
	;
	if v1021 <= int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 276, 4)))
	if v1071 == int32(0) {
		goto L240
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v1078 = F_my_delete(m, v46+int32(960), int32(48))
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L38
	} else {
		goto L246
	}
L245:
	;
	goto L244
L246:
	;
	if v1078 == int32(0) {
		v1104 = int32(0)
		goto L238
	} else {
		goto L247
	}
L247:
	;
	v1082 = m.G1
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082+int32(368))), 0, 4)))
	goto L248
L248:
	;
	v1102 = v1085
	goto L239
L249:
	;
	v1093 = int32(48)
	goto L251
L250:
	;
	v1093 = int32(16)
	goto L251
L251:
	;
	v1094 = F_my_delete(m, v46+int32(960), v1093)
	mBase = m.M
	v1095 = m.ExcPending
	if v1095 != 0 {
		goto L38
	} else {
		goto L252
	}
L252:
	;
	if v1094 == int32(0) {
		v1104 = v1086
		goto L238
	} else {
		goto L253
	}
L253:
	;
	v1098 = m.G1
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098+int32(368))), 0, 4)))
	goto L254
L254:
	;
	v1102 = v1101
	goto L239
L255:
	;
	if v1172 != 0 {
		goto L268
	} else {
		goto L269
	}
L256:
	;
	goto L255
L257:
	;
	v1172 = int32(0)
	goto L256
L258:
	;
	if v1119 != int32(6) {
		goto L257
	} else {
		goto L266
	}
L259:
	;
	switch v1119 - int32(29) {
	case 0, 15:
		v1172 = v1152
		goto L256
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L257
	default:
		goto L262
	}
L260:
	;
	goto L261
L261:
	;
	if v1119 == int32(1146) {
		v1172 = v1152
		goto L256
	} else {
		goto L263
	}
L262:
	;
	switch v1119 - int32(138) {
	case 0, 17:
		v1172 = v1152
		goto L256
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L257
	default:
		goto L258
	}
L263:
	;
	if v1119 == int32(1347) {
		v1172 = v1152
		goto L256
	} else {
		goto L264
	}
L264:
	;
	if v1119 != int32(1932) {
		goto L257
	} else {
		goto L265
	}
L265:
	;
	v1172 = v1152
	goto L256
L266:
	;
	v1167 = F__my_thread_var(m)
	mBase = m.M
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
	if v1168 == int32(44) {
		v1172 = v1152
		goto L256
	} else {
		goto L267
	}
L267:
	;
	goto L257
L268:
	;
	v1180 = F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_(m, v88, int32(0), v46+int32(648), v46+int32(664), v46+int32(656))
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L38
	} else {
		goto L271
	}
L269:
	;
	v1216 = v1119
	v1218 = v1122
	goto L270
L270:
	;
	v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7475, 1))))
	if v781 != int32(3) {
		goto L288
	} else {
		goto L289
	}
L271:
	;
	if v1180 != 0 {
		v1781 = v1131
		v1783 = v651
		v1785 = v652
		v1786 = v653
		goto L56
	} else {
		goto L272
	}
L272:
	;
	v1182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))) = uint8(v1182)
	v1190 = F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_(m, l0, v46+int32(960), v46+int32(664), v46+int32(656))
	mBase = m.M
	v1191 = m.ExcPending
	if v1191 != 0 {
		goto L38
	} else {
		goto L273
	}
L273:
	;
	if int32(0) < v1190 {
		v1209 = v1190
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1210 = int32(0)
	if v1190 != 0 {
		goto L282
	} else {
		goto L283
	}
L275:
	;
	v1195 = F___stpcpy(m, v654, int32(27399392))
	mBase = m.M
	goto L276
L276:
	;
	v1199 = F_my_delete(m, v46+int32(960), int32(48))
	mBase = m.M
	v1200 = m.ExcPending
	if v1200 != 0 {
		goto L38
	} else {
		goto L277
	}
L277:
	;
	if v1199 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1209 = int32(0)
	goto L274
L279:
	;
	goto L280
L280:
	;
	v1204 = m.G1
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204+int32(368))), 0, 4)))
	goto L281
L281:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 0, 4)))
	v1209 = v1208
	goto L274
L282:
	;
	v1214 = v1119
	goto L284
L283:
	;
	v1214 = v1210
	goto L284
L284:
	;
	if v1214 != 0 {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v1215 = v1214
	goto L287
L286:
	;
	v1215 = v1209
	goto L287
L287:
	;
	v1216 = v1215
	v1218 = base.B2i32(v1190 == v1210) | v1122
	goto L270
L288:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, v88, int32(1))
	mBase = m.M
	v1225 = m.ExcPending
	if v1225 != 0 {
		goto L38
	} else {
		goto L291
	}
L289:
	;
	goto L290
L290:
	;
	v1230 = int32(base.Ui32(v1220&int32(16))>>(uint(int32(4))%32)) | v1131
	if v1216 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	goto L290
L292:
	;
	v1260 = F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m(m, l0, v46+int32(664), v46+int32(656))
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L38
	} else {
		goto L308
	}
L293:
	;
	v1234 = int32(1)
	if v1216 <= int32(1145) {
		goto L298
	} else {
		goto L299
	}
L294:
	;
	if v1254 != 0 {
		goto L292
	} else {
		goto L307
	}
L295:
	;
	goto L294
L296:
	;
	v1254 = int32(0)
	goto L295
L297:
	;
	if v1216 != int32(6) {
		goto L296
	} else {
		goto L305
	}
L298:
	;
	switch v1216 - int32(29) {
	case 0, 15:
		v1254 = v1234
		goto L295
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L296
	default:
		goto L301
	}
L299:
	;
	goto L300
L300:
	;
	if v1216 == int32(1146) {
		v1254 = v1234
		goto L295
	} else {
		goto L302
	}
L301:
	;
	switch v1216 - int32(138) {
	case 0, 17:
		v1254 = v1234
		goto L295
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L296
	default:
		goto L297
	}
L302:
	;
	if v1216 == int32(1347) {
		v1254 = v1234
		goto L295
	} else {
		goto L303
	}
L303:
	;
	if v1216 != int32(1932) {
		goto L296
	} else {
		goto L304
	}
L304:
	;
	v1254 = v1234
	goto L295
L305:
	;
	v1249 = F__my_thread_var(m)
	mBase = m.M
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 0, 4)))
	if v1250 == int32(44) {
		v1254 = v1234
		goto L295
	} else {
		goto L306
	}
L306:
	;
	goto L296
L307:
	;
	v1279 = v1216
	v1280 = int32(0)
	v1282 = v1218
	v1291 = v1230
	goto L168
L308:
	;
	if v1260 != 0 {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	if v1216 != 0 {
		goto L312
	} else {
		goto L313
	}
L310:
	;
	goto L311
L311:
	;
	v1265 = int32(0)
	if v1216 == v1265 {
		v1541 = v1218
		v1550 = v1230
		v1570 = v1265
		goto L167
	} else {
		goto L315
	}
L312:
	;
	v1263 = v1216
	goto L314
L313:
	;
	v1263 = int32(-1)
	goto L314
L314:
	;
	v1279 = v1263
	v1280 = int32(0)
	v1282 = v1218
	v1291 = v1230
	goto L168
L315:
	;
	v1279 = v1216
	v1280 = v1265
	v1282 = v1218
	v1291 = v1230
	goto L168
L316:
	;
	v1511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))))
	if v1511 == int32(1) {
		goto L394
	} else {
		goto L395
	}
L317:
	;
	v1502 = int32(1)
	v1505 = v1502
	v1507 = v1502
	v1510 = int32(0)
	goto L316
L318:
	;
	v1505 = v1491
	v1507 = int32(0)
	v1510 = int32(1)
	goto L316
L319:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 668, 4)))
	v1325 = F__ZN6String6appendEPKcm(m, v46+int32(80), v1323, v1324)
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	if v1466 != 0 {
		goto L317
	} else {
		goto L393
	}
L321:
	;
	v1472 = int32(m.ExcTag)
	v1473 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v46
	v1476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))))
	if v1476 == int32(1) {
		goto L385
	} else {
		goto L386
	}
L322:
	;
	v1327 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 616, 1))) = uint8(v1327)
	v1334 = F__ZN6String6appendEPKcm(m, v46+int32(80), v46+int32(616), int32(1))
	mBase = m.M
	v1335 = m.ExcPending
	if v1335 != 0 {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 660, 4)))
	v1340 = F__ZN6String6appendEPKcm(m, v46+int32(80), v1338, v1339)
	mBase = m.M
	v1341 = m.ExcPending
	if v1341 != 0 {
		goto L321
	} else {
		goto L324
	}
L324:
	;
	v1343 = int32(1)
	if v1279 <= int32(1145) {
		goto L329
	} else {
		goto L330
	}
L325:
	;
	v1369 = l4 & (base.B2i32(v781 == int32(3)) | v1280)
	if (v1363^int32(-1)|v1369)&int32(1) != 0 {
		goto L338
	} else {
		goto L339
	}
L326:
	;
	goto L325
L327:
	;
	v1363 = int32(0)
	goto L326
L328:
	;
	if v1279 != int32(6) {
		goto L327
	} else {
		goto L336
	}
L329:
	;
	switch v1279 - int32(29) {
	case 0, 15:
		v1363 = v1343
		goto L326
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L327
	default:
		goto L332
	}
L330:
	;
	goto L331
L331:
	;
	if v1279 == int32(1146) {
		v1363 = v1343
		goto L326
	} else {
		goto L333
	}
L332:
	;
	switch v1279 - int32(138) {
	case 0, 17:
		v1363 = v1343
		goto L326
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L327
	default:
		goto L328
	}
L333:
	;
	if v1279 == int32(1347) {
		v1363 = v1343
		goto L326
	} else {
		goto L334
	}
L334:
	;
	if v1279 != int32(1932) {
		goto L327
	} else {
		goto L335
	}
L335:
	;
	v1363 = v1343
	goto L326
L336:
	;
	v1358 = F__my_thread_var(m)
	mBase = m.M
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 0, 4)))
	if v1359 == int32(44) {
		v1363 = v1343
		goto L326
	} else {
		goto L337
	}
L337:
	;
	goto L327
L338:
	;
	if v1369 != 0 {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	goto L340
L340:
	;
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 4)))
	if v1426 != 0 {
		goto L370
	} else {
		goto L371
	}
L341:
	;
	v1375 = int32(1024)
	goto L343
L342:
	;
	v1375 = int32(0)
	goto L343
L343:
	;
	if v824 == int32(0) {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	if v1369 != 0 {
		goto L367
	} else {
		goto L368
	}
L345:
	;
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 4)))
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	if v1379 != 0 {
		goto L350
	} else {
		goto L351
	}
L346:
	;
	goto L347
L347:
	;
	if v1280 == int32(0) {
		goto L344
	} else {
		goto L357
	}
L348:
	;
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v1392
	F_my_error(m, int32(1965), v1375, v46+int32(16))
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L321
	} else {
		goto L356
	}
L349:
	;
	v1389 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378+v1387)), 0, 1))) = uint8(v1389)
	goto L348
L350:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	if base.Ui32(v1378) < base.Ui32(v1380) {
		v1387 = v1379
		goto L349
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	v1384 = F__ZN13Binary_string11realloc_rawEm(m, v375, v1378+int32(1))
	mBase = m.M
	v1385 = m.ExcPending
	if v1385 != 0 {
		goto L321
	} else {
		goto L354
	}
L353:
	;
	goto L352
L354:
	;
	if v1384 != 0 {
		goto L348
	} else {
		goto L355
	}
L355:
	;
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	v1387 = v1386
	goto L349
L356:
	;
	goto L344
L357:
	;
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 4)))
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	if v1402 != 0 {
		goto L360
	} else {
		goto L361
	}
L358:
	;
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4))) = v1415
	F_my_error(m, int32(4090), v1375, v46+int32(32))
	mBase = m.M
	v1421 = m.ExcPending
	if v1421 != 0 {
		goto L321
	} else {
		goto L366
	}
L359:
	;
	v1412 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401+v1410)), 0, 1))) = uint8(v1412)
	goto L358
L360:
	;
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	if base.Ui32(v1401) < base.Ui32(v1403) {
		v1410 = v1402
		goto L359
	} else {
		goto L363
	}
L361:
	;
	goto L362
L362:
	;
	v1407 = F__ZN13Binary_string11realloc_rawEm(m, v375, v1401+int32(1))
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		goto L321
	} else {
		goto L364
	}
L363:
	;
	goto L362
L364:
	;
	if v1407 != 0 {
		goto L358
	} else {
		goto L365
	}
L365:
	;
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	v1410 = v1409
	goto L359
L366:
	;
	goto L344
L367:
	;
	v1425 = int32(44)
	goto L369
L368:
	;
	v1425 = v1279
	goto L369
L369:
	;
	v1491 = v1425
	goto L318
L370:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4)))
	v1429 = v1428 + v1426
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 780, 4)))
	if base.Ui32(v1430) <= base.Ui32(v1429) {
		goto L373
	} else {
		goto L374
	}
L371:
	;
	goto L372
L372:
	;
	v1459 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 616, 1))) = uint8(v1459)
	v1466 = F__ZN6String6appendEPKcm(m, v46+int32(768), v46+int32(616), int32(1))
	mBase = m.M
	v1467 = m.ExcPending
	if v1467 != 0 {
		goto L321
	} else {
		goto L384
	}
L373:
	;
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 784, 4)))
	if base.Ui32(v1432) <= base.Ui32(int32(4095)) {
		goto L376
	} else {
		goto L377
	}
L374:
	;
	goto L375
L375:
	;
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	v1447 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445+v1429)), 0, 1))) = uint8(v1447)
	if v1426 != 0 {
		goto L381
	} else {
		goto L382
	}
L376:
	;
	v1438 = v1432<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 784, 4))) = v1438
	v1440 = v1438
	goto L378
L377:
	;
	v1440 = v1432
	goto L378
L378:
	;
	v1442 = F__ZN13Binary_string11realloc_rawEm(m, v368, v1429+v1440)
	mBase = m.M
	v1443 = m.ExcPending
	if v1443 != 0 {
		goto L321
	} else {
		goto L379
	}
L379:
	;
	if v1442 != 0 {
		goto L317
	} else {
		goto L380
	}
L380:
	;
	goto L375
L381:
	;
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4)))
	base.MemoryCopy(m, v1449+v1450, v1427, v1426)
	goto L383
L382:
	;
	goto L383
L383:
	;
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4))) = v1453 + v1426
	goto L372
L384:
	;
	goto L320
L385:
	;
	v1479 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))) = uint8(v1479)
	goto L388
L386:
	;
	goto L387
L387:
	;
	{
		m.ExcTag = uint32(v1472)
		m.ExcVals[0] = uint64(v1473)
		m.ExcPending = 1
	}
	goto L38
L388:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	F_my_free(m, v1481)
	mBase = m.M
	v1483 = m.ExcPending
	if v1483 != 0 {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	goto L387
L390:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L38
	} else {
		goto L392
	}
L391:
	;
	goto L389
L392:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L393:
	;
	v1491 = v1279
	goto L318
L394:
	;
	v1514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))) = uint8(v1514)
	goto L397
L395:
	;
	goto L396
L396:
	;
	if v1510 == int32(0) {
		goto L166
	} else {
		goto L402
	}
L397:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	F_my_free(m, v1516)
	mBase = m.M
	v1518 = m.ExcPending
	if v1518 != 0 {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	goto L396
L399:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L38
	} else {
		goto L401
	}
L400:
	;
	goto L398
L401:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L402:
	;
	v1541 = v1282
	v1550 = v1291
	v1570 = v1505
	goto L167
L403:
	;
	v1573 = int32(1)
	if v1570 <= int32(1145) {
		goto L410
	} else {
		goto L411
	}
L404:
	;
	v1595 = v1570
	goto L405
L405:
	;
	v1597 = base.B2i32(v1595 == int32(0))
	if v1597&v1541&v574 != 0 {
		goto L422
	} else {
		goto L423
	}
L406:
	;
	if v1593 != 0 {
		goto L419
	} else {
		goto L420
	}
L407:
	;
	goto L406
L408:
	;
	v1593 = int32(0)
	goto L407
L409:
	;
	if v1570 != int32(6) {
		goto L408
	} else {
		goto L417
	}
L410:
	;
	switch v1570 - int32(29) {
	case 0, 15:
		v1593 = v1573
		goto L407
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L408
	default:
		goto L413
	}
L411:
	;
	goto L412
L412:
	;
	if v1570 == int32(1146) {
		v1593 = v1573
		goto L407
	} else {
		goto L414
	}
L413:
	;
	switch v1570 - int32(138) {
	case 0, 17:
		v1593 = v1573
		goto L407
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L408
	default:
		goto L409
	}
L414:
	;
	if v1570 == int32(1347) {
		v1593 = v1573
		goto L407
	} else {
		goto L415
	}
L415:
	;
	if v1570 != int32(1932) {
		goto L408
	} else {
		goto L416
	}
L416:
	;
	v1593 = v1573
	goto L407
L417:
	;
	v1588 = F__my_thread_var(m)
	mBase = m.M
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 4)))
	if v1589 == int32(44) {
		v1593 = v1573
		goto L407
	} else {
		goto L418
	}
L418:
	;
	goto L408
L419:
	;
	v1594 = int32(0)
	goto L421
L420:
	;
	v1594 = v1570
	goto L421
L421:
	;
	v1595 = v1594
	goto L405
L422:
	;
	v1600 = int32(0)
	base.MemoryFill(m, v46+int32(88), v1600, int32(68))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 152, 1))) = uint8(base.B2i32(v782 != v1600))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = int32(8747399)
	if v782 != 0 {
		goto L426
	} else {
		goto L427
	}
L423:
	;
	goto L424
L424:
	;
	if v781 != int32(3) {
		goto L433
	} else {
		goto L434
	}
L425:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 116, 4))) = v1622
	v1624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 8))) = v1624
	v1626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 96, 8))) = v1626
	v1628 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 104, 8))) = v1628
	F__Z14backup_log_ddlPK15backup_log_info(m, v46+int32(80))
	mBase = m.M
	v1633 = m.ExcPending
	if v1633 != 0 {
		goto L38
	} else {
		goto L432
	}
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 112, 4))) = v782
	v1622 = v783
	goto L425
L427:
	;
	goto L428
L428:
	;
	switch v779 {
	case 0:
		v1618 = int32(8749509)
		goto L429
	case 1:
		goto L430
	default:
		goto L431
	}
L429:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 112, 4))) = v1618
	v1620 = F_strlen(m, v1618)
	mBase = m.M
	v1622 = v1620
	goto L425
L430:
	;
	v1618 = int32(8722012)
	goto L429
L431:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4)))
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612<<(uint(int32(2))%32))), 27458080, 4)))
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 0, 4)))
	v1618 = v1616
	goto L429
L432:
	;
	goto L424
L433:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, v88, int32(2))
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L38
	} else {
		goto L436
	}
L434:
	;
	goto L435
L435:
	;
	if l8 != 0 {
		v1741 = v413
		goto L437
	} else {
		goto L438
	}
L436:
	;
	goto L435
L437:
	;
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 244, 4)))
	if v1742 != 0 {
		v2479 = v1550
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v1741
		v2492 = v822
		goto L52
	} else {
		goto L475
	}
L438:
	;
	if (v1597|v1541)&int32(1) == int32(0) {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v1647 = int32(1)
	if v1595 <= int32(1145) {
		goto L446
	} else {
		goto L447
	}
L440:
	;
	goto L441
L441:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 668, 4)))
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1671 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L442:
	;
	if v1667 == int32(0) {
		v1741 = v413
		goto L437
	} else {
		goto L455
	}
L443:
	;
	goto L442
L444:
	;
	v1667 = int32(0)
	goto L443
L445:
	;
	if v1595 != int32(6) {
		goto L444
	} else {
		goto L453
	}
L446:
	;
	switch v1595 - int32(29) {
	case 0, 15:
		v1667 = v1647
		goto L443
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L444
	default:
		goto L449
	}
L447:
	;
	goto L448
L448:
	;
	if v1595 == int32(1146) {
		v1667 = v1647
		goto L443
	} else {
		goto L450
	}
L449:
	;
	switch v1595 - int32(138) {
	case 0, 17:
		v1667 = v1647
		goto L443
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L444
	default:
		goto L445
	}
L450:
	;
	if v1595 == int32(1347) {
		v1667 = v1647
		goto L443
	} else {
		goto L451
	}
L451:
	;
	if v1595 != int32(1932) {
		goto L444
	} else {
		goto L452
	}
L452:
	;
	v1667 = v1647
	goto L443
L453:
	;
	v1662 = F__my_thread_var(m)
	mBase = m.M
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 0, 4)))
	if v1663 == int32(44) {
		v1667 = v1647
		goto L443
	} else {
		goto L454
	}
L454:
	;
	goto L444
L455:
	;
	goto L441
L456:
	;
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 660, 4)))
	v1726 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v46+int32(728), v1724, v1725)
	mBase = m.M
	v1727 = m.ExcPending
	if v1727 != 0 {
		goto L38
	} else {
		goto L473
	}
L457:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v1711 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v46+int32(728), v1710, v1670)
	mBase = m.M
	v1712 = m.ExcPending
	if v1712 != 0 {
		goto L38
	} else {
		goto L471
	}
L458:
	;
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1670 != v1674 {
		goto L457
	} else {
		goto L459
	}
L459:
	;
	if v1670 == int32(0) {
		goto L456
	} else {
		goto L460
	}
L460:
	;
	v1678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 664, 4)))
	v1679 = int32(0)
	if v1670 == v1679 {
		v1703 = v1679
		goto L462
	} else {
		goto L463
	}
L461:
	;
	if v1703 == int32(0) {
		goto L456
	} else {
		goto L470
	}
L462:
	;
	goto L461
L463:
	;
	v1684 = v1678
	v1685 = v1671
	v1686 = v1670
	goto L464
L464:
	;
	v1690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 0, 1))))
	v1691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1685)), 0, 1))))
	if v1690 == v1691 {
		goto L466
	} else {
		goto L467
	}
L465:
	;
	v1703 = v1690 - v1691
	goto L462
L466:
	;
	v1693 = int32(1)
	v1698 = v1686 - v1693
	if v1698 != 0 {
		v1684 = v1684 + v1693
		v1685 = v1685 + v1693
		v1686 = v1698
		goto L464
	} else {
		goto L469
	}
L467:
	;
	goto L468
L468:
	;
	goto L465
L469:
	;
	v1703 = v1679
	goto L462
L470:
	;
	goto L457
L471:
	;
	v1713 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v1713)
	v1720 = F__ZN6String6appendEPKcm(m, v46+int32(728), v46+int32(80), int32(1))
	mBase = m.M
	v1721 = m.ExcPending
	if v1721 != 0 {
		goto L38
	} else {
		goto L472
	}
L472:
	;
	goto L456
L473:
	;
	v1728 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v1728)
	v1735 = F__ZN6String6appendEPKcm(m, v46+int32(728), v46+int32(80), int32(1))
	mBase = m.M
	v1736 = m.ExcPending
	if v1736 != 0 {
		goto L38
	} else {
		goto L474
	}
L474:
	;
	v1741 = v413 | (l4 | v1541)
	goto L437
L475:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 224, 4)))
	if v1743 != 0 {
		v2479 = v1550
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v1741
		v2492 = v822
		goto L52
	} else {
		goto L476
	}
L476:
	;
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 148, 4)))
	if v1744 == int32(0) {
		v2479 = v1550
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v1741
		v2492 = v822
		goto L52
	} else {
		goto L477
	}
L477:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1744)), 0, 4)))
	if v1747 == int32(0) {
		v2479 = v1550
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v1741
		v2492 = v822
		goto L52
	} else {
		goto L478
	}
L478:
	;
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 552, 4)))
	if v1750 == int32(0) {
		v2479 = v1550
		v2481 = v651
		v2483 = v652
		v2484 = v653
		v2487 = v1741
		v2492 = v822
		goto L52
	} else {
		goto L479
	}
L479:
	;
	v1753 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7547, 1))) = uint8(v1753)
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v395 = v1755
	v405 = v1550
	v407 = v651
	v409 = v652
	v410 = v653
	v413 = v1741
	v418 = v822
	goto L50
L480:
	;
	v1781 = v1291
	v1783 = v651
	v1785 = v652
	v1786 = v653
	goto L56
L481:
	;
	v1805 = v1801 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4))) = v1805
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 768, 4)))
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 104, 4)))
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 92, 4)))
	v1814 = m.T0[v1813].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v1807, v1808, v1805+v1808, v1805, v46+int32(80))
	mBase = m.M
	v1815 = m.ExcPending
	if v1815 != 0 {
		goto L38
	} else {
		goto L484
	}
L482:
	;
	goto L483
L483:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 556, 4)))
	if v1786 != 0 {
		goto L500
	} else {
		goto L501
	}
L484:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4)))
	v1817 = v1816 - v1808
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4))) = v1817
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	if v1819 != 0 {
		goto L487
	} else {
		goto L488
	}
L485:
	;
	v1832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v1832
	if l7 != 0 {
		goto L493
	} else {
		goto L494
	}
L486:
	;
	v1829 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817+v1827)), 0, 1))) = uint8(v1829)
	goto L485
L487:
	;
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 780, 4)))
	if base.Ui32(v1817) < base.Ui32(v1820) {
		v1827 = v1819
		goto L486
	} else {
		goto L490
	}
L488:
	;
	goto L489
L489:
	;
	v1824 = F__ZN13Binary_string11realloc_rawEm(m, v368, v1817+int32(1))
	mBase = m.M
	v1825 = m.ExcPending
	if v1825 != 0 {
		goto L38
	} else {
		goto L491
	}
L490:
	;
	goto L489
L491:
	;
	if v1824 != 0 {
		goto L485
	} else {
		goto L492
	}
L492:
	;
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	v1827 = v1826
	goto L486
L493:
	;
	v1836 = int32(4091)
	goto L495
L494:
	;
	v1836 = int32(1051)
	goto L495
L495:
	;
	if l4 != 0 {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	v1839 = int32(1024)
	goto L498
L497:
	;
	v1839 = int32(0)
	goto L498
L498:
	;
	F_my_error(m, v1836, v1839, v46)
	mBase = m.M
	v1841 = m.ExcPending
	if v1841 != 0 {
		goto L38
	} else {
		goto L499
	}
L499:
	;
	goto L483
L500:
	;
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l0, l1, int32(0))
	mBase = m.M
	v1849 = m.ExcPending
	if v1849 != 0 {
		goto L38
	} else {
		goto L503
	}
L501:
	;
	goto L502
L502:
	;
	v1851 = base.B2i32(v1846 == int32(5))
	v1852 = v1783 | v1785
	if (v1852|v413)&int32(1) == int32(0) {
		v2103 = v1851
		goto L504
	} else {
		goto L505
	}
L503:
	;
	goto L502
L504:
	;
	if v46+int32(752) == v88 {
		goto L573
	} else {
		goto L574
	}
L505:
	;
	if v1852&int32(1) != 0 {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 32, 4))) = v1861 | int32(4)
	goto L508
L507:
	;
	goto L508
L508:
	;
	if l8 != 0 {
		v2103 = v1851
		goto L504
	} else {
		goto L509
	}
L509:
	;
	v1867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v1867 == int32(1) {
		v2103 = v1851
		goto L504
	} else {
		goto L510
	}
L510:
	;
	if v1785&int32(1) != 0 {
		goto L511
	} else {
		goto L512
	}
L511:
	;
	v1872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4)))
	if v1872 != 0 {
		goto L514
	} else {
		goto L515
	}
L512:
	;
	v1912 = v1851
	goto L513
L513:
	;
	if v1783&int32(1) != 0 {
		goto L520
	} else {
		goto L521
	}
L514:
	;
	v1874 = v1872 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v1874
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 680, 4)))
	v1877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 684, 4)))
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1876)), 104, 4)))
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1881)), 92, 4)))
	v1883 = m.T0[v1882].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v1876, v1877, v1877+v1874, v1874, v46+int32(80))
	mBase = m.M
	v1884 = m.ExcPending
	if v1884 != 0 {
		goto L38
	} else {
		goto L517
	}
L515:
	;
	goto L516
L516:
	;
	v1894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628980, 0, 4)))
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628984, 0, 4)))
	v1897 = F__ZN6String6appendEPKcm(m, v46+int32(680), v1894, v1896)
	mBase = m.M
	v1898 = m.ExcPending
	if v1898 != 0 {
		goto L38
	} else {
		goto L518
	}
L517:
	;
	v1885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v1885 - v1877
	goto L516
L518:
	;
	v1902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 684, 4)))
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4)))
	v1904 = int32(0)
	v1906 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), v1902, v1903, v1904, v371, v1904)
	mBase = m.M
	v1907 = m.ExcPending
	if v1907 != 0 {
		goto L38
	} else {
		goto L519
	}
L519:
	;
	v1912 = base.B2i32(v1846 == int32(5)) | base.B2i32(int32(0) < v1906)
	goto L513
L520:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4)))
	if v1916 != 0 {
		goto L523
	} else {
		goto L524
	}
L521:
	;
	v1955 = v1912
	goto L522
L522:
	;
	if v413&int32(1) == int32(0) {
		v2103 = v1955
		goto L504
	} else {
		goto L529
	}
L523:
	;
	v1918 = v1916 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4))) = v1918
	v1920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 4)))
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 708, 4)))
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1920)), 104, 4)))
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 92, 4)))
	v1927 = m.T0[v1926].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v1920, v1921, v1918+v1921, v1918, v46+int32(80))
	mBase = m.M
	v1928 = m.ExcPending
	if v1928 != 0 {
		goto L38
	} else {
		goto L526
	}
L524:
	;
	goto L525
L525:
	;
	v1938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628980, 0, 4)))
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628984, 0, 4)))
	v1941 = F__ZN6String6appendEPKcm(m, v46+int32(704), v1938, v1940)
	mBase = m.M
	v1942 = m.ExcPending
	if v1942 != 0 {
		goto L38
	} else {
		goto L527
	}
L526:
	;
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4))) = v1929 - v1921
	goto L525
L527:
	;
	v1943 = int32(1)
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 708, 4)))
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4)))
	v1948 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v1943, v1944, v1945, v1943, v371, int32(0))
	mBase = m.M
	v1949 = m.ExcPending
	if v1949 != 0 {
		goto L38
	} else {
		goto L528
	}
L528:
	;
	v1955 = v1912 | base.B2i32(int32(0) < v1948)
	goto L522
L529:
	;
	v1961 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 2))) = uint16(v1961)
	v1963, v1963__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v46, int32(84), v1963, v1963__h)
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = v1966
	goto L530
L530:
	;
	v1972 = F__ZN6String6appendEPKcm(m, v46+int32(80), int32(8925731), int32(5))
	mBase = m.M
	v1973 = m.ExcPending
	if v1973 != 0 {
		goto L532
	} else {
		goto L533
	}
L531:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	v2084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))))
	if v2084 == int32(1) {
		goto L565
	} else {
		goto L566
	}
L532:
	;
	v2063 = int32(m.ExcTag)
	v2064 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v46
	v2067 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))))
	if v2067 == int32(1) {
		goto L557
	} else {
		goto L558
	}
L533:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if l7 != 0 {
		goto L534
	} else {
		goto L535
	}
L534:
	;
	v1979 = int32(8)
	goto L536
L535:
	;
	v1979 = int32(5)
	goto L536
L536:
	;
	v1980 = F__ZN6String6appendEPKcm(m, v46+int32(80), v1976, v1979)
	mBase = m.M
	v1981 = m.ExcPending
	if v1981 != 0 {
		goto L532
	} else {
		goto L537
	}
L537:
	;
	v1982 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 624, 1))) = uint8(v1982)
	v1989 = F__ZN6String6appendEPKcm(m, v46+int32(80), v46+int32(624), int32(1))
	mBase = m.M
	v1990 = m.ExcPending
	if v1990 != 0 {
		goto L532
	} else {
		goto L538
	}
L538:
	;
	if v1781&int32(1) != 0 {
		goto L539
	} else {
		goto L540
	}
L539:
	;
	v1997 = F__ZN6String6appendEPKcm(m, v46+int32(80), int32(8925496), int32(10))
	mBase = m.M
	v1998 = m.ExcPending
	if v1998 != 0 {
		goto L532
	} else {
		goto L542
	}
L540:
	;
	goto L541
L541:
	;
	if v306 != 0 {
		goto L543
	} else {
		goto L544
	}
L542:
	;
	goto L541
L543:
	;
	v2001 = F__ZN6String6appendEPKcm(m, v46+int32(80), v298, v306)
	mBase = m.M
	v2002 = m.ExcPending
	if v2002 != 0 {
		goto L532
	} else {
		goto L546
	}
L544:
	;
	goto L545
L545:
	;
	v2012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 736, 4)))
	if v2012 == int32(0) {
		goto L549
	} else {
		goto L550
	}
L546:
	;
	v2003 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 624, 1))) = uint8(v2003)
	v2010 = F__ZN6String6appendEPKcm(m, v46+int32(80), v46+int32(624), int32(1))
	mBase = m.M
	v2011 = m.ExcPending
	if v2011 != 0 {
		goto L532
	} else {
		goto L547
	}
L547:
	;
	goto L545
L548:
	;
	v2036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 732, 4)))
	v2037 = F__ZN6String6appendEPKcm(m, v46+int32(80), v2036, v2031)
	mBase = m.M
	v2038 = m.ExcPending
	if v2038 != 0 {
		goto L532
	} else {
		goto L553
	}
L549:
	;
	v2031 = int32(0)
	goto L548
L550:
	;
	goto L551
L551:
	;
	v2017 = v2012 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 736, 4))) = v2017
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 728, 4)))
	v2020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 732, 4)))
	v2024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2019)), 104, 4)))
	v2025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2024)), 92, 4)))
	v2026 = m.T0[v2025].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v2019, v2020, v2017+v2020, v2017, v46+int32(624))
	mBase = m.M
	v2027 = m.ExcPending
	if v2027 != 0 {
		goto L532
	} else {
		goto L552
	}
L552:
	;
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 624, 4)))
	v2029 = v2028 - v2020
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 736, 4))) = v2029
	v2031 = v2029
	goto L548
L553:
	;
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628980, 0, 4)))
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628984, 0, 4)))
	v2045 = F__ZN6String6appendEPKcm(m, v46+int32(80), v2042, v2044)
	mBase = m.M
	v2046 = m.ExcPending
	if v2046 != 0 {
		goto L532
	} else {
		goto L554
	}
L554:
	;
	v2047 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v2047
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v88, v2047)
	mBase = m.M
	v2050 = m.ExcPending
	if v2050 != 0 {
		goto L532
	} else {
		goto L555
	}
L555:
	;
	v2051 = int32(1)
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 88, 4)))
	v2055 = int32(0)
	v2057 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v2051, v2052, v2053, v2051, v2055, v2055)
	mBase = m.M
	v2058 = m.ExcPending
	if v2058 != 0 {
		goto L532
	} else {
		goto L556
	}
L556:
	;
	goto L531
L557:
	;
	v2070 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))) = uint8(v2070)
	goto L560
L558:
	;
	goto L559
L559:
	;
	{
		m.ExcTag = uint32(v2063)
		m.ExcVals[0] = uint64(v2064)
		m.ExcPending = 1
	}
	goto L38
L560:
	;
	v2072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	F_my_free(m, v2072)
	mBase = m.M
	v2074 = m.ExcPending
	if v2074 != 0 {
		goto L562
	} else {
		goto L563
	}
L561:
	;
	goto L559
L562:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2080 = m.ExcPending
	if v2080 != 0 {
		goto L38
	} else {
		goto L564
	}
L563:
	;
	goto L561
L564:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L565:
	;
	v2087 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 100, 1))) = uint8(v2087)
	goto L568
L566:
	;
	goto L567
L567:
	;
	v2103 = v1955 | base.B2i32(int32(0) < v2057)
	goto L504
L568:
	;
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	F_my_free(m, v2089)
	mBase = m.M
	v2091 = m.ExcPending
	if v2091 != 0 {
		goto L570
	} else {
		goto L571
	}
L569:
	;
	goto L567
L570:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2097 = m.ExcPending
	if v2097 != 0 {
		goto L38
	} else {
		goto L572
	}
L571:
	;
	goto L569
L572:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L573:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v88)
	mBase = m.M
	v2110 = m.ExcPending
	if v2110 != 0 {
		goto L38
	} else {
		goto L576
	}
L574:
	;
	goto L575
L575:
	;
	if l5 != 0 {
		goto L579
	} else {
		goto L580
	}
L576:
	;
	goto L575
L577:
	;
	v2320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 700, 1))))
	if v2320 == int32(1) {
		goto L597
	} else {
		goto L598
	}
L578:
	;
	v2272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v2273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2272)), 556, 4)))
	v2319 = base.B2i32(v2273 == int32(5))
	goto L577
L579:
	;
	if v2103 == int32(0) {
		goto L578
	} else {
		goto L596
	}
L580:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v2111 == int32(0) {
		goto L579
	} else {
		goto L581
	}
L581:
	;
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v2114 == int32(0) {
		goto L582
	} else {
		goto L583
	}
L582:
	;
	v2131 = l1
	goto L589
L583:
	;
	if v1786 == int32(0) {
		goto L582
	} else {
		goto L584
	}
L584:
	;
	if l9 != 0 {
		goto L582
	} else {
		goto L585
	}
L585:
	;
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 8, 4)))
	if v2119 != 0 {
		goto L582
	} else {
		goto L586
	}
L586:
	;
	v2122 = F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m, l0+int32(10564), l0)
	mBase = m.M
	v2123 = m.ExcPending
	if v2123 != 0 {
		goto L38
	} else {
		goto L587
	}
L587:
	;
	if v2122|v2103 == int32(0) {
		goto L578
	} else {
		goto L588
	}
L588:
	;
	v2319 = int32(1)
	goto L577
L589:
	;
	if v2131 == int32(0) {
		goto L579
	} else {
		goto L591
	}
L591:
	;
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 148, 4)))
	if v2175 != 0 {
		goto L592
	} else {
		goto L593
	}
L592:
	;
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 0, 4)))
	v2131 = v2182
	goto L589
L593:
	;
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 772, 4)))
	if v2176 == int32(0) {
		goto L592
	} else {
		goto L594
	}
L594:
	;
	F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket(m, l0+int32(296), v2176)
	mBase = m.M
	v2180 = m.ExcPending
	if v2180 != 0 {
		goto L38
	} else {
		goto L595
	}
L595:
	;
	goto L592
L596:
	;
	v2319 = int32(1)
	goto L577
L597:
	;
	v2323 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 700, 1))) = uint8(v2323)
	goto L600
L598:
	;
	goto L599
L599:
	;
	v2334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 724, 1))))
	if v2334 == int32(1) {
		goto L605
	} else {
		goto L606
	}
L600:
	;
	v2325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 684, 4)))
	F_my_free(m, v2325)
	mBase = m.M
	v2327 = m.ExcPending
	if v2327 != 0 {
		goto L602
	} else {
		goto L603
	}
L601:
	;
	goto L599
L602:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2333 = m.ExcPending
	if v2333 != 0 {
		goto L38
	} else {
		goto L604
	}
L603:
	;
	goto L601
L604:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L605:
	;
	v2337 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 724, 1))) = uint8(v2337)
	goto L608
L606:
	;
	goto L607
L607:
	;
	v2348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 748, 1))))
	if v2348 == int32(1) {
		goto L613
	} else {
		goto L614
	}
L608:
	;
	v2339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 708, 4)))
	F_my_free(m, v2339)
	mBase = m.M
	v2341 = m.ExcPending
	if v2341 != 0 {
		goto L610
	} else {
		goto L611
	}
L609:
	;
	goto L607
L610:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2347 = m.ExcPending
	if v2347 != 0 {
		goto L38
	} else {
		goto L612
	}
L611:
	;
	goto L609
L612:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L613:
	;
	v2351 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 748, 1))) = uint8(v2351)
	goto L616
L614:
	;
	goto L615
L615:
	;
	v2362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 788, 1))))
	if v2362 == int32(1) {
		goto L621
	} else {
		goto L622
	}
L616:
	;
	v2353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 732, 4)))
	F_my_free(m, v2353)
	mBase = m.M
	v2355 = m.ExcPending
	if v2355 != 0 {
		goto L618
	} else {
		goto L619
	}
L617:
	;
	goto L615
L618:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2361 = m.ExcPending
	if v2361 != 0 {
		goto L38
	} else {
		goto L620
	}
L619:
	;
	goto L617
L620:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L621:
	;
	v2365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 788, 1))) = uint8(v2365)
	goto L624
L622:
	;
	goto L623
L623:
	;
	m.G0 = v46 + int32(1488)
	return v2319
L624:
	;
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	F_my_free(m, v2367)
	mBase = m.M
	v2369 = m.ExcPending
	if v2369 != 0 {
		goto L626
	} else {
		goto L627
	}
L625:
	;
	goto L623
L626:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2375 = m.ExcPending
	if v2375 != 0 {
		goto L38
	} else {
		goto L628
	}
L627:
	;
	goto L625
L628:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L629:
	;
	v2390 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v2390)
	v2397 = F__ZN6String6appendEPKcm(m, v46+int32(768), v46+int32(80), int32(1))
	mBase = m.M
	v2398 = m.ExcPending
	if v2398 != 0 {
		goto L38
	} else {
		goto L630
	}
L630:
	;
	v2401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	v2402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 660, 4)))
	v2403 = F__ZN6String6appendEPKcm(m, v46+int32(768), v2401, v2402)
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L38
	} else {
		goto L631
	}
L631:
	;
	v2405 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v2405)
	v2412 = F__ZN6String6appendEPKcm(m, v46+int32(768), v46+int32(80), int32(1))
	mBase = m.M
	v2413 = m.ExcPending
	if v2413 != 0 {
		goto L38
	} else {
		goto L632
	}
L632:
	;
	v2479 = v405
	v2481 = v2383
	v2483 = v2384
	v2484 = v410
	v2487 = v413
	v2492 = v418
	goto L52
L633:
	;
	v2418 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v2418)
	v2425 = F__ZN6String6appendEPKcm(m, v46+int32(768), v46+int32(80), int32(1))
	mBase = m.M
	v2426 = m.ExcPending
	if v2426 != 0 {
		goto L38
	} else {
		goto L634
	}
L634:
	;
	v2429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 656, 4)))
	v2430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 660, 4)))
	v2431 = F__ZN6String6appendEPKcm(m, v46+int32(768), v2429, v2430)
	mBase = m.M
	v2432 = m.ExcPending
	if v2432 != 0 {
		goto L38
	} else {
		goto L635
	}
L635:
	;
	v2433 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 1))) = uint8(v2433)
	v2440 = F__ZN6String6appendEPKcm(m, v46+int32(768), v46+int32(80), int32(1))
	mBase = m.M
	v2441 = m.ExcPending
	if v2441 != 0 {
		goto L38
	} else {
		goto L636
	}
L636:
	;
	v2479 = v405
	v2481 = v407
	v2483 = v409
	v2484 = v410
	v2487 = v413
	v2492 = v418
	goto L52
L637:
	;
	v2445 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 644, 1))) = uint8(v2445)
	goto L638
L638:
	;
	v2447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 628, 4)))
	F_my_free(m, v2447)
	mBase = m.M
	v2449 = m.ExcPending
	if v2449 != 0 {
		goto L640
	} else {
		goto L641
	}
L639:
	;
	v2479 = v405
	v2481 = v407
	v2483 = v409
	v2484 = v410
	v2487 = v413
	v2492 = v418
	goto L52
L640:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2455 = m.ExcPending
	if v2455 != 0 {
		goto L38
	} else {
		goto L642
	}
L641:
	;
	goto L639
L642:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L643:
	;
	v2550 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 700, 1))) = uint8(v2550)
	goto L646
L644:
	;
	goto L645
L645:
	;
	v2563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 724, 1))))
	if v2563 == int32(1) {
		goto L652
	} else {
		goto L653
	}
L646:
	;
	v2552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 684, 4)))
	F_my_free(m, v2552)
	mBase = m.M
	v2554 = m.ExcPending
	if v2554 != 0 {
		goto L648
	} else {
		goto L649
	}
L647:
	;
	goto L645
L648:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2562 = m.ExcPending
	if v2562 != 0 {
		goto L650
	} else {
		goto L651
	}
L649:
	;
	goto L647
L650:
	;
	return int32(0)
L651:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L652:
	;
	v2566 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 724, 1))) = uint8(v2566)
	goto L655
L653:
	;
	goto L654
L654:
	;
	v2577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 748, 1))))
	if v2577 == int32(1) {
		goto L660
	} else {
		goto L661
	}
L655:
	;
	v2568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 708, 4)))
	F_my_free(m, v2568)
	mBase = m.M
	v2570 = m.ExcPending
	if v2570 != 0 {
		goto L657
	} else {
		goto L658
	}
L656:
	;
	goto L654
L657:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2576 = m.ExcPending
	if v2576 != 0 {
		goto L650
	} else {
		goto L659
	}
L658:
	;
	goto L656
L659:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L660:
	;
	v2580 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 748, 1))) = uint8(v2580)
	goto L663
L661:
	;
	goto L662
L662:
	;
	v2591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 788, 1))))
	if v2591 == int32(1) {
		goto L668
	} else {
		goto L669
	}
L663:
	;
	v2582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 732, 4)))
	F_my_free(m, v2582)
	mBase = m.M
	v2584 = m.ExcPending
	if v2584 != 0 {
		goto L665
	} else {
		goto L666
	}
L664:
	;
	goto L662
L665:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2590 = m.ExcPending
	if v2590 != 0 {
		goto L650
	} else {
		goto L667
	}
L666:
	;
	goto L664
L667:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L668:
	;
	v2594 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 788, 1))) = uint8(v2594)
	goto L671
L669:
	;
	goto L670
L670:
	;
	{
		m.ExcTag = uint32(v2543)
		m.ExcVals[0] = uint64(v2544)
		m.ExcPending = 1
	}
	goto L650
L671:
	;
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 772, 4)))
	F_my_free(m, v2596)
	mBase = m.M
	v2598 = m.ExcPending
	if v2598 != 0 {
		goto L673
	} else {
		goto L674
	}
L672:
	;
	goto L670
L673:
	;
	m.ExcPending = 0
	m.G0 = v46
	F__ZSt9terminatev(m)
	mBase = m.M
	v2604 = m.ExcPending
	if v2604 != 0 {
		goto L650
	} else {
		goto L675
	}
L674:
	;
	goto L672
L675:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z23tab_create_graph_createP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int64
	_ = v128
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v183 int32
	_ = v183
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int64
	_ = v215
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v262, v262__h uint64
	_, _ = v262, v262__h
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int64
	_ = v302
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(24))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(36))), 0, 4)))
	v17 = v15 + int32(72)
	if base.Ui32(v12) < base.Ui32(v17) {
		v20 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(68))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(36))), 0, 4)))
			v29 = v20
			v30 = v26 + int32(72)
			v31 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(36))), 0, 4))) = v30
			v35 = v29 + v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(14)
			v41 = int32(0)
			v44 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v41, int32(256), v41)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v44
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4))) = v44
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
				v65 = v63 + int32(136)
				if base.Ui32(v60) < base.Ui32(v65) {
					v68 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(36))), 0, 4)))
						v75 = v72 + int32(136)
						v76 = v68
						v77 = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(36))), 0, 4))) = v75
						v81 = v76 + v77
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = int64(0)
						v84 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v84
						v86, v86__h = 0x0, 0x0
						v88, v88__h = base.Simd_p_i32x4_replace_lane(v86, v86__h, v84, v56)
						base.Simd_p_v128_store(m, v81, int32(40), v88, v88__h)
						base.Simd_p_v128_store(m, v81, int32(60), v86, v86__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4))) = int32(0)
						v96 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v96
						base.Simd_p_v128_store(m, v81, int32(4), v86, v86__h)
						base.Simd_p_v128_store(m, v81, int32(20), v86, v86__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4))) = v96
						v106 = int32(0)
						v109 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v106, int32(128), v106)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							v111 = int32(m.ExcTag)
							v112 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4)))
							if v115 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 4))) = v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4)))
								if v115 == int32(0) {
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v121 == int32(0) {
									} else {
										v125 = F_malloc_usable_size(m, v115)
										mBase = m.M
										v128 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v125))
									}
								}
								F_dlfree(m, v115)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v111)
								m.ExcVals[0] = uint64(v112)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							if v109 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 8))) = int64(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v109
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v109
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v35
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739700, 0, 4)))
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(24))), 0, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(36))), 0, 4)))
							v152 = v150 + int32(136)
							if base.Ui32(v147) < base.Ui32(v152) {
								v155 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(36))), 0, 4)))
									v162 = v159 + int32(136)
									v163 = v155
									v164 = v159
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
									v168 = v163 + v164
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
									v171 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
									v173, v173__h = 0x0, 0x0
									v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
									base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
									base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
									v183 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
									base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
									base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
									v193 = int32(0)
									v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										v198 = int32(m.ExcTag)
										v199 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
										if v202 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
											if v202 == int32(0) {
											} else {
												v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v208 == int32(0) {
												} else {
													v212 = F_malloc_usable_size(m, v202)
													mBase = m.M
													v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
												}
											}
											F_dlfree(m, v202)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v198)
											m.ExcVals[0] = uint64(v199)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v196 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
										v239 = v237 + int32(136)
										if base.Ui32(v234) < base.Ui32(v239) {
											v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
											mBase = m.M
											v243 = m.ExcPending
											if v243 != 0 {
												return int32(0)
											} else {
												v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
												v249 = v246 + int32(136)
												v250 = v242
												v251 = v246
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
												v255 = v250 + v251
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
												v258 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
												v260, v260__h = 0x0, 0x0
												v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
												base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
												base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
												v270 = int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
												base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
												base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
												v280 = int32(0)
												v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
												mBase = m.M
												v284 = m.ExcPending
												if v284 != 0 {
													v285 = int32(m.ExcTag)
													v286 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
													if v289 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
														v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
														if v289 == int32(0) {
														} else {
															v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v295 == int32(0) {
															} else {
																v299 = F_malloc_usable_size(m, v289)
																mBase = m.M
																v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
															}
														}
														F_dlfree(m, v289)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v285)
														m.ExcVals[0] = uint64(v286)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													if v283 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
													return v35
												}
											}
										} else {
											v249 = v239
											v250 = v231
											v251 = v237
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
											v255 = v250 + v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
											v258 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
											v260, v260__h = 0x0, 0x0
											v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
											base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
											base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
											v270 = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
											base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
											base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
											v280 = int32(0)
											v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												v285 = int32(m.ExcTag)
												v286 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
												if v289 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
													if v289 == int32(0) {
													} else {
														v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v295 == int32(0) {
														} else {
															v299 = F_malloc_usable_size(m, v289)
															mBase = m.M
															v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
														}
													}
													F_dlfree(m, v289)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v285)
													m.ExcVals[0] = uint64(v286)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												if v283 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
												return v35
											}
										}
									}
								}
							} else {
								v162 = v152
								v163 = v144
								v164 = v150
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
								v168 = v163 + v164
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
								v171 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
								v173, v173__h = 0x0, 0x0
								v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
								base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
								base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
								v183 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
								base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
								base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
								v193 = int32(0)
								v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									v198 = int32(m.ExcTag)
									v199 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
									if v202 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
										if v202 == int32(0) {
										} else {
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v208 == int32(0) {
											} else {
												v212 = F_malloc_usable_size(m, v202)
												mBase = m.M
												v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
											}
										}
										F_dlfree(m, v202)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v198)
										m.ExcVals[0] = uint64(v199)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v196 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
									v239 = v237 + int32(136)
									if base.Ui32(v234) < base.Ui32(v239) {
										v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
										mBase = m.M
										v243 = m.ExcPending
										if v243 != 0 {
											return int32(0)
										} else {
											v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
											v249 = v246 + int32(136)
											v250 = v242
											v251 = v246
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
											v255 = v250 + v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
											v258 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
											v260, v260__h = 0x0, 0x0
											v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
											base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
											base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
											v270 = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
											base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
											base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
											v280 = int32(0)
											v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												v285 = int32(m.ExcTag)
												v286 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
												if v289 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
													if v289 == int32(0) {
													} else {
														v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v295 == int32(0) {
														} else {
															v299 = F_malloc_usable_size(m, v289)
															mBase = m.M
															v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
														}
													}
													F_dlfree(m, v289)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v285)
													m.ExcVals[0] = uint64(v286)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												if v283 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
												return v35
											}
										}
									} else {
										v249 = v239
										v250 = v231
										v251 = v237
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								}
							}
						}
					}
				} else {
					v75 = v65
					v76 = v57
					v77 = v63
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(36))), 0, 4))) = v75
					v81 = v76 + v77
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = int64(0)
					v84 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v84
					v86, v86__h = 0x0, 0x0
					v88, v88__h = base.Simd_p_i32x4_replace_lane(v86, v86__h, v84, v56)
					base.Simd_p_v128_store(m, v81, int32(40), v88, v88__h)
					base.Simd_p_v128_store(m, v81, int32(60), v86, v86__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4))) = int32(0)
					v96 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v96
					base.Simd_p_v128_store(m, v81, int32(4), v86, v86__h)
					base.Simd_p_v128_store(m, v81, int32(20), v86, v86__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4))) = v96
					v106 = int32(0)
					v109 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v106, int32(128), v106)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4)))
						if v115 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 4))) = v115
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4)))
							if v115 == int32(0) {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v121 == int32(0) {
								} else {
									v125 = F_malloc_usable_size(m, v115)
									mBase = m.M
									v128 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v125))
								}
							}
							F_dlfree(m, v115)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						if v109 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 8))) = int64(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v109
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4))) = v109
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v35
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739700, 0, 4)))
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(24))), 0, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(36))), 0, 4)))
						v152 = v150 + int32(136)
						if base.Ui32(v147) < base.Ui32(v152) {
							v155 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
							mBase = m.M
							v156 = m.ExcPending
							if v156 != 0 {
								return int32(0)
							} else {
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(36))), 0, 4)))
								v162 = v159 + int32(136)
								v163 = v155
								v164 = v159
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
								v168 = v163 + v164
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
								v171 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
								v173, v173__h = 0x0, 0x0
								v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
								base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
								base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
								v183 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
								base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
								base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
								v193 = int32(0)
								v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									v198 = int32(m.ExcTag)
									v199 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
									if v202 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
										if v202 == int32(0) {
										} else {
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v208 == int32(0) {
											} else {
												v212 = F_malloc_usable_size(m, v202)
												mBase = m.M
												v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
											}
										}
										F_dlfree(m, v202)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v198)
										m.ExcVals[0] = uint64(v199)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v196 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
									v239 = v237 + int32(136)
									if base.Ui32(v234) < base.Ui32(v239) {
										v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
										mBase = m.M
										v243 = m.ExcPending
										if v243 != 0 {
											return int32(0)
										} else {
											v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
											v249 = v246 + int32(136)
											v250 = v242
											v251 = v246
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
											v255 = v250 + v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
											v258 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
											v260, v260__h = 0x0, 0x0
											v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
											base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
											base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
											v270 = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
											base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
											base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
											v280 = int32(0)
											v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												v285 = int32(m.ExcTag)
												v286 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
												if v289 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
													if v289 == int32(0) {
													} else {
														v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v295 == int32(0) {
														} else {
															v299 = F_malloc_usable_size(m, v289)
															mBase = m.M
															v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
														}
													}
													F_dlfree(m, v289)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v285)
													m.ExcVals[0] = uint64(v286)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												if v283 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
												return v35
											}
										}
									} else {
										v249 = v239
										v250 = v231
										v251 = v237
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								}
							}
						} else {
							v162 = v152
							v163 = v144
							v164 = v150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
							v168 = v163 + v164
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
							v171 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
							v173, v173__h = 0x0, 0x0
							v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
							base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
							base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
							v183 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
							base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
							base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
							v193 = int32(0)
							v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								v198 = int32(m.ExcTag)
								v199 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
								if v202 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
									if v202 == int32(0) {
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v208 == int32(0) {
										} else {
											v212 = F_malloc_usable_size(m, v202)
											mBase = m.M
											v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
										}
									}
									F_dlfree(m, v202)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v198)
									m.ExcVals[0] = uint64(v199)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v196 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
								v239 = v237 + int32(136)
								if base.Ui32(v234) < base.Ui32(v239) {
									v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
									mBase = m.M
									v243 = m.ExcPending
									if v243 != 0 {
										return int32(0)
									} else {
										v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
										v249 = v246 + int32(136)
										v250 = v242
										v251 = v246
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								} else {
									v249 = v239
									v250 = v231
									v251 = v237
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
									v255 = v250 + v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
									v258 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
									v260, v260__h = 0x0, 0x0
									v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
									base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
									base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
									v270 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
									base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
									base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
									v280 = int32(0)
									v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										v285 = int32(m.ExcTag)
										v286 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
										if v289 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
											if v289 == int32(0) {
											} else {
												v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v295 == int32(0) {
												} else {
													v299 = F_malloc_usable_size(m, v289)
													mBase = m.M
													v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
												}
											}
											F_dlfree(m, v289)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v285)
											m.ExcVals[0] = uint64(v286)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v283 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
										return v35
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v29 = v9
		v30 = v17
		v31 = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(36))), 0, 4))) = v30
		v35 = v29 + v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(14)
		v41 = int32(0)
		v44 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v41, int32(256), v41)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			if v44 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 8))) = int64(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v44
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4))) = v44
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
			v65 = v63 + int32(136)
			if base.Ui32(v60) < base.Ui32(v65) {
				v68 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(36))), 0, 4)))
					v75 = v72 + int32(136)
					v76 = v68
					v77 = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(36))), 0, 4))) = v75
					v81 = v76 + v77
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = int64(0)
					v84 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v84
					v86, v86__h = 0x0, 0x0
					v88, v88__h = base.Simd_p_i32x4_replace_lane(v86, v86__h, v84, v56)
					base.Simd_p_v128_store(m, v81, int32(40), v88, v88__h)
					base.Simd_p_v128_store(m, v81, int32(60), v86, v86__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4))) = int32(0)
					v96 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v96
					base.Simd_p_v128_store(m, v81, int32(4), v86, v86__h)
					base.Simd_p_v128_store(m, v81, int32(20), v86, v86__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4))) = v96
					v106 = int32(0)
					v109 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v106, int32(128), v106)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4)))
						if v115 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 4))) = v115
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4)))
							if v115 == int32(0) {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v121 == int32(0) {
								} else {
									v125 = F_malloc_usable_size(m, v115)
									mBase = m.M
									v128 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v125))
								}
							}
							F_dlfree(m, v115)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						if v109 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 8))) = int64(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v109
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4))) = v109
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v35
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739700, 0, 4)))
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(24))), 0, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(36))), 0, 4)))
						v152 = v150 + int32(136)
						if base.Ui32(v147) < base.Ui32(v152) {
							v155 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
							mBase = m.M
							v156 = m.ExcPending
							if v156 != 0 {
								return int32(0)
							} else {
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(36))), 0, 4)))
								v162 = v159 + int32(136)
								v163 = v155
								v164 = v159
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
								v168 = v163 + v164
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
								v171 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
								v173, v173__h = 0x0, 0x0
								v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
								base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
								base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
								v183 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
								base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
								base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
								v193 = int32(0)
								v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									v198 = int32(m.ExcTag)
									v199 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
									if v202 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
										if v202 == int32(0) {
										} else {
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v208 == int32(0) {
											} else {
												v212 = F_malloc_usable_size(m, v202)
												mBase = m.M
												v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
											}
										}
										F_dlfree(m, v202)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v198)
										m.ExcVals[0] = uint64(v199)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v196 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
									v239 = v237 + int32(136)
									if base.Ui32(v234) < base.Ui32(v239) {
										v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
										mBase = m.M
										v243 = m.ExcPending
										if v243 != 0 {
											return int32(0)
										} else {
											v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
											v249 = v246 + int32(136)
											v250 = v242
											v251 = v246
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
											v255 = v250 + v251
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
											v258 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
											v260, v260__h = 0x0, 0x0
											v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
											base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
											base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
											v270 = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
											base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
											base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
											v280 = int32(0)
											v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												v285 = int32(m.ExcTag)
												v286 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
												if v289 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
													if v289 == int32(0) {
													} else {
														v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v295 == int32(0) {
														} else {
															v299 = F_malloc_usable_size(m, v289)
															mBase = m.M
															v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
														}
													}
													F_dlfree(m, v289)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v285)
													m.ExcVals[0] = uint64(v286)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												if v283 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
												return v35
											}
										}
									} else {
										v249 = v239
										v250 = v231
										v251 = v237
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								}
							}
						} else {
							v162 = v152
							v163 = v144
							v164 = v150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
							v168 = v163 + v164
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
							v171 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
							v173, v173__h = 0x0, 0x0
							v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
							base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
							base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
							v183 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
							base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
							base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
							v193 = int32(0)
							v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								v198 = int32(m.ExcTag)
								v199 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
								if v202 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
									if v202 == int32(0) {
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v208 == int32(0) {
										} else {
											v212 = F_malloc_usable_size(m, v202)
											mBase = m.M
											v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
										}
									}
									F_dlfree(m, v202)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v198)
									m.ExcVals[0] = uint64(v199)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v196 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
								v239 = v237 + int32(136)
								if base.Ui32(v234) < base.Ui32(v239) {
									v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
									mBase = m.M
									v243 = m.ExcPending
									if v243 != 0 {
										return int32(0)
									} else {
										v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
										v249 = v246 + int32(136)
										v250 = v242
										v251 = v246
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								} else {
									v249 = v239
									v250 = v231
									v251 = v237
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
									v255 = v250 + v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
									v258 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
									v260, v260__h = 0x0, 0x0
									v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
									base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
									base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
									v270 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
									base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
									base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
									v280 = int32(0)
									v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										v285 = int32(m.ExcTag)
										v286 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
										if v289 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
											if v289 == int32(0) {
											} else {
												v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v295 == int32(0) {
												} else {
													v299 = F_malloc_usable_size(m, v289)
													mBase = m.M
													v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
												}
											}
											F_dlfree(m, v289)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v285)
											m.ExcVals[0] = uint64(v286)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v283 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
										return v35
									}
								}
							}
						}
					}
				}
			} else {
				v75 = v65
				v76 = v57
				v77 = v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(36))), 0, 4))) = v75
				v81 = v76 + v77
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = int64(0)
				v84 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 4))) = v84
				v86, v86__h = 0x0, 0x0
				v88, v88__h = base.Simd_p_i32x4_replace_lane(v86, v86__h, v84, v56)
				base.Simd_p_v128_store(m, v81, int32(40), v88, v88__h)
				base.Simd_p_v128_store(m, v81, int32(60), v86, v86__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4))) = int32(0)
				v96 = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v96
				base.Simd_p_v128_store(m, v81, int32(4), v86, v86__h)
				base.Simd_p_v128_store(m, v81, int32(20), v86, v86__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4))) = v96
				v106 = int32(0)
				v109 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v106, int32(128), v106)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4)))
					if v115 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 4))) = v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4)))
						if v115 == int32(0) {
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v121 == int32(0) {
							} else {
								v125 = F_malloc_usable_size(m, v115)
								mBase = m.M
								v128 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v125))
							}
						}
						F_dlfree(m, v115)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v111)
						m.ExcVals[0] = uint64(v112)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					if v109 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 8))) = int64(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v109
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4))) = v109
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v35
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739700, 0, 4)))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(24))), 0, 4)))
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(36))), 0, 4)))
					v152 = v150 + int32(136)
					if base.Ui32(v147) < base.Ui32(v152) {
						v155 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							return int32(0)
						} else {
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(36))), 0, 4)))
							v162 = v159 + int32(136)
							v163 = v155
							v164 = v159
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
							v168 = v163 + v164
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
							v171 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
							v173, v173__h = 0x0, 0x0
							v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
							base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
							base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
							v183 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
							base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
							base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
							v193 = int32(0)
							v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								v198 = int32(m.ExcTag)
								v199 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
								if v202 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
									if v202 == int32(0) {
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v208 == int32(0) {
										} else {
											v212 = F_malloc_usable_size(m, v202)
											mBase = m.M
											v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
										}
									}
									F_dlfree(m, v202)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v198)
									m.ExcVals[0] = uint64(v199)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v196 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
								v239 = v237 + int32(136)
								if base.Ui32(v234) < base.Ui32(v239) {
									v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
									mBase = m.M
									v243 = m.ExcPending
									if v243 != 0 {
										return int32(0)
									} else {
										v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
										v249 = v246 + int32(136)
										v250 = v242
										v251 = v246
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
										v255 = v250 + v251
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
										v258 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
										v260, v260__h = 0x0, 0x0
										v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
										base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
										base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
										v270 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
										base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
										base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
										v280 = int32(0)
										v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
										mBase = m.M
										v284 = m.ExcPending
										if v284 != 0 {
											v285 = int32(m.ExcTag)
											v286 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
											if v289 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
												v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
												if v289 == int32(0) {
												} else {
													v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v295 == int32(0) {
													} else {
														v299 = F_malloc_usable_size(m, v289)
														mBase = m.M
														v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
													}
												}
												F_dlfree(m, v289)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v285)
												m.ExcVals[0] = uint64(v286)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v283 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
											return v35
										}
									}
								} else {
									v249 = v239
									v250 = v231
									v251 = v237
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
									v255 = v250 + v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
									v258 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
									v260, v260__h = 0x0, 0x0
									v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
									base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
									base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
									v270 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
									base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
									base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
									v280 = int32(0)
									v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										v285 = int32(m.ExcTag)
										v286 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
										if v289 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
											if v289 == int32(0) {
											} else {
												v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v295 == int32(0) {
												} else {
													v299 = F_malloc_usable_size(m, v289)
													mBase = m.M
													v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
												}
											}
											F_dlfree(m, v289)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v285)
											m.ExcVals[0] = uint64(v286)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v283 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
										return v35
									}
								}
							}
						}
					} else {
						v162 = v152
						v163 = v144
						v164 = v150
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(36))), 0, 4))) = v162
						v168 = v163 + v164
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 8))) = int64(0)
						v171 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4))) = v171
						v173, v173__h = 0x0, 0x0
						v175, v175__h = base.Simd_p_i32x4_replace_lane(v173, v173__h, v171, v143)
						base.Simd_p_v128_store(m, v168, int32(40), v175, v175__h)
						base.Simd_p_v128_store(m, v168, int32(60), v173, v173__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 4))) = int32(0)
						v183 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v183
						base.Simd_p_v128_store(m, v168, int32(4), v173, v173__h)
						base.Simd_p_v128_store(m, v168, int32(20), v173, v173__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 36, 4))) = v183
						v193 = int32(0)
						v196 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v193, int32(128), v193)
						mBase = m.M
						v197 = m.ExcPending
						if v197 != 0 {
							v198 = int32(m.ExcTag)
							v199 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
							if v202 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 4))) = v202
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 72, 4)))
								if v202 == int32(0) {
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v208 == int32(0) {
									} else {
										v212 = F_malloc_usable_size(m, v202)
										mBase = m.M
										v215 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v212))
									}
								}
								F_dlfree(m, v202)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v198)
								m.ExcVals[0] = uint64(v199)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							if v196 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 8))) = int64(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v196
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v196
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4))) = v196
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v35
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(24))), 0, 4)))
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(36))), 0, 4)))
							v239 = v237 + int32(136)
							if base.Ui32(v234) < base.Ui32(v239) {
								v242 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(136))
								mBase = m.M
								v243 = m.ExcPending
								if v243 != 0 {
									return int32(0)
								} else {
									v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4)))
									v249 = v246 + int32(136)
									v250 = v242
									v251 = v246
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
									v255 = v250 + v251
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
									v258 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
									v260, v260__h = 0x0, 0x0
									v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
									base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
									base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
									v270 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
									base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
									base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
									v280 = int32(0)
									v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										v285 = int32(m.ExcTag)
										v286 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
										if v289 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
											if v289 == int32(0) {
											} else {
												v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v295 == int32(0) {
												} else {
													v299 = F_malloc_usable_size(m, v289)
													mBase = m.M
													v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
												}
											}
											F_dlfree(m, v289)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v285)
											m.ExcVals[0] = uint64(v286)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v283 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
										return v35
									}
								}
							} else {
								v249 = v239
								v250 = v231
								v251 = v237
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(36))), 0, 4))) = v249
								v255 = v250 + v251
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 8))) = int64(0)
								v258 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v258
								v260, v260__h = 0x0, 0x0
								v262, v262__h = base.Simd_p_i32x4_replace_lane(v260, v260__h, v258, v230)
								base.Simd_p_v128_store(m, v255, int32(40), v262, v262__h)
								base.Simd_p_v128_store(m, v255, int32(60), v260, v260__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = int32(0)
								v270 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v270
								base.Simd_p_v128_store(m, v255, int32(4), v260, v260__h)
								base.Simd_p_v128_store(m, v255, int32(20), v260, v260__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4))) = v270
								v280 = int32(0)
								v283 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v280, int32(128), v280)
								mBase = m.M
								v284 = m.ExcPending
								if v284 != 0 {
									v285 = int32(m.ExcTag)
									v286 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 64, 4)))
									if v289 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4))) = v289
										v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
										if v289 == int32(0) {
										} else {
											v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v295 == int32(0) {
											} else {
												v299 = F_malloc_usable_size(m, v289)
												mBase = m.M
												v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
											}
										}
										F_dlfree(m, v289)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v285)
										m.ExcVals[0] = uint64(v286)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v283 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v283
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v283
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 128, 4))) = v283
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4))) = v255
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v35
									return v35
								}
							}
						}
					}
				}
			}
		}
	}
}
