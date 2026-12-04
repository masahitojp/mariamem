package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v119 int32
	_ = v119
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v429 int32
	_ = v429
	v5 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(608)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 604, 4))) = v5
	v24 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8643422), int32(8701644), int32(1119))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L7
	} else {
		goto L75
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v38 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l2, v20, int32(base.Ui32(v30)>>(uint(int32(20))%32))&int32(1023), int32(-1), v20+int32(604))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v40 = l3
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(28))), 0, 4)))
	v47 = int32(base.Ui32(v43)>>(uint(int32(10))%32)) & int32(1023)
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	return
L8:
	;
	v40 = v38
	goto L6
L9:
	;
	if v47 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v59 = v47
	v63 = int32(0)
	v64 = int32(16)
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v69 = v68 + v64
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v63)), 0, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v77 = v73 | v74&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v77
	v80 = v69 - int32(4)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v81
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 5, 2))))
	v88 = v77&int32(-16776961) | v85<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v88
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v95 = v88&int32(-117440513) | v92&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v95
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v95&int32(-939524097) | v99&int32(939524096)
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 25, 1))))
	if v104&int32(16) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v119 = v59 - int32(1)
	if v119 != 0 {
		v59 = v119
		v63 = v63 + int32(12)
		v64 = v64 + int32(20)
		goto L13
	} else {
		goto L18
	}
L16:
	;
	if v73 != int32(14) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v81 | int32(2048)
	goto L15
L18:
	;
	goto L14
L19:
	;
	v144 = v5
	v146 = int32(8)
	v147 = int32(16)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 604, 4)))
	if v379 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L22:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	v161 = v158 + v144*int32(12)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 4)))
	v166 = v164 & int32(1023)
	if v144 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	goto L21
L24:
	;
	switch v276 + int32(1) {
	case 0:
		goto L58
	case 1:
		v295 = v276
		goto L56
	default:
		goto L57
	}
L25:
	;
	goto L24
L26:
	;
	v276 = int32(-1)
	goto L25
L27:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v216&int32(16) != 0 {
		goto L42
	} else {
		goto L43
	}
L28:
	;
	if v166 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if v166 == int32(0) {
		goto L26
	} else {
		goto L41
	}
L31:
	;
	v172 = v161 + int32(8)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	if v174&int32(4096) == int32(0) {
		v214 = v172
		v215 = v173
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v181 = int32(0)
	v183 = v173
	goto L33
L33:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v179 == v187 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L26
L35:
	;
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+int32(8))), 0, 2))))
	v193 = v191 & int32(4095)
	if v193 == int32(0) {
		v276 = v181
		goto L25
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v206 = v181 + int32(1)
	if v166 != v206 {
		v181 = v206
		v183 = v183 + int32(12)
		goto L33
	} else {
		goto L40
	}
L38:
	;
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))))
	if base.Ui32(v196&int32(4095)-int32(1)) < base.Ui32(v193) {
		v276 = v181
		goto L25
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	goto L34
L41:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v214 = v161 + int32(8)
	v215 = v212
	goto L27
L42:
	;
	if v166 == int32(1) {
		goto L26
	} else {
		goto L47
	}
L43:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v219 != v220 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v222 = int32(0)
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 2))))
	v225 = v223 & int32(4095)
	if v225 == v222 {
		v276 = v222
		goto L25
	} else {
		goto L45
	}
L45:
	;
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	if base.Ui32(v228&int32(4095)-int32(1)) < base.Ui32(v225) {
		v276 = v222
		goto L25
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v242 = int32(1)
	v244 = v215 + int32(20)
	goto L48
L48:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244-int32(8))), 0, 4)))
	if v240 == v250 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L26
L50:
	;
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 2))))
	v254 = v252 & int32(4095)
	if v254 == int32(0) {
		v276 = v242
		goto L25
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v267 = v242 + int32(1)
	if v166 != v267 {
		v242 = v267
		v244 = v244 + int32(12)
		goto L48
	} else {
		goto L55
	}
L53:
	;
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	if base.Ui32(v257&int32(4095)-int32(1)) < base.Ui32(v254) {
		v276 = v242
		goto L25
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	goto L49
L56:
	;
	v296 = v154 + v147
	v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(6)+v276<<(uint(int32(1))%32))), 0, 2))))
	v305 = v303 & int32(49152)
	if v305 == int32(32768) {
		v314 = int32(-1)
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4)+v276<<(uint(int32(1))%32))), 0, 2))))
	v295 = v292 & int32(16383)
	goto L56
