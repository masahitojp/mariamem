package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z19binlog_buf_compressPKhPhjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if base.Ui32(int32(16777216)) <= base.Ui32(v3) {
		v16 = int32(base.Ui32(v3) >> (uint(int32(24)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v16)
		v26 = int32(3)
		v27 = int32(2)
		v28 = int32(4)
		v31 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v27)), 0, 1))) = uint8(v31)
		v37 = v26
		v38 = v28
		v42 = int32(base.Ui32(v3) >> (uint(int32(8)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37)), 0, 1))) = uint8(v42)
		v47 = v38
	} else {
		if base.Ui32(v3) <= base.Ui32(int32(65535)) {
			v34 = int32(1)
			if base.Ui32(v3) < base.Ui32(int32(256)) {
				v47 = v34
			} else {
				v37 = v34
				v38 = int32(2)
				v42 = int32(base.Ui32(v3) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37)), 0, 1))) = uint8(v42)
				v47 = v38
			}
		} else {
			v26 = int32(2)
			v27 = int32(1)
			v28 = int32(3)
			v31 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v27)), 0, 1))) = uint8(v31)
			v37 = v26
			v38 = v28
			v42 = int32(base.Ui32(v3) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37)), 0, 1))) = uint8(v42)
			v47 = v38
		}
	}
	v48 = v47 + l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v3)
	v51 = v47 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v51)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v53 - v47 - int32(2)
	v58 = int32(1)
	v64 = F_compress2(m, v48+v58, v11+int32(12), l0, v3, int32(-1))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		return int32(0)
	} else {
		if v64 == int32(0) {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v47 + v70 + int32(1)
			v76 = int32(0)
		} else {
			v76 = v58
		}
		m.G0 = v11 + int32(16)
		return v76
	}
}
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 172, 4)))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m, l0, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v27 = v14 - v26
	v28 = v27 & v13
	v29 = v28 + v26
	v31 = v29 - int32(10)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(38))), 0, 2))))
	v35 = int32(8)
	v44 = v31 - (v34<<(uint(v35)%32)|int32(base.Ui32(v34)>>(uint(v35)%32)))&int32(65535)<<(uint(int32(1))%32)
	v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 42, 1))))
	if v45 < v14 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	return v8
L6:
	;
	if v301 == int32(-1) {
		goto L44
	} else {
		goto L45
	}
L7:
	;
	goto L6
L8:
	;
	v289 = int32(0)
	if v289 < v281 {
		goto L41
	} else {
		goto L42
	}
L9:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13-int32(5))), 0, 1))))
	if v50&int32(15) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13-int32(6))), 0, 1))))
	if v168&int32(15) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L12:
	;
	v55 = int32(-1)
	v60 = v13
	v63 = v14
	goto L15
L13:
	;
	v106 = v13
	v109 = v14
	goto L14
L14:
	;
	v121 = v29 - int32(10)
	v122 = v109
	v124 = v31
	goto L21
L15:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60-int32(2))), 0, 2))))
	if v73 == int32(0) {
		v301 = v55
		goto L7
	} else {
		goto L17
	}
L16:
	;
	v106 = v98
	v109 = v97
	goto L14
L17:
	;
	v76 = int32(8)
	v84 = (v26 - int32(1)) & (v60 + (v73<<(uint(v76)%32)|int32(base.Ui32(v73)>>(uint(v76)%32)))&int32(65535))
	if base.Ui32(v84) < base.Ui32(int32(112)) {
		v301 = v55
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 2))))
	v88 = int32(8)
	if base.Ui32((v87<<(uint(v88)%32)|int32(base.Ui32(v87)>>(uint(v88)%32)))&int32(65535)) < base.Ui32(v84) {
		v301 = v55
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v97 = v63 - int32(1)
	v98 = v84 + v28
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98-int32(5))), 0, 1))))
	if v101&int32(15) == int32(0) {
		v60 = v98
		v63 = v97
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v130 = int32(-1)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 2))))
	v132 = int32(8)
	v138 = (v131<<(uint(v132)%32) | int32(base.Ui32(v131)>>(uint(v132)%32))) & int32(65535)
	if base.Ui32(v138) < base.Ui32(int32(99)) {
		v301 = v130
		goto L7
	} else {
		goto L23
	}
L22:
	;
	v301 = v130
	goto L7
L23:
	;
	v141 = v121 & v27
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
	v145 = int32(8)
	if base.Ui32((v144<<(uint(v145)%32)|int32(base.Ui32(v144)>>(uint(v145)%32)))&int32(65535)) < base.Ui32(v138) {
		v301 = v130
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v153 = v138 + v141
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(5))), 0, 1))))
	v159 = v122 + v156&int32(15)
	if v106 == v153 {
		v281 = v159
		goto L8
	} else {
		goto L25
	}
L25:
	;
	v161 = int32(2)
	v164 = v124 - v161
	if base.Ui32(v44) < base.Ui32(v164) {
		v121 = v121 - v161
		v122 = v159
		v124 = v164
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
L27:
	;
	v175 = int32(-1)
	v176 = v13
	v179 = v14
	goto L30
L28:
	;
	v218 = v13
	v221 = v14
	goto L29
L29:
	;
	v233 = v29 - int32(10)
	v234 = v221
	v236 = v31
	goto L35
L30:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176-int32(2))), 0, 2))))
	v190 = int32(8)
	v196 = (v189<<(uint(v190)%32) | int32(base.Ui32(v189)>>(uint(v190)%32))) & int32(65535)
	if base.Ui32(v196) < base.Ui32(int32(116)) {
		v301 = v175
		goto L7
	} else {
		goto L32
	}
L31:
	;
	v218 = v210
	v221 = v209
	goto L29
