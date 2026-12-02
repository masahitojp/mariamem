package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z14fts_cache_initP11fts_cache_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v5 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = int32(0)
	v11 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v8, int32(1024), v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759920), int32(8702557), int32(567))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L17
	}
L4:
	;
	return
L5:
	;
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11
	goto L8
L7:
	;
	goto L8
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 8))) = int64(0)
	v26 = l0 + int32(56)
	v27 = F___pthread_mutex_lock(m, v26)
	mBase = m.M
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v31 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v28, int32(8), int32(4))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v31
	v34 = F___pthread_mutex_unlock(m, v26)
	mBase = m.M
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(8))), 0, 4)))
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v40 = v35
	v41 = v2
	goto L13
L11:
	;
	goto L12
L12:
	;
	return
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	F__ZL20fts_index_cache_initP10ib_alloc_tP17fts_index_cache_t(m, v42, v43+v44*v41)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v50 = v41 + int32(1)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 4)))
	if base.Ui32(v50) < base.Ui32(v54) {
		v40 = v51
		v41 = v50
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v402 int32
	_ = v402
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v419 = F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t(m, l2, l1)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L12
	} else {
		goto L83
	}
L2:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 4)))
	if v328 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
	switch v21 {
	case 0:
		goto L9
	case 1:
		goto L8
	default:
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8482802), int32(8702557), int32(825))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L12
	} else {
		goto L72
	}
L6:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v59 = v57 + int32(28)
	v60 = F___pthread_mutex_lock(m, v59)
	mBase = m.M
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 116, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(8))), 0, 4)))
	if v64 == int32(0) {
		goto L2
	} else {
		goto L16
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v31 & int32(-65537)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 160, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 144, 8)))
	F__Z15fts_cache_clearP11fts_cache_t(m, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if l1 != v24 {
		goto L6
	} else {
		goto L10
	}
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v31 = v22
	goto L7
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v26&int32(32768) == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v31 = v26
	goto L7
L12:
	;
	return int32(0)
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	F__ZL17fts_cache_destroyP11fts_cache_t(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = F__Z16fts_cache_createP12dict_table_t(m, l0)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v46
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 144, 8))) = v37
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 8))) = v36
	goto L1
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v69 = v64
	v74 = v68
	goto L17
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if l1 != v85 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	if v92 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v89 = v69 - int32(1)
	if v89 != 0 {
		v69 = v89
		v74 = v67 + v74
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	goto L2
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v99 = int32(0)
	v100 = v97
	goto L27
L24:
	;
	v242 = v64
	v247 = v61
	v248 = l1
	goto L25
L25:
	;
	if v242 == int32(0) {
		goto L2
	} else {
		goto L56
	}
L26:
	;
	if v99 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v103 != v96 {
		v99 = v103
		v100 = v103
		goto L27
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	goto L28
L30:
	;
	v109 = v99
	goto L33
L31:
	;
	goto L32
L32:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v229, v230)
	mBase = m.M
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	F___wrap_free(m, v232)
	mBase = m.M
	F___wrap_free(m, v228)
	mBase = m.M
	goto L55
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(8))), 0, 4)))
	if v124 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v126 = v121
	v129 = int32(0)
	goto L38
L36:
	;
	goto L37
L37:
	;
	v184 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v92, v109)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L12
	} else {
		goto L45
	}
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	v145 = v142 + v143*v129
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	if v146 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L37
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4))) = int32(0)
	v162 = v129 + int32(1)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(8))), 0, 4)))
	if base.Ui32(v162) < base.Ui32(v166) {
		v126 = v163
		v129 = v162
		goto L38
	} else {
		goto L44
	}
L41:
	;
	F_dlfree(m, v146)
	mBase = m.M
	goto L40
L42:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v150 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v154 = F_malloc_usable_size(m, v146)
	mBase = m.M
	v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
	goto L41
L44:
	;
	goto L39
L45:
	;
	if v184 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v204 = int32(0)
	v205 = v202
	goto L51
L47:
	;
	F_dlfree(m, v184)
	mBase = m.M
	goto L46
L48:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v189 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v193 = F_malloc_usable_size(m, v184)
	mBase = m.M
	v196 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v193))
	goto L47
L50:
	;
	if v204 != 0 {
		v109 = v204
		goto L33
	} else {
		goto L54
	}
L51:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	if v208 != v201 {
		v204 = v208
		v205 = v208
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	goto L52
L54:
	;
	goto L34
L55:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 116, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4)))
	v242 = v237
	v247 = v236
	v248 = v235
	goto L25
L56:
	;
	v257 = v242 - int32(1)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4)))
	v260 = int32(0)
	v262 = v260
	v265 = v260
	goto L57
L57:
	;
	v278 = v262 + v259
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	if v248 == v279 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L2
L59:
	;
	if v265 != v242-int32(1) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	goto L61
L61:
	;
	v305 = v265 + int32(1)
	if v242 != v305 {
		v262 = v262 + v258
		v265 = v305
		goto L57
	} else {
		goto L71
	}
L62:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L12
	} else {
		goto L70
	}
