package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	switch v10 - int32(10) {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L6
	case 3:
		goto L8
	default:
		goto L11
	}
L5:
	;
	goto L3
L6:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L15
	} else {
		goto L30
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	F_TLSX_KeyShare_FreeAll(m, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L15
	} else {
		goto L29
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v42 == int32(0) {
		goto L6
	} else {
		goto L27
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v32 == int32(0) {
		goto L6
	} else {
		goto L22
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v22 == int32(0) {
		goto L6
	} else {
		goto L17
	}
L11:
	;
	if v10 == int32(51) {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v10 != int32(65281) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v17 == int32(0) {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	goto L6
L17:
	;
	v26 = v22
	goto L18
L18:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	F_wolfSSL_Free(m, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L15
	} else {
		goto L20
	}
L19:
	;
	goto L6
L20:
	;
	if v29 != 0 {
		v26 = v29
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v36 = v32
	goto L23
L23:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	F_wolfSSL_Free(m, v36)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L15
	} else {
		goto L25
	}
L24:
	;
	goto L6
L25:
	;
	if v39 != 0 {
		v36 = v39
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	goto L6
L29:
	;
	goto L6
L30:
	;
	if v9 != 0 {
		v5 = v9
		goto L4
	} else {
		goto L31
	}
L31:
	;
	goto L5
}
func F_TLSX_HandleUnsupportedExtension(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_SendAlert(m, l0, int32(2), int32(110))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return int32(-429)
	}
}
func F_TLSX_KeyShare_Empty(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v4 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return int32(0)
L2:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v50 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L3:
	;
	v6 = v4
	goto L6
L4:
	;
	goto L5
L5:
	;
	v16 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v8 == int32(51) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	if v11 != 0 {
		v6 = v11
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v16 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(-125)
L13:
	;
	goto L14
L14:
	;
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v24
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(51)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = v16
	v34 = v16
	goto L15
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if v36 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v36, v36)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v39 != int32(51) {
		v34 = v36
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	return int32(0)
L21:
	;
	goto L22
L22:
	;
	F_TLSX_KeyShare_FreeAll(m, v50)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
	goto L1
}
func F_TLSX_KeyShare_GenKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v412 int32
	_ = v412
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505, v505__h uint64
	_, _ = v505, v505__h
	var v508 int32
	_ = v508
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	v3 = int32(0)
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v8&int32(65280) == int32(256) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v548
L2:
	;
	if v455 != 0 {
		goto L177
	} else {
		goto L178
	}
L3:
	;
	v455 = v67
	v456 = int32(-125)
	v458 = v3
	goto L2
L4:
	;
	if v8 != int32(256) {
		v548 = int32(-173)
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if base.Ui32((v8-int32(29))&int32(65535)) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535244, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v103 != v18 {
		goto L43
	} else {
		goto L44
	}
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v20 != 0 {
		v100 = v16
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v21 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	v25 = F_wolfSSL_Malloc(m, int32(6188))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v67 = v16
	v68 = v19
	goto L15
L15:
	;
	if v68 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v25
	if v25 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(-125)
L19:
	;
	goto L20
L20:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v25 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v54 != 0 {
		v455 = v16
		v456 = v54
		v458 = v3
		goto L2
	} else {
		goto L28
	}
L22:
	;
	v54 = int32(-173)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 6184, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 6180, 4))) = v34
	v49 = F_sp_init_multi(m, v25, v25+int32(2060), v25+int32(4120), v39, v39, v39)
	mBase = m.M
	if v49 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v54 = int32(-125)
	goto L21
L26:
	;
	goto L27
L27:
	;
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 6184, 4))) = v51
	v54 = v51
	goto L21
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535240, 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535244, 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535248, 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535252, 0, 4)))
	v64 = F_wc_DhSetKey(m, v55, v57, v59, v61, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L16
	} else {
		goto L29
	}