L32:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 2))))
	v200 = int32(8)
	if base.Ui32((v199<<(uint(v200)%32)|int32(base.Ui32(v199)>>(uint(v200)%32)))&int32(65535)) < base.Ui32(v196) {
		v301 = v175
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v209 = v179 - int32(1)
	v210 = v196 + v28
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210-int32(6))), 0, 1))))
	if v213&int32(15) == int32(0) {
		v176 = v210
		v179 = v209
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	v242 = int32(-1)
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
	v244 = int32(8)
	v250 = (v243<<(uint(v244)%32) | int32(base.Ui32(v243)>>(uint(v244)%32))) & int32(65535)
	if base.Ui32(v250) < base.Ui32(int32(99)) {
		v301 = v242
		goto L7
	} else {
		goto L37
	}
L36:
	;
	v301 = v242
	goto L7
L37:
	;
	v253 = v233 & v27
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(40))), 0, 2))))
	v257 = int32(8)
	if base.Ui32((v256<<(uint(v257)%32)|int32(base.Ui32(v256)>>(uint(v257)%32)))&int32(65535)) < base.Ui32(v250) {
		v301 = v242
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v265 = v250 + v253
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265-int32(6))), 0, 1))))
	v271 = v234 + v268&int32(15)
	if v218 == v265 {
		v281 = v271
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v273 = int32(2)
	v276 = v236 - v273
	if base.Ui32(v44) < base.Ui32(v276) {
		v233 = v233 - v273
		v234 = v271
		v236 = v276
		goto L35
	} else {
		goto L40
	}
L40:
	;
	goto L36
L41:
	;
	v292 = v281
	goto L43
L42:
	;
	v292 = v289
	goto L43
L43:
	;
	v301 = v292 - int32(1)
	goto L7
L44:
	;
	return int32(37)
L45:
	;
	goto L46
L46:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
	v315 = F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m, v310, v311, v313, l1, int32(1))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	if v301 == int32(0) {
		v555 = v315
		goto L48
	} else {
		goto L49
	}
L48:
	;
	return v555
L49:
	;
	if v315 == int32(1000) {
		v555 = v315
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 168, 4)))
	if v301 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v551
	if v551 != 0 {
		goto L86
	} else {
		goto L87
	}
L52:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v337 = v322 + v334 - int32(10)
	v338 = int32(0)
	v339 = v338 - v334
	v340 = v337 & v339
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 2))))
	v342 = int32(8)
	v352 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 42, 1))))
	if v352 < v338 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	v534 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 42, 1))))
	if int32(0) <= v534 {
		goto L83
	} else {
		goto L84
	}
L55:
	;
	v551 = v523
	goto L51
L56:
	;
	v355 = int32(-5)
	goto L58
L57:
	;
	v355 = int32(-6)
	goto L58
L58:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+(v341<<(uint(v342)%32)|int32(base.Ui32(v341)>>(uint(v342)%32)))&int32(65535)+v355)), 0, 1))))
	v359 = v357 & int32(15)
	if base.Ui32(v301) < base.Ui32(v359) {
		v523 = int32(0)
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v363 = v301
	v364 = v322
	v365 = v322
	v367 = int32(0)
	v368 = v359
	goto L60
L60:
	;
	v376 = int32(2)
	v377 = v365 - v376
	v379 = v364 - v376
	v381 = v367 - int32(1)
	v382 = v363 - v368
	v383 = int32(12)
	v385 = (v365 + v334 - v383) & v339
	v388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v334-v383)), 0, 2))))
	v389 = int32(8)
	v399 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 42, 1))))
	if v399 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v381 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v402 = int32(-5)
	goto L64
L63:
	;
	v402 = int32(-6)
	goto L64
L64:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+(v388<<(uint(v389)%32)|int32(base.Ui32(v388)>>(uint(v389)%32)))&int32(65535)+v402)), 0, 1))))
	v406 = v404 & int32(15)
	if base.Ui32(v406) <= base.Ui32(v382) {
		v363 = v382
		v364 = v379
		v365 = v377
		v367 = v381
		v368 = v406
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v551 = int32(0)
	goto L51
L67:
	;
	goto L68
L68:
	;
	v412 = int32(8)
	v418 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v334-v412)), 0, 2))))
	v426 = (v377+v334-v412)&v339 + (v418<<(uint(v412)%32)|int32(base.Ui32(v418)>>(uint(v412)%32)))&int32(65535)
	v427 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 42, 1))))
	if int32(0) <= v427 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v438 = v426
	v439 = v363 ^ int32(-1) + v368
	goto L72
L70:
	;
	goto L71
L71:
	;
	v480 = v363 ^ int32(-1) + v368
	v481 = v426
	goto L77
L72:
	;
	v449 = int32(0)
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438-int32(2))), 0, 2))))
	v451 = int32(8)
	v457 = (v450<<(uint(v451)%32) | int32(base.Ui32(v450)>>(uint(v451)%32))) & int32(65535)
	if base.Ui32(v457) < base.Ui32(int32(116)) {
		v523 = v449
		goto L55
	} else {
		goto L74
	}
L73:
	;
	v523 = v469
	goto L55
L74:
	;
	v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(40))), 0, 2))))
	v461 = int32(8)
	if base.Ui32((v460<<(uint(v461)%32)|int32(base.Ui32(v460)>>(uint(v461)%32)))&int32(65535)) < base.Ui32(v457) {
		v523 = v449
		goto L55
	} else {
		goto L75
	}
L75:
	;
	v469 = v322 + v457
	v471 = v439 + int32(1)
	if v471 != 0 {
		v438 = v469
		v439 = v471
		goto L72
	} else {
		goto L76
	}
L76:
	;
	goto L73
L77:
	;
	v491 = int32(0)
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481-int32(2))), 0, 2))))
	if v494 == v491 {
		v523 = v491
		goto L55
	} else {
		goto L79
	}