L58:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792926), int32(8701644), int32(1145))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v315 = l1 + v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296-int32(16))), 0, 4))) = v315
	v318 = v296 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = v314
	v321 = v296 - int32(12)
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	v324 = v322 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v324)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v146)), 0, 2))))
	v330 = v328 & int32(4095)
	if v330 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	if v305 == int32(49152) {
		v314 = int32(-2)
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v314 = v303&int32(16383) - v295
	goto L60
L63:
	;
	v360 = v144 + int32(1)
	if v47 != v360 {
		v144 = v360
		v146 = v146 + int32(12)
		v147 = v147 + int32(20)
		goto L22
	} else {
		goto L67
	}
L64:
	;
	if v314 == int32(-1) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296-int32(4))), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v341 = int32(7)
	v347 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v337, int32(base.Ui32(v338)>>(uint(int32(24))%32))&v341, int32(base.Ui32(v338)>>(uint(int32(27))%32))&v341, v330, v314, v315)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L7
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = v347
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	v352 = v350 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v352)
	goto L63
L67:
	;
	goto L23
L68:
	;
	m.G0 = v20 + int32(608)
	return
L69:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 8, 4)))
	if v382 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v389 = v382
	goto L71
L71:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v379, v389)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L7
	} else {
		goto L73
	}
L72:
	;
	goto L68
L73:
	;
	if v402 != 0 {
		v389 = v402
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26row_fts_psort_info_destroyP11fts_psort_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int64
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int64
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int64
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int64
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int64
	_ = v301
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v388 int64
	_ = v388
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int64
	_ = v401
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int64
	_ = v413
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int64
	_ = v431
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4)))
	if v8 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if l1 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L4:
	;
	v11 = l0
	v14 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v326 = v324 + int32(20)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	if v329 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L7:
	;
	v16 = v11 + int32(28)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(52))), 0, 4)))
	if v22 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v35 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	F_dlfree(m, v22)
	mBase = m.M
	goto L14
L16:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v26 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v30 = F_malloc_usable_size(m, v22)
	mBase = m.M
	v33 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v30))
	goto L15
L18:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(76))), 0, 4)))
	if v50 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	F_dlfree(m, v35)
	mBase = m.M
	goto L18
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v39 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v43 = F_malloc_usable_size(m, v35)
	mBase = m.M
	v46 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v43))
	goto L19
L22:
	;
	v64 = v11 + int32(32)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v65 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	F_dlfree(m, v50)
	mBase = m.M
	goto L22
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v54 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v58 = F_malloc_usable_size(m, v50)
	mBase = m.M
	v61 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v58))
	goto L23
L26:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L12
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(56))), 0, 4)))
	if v70 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L28
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v83 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	F_dlfree(m, v70)
	mBase = m.M
	goto L30
L32:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v74 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v78 = F_malloc_usable_size(m, v70)
	mBase = m.M
	v81 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v78))
	goto L31
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(80))), 0, 4)))
	if v98 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	F_dlfree(m, v83)
	mBase = m.M
	goto L34
L36:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v87 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v91 = F_malloc_usable_size(m, v83)
	mBase = m.M
	v94 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v91))
	goto L35
L38:
	;
	v112 = v11 + int32(36)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	if v113 != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	F_dlfree(m, v98)
	mBase = m.M
	goto L38
L40:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v102 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v106 = F_malloc_usable_size(m, v98)
	mBase = m.M
	v109 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v106))
	goto L39
L42:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v113)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L12
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(60))), 0, 4)))
	if v118 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L44
L46:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	if v131 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	F_dlfree(m, v118)
	mBase = m.M
	goto L46
L48:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v122 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v126 = F_malloc_usable_size(m, v118)
	mBase = m.M
	v129 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v126))
	goto L47
L50:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(84))), 0, 4)))
	if v146 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	F_dlfree(m, v131)
	mBase = m.M
	goto L50
L52:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v135 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v139 = F_malloc_usable_size(m, v131)
	mBase = m.M
	v142 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v139))
	goto L51
L54:
	;
	v160 = v11 + int32(40)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v161 != 0 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	F_dlfree(m, v146)
	mBase = m.M
	goto L54
L56:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v150 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v154 = F_malloc_usable_size(m, v146)
	mBase = m.M
	v157 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v154))
	goto L55
L58:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L12
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(-64))), 0, 4)))
	if v166 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L60
L62:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v179 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	F_dlfree(m, v166)
	mBase = m.M
	goto L62
L64:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v170 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v174 = F_malloc_usable_size(m, v166)
	mBase = m.M
	v177 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v174))
	goto L63