L29:
	;
	if v64 != 0 {
		v455 = v55
		v456 = v64
		v458 = v3
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v67 = v55
	v68 = v66
	goto L15
L31:
	;
	v71 = F_wolfSSL_Malloc(m, v18)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L16
	} else {
		goto L34
	}
L32:
	;
	v76 = v68
	goto L33
L33:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v77 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v71
	if v71 == int32(0) {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	v76 = v71
	goto L33
L36:
	;
	v81 = F_wolfSSL_Malloc(m, int32(29))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L16
	} else {
		goto L39
	}
L37:
	;
	v87 = v76
	v88 = v77
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v18
	v96 = F_DhGenKeyPair(m, l0, v67, v88, l1+int32(16), v87, l1+int32(24))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L16
	} else {
		goto L41
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v81
	if v81 == int32(0) {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v87 = v86
	v88 = v81
	goto L38
L41:
	;
	if v96 == int32(0) {
		v100 = v67
		goto L8
	} else {
		goto L42
	}
L42:
	;
	v455 = v67
	v456 = v96
	v458 = v3
	goto L2
L43:
	;
	if v103 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v118 = int32(1)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v119 == int32(29) {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	base.MemoryCopy(m, v105+v18-v103, v105, v103)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v111 = v18 - v110
	if v111 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	base.MemoryFill(m, v112, int32(0), v111)
	goto L51
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v18
	goto L45
L52:
	;
	v455 = v100
	v456 = int32(0)
	v458 = v118
	goto L2
L53:
	;
	goto L54
L54:
	;
	if v119 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	base.MemoryCopy(m, v123-v119+int32(29), v123, v119)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v132 = int32(29) - v131
	if v132 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	base.MemoryFill(m, v133, int32(0), v132)
	goto L60
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(29)
	v455 = v100
	v456 = int32(0)
	v458 = v118
	goto L2
L61:
	;
	return int32(-174)
L62:
	;
	goto L63
L63:
	;
	v147 = v8 - int32(23)
	if base.Ui32(int32(2)) < base.Ui32(v147&int32(65535)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	return int32(-173)
L65:
	;
	goto L66
L66:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147&int32(65535)+int32(15919668))), 0, 1))))
	v161 = int32(-170)
	v163 = v159 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v163) {
		v180 = v161
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v180 < int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L67
L69:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v163)%32))&int32(1) == int32(0) {
		v180 = v161
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(15954432))), 0, 1))))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174*int32(52)+int32(18535264))), 0, 4)))
	v180 = v179
	goto L68
L71:
	;
	return v180
L72:
	;
	goto L73
L73:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v184 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v428 != 0 {
		goto L162
	} else {
		goto L163
	}
L75:
	;
	v188 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L16
	} else {
		goto L78
	}
L76:
	;
	v308 = v154
	goto L77
L77:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v309 != 0 {
		v315 = v309
		goto L124
	} else {
		goto L125
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v188
	if v188 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	return int32(-125)
L80:
	;
	goto L81
L81:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v188 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v217 != 0 {
		v426 = v217
		v427 = v154
		goto L74
	} else {
		goto L89
	}
L83:
	;
	v217 = int32(-173)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v200 = int32(0)
	base.MemoryFill(m, v188, v200, int32(8272))
	v213 = F_sp_init_multi(m, v188+int32(6208), v188+int32(24), v188+int32(2084), v188+int32(4144), v200, v200)
	mBase = m.M
	if v213 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v217 = int32(-125)
	goto L82
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4))) = v195
	v217 = int32(0)
	goto L82
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v180
	v219 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v180<<(uint(v219)%32) | v219
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v226 = int32(-173)
	if v224 == int32(0) {
		v300 = v226
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v304 != 0 {
		v426 = v304
		v427 = v224
		goto L74
	} else {
		goto L121
	}
L91:
	;
	v304 = v300
	goto L90
L92:
	;
	v229 = int32(0)
	if base.B2i32(v159 < v229)&base.B2i32(v180 <= v229) != 0 {
		v300 = v226
		goto L91
	} else {
		goto L93
	}
L93:
	;
	if int32(66) < v180 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v304 = int32(-170)
	goto L90
L95:
	;
	goto L96
L96:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	if v237 != int32(-1) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v240 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = v240
	if v240 < v159 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	v300 = int32(0)
	goto L91
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = v291
	goto L99
L101:
	;
	v247 = int32(-172)
	v249 = v159 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v249) {
		v300 = v247
		goto L91
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	if v180 < int32(29) {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v249)%32))&int32(1) == int32(0) {
		v300 = v247
		goto L91
	} else {
		goto L105
	}