L78:
	;
	v523 = v517
	goto L55
L79:
	;
	v497 = int32(8)
	v505 = (v334 - int32(1)) & (v481 + (v494<<(uint(v497)%32)|int32(base.Ui32(v494)>>(uint(v497)%32)))&int32(65535))
	if base.Ui32(v505) < base.Ui32(int32(112)) {
		v523 = v491
		goto L55
	} else {
		goto L80
	}
L80:
	;
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(40))), 0, 2))))
	v509 = int32(8)
	if base.Ui32((v508<<(uint(v509)%32)|int32(base.Ui32(v508)>>(uint(v509)%32)))&int32(65535)) < base.Ui32(v505) {
		v523 = v491
		goto L55
	} else {
		goto L81
	}
L81:
	;
	v517 = v322 + v505
	v519 = v480 + int32(1)
	if v519 != 0 {
		v480 = v519
		v481 = v517
		goto L77
	} else {
		goto L82
	}
L82:
	;
	goto L78
L83:
	;
	v537 = int32(101)
	goto L85
L84:
	;
	v537 = int32(99)
	goto L85
L85:
	;
	v551 = v322 + v537
	goto L51
L86:
	;
	v554 = v315
	goto L88
L87:
	;
	v554 = int32(37)
	goto L88
L88:
	;
	v555 = v554
	goto L48
}
func F__Z19buf_buddy_alloc_lowmPb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v10 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(l0) < base.Ui32(v12-int32(10)) {
		v16 = F__ZL19buf_buddy_alloc_zipm(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v16 != 0 {
				v115 = v16
				v122 = l0*int32(24) + int32(18742016)
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4))) = v123 + int32(1)
				return v115
			} else {
				v19 = F__ZN10buf_pool_t8allocateEv(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v19 != 0 {
						v38 = v19
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
						if base.Ui32(l0) < base.Ui32(v41-int32(10)) {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							v55 = v41<<(uint(int32(4))%32) + int32(18742016)
							v56 = v41 - int32(11)
							v59 = v52
							for {
								v63 = int32(base.Ui32(v59) >> (uint(int32(1)) % 32))
								v64 = v39 + v63
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v56
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 34, 4))) = int32(-251658241)
								v69 = v55 + int32(712)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v71 = v64 + v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
								v75 = v55 + int32(704)
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v76
								if v76 != 0 {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v78)), 0, 4))) = v64
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v64
								v83 = v55 + int32(708)
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
								if v84 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v64
								} else {
								}
								v89 = v55 + int32(700)
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								v91 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90 + v91
								if base.Ui32(l0) < base.Ui32(v56) {
									v55 = v55 - int32(16)
									v56 = v56 - v91
									v59 = v63
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 34, 4))) = int32(-1)
						v115 = v39
						v122 = l0*int32(24) + int32(18742016)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4))) = v123 + int32(1)
						return v115
					} else {
						v22 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if l1 == int32(0) {
								v38 = v22
							} else {
								v36 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v36)
								v38 = v22
							}
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
							if base.Ui32(l0) < base.Ui32(v41-int32(10)) {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								v55 = v41<<(uint(int32(4))%32) + int32(18742016)
								v56 = v41 - int32(11)
								v59 = v52
								for {
									v63 = int32(base.Ui32(v59) >> (uint(int32(1)) % 32))
									v64 = v39 + v63
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 34, 4))) = int32(-251658241)
									v69 = v55 + int32(712)
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									v71 = v64 + v70
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
									v75 = v55 + int32(704)
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v76
									if v76 != 0 {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v78)), 0, 4))) = v64
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v64
									v83 = v55 + int32(708)
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
									if v84 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v64
									} else {
									}
									v89 = v55 + int32(700)
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									v91 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90 + v91
									if base.Ui32(l0) < base.Ui32(v56) {
										v55 = v55 - int32(16)
										v56 = v56 - v91
										v59 = v63
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 34, 4))) = int32(-1)
							v115 = v39
							v122 = l0*int32(24) + int32(18742016)
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4))) = v123 + int32(1)
							return v115
						}
					}
				}
			}
		}
	} else {
		v19 = F__ZN10buf_pool_t8allocateEv(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v19 != 0 {
				v38 = v19
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
				if base.Ui32(l0) < base.Ui32(v41-int32(10)) {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					v55 = v41<<(uint(int32(4))%32) + int32(18742016)
					v56 = v41 - int32(11)
					v59 = v52
					for {
						v63 = int32(base.Ui32(v59) >> (uint(int32(1)) % 32))
						v64 = v39 + v63
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v56
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 34, 4))) = int32(-251658241)
						v69 = v55 + int32(712)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v71 = v64 + v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
						v75 = v55 + int32(704)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v76
						if v76 != 0 {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v78)), 0, 4))) = v64
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v64
						v83 = v55 + int32(708)
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
						if v84 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v64
						} else {
						}
						v89 = v55 + int32(700)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						v91 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90 + v91
						if base.Ui32(l0) < base.Ui32(v56) {
							v55 = v55 - int32(16)
							v56 = v56 - v91
							v59 = v63
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 34, 4))) = int32(-1)
				v115 = v39
				v122 = l0*int32(24) + int32(18742016)
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4))) = v123 + int32(1)
				return v115
			} else {
				v22 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(1))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l1 == int32(0) {
						v38 = v22
					} else {
						v36 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v36)
						v38 = v22
					}
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
					if base.Ui32(l0) < base.Ui32(v41-int32(10)) {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						v55 = v41<<(uint(int32(4))%32) + int32(18742016)
						v56 = v41 - int32(11)
						v59 = v52
						for {
							v63 = int32(base.Ui32(v59) >> (uint(int32(1)) % 32))
							v64 = v39 + v63
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 34, 4))) = int32(-251658241)
							v69 = v55 + int32(712)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v71 = v64 + v70
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
							v75 = v55 + int32(704)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v76
							if v76 != 0 {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v78)), 0, 4))) = v64
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v64
							v83 = v55 + int32(708)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
							if v84 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v64
							} else {
							}
							v89 = v55 + int32(700)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							v91 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90 + v91
							if base.Ui32(l0) < base.Ui32(v56) {
								v55 = v55 - int32(16)
								v56 = v56 - v91
								v59 = v63
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 34, 4))) = int32(-1)
					v115 = v39
					v122 = l0*int32(24) + int32(18742016)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 312, 4))) = v123 + int32(1)
					return v115
				}
			}
		}
	}
}
func F__Z19bulk_parameters_setP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9968, 4)))
	if v9 == v2 {
		v71 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v71
L2:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 807, 1))))
	if v12 != int32(1) {
		v71 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 804, 1))))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 805, 1))) = uint8(v66)
	v71 = v66
	goto L1
