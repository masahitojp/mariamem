package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26create_json_schema_keywordP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(32))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(0)
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16747584)
		} else {
		}
		return v6
	}
}
func F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	v8 = m.G0
	v10 = v8 - int32(368)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(368)
	return
L2:
	;
	if l3 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477618), int32(8702712), int32(4468))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L19
	} else {
		goto L32
	}
L5:
	;
	v56 = int32(0)
	v58 = v15
	goto L24
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 360, 4))) = l1
	if l2 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	if l2 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v18 = l2
	goto L12
L11:
	;
	v18 = l0
	goto L12
L12:
	;
	goto L5
L13:
	;
	v21 = l2
	goto L15
L14:
	;
	v21 = l0
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 356, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(12406)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(12407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v29
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 8))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(356)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v36 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v39 = m.T0[v36].(func(*base.Module, int32) int32)(m, v10+int32(16))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v10+int32(16))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L19
	} else {
		goto L21
	}
L19:
	;
	return
L20:
	;
	goto L18
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v46 == int32(0) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v51 = m.T0[v46].(func(*base.Module, int32) int32)(m, v10+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	goto L1
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 356, 4))) = v10 + int32(16)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v69 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v64, v60+v56, v60+v58, v10+int32(356))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L27
	}
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824650), int32(8702712), int32(4482))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L19
	} else {
		goto L31
	}
L26:
	;
	goto L25
L27:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 356, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v71
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v73
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 360, 4)))
	F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m, v18, v10, v69+(l1+v56)-v77)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	if v69 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v83 = v69 + v56
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v83) < base.Ui32(v84) {
		v56 = v83
		v58 = v84
		goto L24
	} else {
		goto L30
	}
L30:
	;
	goto L1
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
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
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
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
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v333 int32
	_ = v333
	var v334 int64
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	v5 = int32(0)
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(1264)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 716, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v15, int32(720), v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1096, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1168, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1088, 4))) = int32(18586424)
	base.Simd_p_v128_store(m, v15, int32(1176), v12, v12__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1092, 4))) = v15 + int32(1088)
	goto L2
L1:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 1))))
	if v366 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L2:
	;
	v36 = int32(0)
	v37 = int32(1)
	v43 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, l1, int32(16786528), v36, v37, v36, v15+int32(552), v37, v36)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v359 = v311
	goto L1
L4:
	;
	v333 = int32(m.ExcTag)
	v334 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 1))))
	if v337 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	if v43 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v359 = int32(1)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v48 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(552))), 0, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8))) = v50
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 8))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 668, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 312, 4))) = v62
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 292, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8))) = v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 176, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 752, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 169, 1))) = uint8(base.B2i32(v76 != v48))
	goto L9
L9:
	;
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4))) = v80
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v80)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 360, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v86 != int32(2) {
		v194 = v84
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v201 = F__ZN5TABLE25check_sequence_privilegesEP3THD(m, v15+int32(552), l0)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L4
	} else {
		goto L36
	}
L11:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 8)))
	if v90&int64(67108864) != int64(0) {
		v194 = v84
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 364, 4)))
	v101 = v5
	goto L13
L13:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406012, 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v101<<(uint(int32(2))%32))), 0, 4)))
	v118 = v84
	v119 = v113
	goto L17
L14:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547124, 0, 4)))
	if base.Ui32(v95) < base.Ui32(v144) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	if v135 != 0 {
		v194 = v84
		goto L10
	} else {
		goto L21
	}
L16:
	;
	goto L15
L17:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v123 == int32(0) {
		v135 = int32(1)
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v135 = int32(0)
	goto L16
L19:
	;
	v126 = int32(1)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v123 == v128 {
		v118 = v118 + v126
		v119 = v119 + v126
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v138 = v101 + int32(1)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406020, 0, 4)))
	if base.Ui32(v138) <= base.Ui32(v140) {
		v101 = v138
		goto L13
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	v146 = v95
	goto L25
L24:
	;
	v146 = v144
	goto L25
L25:
	;
	if base.Ui32(int32(512)) <= base.Ui32(v146) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v149 = int32(512)
	goto L28
L27:
	;
	v149 = v146
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4))) = v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	if v149 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v15+int32(32), v84, v149)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4)))
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+(v15+int32(32)))), 0, 1))) = uint8(v160)
	v163 = v95 - v144
	if base.Ui32(v163) <= base.Ui32(v95) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v166 = v163
	goto L34
L33:
	;
	v166 = v160
	goto L34
L34:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 104, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 36, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v152, v146+v84, v166, v167+(v15+int32(32)), int32(512)-v167)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4)))
	v178 = v175 + v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 4))) = v178
	v181 = v15 + int32(32)
	v183 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v178)), 0, 1))) = uint8(v183)
	v194 = v181
	goto L10
L36:
	;
	if v201 != 0 {
		v270 = int32(1)
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v315
	F__Z8closefrmP5TABLE(m, v15+int32(552))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L4
	} else {
		goto L71
	}
L38:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 556, 4)))
	if v272 == int32(5) {
		goto L63
	} else {
		goto L64
	}