L63:
	;
	if base.Ui32(v242) <= base.Ui32(v265+int32(1)) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	v296 = v257
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 4))) = v296
	goto L2
L66:
	;
	v288 = v258*v257 - v262
	if v288 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	base.MemoryCopy(m, v278, v259+v258+v262, v288)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 4)))
	v296 = v292 - int32(1)
	goto L65
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	goto L58
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v402 = F___pthread_mutex_unlock(m, v59)
	mBase = m.M
	goto L1
L74:
	;
	v331 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4))) = v331
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 116, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+int32(8))), 0, 4)))
	if v336 == v331 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v340 = v333
	v344 = int32(0)
	goto L76
L76:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4)))
	if base.Ui32(v362) <= base.Ui32(v361) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L73
L78:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v360)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L12
	} else {
		goto L81
	}
L79:
	;
	v367 = v361
	goto L80
L80:
	;
	v368 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4))) = v367 + v368
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 4, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 16, 4)))
	v374 = v371 + v372*v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v356 + v357*v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4))) = int32(0)
	v380 = v344 + v368
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 116, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(8))), 0, 4)))
	if base.Ui32(v380) < base.Ui32(v384) {
		v340 = v381
		v344 = v380
		goto L76
	} else {
		goto L82
	}
L81:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4)))
	v367 = v366
	goto L80
L82:
	;
	goto L77
L83:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
	if v423 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	return v419
L85:
	;
	v427 = v423 - int32(1)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v430 = int32(0)
	v432 = v430
	v435 = v430
	goto L86
L86:
	;
	v448 = v432 + v429
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if l1 == v449 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L84
L88:
	;
	if v435 != v423-int32(1) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	goto L90
L90:
	;
	v479 = v435 + int32(1)
	if v423 != v479 {
		v432 = v432 + v428
		v435 = v479
		goto L86
	} else {
		goto L100
	}
L91:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L12
	} else {
		goto L99
	}
L92:
	;
	if base.Ui32(v423) <= base.Ui32(v435+int32(1)) {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	v470 = v427
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4))) = v470
	goto L84
L95:
	;
	v460 = v427*v428 - v432
	if v460 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	base.MemoryCopy(m, v448, v428+v429+v432, v460)
	goto L98
L97:
	;
	goto L98