L5:
	;
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 180, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 572, 1))))
	if v20 == v18 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4)))
	if base.Ui32(v60) < base.Ui32(v61) {
		goto L4
	} else {
		goto L20
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 812, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v9, v9+int32(272), v25, int32(0))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8619173)
	F_my_error(m, int32(1210), int32(0), v7)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v28 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 280, 4)))
	if v40 == int32(0) {
		v71 = v18
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4)))
	v47 = v43
	goto L15
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	F__ZN10Item_param5resetEv(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	v71 = v18
	goto L1
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v58 = v47 + int32(4)
	if base.Ui32(v58) < base.Ui32(v43+v40<<(uint(int32(2))%32)) {
		v47 = v58
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 804, 1))) = uint8(v63)
	goto L4
}
func F__Z19create_schema_tableP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int64
	_ = v141
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v169 int32
	_ = v169
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v397 int32
	_ = v397
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v431 int32
	_ = v431
	var v455 int32
	_ = v455
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v512 int64
	_ = v512
	var v519 int32
	_ = v519
	var v533 int32
	_ = v533
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	v3 = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 1))))
	if v29 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v32 = int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	switch v34 - v32 {
	case 0:
		goto L5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42:
		goto L7
	case 11, 12, 23, 33, 43:
		v47 = v32
		goto L6
	default:
		goto L8
	}
L2:
	;
	v59 = v3
	goto L3
L3:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	if v62 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v59 = v56 ^ int32(1)
	goto L3
L5:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3528, 1))))
	v56 = int32(base.Ui32(v49&int32(4)) >> (uint(int32(2)) % 32))
	goto L4
L6:
	;
	v56 = v47
	goto L4
L7:
	;
	v47 = int32(0)
	goto L6
L8:
	;
	v38 = v34 - int32(84)
	if base.Ui32(int32(15)) < base.Ui32(v38) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if int32(1)<<(uint(v38)%32)&int32(32771) != 0 {
		v47 = v32
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v67 = v28 + int32(56)
	v74 = v3
	goto L14
L12:
	;
	v105 = v3
	goto L13
L13:
	;
	v122 = m.G0
	goto L17
L14:
	;
	v92 = v74 + int32(1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v93 != 0 {
		v67 = v67 + int32(40)
		v74 = v92
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v105 = v92
	goto L13
L16:
	;
	goto L15
L17:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v125 = F_alloc_root(m, v123, int32(120))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v125 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v122
	F__ZSt9terminatev(m)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	return int32(0)
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 108, 4))) = v135
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 100, 1))) = uint8(v135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 92, 4))) = v135
	v141 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 84, 8))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 8))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 111, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v125 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v135
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 8))) = v141
	v156, v156__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v125, int32(80), v156, v156__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 104, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 113, 2))) = uint16(v135)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 109, 2))) = uint16(v135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 4))) = int32(8642672)
	goto L26
L24:
	;
	goto L25
L25:
	;
	v169 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 8))) = int64(0)
	v173, v173__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v125, int32(80), v173, v173__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 104, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 113, 2))) = uint16(v169)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 109, 2))) = uint16(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 4))) = int32(8642672)
	goto L27
L26:
	;
	goto L25
L27:
	;
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 108, 1))) = uint8(v186)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 4))) = v105
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 104, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 32, 8)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
	v201 = int32(4)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v201)), 0, 4)))
	v204 = int32(2)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(v204)%32))), 27475920, 4)))
	v211 = int32(0)
	v212 = m.G0
	v214 = v212 - int32(128)
	m.G0 = v214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 20, 8))) = int64(0)
	v218, v218__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v214, v201, v218, v218__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 56, 8))) = int64(4294967295)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 52, 1))) = uint8(v211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 48, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(16832024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 63, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 124, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 88, 4))) = v211
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 80, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 8))) = v193 | v194 | int64(4096)
	base.Simd_p_v128_store(m, v214, int32(92), v218, v218__h)
	base.Simd_p_v128_store(m, v214, int32(108), v218, v218__h)
	v246 = F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string(m, v214, l0, v125, l1+int32(44))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	m.G0 = v214 + int32(128)
	if v533 != 0 {
		goto L64
	} else {
		goto L65
	}
L29:
	;
	if v246 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v248 = m.G0
	v250 = v248 - int32(16)
	m.G0 = v250
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v256 = v246 + int32(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 16, 4)))
	if v258 != 0 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 56, 4)))
	if v499 == int32(-1) {
		v533 = v211
		goto L28
	} else {
		goto L62
	}
L33:
	;
	m.G0 = v250 + int32(16)
	if v455 != 0 {
		goto L57
	} else {
		goto L58
	}
L34:
	;
	v275 = v254
	v277 = v3
	v281 = v3
	goto L37