L105:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(int32(2))%32)+int32(18535576))), 0, 4)))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(15954432))), 0, 1))))
	v290 = v262
	v291 = v265
	goto L100
L106:
	;
	v290 = int32(18535264)
	v291 = v240
	goto L100
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v180) < base.Ui32(int32(31)) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v290 = int32(18535316)
	v291 = int32(1)
	goto L100
L110:
	;
	goto L111
L111:
	;
	if base.Ui32(v180) < base.Ui32(int32(33)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v290 = int32(18535368)
	v291 = int32(2)
	goto L100
L113:
	;
	goto L114
L114:
	;
	v284 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(v180))
	if base.Ui32(int32(48)) < base.Ui32(v180) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v285 = int32(18535472)
	goto L117
L116:
	;
	v285 = int32(18535420)
	goto L117
L117:
	;
	if base.Ui32(int32(48)) < base.Ui32(v180) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v288 = int32(4)
	goto L120
L119:
	;
	v288 = int32(3)
	goto L120
L120:
	;
	v290 = v285
	v291 = v288
	goto L100
L121:
	;
	v305 = F_EccMakeKey(m, l0, v224, v224)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L16
	} else {
		goto L122
	}
L122:
	;
	if v305 != 0 {
		v426 = v305
		v427 = v224
		goto L74
	} else {
		goto L123
	}
L123:
	;
	v308 = v224
	goto L77
L124:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v317 != 0 {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v311 = F_wolfSSL_Malloc(m, v310)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L16
	} else {
		goto L126
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v311
	if v311 != 0 {
		v315 = v311
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v426 = int32(-125)
	v427 = v308
	goto L74
L128:
	;
	base.MemoryFill(m, v315, int32(0), v317)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v322 = l1 + int32(24)
	v330 = m.G0
	v332 = v330 - int32(272)
	m.G0 = v332
	if v320 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	if v412 == int32(0) {
		v548 = int32(0)
		goto L1
	} else {
		goto L161
	}
L132:
	;
	m.G0 = v332 + int32(272)
	goto L131
L133:
	;
	v348 = int32(-170)
	if v320 == int32(0) {
		v412 = v348
		goto L132
	} else {
		goto L140
	}
L134:
	;
	if v308 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	if v322 == int32(0) {
		goto L133
	} else {
		goto L136
	}
L136:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 16, 4)))
	if v338 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v340 = int32(1)
	v345 = v339<<(uint(v340)%32) | v340
	goto L139
L138:
	;
	v345 = int32(133)
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v345
	v412 = int32(-202)
	goto L132
L140:
	;
	if v308 == int32(0) {
		v412 = v348
		goto L132
	} else {
		goto L141
	}
L141:
	;
	if v322 == int32(0) {
		v412 = v348
		goto L132
	} else {
		goto L142
	}
L142:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	switch v356 {
	case 0:
		goto L144
	default:
		goto L145
	case 3:
		v412 = int32(-246)
		goto L132
	}
L143:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v366 = int32(1)
	v367 = v365 << (uint(v366) % 32)
	v369 = v367 | v366
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	if base.Ui32(v370) <= base.Ui32(v367) {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	v412 = int32(-170)
	goto L132
L145:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 4)))
	if base.Ui32(v357-int32(5)) < base.Ui32(int32(-6)) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 16, 4)))
	if v362 != 0 {
		goto L143
	} else {
		goto L147
	}
