package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Histogram_binary17range_selectivityEP5FieldP12st_key_rangeS3_d(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) float64 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 float64
	_ = v27
	var v28 int32
	_ = v28
	var v30 float64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v42 float64
	_ = v42
	var v43 int32
	_ = v43
	var v45 float64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v568 int32
	_ = v568
	var v585 int32
	_ = v585
	var v590 float64
	_ = v590
	var v592 float64
	_ = v592
	v7 = float64(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if l2 == int32(0) {
		v30 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v14 != 0 {
		v30 = v7
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return float64(0)
L8:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, l1, v12, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 520, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) float64)(m, l1, v23, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v30 = v27
	goto L1
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 228, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	v45 = float64(1)
	goto L13
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v47 {
	case 0:
		goto L19
	case 1:
		goto L18
	default:
		v52 = int32(0)
		goto L17
	}
L14:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, l1, v31, v34)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 520, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) float64)(m, l1, v38, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v45 = v42
	goto L13
L17:
	;
	v53 = int32(1)
	v54 = int32(0)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v63 == v53 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v52 = int32(base.Ui32(v49) >> (uint(int32(1)) % 32))
	goto L17
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v52 = v48
	goto L17
L20:
	;
	v318 = int32(1)
	v322 = int32(0)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v332 == v318 {
		goto L108
	} else {
		goto L109
	}
L21:
	;
	v66 = int32(65535)
	goto L23
L22:
	;
	v66 = v53
	goto L23
L23:
	;
	if v63 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v68 = v66
	goto L26
L25:
	;
	v68 = int32(255)
	goto L26
L26:
	;
	v71 = base.I32_trunc_sat_f64_u(base.F64_mul(v30, base.F64_convert_i32_u(v68)))
	switch v63 {
	case 0:
		goto L30
	case 1:
		goto L29
	default:
		v142 = v54
		goto L27
	}
L27:
	;
	switch v63 {
	case 0:
		goto L51
	case 1:
		goto L50
	default:
		v157 = v54
		goto L49
	}
L28:
	;
	v78 = int32(base.Ui32(v76) >> (uint(int32(1)) % 32))
	if v78 == int32(0) {
		v142 = v54
		goto L27
	} else {
		goto L31
	}
L29:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v76 = int32(base.Ui32(v73) >> (uint(int32(1)) % 32))
	goto L28
L30:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v76 = v72
	goto L28
L31:
	;
	v87 = v78
	v89 = int32(0)
	v92 = v76 - int32(1)
	goto L32
L32:
	;
	switch v63 {
	case 0:
		goto L36
	case 1:
		goto L35
	default:
		v103 = int32(0)
		goto L34
	}
L33:
	;
	v142 = v134
	goto L27
L34:
	;
	if v103 == v71 {
		v142 = v87
		goto L27
	} else {
		goto L37
	}
L35:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v87<<(uint(int32(1))%32))), 0, 2))))
	v103 = v102
	goto L34
L36:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v87)), 0, 1))))
	v103 = v97
	goto L34
L37:
	;
	switch v63 {
	case 0:
		goto L42
	case 1:
		goto L41
	default:
		goto L39
	}
L38:
	;
	v131 = v130 - v128
	v132 = int32(2)
	v133 = base.I32_div_s(v131, v132)
	v134 = v133 + v128
	if base.Ui32(v132) < base.Ui32(v131+int32(1)) {
		v87 = v134
		v89 = v128
		v92 = v130
		goto L32
	} else {
		goto L48
	}
L39:
	;
	v116 = v87 + int32(1)
	switch v63 {
	case 0:
		goto L46
	case 1:
		goto L45
	default:
		v126 = int32(0)
		goto L44
	}
L40:
	;
	if base.Ui32(v113) <= base.Ui32(v71) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v87<<(uint(int32(1))%32))), 0, 2))))
	v113 = v112
	goto L40
L42:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v87)), 0, 1))))
	v113 = v107
	goto L40
L43:
	;
	v128 = v89
	v130 = v87
	goto L38
L44:
	;
	if base.Ui32(v71) <= base.Ui32(v126) {
		v142 = v87
		goto L27
	} else {
		goto L47
	}
L45:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116<<(uint(int32(1))%32))), 0, 2))))
	v126 = v125
	goto L44
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116)), 0, 1))))
	v126 = v120
	goto L44
L47:
	;
	v128 = v116
	v130 = v92
	goto L38
L48:
	;
	goto L33
L49:
	;
	if base.Ui32(v157) < base.Ui32(v71) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v142<<(uint(int32(1))%32))), 0, 2))))
	v157 = v156
	goto L49
L51:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v142)), 0, 1))))
	v157 = v151
	goto L49