L35:
	;
	v397 = v3
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 588, 4))) = v397
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 608, 4))) = v414
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 116, 4)))
	v417 = int32(2)
	v420 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+v397<<(uint(v417)%32))), 0, 4))) = v420
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 268, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v423<<(uint(v417)%32))), 0, 4))) = v420
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 68, 4))) = v420
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 708, 4))) = int32(base.Ui32(v431+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v252
	v455 = v3
	goto L33
L37:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(24))), 0, 4)))
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 12, 1))) = uint8(v296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4))) = v296
	if v295 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v397 = v381
	goto L36
L39:
	;
	v304 = int32(8953159)
	goto L41
L40:
	;
	v304 = v296
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4))) = v304
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 384, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v306, v256, v246, v250+int32(4), v275)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L21
	} else {
		goto L42
	}
L42:
	;
	if v311 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v252
	v455 = int32(1)
	goto L33
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 20, 4))) = v246 + int32(168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4))) = v246
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 4))) = v320 | int32(4096)
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 109, 1))))
	if v324 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 152, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32) int32)(m, v311)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L21
	} else {
		goto L51
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 4))) = v320 | int32(4097)
	goto L46
L48:
	;
	goto L49
L49:
	;
	if v320&int32(1) != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 124, 4)))
	v337 = v214 + int32(100) + v334<<(uint(int32(2))%32)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = v338 + int32(1)
	goto L46
L51:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 424, 4))) = v345 + v348
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 1))))
	if v351&int32(16) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 268, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 24, 4)))
	v357 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v356<<(uint(v357)%32))), 0, 4))) = v277
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 124, 4)))
	v364 = v214 + int32(108) + v361<<(uint(v357)%32)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = v365 + int32(1)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v281)), 0, 4))) = v311
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 100, 2))) = uint16(v277)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 316, 4)))
	m.T0[v375].(func(*base.Module, int32, int32))(m, v311, v214+int32(4))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v381 = v277 + int32(1)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(56))), 0, 4)))
	if v386 != 0 {
		v275 = v275 + int32(40)
		v277 = v381
		v281 = v281 + int32(4)
		goto L37
	} else {
		goto L56
	}
L56:
	;
	goto L38
L57:
	;
	F__Z14free_tmp_tableP3THDP5TABLE(m, l0, v246)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L21
	} else {
		goto L61
	}
L58:
	;
	v469 = F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb(m, v214, l0, v246, v125, v59, int32(base.Ui32(v206&v201)>>(uint(v204)%32)))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L21
	} else {
		goto L59
	}
L59:
	;
	if v469 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v533 = v246
	goto L28
L61:
	;
	goto L32
L62:
	;
	v503 = int32(27406052)
	v504 = F___pthread_mutex_lock(m, v503)
	mBase = m.M
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406080, 0, 4)))
	v511 = v506 + int32(base.Ui32(v499)>>(uint(int32(3))%32))&int32(536870904)
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 8))) = v512 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v499))
	v519 = F___pthread_mutex_unlock(m, v503)
	mBase = m.M
	goto L63
L63:
	;
	v533 = v211
	goto L28
L64:
	;
	v550 = v533 + int32(192)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v558 = F_alloc_root(m, v551, int32(base.Ui32(v105+int32(63))>>(uint(int32(3))%32))&int32(536870904))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L21
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	return v533
L67:
	;
	v560 = F_my_bitmap_init(m, v550, v558, v105)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L21
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 336, 4))) = v550
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 208, 4)))
	v569 = int32(base.Ui32(v563+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v569 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 192, 4)))
	base.MemoryFill(m, v570, int32(0), v569)
	goto L71
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v125
	goto L66
}
func F__Z19dict_mem_index_freeP12dict_index_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	v8 = F__ZNSt3__25mutexD2Ev(m, l0+int32(120))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v10&int32(16) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v68&int32(32) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v18 = v16
	goto L8
L6:
	;
	v32 = v15
	goto L7
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
	goto L12
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = int32(0)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v25 != 0 {
		v18 = v25
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v32 = v26
	goto L7
L10:
	;
	goto L9
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v42 == int32(0) {
		goto L3
	} else {
		goto L15
	}
L12:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v46 = v42
	goto L16
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v46 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L3
L18:
	;
	if v50 != 0 {
		v46 = v50
		goto L16
	} else {
		goto L22
	}
L19:
	;
	F_dlfree(m, v46)
	mBase = m.M
	goto L18
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v54 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v58 = F_malloc_usable_size(m, v46)
	mBase = m.M
	v61 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v58))
	goto L19
L22:
	;
	goto L17
L23:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	if v154 != 0 {
		goto L46
	} else {
		goto L47
	}
L24:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v73&int32(1) == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v78&int32(1023) == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v86 = int32(0)
	v88 = v78
	goto L27
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v86*int32(12))), 0, 4)))
	if v93 == int32(0) {
		v142 = v88
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L23
L29:
	;
	v144 = v86 + int32(1)
	if base.Ui32(v144) < base.Ui32(v142&int32(1023)) {
		v86 = v144
		v88 = v142
		goto L27
	} else {
		goto L45
	}
L30:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))))
	if v96&int32(32) == int32(0) {
		v142 = v88
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4)))
	if v101 == int32(0) {
		v142 = v88
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if l0 == v104 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v123
	if v119 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	v119 = v101
	v121 = v93 + int32(28)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v109 = v101
	goto L37
L37:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v113 == int32(0) {
		v142 = v88
		goto L29
	} else {
		goto L39
	}
L38:
	;
	v119 = v113
	v121 = v109
	goto L33
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v116 != l0 {
		v109 = v113
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v142 = v137
	goto L29
L42:
	;
	F_dlfree(m, v119)
	mBase = m.M
	goto L41
L43:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v128 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v132 = F_malloc_usable_size(m, v119)
	mBase = m.M
	v135 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v132))
	goto L42