L39:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4)))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 369, 1))))
	if v205 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v208 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 369, 1))) = uint8(v208)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
	if v213 != 0 {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	goto L42
L42:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 1))))
	if v245&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L43:
	;
	goto L42
L44:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 112, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v222 = v217 + v219<<(uint(int32(5))%32)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 7560, 4)))
	if v223 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 32, 4)))
	if v214 != 0 {
		v217 = v214
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v216 = F__current_thd(m)
	mBase = m.M
	v217 = v216
	goto L44
L48:
	;
	goto L47
L49:
	;
	goto L43
L50:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v226 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 10, 1))))
	if v234&int32(1) == int32(0) {
		goto L49
	} else {
		goto L56
	}
L52:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 552, 4)))
	if v227 != 0 {
		v233 = v218
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 7564, 1))))
	v230 = v228 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 7564, 1))) = uint8(v230)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 112, 4)))
	v233 = v232
	goto L51
L55:
	;
	goto L54
L56:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 7564, 1))))
	v241 = v239 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 7564, 1))) = uint8(v241)
	goto L49
L57:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 116, 4))) = v261
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 784, 4)))
	v267 = m.T0[v266].(func(*base.Module, int32, int32, int32, int32) int32)(m, v204, v194, v15+int32(552), l2)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L4
	} else {
		goto L61
	}
L58:
	;
	v250 = m.G1
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(372))), 0, 4)))
	goto L59
L59:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 10446, 1))))
	if v254 != int32(1) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4))) = v257 | int32(128)
	goto L57
L61:
	;
	if v267 != 0 {
		v270 = v267
		goto L38
	} else {
		goto L62
	}
L62:
	;
	v311 = int32(0)
	goto L37
L63:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 40, 4)))
	m.T0[v307].(func(*base.Module, int32, int32, int32))(m, v304, v270, int32(2048))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L4
	} else {
		goto L70
	}
L64:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 1))))
	if v275&int32(8) != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 12, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 1024, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v281
	F_my_printf_error(m, int32(1005), v280, int32(0), v15+int32(16))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v292
	F_my_error(m, int32(1005), int32(0), v15)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L4
	} else {
		goto L69
	}
L68:
	;
	goto L63
L69:
	;
	goto L63
L70:
	;
	v311 = v270
	goto L37
L71:
	;
	goto L3
L72:
	;
	v340 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 1))) = uint8(v340)
	goto L75
L73:
	;
	goto L74
L74:
	;
	{
		m.ExcTag = uint32(v333)
		m.ExcVals[0] = uint64(v334)
		m.ExcPending = 1
	}
	goto L79
L75:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 720, 4)))
	F_my_free(m, v342)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	return int32(0)
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 736, 1))) = uint8(v369)
	goto L84
L82:
	;
	goto L83
L83:
	;
	m.G0 = v15 + int32(1264)
	return v359
L84:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 720, 4)))
	F_my_free(m, v371)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L83
L86:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L79
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL26lock_prdt_update_split_lowP11buf_block_tP9lock_prdtS2_9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 float64
	_ = v66
	var v67 int32
	_ = v67
	var v68 float64
	_ = v68
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v78 int32
	_ = v78
	var v79 float64
	_ = v79
	var v80 float64
	_ = v80
	var v82 float64
	_ = v82
	var v83 float64
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	if l3&int32(8192) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v13 = int32(176)
	goto L4
L3:
	;
	v13 = int32(184)
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(27587520))), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27587520, 4)))
	v25 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v24)
	v26 = int32(2)
	v30 = base.I32_div_u_s(v25, int32(15))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v25<<(uint(v26)%32)+v30<<(uint(v26)%32)+int32(4))), 0, 4)))
	if v36 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v42 = v36
	goto L6
L6:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 8)))
	if l2 == v47 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L1
L8:
	;
	v52 = v42
	goto L11
L9:
	;
	goto L10
L10:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if v112 != 0 {
		v42 = v112
		goto L6
	} else {
		goto L29
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
	if v58&int32(16384) != 0 {
		v89 = int32(0)
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 8)))
	v102 = v52
	goto L25
L14:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m, v58, l0, v90, v91, v89, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	if v58&int32(7) == int32(3) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 68, 4)))
	v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 8)))
	if base.F64_le(v66, v68) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 8)))
	v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	if base.F64_ge(v72, v73) == int32(0) {
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v78 = v52 + int32(68)
	v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8)))
	v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 8)))
	if base.F64_le(v79, v80) != 0 {
		v89 = v78
		goto L14
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 8)))
	v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8)))
	if base.F64_ge(v82, v83) == int32(0) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v89 = v78
	goto L14
L23:
	;
	return
L24:
	;
	goto L13
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	if v107 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v52 = v107
	goto L11
L27:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 40, 8)))
	if v98 != v110 {
		v102 = v107
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L7
}
func F__ZL26old_password_make_scramblePKcmPcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	if l1 == int32(0) {
		v7 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v7
		return v7
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(16)
		F_my_make_scrambled_password_1(m, l2, l0, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