L52:
	;
	switch v63 {
	case 0:
		goto L57
	case 1:
		goto L56
	default:
		v164 = int32(0)
		goto L55
	}
L53:
	;
	v169 = v142
	goto L54
L54:
	;
	switch v63 {
	case 0:
		goto L60
	case 1:
		goto L59
	default:
		v180 = int32(0)
		goto L58
	}
L55:
	;
	v169 = v142 + base.B2i32(base.Ui32(v142) < base.Ui32(v164-int32(1)))
	goto L54
L56:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v164 = int32(base.Ui32(v161) >> (uint(int32(1)) % 32))
	goto L55
L57:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v164 = v160
	goto L55
L58:
	;
	if v180 != v71 {
		v299 = v169
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v169<<(uint(int32(1))%32))), 0, 2))))
	v180 = v179
	goto L58
L60:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v169)), 0, 1))))
	v180 = v174
	goto L58
L61:
	;
	v316 = v299
	goto L20
L62:
	;
	goto L64
L64:
	;
	goto L65
L65:
	;
	switch v63 {
	case 0:
		goto L90
	case 1:
		goto L91
	default:
		goto L88
	}
L88:
	;
	if v71 != 0 {
		goto L104
	} else {
		goto L105
	}
L89:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v280 = v169
	v281 = v271 + v169<<(uint(int32(1))%32) - int32(2)
	goto L100
L90:
	;
	if v169 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	if v169 != 0 {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v316 = int32(0)
	goto L20
L93:
	;
	v316 = int32(0)
	goto L20
L94:
	;
	goto L95
L95:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v258 = v169
	goto L96
L96:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+(v252-int32(1)))), 0, 1))))
	if v71 != v266 {
		v299 = v258
		goto L61
	} else {
		goto L98
	}
L97:
	;
	v316 = int32(0)
	goto L20
L98:
	;
	v269 = v258 - int32(1)
	if v269 != 0 {
		v258 = v269
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))))
	if v71 != v287 {
		v299 = v280
		goto L61
	} else {
		goto L102
	}
L101:
	;
	v316 = int32(0)
	goto L20
L102:
	;
	v292 = v280 - int32(1)
	if v292 != 0 {
		v280 = v292
		v281 = v281 - int32(2)
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v295 = v169
	goto L106
L105:
	;
	v295 = int32(0)
	goto L106
L106:
	;
	v299 = v295
	goto L61
L107:
	;
	v590 = base.F64_mul(base.F64_div(float64(1), base.F64_convert_i32_u(v52+v318)), base.F64_convert_i32_u(v585-v316+int32(1)))
	if base.F64_gt(l4, v590) != 0 {
		goto L194
	} else {
		goto L195
	}
L108:
	;
	v335 = int32(65535)
	goto L110
L109:
	;
	v335 = v318
	goto L110
L110:
	;
	if v332 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v337 = v335
	goto L113
L112:
	;
	v337 = int32(255)
	goto L113
L113:
	;
	v340 = base.I32_trunc_sat_f64_u(base.F64_mul(v45, base.F64_convert_i32_u(v337)))
	switch v332 {
	case 0:
		goto L117
	case 1:
		goto L116
	default:
		v411 = v322
		goto L114
	}
L114:
	;
	switch v332 {
	case 0:
		goto L138
	case 1:
		goto L137
	default:
		v426 = v322
		goto L136
	}
L115:
	;
	v347 = int32(base.Ui32(v345) >> (uint(int32(1)) % 32))
	if v347 == int32(0) {
		v411 = v322
		goto L114
	} else {
		goto L118
	}
L116:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v345 = int32(base.Ui32(v342) >> (uint(int32(1)) % 32))
	goto L115
L117:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v345 = v341
	goto L115
L118:
	;
	v356 = v347
	v358 = int32(0)
	v361 = v345 - int32(1)
	goto L119
L119:
	;
	switch v332 {
	case 0:
		goto L123
	case 1:
		goto L122
	default:
		v372 = int32(0)
		goto L121
	}
L120:
	;
	v411 = v403
	goto L114
L121:
	;
	if v372 == v340 {
		v411 = v356
		goto L114
	} else {
		goto L124
	}
L122:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v356<<(uint(int32(1))%32))), 0, 2))))
	v372 = v371
	goto L121
L123:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v356)), 0, 1))))
	v372 = v366
	goto L121
L124:
	;
	switch v332 {
	case 0:
		goto L129
	case 1:
		goto L128
	default:
		goto L126
	}