L45:
	;
	goto L28
L46:
	;
	v156 = v154
	goto L49
L47:
	;
	goto L48
L48:
	;
	return
L49:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v153, v156)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L1
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	if v160 != 0 {
		v156 = v160
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
}
func F__Z19fil_page_decompressPhS_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	v4 = int32(0)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v8 = int32(8)
	v13 = base.I32_extend16_s(v7<<(uint(v8)%32) | int32(base.Ui32(v7)>>(uint(v8)%32)))
	if l2&int32(16) != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
		if int32(0) <= v13 {
			v148 = v17
			return v148
		} else {
			v23 = v13 & int32(32767) << (uint(int32(8)) % 32)
			if base.Ui32(v17) <= base.Ui32(v23) {
				v148 = v17
				return v148
			} else {
				v25 = int32(0)
				if l2&int32(65760) == v25 {
					v148 = v25
					return v148
				} else {
					v33 = int32(base.Ui32(l2)>>(uint(int32(5))%32)) & int32(7)
					if base.Ui32(int32(6)) < base.Ui32(v33) {
						v53 = v23
					} else {
						if int32(1)<<(uint(v33)%32)&int32(76) == int32(0) {
							v53 = v23
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v23-int32(5))), 0, 1))))
							if v45 != 0 {
								v49 = v45 | int32(-256)
							} else {
								v49 = int32(0)
							}
							v53 = v23 + v49 - int32(5)
						}
					}
					v55 = int32(26)
					v58 = F__ZL23fil_page_decompress_lowPhS_mmm(m, l0, l1, v33, v55, v53-v55)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						if v58 == int32(0) {
							v148 = v25
							return v148
						} else {
							v66 = int32(0)
							v67 = base.AtomicRmwAdd32(m, int32(27646016), v66, int32(1))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							if v69 == v66 {
								return v53
							} else {
								base.MemoryCopy(m, l1, l0, v69)
								return v53
							}
						}
					}
				}
			}
		}
	} else {
		if v13 == int32(-28135) {
			v107 = int32(42)
			v108 = int32(40)
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v109 != int32(-272716322) {
				v148 = v4
				return v148
			} else {
				v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 38, 2))))
				if v112 == int32(0) {
					v148 = v4
					return v148
				} else {
					v115 = int32(8)
					v121 = (v112<<(uint(v115)%32) | int32(base.Ui32(v112)>>(uint(v115)%32))) & int32(65535)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					if base.Ui32(v123-v107) < base.Ui32(v121) {
						v148 = v4
						return v148
					} else {
						v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v108)), 0, 2))))
						v128 = int32(8)
						v135 = F__ZL23fil_page_decompress_lowPhS_mmm(m, l0, l1, (v127<<(uint(v128)%32)|int32(base.Ui32(v127)>>(uint(v128)%32)))&int32(65535), v107, v121)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							if v135 == int32(0) {
								v148 = v4
							} else {
								v142 = base.AtomicRmwAdd32(m, int32(27646016), int32(0), int32(1))
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								if v144 != 0 {
									base.MemoryCopy(m, l1, l0, v144)
								} else {
								}
								v148 = v121
							}
							return v148
						}
					}
				}
			}
		} else {
			if v13&int32(65535) != int32(34354) {
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				return v152
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
				v91 = int32(8)
				v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 2))))
				if int32(base.Ui32((v85^base.I32_rotr(v85, int32(16)))&int32(-16711936))>>(uint(v91)%32))^base.I32_rotr(v85, v91)|(v96<<(uint(v91)%32)|int32(base.Ui32(v96)>>(uint(v91)%32)))&int32(65535) != 0 {
					v148 = v4
					return v148
				} else {
					v107 = int32(40)
					v108 = int32(32)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v109 != int32(-272716322) {
						v148 = v4
						return v148
					} else {
						v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 38, 2))))
						if v112 == int32(0) {
							v148 = v4
							return v148
						} else {
							v115 = int32(8)
							v121 = (v112<<(uint(v115)%32) | int32(base.Ui32(v112)>>(uint(v115)%32))) & int32(65535)
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							if base.Ui32(v123-v107) < base.Ui32(v121) {
								v148 = v4
								return v148
							} else {
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v108)), 0, 2))))
								v128 = int32(8)
								v135 = F__ZL23fil_page_decompress_lowPhS_mmm(m, l0, l1, (v127<<(uint(v128)%32)|int32(base.Ui32(v127)>>(uint(v128)%32)))&int32(65535), v107, v121)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									if v135 == int32(0) {
										v148 = v4
									} else {
										v142 = base.AtomicRmwAdd32(m, int32(27646016), int32(0), int32(1))
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										if v144 != 0 {
											base.MemoryCopy(m, l1, l0, v144)
										} else {
										}
										v148 = v121
									}
									return v148
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z19get_index_for_orderP8st_orderP5TABLEP10SQL_SELECTyPyPbS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = l3
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v170
L2:
	;
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v20)
	if l2 == v20 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l0 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 384, 4)))
	v170 = v30
	goto L1
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v24 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	v170 = v27
	goto L1
L8:
	;
	v170 = int32(64)
	goto L1
L9:
	;
	v39 = l0
	goto L12
L10:
	;
	v72 = int32(1)
	goto L11
L11:
	;
	if v72 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 396, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v44)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v72 = base.B2i32(v53 == int32(0))
	goto L11
L14:
	;
	goto L13
L15:
	;
	return int32(0)
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 112, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v53 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v57 != 0 {
		v39 = v57
		goto L12
	} else {
		goto L19
	}
L19:
	;
	goto L14
L20:
	;
	v75 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v75)
	goto L8
L21:
	;
	goto L22
