package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_new_table(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v311 int64
	_ = v311
	var v315 int64
	_ = v315
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int64
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int64
	_ = v361
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v384 int64
	_ = v384
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v396 int64
	_ = v396
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v408 int64
	_ = v408
	var v409 int64
	_ = v409
	var v412 int64
	_ = v412
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	v3 = l2
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(160)
	m.G0 = v16
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27396493, 0, 1))) = uint8(v18)
	if l1 == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v16 + int32(160)
	return v514
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = l0
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v56, int32(8431147), v16+int32(144))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L12
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v28, int32(8672469), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v26 = int32(8761110)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v25 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v26 = l1
	goto L3
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v26
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_eprint(m, v37, int32(8672756), v16)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v41 = int32(27396476)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396476, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396476, 0, 4))) = v43 + int32(1)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v48, int32(8953108), int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v514 = v18
	goto L1
L12:
	;
	v64 = F_maria_open(m, l1, int32(335544320), int32(32))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L17
	}
L13:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v494, int32(8953108), int32(0))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L8
	} else {
		goto L118
	}
L14:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = v476 + int32(1)
	v484 = v472
	goto L13
L15:
	;
	v472 = v468
	v475 = int32(27396476)
	goto L14
L16:
	;
	v461 = int32(0)
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v463, int32(8953108), v461)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L8
	} else {
		goto L117
	}
L17:
	;
	if v64 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v69, int32(8451742), int32(0))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1444, 4)))
	if v102 != int32(1) {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v74 = m.G1
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(368))), 0, 4)))
	goto L22
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v78 == int32(44) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v81 = int32(19001464)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001464, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001464, 0, 4))) = v83 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	v89 = m.G1
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
	goto L24
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = l1
	F_eprint(m, v88, int32(8697631), v16+int32(16))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L16
L26:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 2120, 8))) = v3
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396484, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+l0<<(uint(int32(2))%32))), 0, 4))) = v64
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v443, int32(8682468), int32(0))
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L8
	} else {
		goto L116
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v102
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v107, int32(8951129), v16+int32(128))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L8
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 992, 1))))
	if v289 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L30:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396484, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1180, 4)))
	v121 = int32(0)
	v127 = v4
	goto L31
L31:
	;
	v130 = v114 + v121
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v131 == int32(0) {
		v174 = v127
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v174&int32(255) != 0 {
		v484 = int32(1)
		goto L13
	} else {
		goto L50
	}
L33:
	;
	if base.Ui32(v121) < base.Ui32(int32(262140)) {
		v121 = v121 + int32(4)
		v127 = v174
		goto L31
	} else {
		goto L49
	}
L34:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1180, 4)))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v139 == int32(0) {
		v162 = v138
		v163 = v139
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v163-v162 != 0 {
		v174 = v127
		goto L33
	} else {
		goto L43
	}
L36:
	;
	goto L35
L37:
	;
	if v138 != v139 {
		v162 = v138
		v163 = v139
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v143 = int32(1)
	v147 = v135 + v143
	v148 = v115 + v143
	goto L39
L39:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	if v152 == int32(0) {
		v162 = v151
		v163 = v152
		goto L36
	} else {
		goto L41
	}
L40:
	;
	v162 = v151
	v163 = v152
	goto L36
L41:
	;
	v155 = int32(1)
	if v151 == v152 {
		v147 = v147 + v155
		v148 = v148 + v155
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	F_prepare_table_for_close(m, v131, v3)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L8
	} else {
		goto L44
	}
L44:
	;
	v167 = F_maria_close(m, v131)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L8
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = int32(0)
	if v167 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v172 = int32(1)
	goto L48
L47:
	;
	v172 = v127
	goto L48
L48:
	;
	v174 = v172
	goto L33
L49:
	;
	goto L32
L50:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1543, 1))))
	if v183 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1543, 1))) = uint8(v191)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 184, 8))) = v194
	v206 = int32(136)
	base.Simd_p_fx938(m, v193, v182)
	v208 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1119, 1))) = uint8(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4))) = v182 + v206
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v213 == v191 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1480, 4)))
	if v186 != int32(3) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v189 = F__ma_bitmap_flush_all(m, v182)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L8
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = int32(27396200)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1484, 4))) = int32(1)
	F__ma_set_data_pagecache_callbacks(m, v64+int32(768), v182)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L8
	} else {
		goto L58
	}