L125:
	;
	v400 = v399 - v397
	v401 = int32(2)
	v402 = base.I32_div_s(v400, v401)
	v403 = v402 + v397
	if base.Ui32(v401) < base.Ui32(v400+int32(1)) {
		v356 = v403
		v358 = v397
		v361 = v399
		goto L119
	} else {
		goto L135
	}
L126:
	;
	v385 = v356 + int32(1)
	switch v332 {
	case 0:
		goto L133
	case 1:
		goto L132
	default:
		v395 = int32(0)
		goto L131
	}
L127:
	;
	if base.Ui32(v382) <= base.Ui32(v340) {
		goto L126
	} else {
		goto L130
	}
L128:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+v356<<(uint(int32(1))%32))), 0, 2))))
	v382 = v381
	goto L127
L129:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v356)), 0, 1))))
	v382 = v376
	goto L127
L130:
	;
	v397 = v358
	v399 = v356
	goto L125
L131:
	;
	if base.Ui32(v340) <= base.Ui32(v395) {
		v411 = v356
		goto L114
	} else {
		goto L134
	}
L132:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v385<<(uint(int32(1))%32))), 0, 2))))
	v395 = v394
	goto L131
L133:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v385)), 0, 1))))
	v395 = v389
	goto L131
L134:
	;
	v397 = v385
	v399 = v361
	goto L125
L135:
	;
	goto L120
L136:
	;
	if base.Ui32(v426) < base.Ui32(v340) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+v411<<(uint(int32(1))%32))), 0, 2))))
	v426 = v425
	goto L136
L138:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+v411)), 0, 1))))
	v426 = v420
	goto L136
L139:
	;
	switch v332 {
	case 0:
		goto L144
	case 1:
		goto L143
	default:
		v433 = int32(0)
		goto L142
	}
L140:
	;
	v438 = v411
	goto L141
L141:
	;
	switch v332 {
	case 0:
		goto L147
	case 1:
		goto L146
	default:
		v449 = int32(0)
		goto L145
	}
L142:
	;
	v438 = v411 + base.B2i32(base.Ui32(v411) < base.Ui32(v433-int32(1)))
	goto L141
L143:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v433 = int32(base.Ui32(v430) >> (uint(int32(1)) % 32))
	goto L142
L144:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v433 = v429
	goto L142
L145:
	;
	if v449 != v340 {
		v568 = v438
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+v438<<(uint(int32(1))%32))), 0, 2))))
	v449 = v448
	goto L145
L147:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v438)), 0, 1))))
	v449 = v443
	goto L145
L148:
	;
	v585 = v568
	goto L107
L149:
	;
	goto L150
L150:
	;
	switch v332 {
	case 0:
		goto L154
	case 1:
		goto L153
	default:
		v568 = v438
		goto L148
	}
L153:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v483 = int32(1)
	v484 = int32(base.Ui32(v482) >> (uint(v483) % 32))
	v486 = v438 + v483
	if base.Ui32(v486) < base.Ui32(v484) {
		goto L165
	} else {
		goto L166
	}
L154:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v455 = v438 + int32(1)
	if base.Ui32(v455) < base.Ui32(v453) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v457 = v453
	goto L157
L156:
	;
	v457 = v455
	goto L157
L157:
	;
	v459 = v457 - int32(1)
	if base.Ui32(v453) <= base.Ui32(v455) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v585 = v459
	goto L107
L159:
	;
	goto L160
L160:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v467 = v438
	goto L161
L161:
	;
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+int32(1)+v467)), 0, 1))))
	if v340 != v475 {
		v568 = v467
		goto L148
	} else {
		goto L163
	}
L162:
	;
	v585 = v459
	goto L107
L163:
	;
	if base.Ui32(v467+int32(2)) < base.Ui32(v453) {
		v467 = v467 + int32(1)
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v488 = v484
	goto L167
L166:
	;
	v488 = v486
	goto L167
L167:
	;
	v490 = v488 - int32(1)
	if base.Ui32(v484) <= base.Ui32(v486) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v585 = v490
	goto L107
L169:
	;
	goto L170
L170:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v501 = v438
	v502 = v492 + v438<<(uint(int32(1))%32) + int32(2)
	goto L171
L171:
	;
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 2))))
	if v340 != v508 {
		v568 = v501
		goto L148
	} else {
		goto L173
	}
L172:
	;
	v585 = v490
	goto L107
L173:
	;
	v510 = int32(2)
	if base.Ui32(v501+v510) < base.Ui32(v484) {
		v501 = v501 + int32(1)
		v502 = v502 + v510
		goto L171
	} else {
		goto L174
	}
L174:
	;
	goto L172
L194:
	;
	v592 = l4
	goto L196
L195:
	;
	v592 = v590
	goto L196
L196:
	;
	return v592
}