L147:
	;
	goto L144
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v369
	v412 = int32(-132)
	goto L132
L149:
	;
	goto L150
L150:
	;
	v375 = v308 + int32(24)
	v376 = F_sp_unsigned_bin_size(m, v375)
	mBase = m.M
	v377 = int32(-132)
	v379 = v308 + int32(2084)
	v380 = F_sp_unsigned_bin_size(m, v379)
	mBase = m.M
	if base.Ui32(v365) < base.Ui32(v376) {
		v412 = v377
		goto L132
	} else {
		goto L151
	}
L151:
	;
	if base.Ui32(v365) < base.Ui32(v380) {
		v412 = v377
		goto L132
	} else {
		goto L152
	}
L152:
	;
	v383 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v383)
	base.MemoryFill(m, v332, int32(0), int32(257))
	v390 = F_sp_to_unsigned_bin(m, v375, v332+(v365-v376))
	mBase = m.M
	if v390 != 0 {
		v412 = v390
		goto L132
	} else {
		goto L153
	}
L153:
	;
	v392 = v320 + int32(1)
	v393 = int32(0)
	v394 = base.B2i32(v365 == v393)
	if v394 == v393 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	base.MemoryCopy(m, v392, v332, v365)
	goto L156
L155:
	;
	goto L156
L156:
	;
	base.MemoryFill(m, v332, int32(0), int32(257))
	v403 = F_sp_to_unsigned_bin(m, v379, v332+(v365-v380))
	mBase = m.M
	if v403 != 0 {
		v412 = v403
		goto L132
	} else {
		goto L157
	}
L157:
	;
	if v394 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	base.MemoryCopy(m, v392+v365, v332, v365)
	goto L160
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v369
	v412 = int32(0)
	goto L132
L161:
	;
	v426 = int32(-354)
	v427 = v308
	goto L74
L162:
	;
	F_wolfSSL_Free(m, v428)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L16
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
	if v427 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L164
L166:
	;
	if v427 != 0 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	goto L168
L168:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v446 != 0 {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	goto L168
L170:
	;
	F_sp_clear(m, v427+int32(24))
	mBase = m.M
	F_sp_clear(m, v427+int32(2084))
	mBase = m.M
	F_sp_clear(m, v427+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v427+int32(6208))
	mBase = m.M
	goto L172
L171:
	;
	goto L172
L172:
	;
	goto L169
L173:
	;
	F_wolfSSL_Free(m, v446)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L16
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
	v548 = v426
	goto L1
L176:
	;
	goto L175
L177:
	;
	if v455 != 0 {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v467 != 0 {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	goto L179
L181:
	;
	F_sp_clear(m, v455)
	mBase = m.M
	F_sp_clear(m, v455+int32(2060))
	mBase = m.M
	F_sp_clear(m, v455+int32(4120))
	mBase = m.M
	goto L183
L182:
	;
	goto L183
L183:
	;
	goto L180
L184:
	;
	F_wolfSSL_Free(m, v467)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L16
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
	if v458 != 0 {
		v548 = v456
		goto L1
	} else {
		goto L188
	}
L187:
	;
	goto L186
L188:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v472 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v473 = base.AtomicFence(m)
	if v472&int32(3) == int32(0) {
		v514 = v472
		v516 = int32(29)
		goto L193
	} else {
		goto L194
	}
L190:
	;
	goto L191
L191:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v540 != 0 {
		goto L211
	} else {
		goto L212
	}
L192:
	;
	v531 = base.AtomicFence(m)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v532 != 0 {
		goto L207
	} else {
		goto L208
	}
L193:
	;
	v518 = v516 & int32(28)
	if v518 != 0 {
		goto L203
	} else {
		goto L204
	}
L194:
	;
	v479 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))) = uint8(v479)
	v482 = v472 + int32(1)
	if v482&int32(3) != 0 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v508 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 3, 1))) = uint8(v508)
	v514 = v472 + int32(4)
	v516 = int32(25)
	goto L193