L22:
	;
	if l2 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l3 == int64(-1) {
		goto L47
	} else {
		goto L48
	}
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v79 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v82 = int32(64)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 28, 4)))
	if v83 == v82 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v86)
	v170 = v82
	goto L1
L27:
	;
	goto L28
L28:
	;
	v90 = F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj(m, l0, l1, v83, v15+int32(8))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L15
	} else {
		goto L32
	}
L29:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 68, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32) int32)(m, v103, v104)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L15
	} else {
		goto L36
	}
L30:
	;
	v101 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v101)
	goto L8
L31:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v92)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 8)))
	if base.Ui64(l3) < base.Ui64(v95) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	switch v90 {
	case 0:
		goto L30
	case 1:
		goto L31
	default:
		goto L29
	}
L33:
	;
	v97 = l3
	goto L35
L34:
	;
	v97 = v95
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 28, 4)))
	v170 = v100
	goto L1
L36:
	;
	if v107 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v109 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v124 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v124)
	goto L8
L40:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	m.T0[v111].(func(*base.Module, int32))(m, v109)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L15
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v107
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v115)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 8)))
	if base.Ui64(l3) < base.Ui64(v118) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v120 = l3
	goto L46
L45:
	;
	v120 = v118
	goto L46
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 28, 4)))
	v170 = v123
	goto L1
L47:
	;
	v158 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v158)
	goto L8
L48:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 416, 8))) = v129
	v131 = int32(0)
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	v145 = F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_(m, v131, v131, l0, l1, v133, int32(-1), l3, v15+int32(20), v15+int32(16), v15+int32(24), v15+int32(8), v131, v131)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L15
	} else {
		goto L49
	}
L49:
	;
	if v145 == int32(0) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v149)
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v155 = int32(base.Ui32(v153) >> (uint(int32(31)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v155)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v170 = v157
	goto L1
}
func F__Z19ha_resize_key_cacheP12st_key_cache(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v9 == int32(0) {
		return int32(0)
	} else {
		v14 = int32(27406416)
		v15 = F___pthread_mutex_lock(m, v14)
		mBase = m.M
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v22 = F___pthread_mutex_unlock(m, v14)
		mBase = m.M
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
		if v23 != 0 {
			v25 = l0 + int32(76)
			v26 = F___pthread_mutex_lock(m, v25)
			mBase = m.M
			if v20 == int32(0) {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
				v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v39, v19, v20, v18, v17, v16)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					if v45 == int32(0) {
						v57 = v42
						v60 = int32(4)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v49
						v51 = v42
						v52 = v49
						if v52 != 0 {
							v56 = int32(8)
						} else {
							v56 = int32(4)
						}
						v57 = v51
						v60 = v56
					}
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v63
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(base.B2i32(int32(0) <= v57))
					v68 = F___pthread_mutex_unlock(m, v25)
					mBase = m.M
					v74 = v57
					return base.B2i32(v74 == int32(0))
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				if v29 == v30 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
					v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v39, v19, v20, v18, v17, v16)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
						if v45 == int32(0) {
							v57 = v42
							v60 = int32(4)
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v49
							v51 = v42
							v52 = v49
							if v52 != 0 {
								v56 = int32(8)
							} else {
								v56 = int32(4)
							}
							v57 = v51
							v60 = v56
						}
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(base.B2i32(int32(0) <= v57))
						v68 = F___pthread_mutex_unlock(m, v25)
						mBase = m.M
						v74 = v57
						return base.B2i32(v74 == int32(0))
					}
				} else {
					v33 = F_repartition_key_cache_internal(m, l0, v19, v20, v18, v17, v16, v29, int32(0))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
						v51 = v33
						v52 = v37
						if v52 != 0 {
							v56 = int32(8)
						} else {
							v56 = int32(4)
						}
						v57 = v51
						v60 = v56
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(base.B2i32(int32(0) <= v57))
						v68 = F___pthread_mutex_unlock(m, v25)
						mBase = m.M
						v74 = v57
						return base.B2i32(v74 == int32(0))
					}
				}
			}
		} else {
			v74 = int32(-1)
			return base.B2i32(v74 == int32(0))
		}
	}
}
func F__Z19innodb_convert_namePK15charset_info_st25st_mysql_const_lex_stringPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = int32(16877200)
	goto L3
L1:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	goto L16
L3:
	;
	goto L4
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v21 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v58 = v55 - v57
	goto L1
L6:
	;
	v53 = v14
	v55 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v29 = v13 + int32(1)
	v30 = v14
	v31 = int32(8)
	v32 = v21
	goto L10
L9:
	;
	v53 = v49
	v55 = v51
	goto L5