L66:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(88))), 0, 4)))
	if v194 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	F_dlfree(m, v179)
	mBase = m.M
	goto L66
L68:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v183 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v187 = F_malloc_usable_size(m, v179)
	mBase = m.M
	v190 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v187))
	goto L67
L70:
	;
	v208 = v11 + int32(44)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	if v209 != 0 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	F_dlfree(m, v194)
	mBase = m.M
	goto L70
L72:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v198 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v202 = F_malloc_usable_size(m, v194)
	mBase = m.M
	v205 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v202))
	goto L71
L74:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v209)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L12
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(68))), 0, 4)))
	if v214 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L76
L78:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	if v227 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	F_dlfree(m, v214)
	mBase = m.M
	goto L78
L80:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v218 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v222 = F_malloc_usable_size(m, v214)
	mBase = m.M
	v225 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v222))
	goto L79
L82:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(92))), 0, 4)))
	if v242 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	F_dlfree(m, v227)
	mBase = m.M
	goto L82
L84:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v231 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v235 = F_malloc_usable_size(m, v227)
	mBase = m.M
	v238 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v235))
	goto L83
L86:
	;
	v256 = v11 + int32(48)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v257 != 0 {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	F_dlfree(m, v242)
	mBase = m.M
	goto L86
L88:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v246 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v250 = F_malloc_usable_size(m, v242)
	mBase = m.M
	v253 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v250))
	goto L87
L90:
	;
	F__Z22row_merge_file_destroyP12merge_file_t(m, v257)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L12
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(72))), 0, 4)))
	if v262 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L92
L94:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v275 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	F_dlfree(m, v262)
	mBase = m.M
	goto L94
L96:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v266 == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v270 = F_malloc_usable_size(m, v262)
	mBase = m.M
	v273 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v270))
	goto L95
L98:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(96))), 0, 4)))
	if v290 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L99:
	;
	F_dlfree(m, v275)
	mBase = m.M
	goto L98
L100:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v279 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v283 = F_malloc_usable_size(m, v275)
	mBase = m.M
	v286 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v283))
	goto L99
L102:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(140))), 0, 4)))
	goto L107
L103:
	;
	F_dlfree(m, v290)
	mBase = m.M
	goto L102
L104:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v294 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v298 = F_malloc_usable_size(m, v290)
	mBase = m.M
	v301 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v298))
	goto L103
L106:
	;
	v314 = v14 + int32(1)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4)))
	if base.Ui32(v314) < base.Ui32(v316) {
		v11 = v11 + int32(168)
		v14 = v314
		goto L7
	} else {
		goto L110
	}
L107:
	;
	goto L109
L109:
	;
	goto L106
L110:
	;
	goto L8
L111:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v377 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L112:
	;
	goto L111
L113:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 12, 4)))
	if v332 == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v336 = v324 + int32(32)
	goto L115
L115:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v344 = base.AtomicRmwCmpxchg32(m, v336, int32(0), v340, v340|int32(-2147483648))
	if v340 != v344 {
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v347 = v324 + int32(28)
	goto L118
L117:
	;
	goto L116
L118:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v355 = base.AtomicRmwCmpxchg32(m, v347, int32(0), v351, v351+int32(1))
	if v351 != v355 {
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v357 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v347, v357)
	mBase = m.M
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	if v359&v357 == int32(0) {
		goto L112
	} else {
		goto L121
	}
L120:
	;
	goto L119
L121:
	;
	v365 = v359
	goto L122
L122:
	;
	F___wait(m, v336, int32(0), v365)
	mBase = m.M
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	if v369&int32(2147483647) != 0 {
		v365 = v369
		goto L122
	} else {
		goto L124
	}
L123:
	;
	goto L112
L124:
	;
	goto L123
L125:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	if v390 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	F_dlfree(m, v377)
	mBase = m.M
	goto L125
L127:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v381 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v385 = F_malloc_usable_size(m, v377)
	mBase = m.M
	v388 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v385))
	goto L126
L129:
	;
	if l0 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L130:
	;
	F_dlfree(m, v390)
	mBase = m.M
	goto L129
L131:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v394 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v398 = F_malloc_usable_size(m, v390)
	mBase = m.M
	v401 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v398))
	goto L130
L133:
	;
	goto L3
L134:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L133
L135:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v406 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v410 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v413 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v410))
	goto L134
L137:
	;
	return
L138:
	;
	F_dlfree(m, l1)
	mBase = m.M
	goto L137
L139:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v424 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v428 = F_malloc_usable_size(m, l1)
	mBase = m.M
	v431 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v428))
	goto L138
}