L196:
	;
	v485 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 1, 1))) = uint8(v485)
	v488 = v472 + int32(2)
	if v488&int32(3) == v485 {
		goto L199
	} else {
		goto L200
	}
L197:
	;
	goto L198
L198:
	;
	v501 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 24, 4))) = v501
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 16, 8))) = int64(0)
	v505, v505__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v482, v501, v505, v505__h)
	goto L192
L199:
	;
	v514 = v488
	v516 = int32(27)
	goto L193
L200:
	;
	goto L201
L201:
	;
	v494 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 2, 1))) = uint8(v494)
	v496 = int32(3)
	v497 = v472 + v496
	if v497&v496 != 0 {
		goto L195
	} else {
		goto L202
	}
L202:
	;
	v514 = v497
	v516 = int32(26)
	goto L193
L203:
	;
	base.MemoryFill(m, v514, int32(0), v518)
	goto L205
L204:
	;
	goto L205
L205:
	;
	v522 = v516 & int32(3)
	if v522 == int32(0) {
		goto L192
	} else {
		goto L206
	}
L206:
	;
	base.MemoryFill(m, v514+v518, int32(0), v522)
	goto L192
L207:
	;
	F_wolfSSL_Free(m, v532)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L16
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(0)
	goto L191
L210:
	;
	goto L209
L211:
	;
	F_wolfSSL_Free(m, v540)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L16
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
	return v456
L214:
	;
	goto L213
}
func F_TLSX_KeyShare_Process(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	v3 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v11 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(1024)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v16&int32(65280) == int32(256) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v377 != 0 {
		goto L148
	} else {
		goto L149
	}
L5:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v368 != 0 {
		goto L144
	} else {
		goto L145
	}
L6:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v341) {
		goto L135
	} else {
		goto L136
	}
L7:
	;
	return v333
L8:
	;
	if v16 != int32(256) {
		v333 = int32(-342)
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32((v16-int32(29))&int32(65535)) < base.Ui32(int32(2)) {
		goto L68
	} else {
		goto L69
	}
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535244, 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v27 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v106 != 0 {
		goto L42
	} else {
		goto L43
	}
L13:
	;
	v31 = F_wolfSSL_Malloc(m, int32(6188))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v73 = v24
	goto L15
L15:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 2))) = uint16(v26)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v83 = int32(0)
	v85 = F_DhAgree(m, l0, v73, v75, v76, v77, v78, v80, v79+int32(8), v83, v83)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L16
	} else {
		goto L31
	}
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v31
	if v31 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(-125)
L19:
	;
	goto L20
L20:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v31 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v60 != 0 {
		v105 = v60
		v106 = v24
		goto L12
	} else {
		goto L28
	}
L22:
	;
	v60 = int32(-173)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6184, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6180, 4))) = v40
	v55 = F_sp_init_multi(m, v31, v31+int32(2060), v31+int32(4120), v45, v45, v45)
	mBase = m.M
	if v55 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v60 = int32(-125)
	goto L21
L26:
	;
	goto L27
L27:
	;
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 6184, 4))) = v57
	v60 = v57
	goto L21
L28:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535240, 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535244, 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535248, 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535252, 0, 4)))
	v70 = F_wc_DhSetKey(m, v61, v63, v65, v67, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L16
	} else {
		goto L29
	}
L29:
	;
	if v70 != 0 {
		v105 = v70
		v106 = v61
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v73 = v61
	goto L15
L31:
	;
	if v85 != 0 {
		v105 = v85
		v106 = v73
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 2))))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if base.Ui32(v87) <= base.Ui32(v89) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v105 = int32(0)
	v106 = v73
	goto L12