L10:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v32 != v34 {
		v49 = v30
		v51 = v32
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v49 = v43
	v51 = int32(0)
	goto L9
L12:
	;
	if v34 == int32(0) {
		v49 = v30
		v51 = v32
		goto L9
	} else {
		goto L13
	}
L13:
	;
	if v31 == int32(0) {
		v49 = v30
		v51 = v32
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v40 = int32(1)
	v43 = v30 + v40
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v44 != 0 {
		v29 = v29 + v40
		v30 = v43
		v31 = v31 - v40
		v32 = v44
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v81
	m.G0 = v11 + int32(16)
	return
L18:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v71 = int32(0)
	goto L21
L20:
	;
	v71 = int32(9)
	goto L21
L21:
	;
	if v58 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v75 = v65
	goto L24
L23:
	;
	v75 = v65 - int32(9)
	goto L24
L24:
	;
	if v58 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v77 = int32(18485760)
	goto L27
L26:
	;
	v77 = v67
	goto L27
L27:
	;
	v81 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, l1, v13+v71, v75, v77, l3, int32(320), v11+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	goto L17
L29:
	;
	return
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19is_eliminated_tableyP10TABLE_LIST(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v25 int32
	_ = v25
	if l0 == int64(0) {
		v25 = int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
		if v7 != 0 {
			v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 440, 8)))
			if v9&l0 != int64(0) {
				v25 = int32(1)
			} else {
				v13 = int32(0)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
				if v14 == v13 {
					v25 = v13
				} else {
					v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
					v25 = base.B2i32(v17&(l0^int64(-1)) == int64(0))
				}
			}
		} else {
			v13 = int32(0)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
			if v14 == v13 {
				v25 = v13
			} else {
				v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
				v25 = base.B2i32(v17&(l0^int64(-1)) == int64(0))
			}
		}
	}
	return v25
}
func F__Z19log_make_checkpointv(m *base.Module) {
	var v4 int32
	_ = v4
	F__Z20buf_flush_sync_batchyb(m, int64(0), int32(1))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v8 = l1 + v7
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		if v9 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v7)), 0, 4))) = v11
			v15 = v11
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13
			v15 = v13
		}
		if v15 != 0 {
			v17 = v15 + v7
		} else {
			v17 = l0
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v18
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22 - int32(1)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v26 - v27
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v30 != 0 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			if base.Ui32(int32(base.Ui32(v33)>>(uint(int32(1))%32))) <= base.Ui32(v31) {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
				F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v49)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					return
				}
			} else {
				if l1 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v40 == int32(0) {
					} else {
						v44 = F_malloc_usable_size(m, l1)
						mBase = m.M
						v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
					}
				}
				F_dlfree(m, l1)
				mBase = m.M
				return
			}
		} else {
			if l1 == int32(0) {
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v40 == int32(0) {
				} else {
					v44 = F_malloc_usable_size(m, l1)
					mBase = m.M
					v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
				}
			}
			F_dlfree(m, l1)
			mBase = m.M
			return
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	v6 = int32(0)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
	v12 = int64(32)
	v13 = int64(base.Ui64(v11) >> (uint(v12) % 64))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v16 = int64(base.Ui64(v14) >> (uint(v12) % 64))
	if v13|v16 == int64(0) {
		v20 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v20)
		return v20
	} else {
		if v13 == int64(0) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(base.B2i32(v13 != v16))
			if v13 == v16 {
				v68 = v6
				return v68
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				if v48 == int32(0) {
					v51 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
					v61 = v51
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					v56 = v54 + int32(1)
					if v56 != 0 {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						base.MemoryCopy(m, v57, v48, v56)
					} else {
					}
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					v61 = v59
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v61
				v63 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l0, l1, l3)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v68 = base.B2i32(v63 != int32(0))
					return v68
				}
			}
		} else {
			if v16 == int64(0) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(base.B2i32(v13 != v16))
				if v13 == v16 {
					v68 = v6
					return v68
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					if v48 == int32(0) {
						v51 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
						v61 = v51
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v56 = v54 + int32(1)
						if v56 != 0 {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							base.MemoryCopy(m, v57, v48, v56)
						} else {
						}
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v61 = v59
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v61
					v63 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l0, l1, l3)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v68 = base.B2i32(v63 != int32(0))
						return v68
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 108, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v29, base.I32_wrap_i64(v11), base.I32_wrap_i64(v13), base.I32_wrap_i64(v14), base.I32_wrap_i64(v16), int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(base.B2i32(v37 != int32(0)))
					if v37 != 0 {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
						if v48 == int32(0) {
							v51 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
							v61 = v51
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							v56 = v54 + int32(1)
							if v56 != 0 {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								base.MemoryCopy(m, v57, v48, v56)
							} else {
							}
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							v61 = v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v61
						v63 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l0, l1, l3)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v68 = base.B2i32(v63 != int32(0))
							return v68
						}
					} else {
						v68 = v6
						return v68
					}
				}
			}
		}
	}
}
func F__Z19pars_open_statementmP10sym_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(36))), 0, 4)))
	v18 = v16 + int32(48)
	if base.Ui32(v13) < base.Ui32(v18) {
		v21 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(44))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
			v30 = v21
			v31 = v27 + int32(48)
			v32 = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v31
			v36 = v30 + v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(25)
			F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), l1)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
				if v43 != int32(97) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739678), int32(8702836), int32(1680))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = l0
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 92, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v52
					return v36
				}
			}
		}
	} else {
		v30 = v10
		v31 = v18
		v32 = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v31
		v36 = v30 + v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(25)
		F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), l1)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
			if v43 != int32(97) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739678), int32(8702836), int32(1680))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = l0
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 92, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v52
				return v36
			}
		}
	}
}
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v7 = m.G0
	v9 = v7 - int32(528)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l4
	v16 = F_my_vsnprintf_ex(m, int32(18485088), v9+int32(16), int32(512), l3, l4)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return
	} else {
		if l1 == int32(2) {
			v22 = int32(1)
		} else {
			v22 = l1
		}
		F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m, l0, l2, int32(16786155), v22, v9+int32(16))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
			if v28 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v29 + int32(1)
			} else {
			}
			m.G0 = v9 + int32(528)
			return
		}
	}
}
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 1))))
	if v5 == int32(1) {
		v8 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 1))) = uint8(v8)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		v11 = v10
	} else {
		v11 = v4
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v12 | v13&int32(63)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	if v19 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549784, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v23, int64(32))
		v28 = F__Z17ha_rollback_transP3THDb(m, l0, int32(0))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			if v32&int32(1) == int32(0) {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v37
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v39 != int32(0)))
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v20
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
			v46 = v45
			v48 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4))) = v48
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 1))) = uint8(v48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 1))) = uint8(v48)
			return v48
		}
	} else {
		v46 = v18
		v48 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4))) = v48
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 1))) = uint8(v48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 1))) = uint8(v48)
		return v48
	}
}