L58:
	;
	v227 = v182 + int32(1388)
	F_pagecache_file_set_null_hooks(m, v227)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 28, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 32, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 24, 4))) = int32(1213)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1529, 1))))
	if v234 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v265 = v182 + int32(1880)
	F_pagecache_file_set_null_hooks(m, v265)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 28, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 32, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 24, 4))) = int32(1213)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1529, 1))))
	if v272 != 0 {
		goto L72
	} else {
		goto L73
	}
L60:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 956, 1))))
	if v253&int32(1) != 0 {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4))) = int32(1214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = int32(1215)
	goto L60
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = int32(1285)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1356, 4)))
	if v243&int32(2048) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v246 = int32(1286)
	goto L66
L65:
	;
	v246 = int32(1261)
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4))) = v246
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1543, 1))))
	if v248 == int32(0) {
		goto L60
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 28, 4))) = int32(1262)
	goto L60
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 24, 4))) = int32(1240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4))) = int32(1244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = int32(1245)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4))) = int32(1243)
	goto L70
L69:
	;
	goto L70
L70:
	;
	goto L59
L71:
	;
	goto L26
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 20, 4))) = int32(1214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4))) = int32(1215)
	goto L71
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4))) = int32(1216)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1356, 4)))
	if v281&int32(2048) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v284 = int32(1217)
	goto L77
L76:
	;
	v284 = int32(1218)
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 20, 4))) = v284
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1543, 1))))
	if v286 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 28, 4))) = int32(1219)
	goto L80
L79:
	;
	goto L80
L80:
	;
	goto L71
L81:
	;
	v292 = int32(0)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v294, int32(8438399), v292)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L8
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 344, 8)))
	if v3 <= v307 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = l1
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_eprint(m, v301, int32(8690032), v16+int32(32))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L8
	} else {
		goto L85
	}
L85:
	;
	v468 = v292
	goto L15
L86:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = uint32(v307)
	v310 = int64(32)
	v311 = int64(base.Ui64(v307) >> (uint(v310) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4))) = uint32(v311)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4))) = uint32(v3)
	v315 = int64(base.Ui64(v3) >> (uint(v310) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4))) = uint32(v315)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v319, int32(8438294), v16+int32(112))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L8
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 336, 1))))
	if v325&int32(2) != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v468 = int32(0)
	goto L15
L90:
	;
	v328 = int32(0)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v330, int32(8953108), v328)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L8
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	F__ma_tmp_disable_logging_for_table(m, v64, int32(0))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L8
	} else {
		goto L95
	}
L93:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = v335
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_eprint(m, v338, int32(8537338), v16+int32(96))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L8
	} else {
		goto L94
	}
L94:
	;
	v472 = v328
	v475 = int32(19001464)
	goto L14
L95:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 776, 4)))
	v352 = F_my_seek(m, v348, int64(0), int32(2), int32(16))
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L8
	} else {
		goto L96
	}
L96:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 1396, 4)))
	v361 = F_my_seek(m, v357, int64(0), int32(2), int32(16))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L8
	} else {
		goto L97
	}
L97:
	;
	if base.B2i32(v352 != int64(-1))&base.B2i32(v361 != int64(-1)) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v369, int32(8936437), int32(0))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L8
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 64, 8)))
	if v352 != v384 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v374
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_eprint(m, v377, int32(8908598), v16+int32(48))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L8
	} else {
		goto L102
	}
L102:
	;
	v468 = int32(1)
	goto L15
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 8))) = v384
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = v352
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v389, int32(8867369), v16+int32(80))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L8
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 8)))
	if v361 != v396 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 64, 8))) = v352
	goto L105
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = v396
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8))) = v361
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v401, int32(8867305), v16-int32(-64))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L8
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v408 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1464, 4))))
	v409 = base.I64_rem_u_s(v352, v408)
	if v409 == int64(0) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 8))) = v361
	goto L109
L111:
	;
	v412 = base.I64_rem_u_s(v361, v408)
	if v412 == int64(0) {
		goto L26
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v416, int32(8654243), int32(0))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L8
	} else {
		goto L115
	}
L114:
	;
	goto L113
L115:
	;
	goto L26
L116:
	;
	goto L16
L117:
	;
	v514 = v461
	goto L1
L118:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v500 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 332, 4))) = v500
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1535, 1))) = uint8(v500)
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 1534, 1))) = uint8(v500)
	v508 = F_maria_close(m, v64)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L8
	} else {
		goto L119
	}
L119:
	;
	v514 = v484
	goto L1
}
func F_ntohs(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	v2 = int32(8)
	return (l0<<(uint(v2)%32) | int32(base.Ui32(l0)>>(uint(v2)%32))) & int32(65535)
}