L34:
	;
	goto L35
L35:
	;
	v92 = v87 - v89
	if v89 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	base.MemoryCopy(m, v93+v92, v93, v89)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if v92 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	base.MemoryFill(m, v99, int32(0), v92)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = v103
	v105 = int32(0)
	v106 = v73
	goto L12
L42:
	;
	if v106 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v117 != 0 {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	goto L44
L46:
	;
	F_sp_clear(m, v106)
	mBase = m.M
	F_sp_clear(m, v106+int32(2060))
	mBase = m.M
	F_sp_clear(m, v106+int32(4120))
	mBase = m.M
	goto L48
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	F_wolfSSL_Free(m, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v120 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v122 == v120 {
		goto L4
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v126 = base.AtomicFence(m)
	if v122&int32(3) == int32(0) {
		v341 = v125
		v342 = v122
		goto L6
	} else {
		goto L54
	}
L54:
	;
	if v125 == int32(0) {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v133)
	v135 = int32(1)
	v136 = v125 - v135
	v138 = v122 + v135
	if v138&int32(3) == v133 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v341 = v136
	v342 = v138
	goto L6
L57:
	;
	goto L58
L58:
	;
	if v136 == int32(0) {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))) = uint8(v145)
	v147 = int32(2)
	v148 = v125 - v147
	v150 = v122 + v147
	if v150&int32(3) == v145 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v341 = v148
	v342 = v150
	goto L6
L61:
	;
	goto L62
L62:
	;
	if v148 == int32(0) {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))) = uint8(v157)
	v159 = int32(3)
	v160 = v125 - v159
	v162 = v122 + v159
	if v162&v159 == v157 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v341 = v160
	v342 = v162
	goto L6
L65:
	;
	goto L66
L66:
	;
	if v160 == int32(0) {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 3, 1))) = uint8(v169)
	v171 = int32(4)
	v341 = v125 - v171
	v342 = v122 + v171
	goto L6
L68:
	;
	return int32(-342)
L69:
	;
	goto L70
L70:
	;
	v184 = v16 - int32(23)
	if base.Ui32(int32(2)) < base.Ui32(v184&int32(65535)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	return int32(-352)
L72:
	;
	goto L73
L73:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184&int32(65535)+int32(15919668))), 0, 1))))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v199 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	if v199 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	goto L76
L76:
	;
	v220 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L16
	} else {
		goto L85
	}
L77:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v213 != 0 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	F_sp_clear(m, v199+int32(24))
	mBase = m.M
	F_sp_clear(m, v199+int32(2084))
	mBase = m.M
	F_sp_clear(m, v199+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v199+int32(6208))
	mBase = m.M
	goto L80
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	F_wolfSSL_Free(m, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L16
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v216)
	goto L76
L84:
	;
	goto L83
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v220
	if v220 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v191 != 0 {
		goto L99
	} else {
		goto L100
	}
L87:
	;
	v263 = int32(-303)
	v264 = v3
	v265 = v3
	goto L86
L88:
	;
	goto L89
L89:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v220 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v248 != 0 {
		v263 = v248
		v264 = v249
		v265 = v3
		goto L86
	} else {
		goto L97
	}
L91:
	;
	v248 = int32(-173)
	goto L90
L92:
	;
	goto L93
L93:
	;
	v231 = int32(0)
	base.MemoryFill(m, v220, v231, int32(8272))
	v244 = F_sp_init_multi(m, v220+int32(6208), v220+int32(24), v220+int32(2084), v220+int32(4144), v231, v231)
	mBase = m.M
	if v244 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v248 = int32(-125)
	goto L90
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4))) = v226
	v248 = int32(0)
	goto L90
L97:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v253 = F_wc_ecc_import_x963_ex2(m, v250, v251, v249, v198, int32(1))
	mBase = m.M
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v253 != 0 {
		v263 = int32(-352)
		v264 = v254
		v265 = v3
		goto L86
	} else {
		goto L98
	}