L98:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
	v470 = v466 - int32(1)
	goto L94
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	goto L87
}
func F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
	if v16 == int32(0) {
		v19 = F__Z14fts_trx_createP5trx_t(m, l0)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v147 = m.ExcPending
			if v147 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4))) = v19
			v22 = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = l1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v29 = F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m, v24, v14, v14+int32(12), int32(12403), int32(0))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v147 = m.ExcPending
				if v147 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				if v31 == int32(0) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v35
					v116 = v35
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if v121 != v122 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
						if base.Ui32(v130) < base.Ui32(v131) {
							v149 = v130
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
							v156 = v153 + v154*v149
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
							v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
							m.G0 = v14 + int32(16)
							return
						} else {
							F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
								v149 = v148
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
								v156 = v153 + v154*v149
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
								v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
								m.G0 = v14 + int32(16)
								return
							}
						}
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
					v41 = int32(24)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v41)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(36))), 0, 4)))
					v48 = v46 + v41
					if base.Ui32(v43) < base.Ui32(v48) {
						v51 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v39, int32(24))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(36))), 0, 4)))
							v58 = v51
							v59 = v55 + int32(24)
							v60 = v55
							v61 = int32(36)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v61)), 0, 4))) = v59
							v64 = v58 + v60
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v37
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61)), 0, 4)))
							v76 = v74 + int32(16)
							if base.Ui32(v71) < base.Ui32(v76) {
								v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v67, int32(16))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
									v86 = v79
									v87 = v83
									v88 = v83 + int32(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
									v92 = v86 + v87
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
									v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
										v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
											v116 = v114
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
											if v121 != v122 {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
												if base.Ui32(v130) < base.Ui32(v131) {
													v149 = v130
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
													v156 = v153 + v154*v149
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
													v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
													m.G0 = v14 + int32(16)
													return
												} else {
													F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
													mBase = m.M
													v134 = m.ExcPending
													if v134 != 0 {
														m.ExcPending = 0
														m.G0 = v14
														F__ZSt9terminatev(m)
														mBase = m.M
														v147 = m.ExcPending
														if v147 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
														v149 = v148
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
														v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
														v156 = v153 + v154*v149
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
														v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
														m.G0 = v14 + int32(16)
														return
													}
												}
											}
										}
									}
								}
							} else {
								v86 = v68
								v87 = v74
								v88 = v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
								v92 = v86 + v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
								v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
									v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
										v116 = v114
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
										if v121 != v122 {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
											if base.Ui32(v130) < base.Ui32(v131) {
												v149 = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
												return
											} else {
												F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
												mBase = m.M
												v134 = m.ExcPending
												if v134 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
													v149 = v148
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
													v156 = v153 + v154*v149
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
													v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
													m.G0 = v14 + int32(16)
													return
												}
											}
										}
									}
								}
							}
						}
					} else {
						v58 = v40
						v59 = v48
						v60 = v46
						v61 = int32(36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v61)), 0, 4))) = v59
						v64 = v58 + v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v37
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61)), 0, 4)))
						v76 = v74 + int32(16)
						if base.Ui32(v71) < base.Ui32(v76) {
							v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v67, int32(16))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
								v86 = v79
								v87 = v83
								v88 = v83 + int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
								v92 = v86 + v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
								v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
									v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
										v116 = v114
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
										if v121 != v122 {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
											if base.Ui32(v130) < base.Ui32(v131) {
												v149 = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
												return
											} else {
												F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
												mBase = m.M
												v134 = m.ExcPending
												if v134 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
													v149 = v148
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
													v156 = v153 + v154*v149
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
													v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
													m.G0 = v14 + int32(16)
													return
												}
											}
										}
									}
								}
							}
						} else {
							v86 = v68
							v87 = v74
							v88 = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
							v92 = v86 + v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
							v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
								v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v116 = v114
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v121 != v122 {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
										if base.Ui32(v130) < base.Ui32(v131) {
											v149 = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
											v156 = v153 + v154*v149
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
											v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
											m.G0 = v14 + int32(16)
											return
										} else {
											F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
												v149 = v148
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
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
		v22 = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = l1
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
		v29 = F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m, v24, v14, v14+int32(12), int32(12403), int32(0))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v147 = m.ExcPending
			if v147 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			if v31 == int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v35
				v116 = v35
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				if v121 != v122 {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
					if base.Ui32(v130) < base.Ui32(v131) {
						v149 = v130
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
						v156 = v153 + v154*v149
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
						v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
						m.G0 = v14 + int32(16)
						return
					} else {
						F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
							v149 = v148
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
							v156 = v153 + v154*v149
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
							v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
							m.G0 = v14 + int32(16)
							return
						}
					}
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
				v41 = int32(24)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v41)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(36))), 0, 4)))
				v48 = v46 + v41
				if base.Ui32(v43) < base.Ui32(v48) {
					v51 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v39, int32(24))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(36))), 0, 4)))
						v58 = v51
						v59 = v55 + int32(24)
						v60 = v55
						v61 = int32(36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v61)), 0, 4))) = v59
						v64 = v58 + v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v37
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61)), 0, 4)))
						v76 = v74 + int32(16)
						if base.Ui32(v71) < base.Ui32(v76) {
							v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v67, int32(16))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
								v86 = v79
								v87 = v83
								v88 = v83 + int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
								v92 = v86 + v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
								v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
									v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
										v116 = v114
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
										if v121 != v122 {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
											if base.Ui32(v130) < base.Ui32(v131) {
												v149 = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
												return
											} else {
												F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
												mBase = m.M
												v134 = m.ExcPending
												if v134 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
													v149 = v148
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
													v156 = v153 + v154*v149
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
													v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
													m.G0 = v14 + int32(16)
													return
												}
											}
										}
									}
								}
							}
						} else {
							v86 = v68
							v87 = v74
							v88 = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
							v92 = v86 + v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
							v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
								v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v116 = v114
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v121 != v122 {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
										if base.Ui32(v130) < base.Ui32(v131) {
											v149 = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
											v156 = v153 + v154*v149
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
											v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
											m.G0 = v14 + int32(16)
											return
										} else {
											F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
												v149 = v148
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
												return
											}
										}
									}
								}
							}
						}
					}
				} else {
					v58 = v40
					v59 = v48
					v60 = v46
					v61 = int32(36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v61)), 0, 4))) = v59
					v64 = v58 + v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v37
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(24))), 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61)), 0, 4)))
					v76 = v74 + int32(16)
					if base.Ui32(v71) < base.Ui32(v76) {
						v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v67, int32(16))
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
							v86 = v79
							v87 = v83
							v88 = v83 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
							v92 = v86 + v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
							v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
								v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v116 = v114
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v121 != v122 {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
										if base.Ui32(v130) < base.Ui32(v131) {
											v149 = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
											v156 = v153 + v154*v149
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
											v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
											m.G0 = v14 + int32(16)
											return
										} else {
											F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
												v149 = v148
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
												v156 = v153 + v154*v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
												v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
												m.G0 = v14 + int32(16)
												return
											}
										}
									}
								}
							}
						}
					} else {
						v86 = v68
						v87 = v74
						v88 = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(36))), 0, 4))) = v88
						v92 = v86 + v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(12401)
						v102 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v92, int32(24), int32(16))
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v102
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v64
							v112 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v24, v14, v14+int32(8))
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v116 = v114
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								if v121 != v122 {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8647179), int32(8702557), int32(2203))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
									if base.Ui32(v130) < base.Ui32(v131) {
										v149 = v130
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
										v156 = v153 + v154*v149
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
										v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
										m.G0 = v14 + int32(16)
										return
									} else {
										F__Z16ib_vector_resizeP11ib_vector_t(m, v129)
										mBase = m.M
										v134 = m.ExcPending
										if v134 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
											v149 = v148
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149 + int32(1)
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4)))
											v156 = v153 + v154*v149
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = l3
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = l2
											v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = v159
											m.G0 = v14 + int32(16)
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
}