L98:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 16, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 44, 4)))
	v258 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v258)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v257
	v263 = int32(0)
	v264 = v254
	v265 = v258
	goto L86
L99:
	;
	v268 = v263
	goto L101
L100:
	;
	v268 = int32(-173)
	goto L101
L101:
	;
	if v265 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v269 = v268
	goto L104
L103:
	;
	v269 = v263
	goto L104
L104:
	;
	if v269 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v273 = int32(8)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v282 = F_EccSharedSecret(m, l0, v191, v264, v272, l1+v273, v193, v192+v273, int32(base.Ui32(v277)>>(uint(v273)%32))&int32(3))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L16
	} else {
		goto L108
	}
L106:
	;
	v285 = v269
	v286 = v264
	goto L107
L107:
	;
	if v286 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	v285 = v282
	v286 = v284
	goto L107
L109:
	;
	if v286 != 0 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	goto L111
L111:
	;
	if v191 != 0 {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v300 != 0 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	F_sp_clear(m, v286+int32(24))
	mBase = m.M
	F_sp_clear(m, v286+int32(2084))
	mBase = m.M
	F_sp_clear(m, v286+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v286+int32(6208))
	mBase = m.M
	goto L115
L114:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	F_wolfSSL_Free(m, v300)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L16
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v303 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v303)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v303
	goto L111
L119:
	;
	goto L118
L120:
	;
	if v191 != 0 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	goto L122
L122:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v327 != 0 {
		goto L131
	} else {
		goto L132
	}
L123:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v321 != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	F_sp_clear(m, v191+int32(24))
	mBase = m.M
	F_sp_clear(m, v191+int32(2084))
	mBase = m.M
	F_sp_clear(m, v191+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v191+int32(6208))
	mBase = m.M
	goto L126
L125:
	;
	goto L126
L126:
	;
	goto L123
L127:
	;
	F_wolfSSL_Free(m, v321)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L16
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
	goto L122
L130:
	;
	goto L129
L131:
	;
	F_wolfSSL_Free(m, v327)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L16
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	v333 = v285
	goto L7
L134:
	;
	goto L133
L135:
	;
	v348 = v341 & int32(-4)
	if v348 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v354 = v341
	v355 = v342
	goto L137
L137:
	;
	if v354 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	base.MemoryFill(m, v342, int32(0), v348)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v354 = v341 & int32(3)
	v355 = v342 + v348
	goto L137
L141:
	;
	v363 = base.AtomicFence(m)
	goto L5
L142:
	;
	if v354 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	base.MemoryFill(m, v355, int32(0), v354)
	goto L141
L144:
	;
	F_wolfSSL_Free(m, v368)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L16
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(0)
	goto L4
L147:
	;
	goto L146
L148:
	;
	F_wolfSSL_Free(m, v377)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L16
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v382 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L150
L152:
	;
	F_wolfSSL_Free(m, v382)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L16
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	return v105
L155:
	;
	goto L154
}
func F_TLSX_KeyShare_Setup(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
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
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	v3 = int32(0)
	v7, v7__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v3
	v16 = int32(-173)
	if l0 == v3 {
		v118 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v118
L2:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v19&int32(3) != 0 {
		v118 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v118 = int32(-192)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v30 = v22
	goto L8
L7:
	;
	if l1 == int32(0) {
		v118 = v16
		goto L1
	} else {
		goto L12
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v35 == int32(51) {
		goto L7
	} else {
		goto L10
	}
L9:
	;
	v118 = int32(-192)
	goto L1
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	if v38 != 0 {
		v30 = v38
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v44 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v44 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v118 = int32(-125)
	goto L1
L16:
	;
	goto L17
L17:
	;
	v51, v51__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v44, int32(0), v51, v51__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v44, int32(16), v7, v7__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v42)
	v64 = v12 + int32(12)
	goto L18
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v70 != 0 {
		v64 = v70 + int32(36)
		goto L18
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v44
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v74 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(0)
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v106)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	F_TLSX_KeyShare_FreeAll(m, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L13
	} else {
		goto L28
	}
L22:
	;
	v77 = F_TLSX_KeyShare_GenKey(m, l0, v44)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L13
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v74
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v85
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v85
	goto L21
L25:
	;
	if v77 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_TLSX_KeyShare_FreeAll(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v118 = v77
	goto L1
L28:
	;
	v111 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))) = uint8(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v44
	v118 = int32(0)
	goto L1
}
func F_TLSX_SupportedFFDHE_Set(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v15 == v2 {
		v195 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v195
L2:
	;
	v19 = v15
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v26 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v30 == int32(0) {
		v195 = v2
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v29 != 0 {
		v19 = v29
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v195 = v2
	goto L1
L9:
	;
	v34 = v30
	goto L10
L10:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))))
	if v41<<(uint(int32(8))%32) != int32(256) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v47 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v46 != 0 {
		v34 = v46
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v195 = v2
	goto L1
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	if v57 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
	if v50 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	F_wolfSSL_Free(m, v47)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	goto L16
L21:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v65
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v65)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v71 & int32(-1073741825)
	v77 = F_TLSX_PopulateSupportedGroups(m, l0, v11+int32(12))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L19
	} else {
		goto L25
	}
L22:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
	if v60 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	F_wolfSSL_Free(m, v57)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v77 != int32(1) {
		v184 = v57
		v185 = v77
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F_TLSX_FreeAll(m, v79, v184)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L19
	} else {
		goto L58
	}
L27:
	;
	if v79 == int32(0) {
		v175 = v57
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v184 = v175
	v185 = int32(0)
	goto L26
L29:
	;
	v85 = v79
	goto L30
L30:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v92 != int32(10) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v96 = int32(0)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v97 == v96 {
		v184 = v85
		v185 = v96
		goto L26
	} else {
		goto L36
	}
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v95 != 0 {
		v85 = v95
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v175 = v95
	goto L28
L36:
	;
	v103 = v97
	v104 = v2
	goto L37
L37:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	if v108&int32(65280) != int32(256) {
		v147 = v30
		v150 = v104
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v162
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v164)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v166 & int32(-16777217)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v170 | int32(1073741824)
	v175 = v114
	goto L28
L39:
	;
	goto L38
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v155 != 0 {
		v103 = v155
		v104 = v150
		goto L37
	} else {
		goto L57
	}
L41:
	;
	v114 = v30
	v115 = v108
	v117 = v104
	goto L42
L42:
	;
	v122 = v115 & int32(65535)
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	if v122 != v123 {
		v138 = v117
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	if v143 == v144 {
		goto L39
	} else {
		goto L56
	}
L44:
	;
	goto L43
L45:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v139 == int32(0) {
		v147 = v139
		v150 = v138
		goto L40
	} else {
		goto L55
	}
L46:
	;
	if v122 == int32(256) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v128 = int32(18535240)
	goto L49
L48:
	;
	v128 = v117
	goto L49
L49:
	;
	if v128 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v184 = v114
	v185 = int32(-173)
	goto L26
L51:
	;
	goto L52
L52:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 2))))
	if base.Ui32(v132) < base.Ui32(v133) {
		v138 = v128
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 838, 2))))
	if base.Ui32(v132) <= base.Ui32(v135) {
		goto L44
	} else {
		goto L54
	}
L54:
	;
	v138 = v128
	goto L45
L55:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	v114 = v139
	v115 = v142
	v117 = v138
	goto L42
L56:
	;
	v147 = v114
	v150 = v128
	goto L40
L57:
	;
	v184 = v147
	v185 = int32(0)
	goto L26
L58:
	;
	v195 = v185
	goto L1
}
