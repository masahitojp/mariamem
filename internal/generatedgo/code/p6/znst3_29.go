package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_getIwE17__stage2_int_loopEwiPcRS2_RjwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSD_PKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v12 != l2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v114
	return v114
L2:
	;
	if l0 != l5 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 96, 4)))
	if v14 == l0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = int32(43)
	goto L6
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 100, 4)))
	if l0 != v17 {
		goto L2
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v12 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v20)
	goto L1
L7:
	;
	v20 = int32(45)
	goto L6
L8:
	;
	return v109
L9:
	;
	v44 = int32(-1)
	goto L17
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v27 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v30 = v26
	goto L13
L12:
	;
	v30 = v27
	goto L13
L13:
	;
	if v30 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if int32(159) < v34-l7 {
		v109 = int32(0)
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v34 + int32(4)
	goto L1
L16:
	;
	if v62 != 0 {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v46 = l9
	v48 = int32(26)
	goto L20
L19:
	;
	v62 = int32(0)
	goto L16
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if l0 == v49 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v62 = v46
	goto L16
L23:
	;
	goto L24
L24:
	;
	v54 = v48 - int32(1)
	if v54 != 0 {
		v46 = v46 + int32(4)
		v48 = v54
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v65 = v62
	goto L28
L27:
	;
	v65 = l9 + int32(104)
	goto L28
L28:
	;
	v68 = (v65 - l9) >> (uint(int32(2)) % 32)
	if int32(23) < v68 {
		v109 = v44
		goto L8
	} else {
		goto L29
	}
L29:
	;
	switch l1 - int32(8) {
	case 0, 2:
		goto L31
	default:
		goto L30
	case 8:
		goto L32
	}
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v96 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v95 + v96
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v101)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v103 + v96
	v109 = int32(0)
	goto L8
L31:
	;
	if l1 <= v68 {
		v109 = v44
		goto L8
	} else {
		goto L37
	}
L32:
	;
	if v68 < int32(22) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v75 == l2 {
		v109 = v44
		goto L8
	} else {
		goto L34
	}
L34:
	;
	if int32(2) < v75-l2 {
		v109 = v44
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(1))), 0, 1))))
	if v82 != int32(48) {
		v109 = v44
		goto L8
	} else {
		goto L36
	}
L36:
	;
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v75 + int32(1)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v90)
	return v85
L37:
	;
	goto L30
}
func F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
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
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v490 int32
	_ = v490
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v547 int64
	_ = v547
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v580 int32
	_ = v580
	var v581 int64
	_ = v581
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v599 int64
	_ = v599
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v23 = int32(27462536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v23
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(0), 4)))))
	if v27 != int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v20 + int32(12)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v20+int32(28), int32(6967))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	goto L6
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
	v45 = v43 - int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if base.Ui32((v46-v47)>>(uint(int32(2))%32)) <= base.Ui32(v45) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v580 = int32(m.ExcTag)
	v581 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v584 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v584 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L9:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v295 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v295 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L10:
	;
	v228 = v118
	goto L54
L11:
	;
	goto L50
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45<<(uint(int32(2))%32))), 0, 4)))
	if v55 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v59 = int32(27462592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v59
	v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
	if v63 != int32(-1) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v20 + int32(12)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
	v81 = v79 - int32(1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if base.Ui32((v82-v83)>>(uint(int32(2))%32)) <= base.Ui32(v81) {
		goto L11
	} else {
		goto L21
	}
L17:
	;
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v20+int32(28), int32(6967))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	goto L8
L20:
	;
	goto L18
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
	if v91 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	goto L23
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	m.T0[v97].(func(*base.Module, int32, int32))(m, v20+int32(12), v91)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch v101 - int32(43) {
	case 0, 2:
		goto L28
	default:
		v118 = l0
		goto L27
	}
L25:
	;
	goto L8
L26:
	;
	goto L24
L27:
	;
	if l2-v118 <= int32(1) {
		goto L10
	} else {
		goto L30
	}
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32) int32)(m, v55, base.I32_extend8_s(v101))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L8
	} else {
		goto L29
	}
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v110 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v109 + v110
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v107)
	v118 = l0 + v110
	goto L27
L30:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v122 != int32(48) {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))))
	if v125|int32(32) != int32(120) {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32) int32)(m, v55, int32(48))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v135 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v133)
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 28, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32) int32)(m, v55, v140)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v145 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))) = uint8(v143)
	v151 = v118 + int32(2)
	v159 = v151
	goto L35
L35:
	;
	if base.Ui32(l2) <= base.Ui32(v159) {
		v284 = v159
		v288 = v151
		goto L9
	} else {
		goto L37
	}
L37:
	;
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v173 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v173&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	goto L48
L39:
	;
	v177 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L8
	} else {
		goto L40
	}
L40:
	;
	if v177 == int32(0) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L42
L42:
	;
	v182 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v182
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L8
	} else {
		goto L47
	}
L44:
	;
	v184 = int32(m.ExcTag)
	v185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L8
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	{
		m.ExcTag = uint32(v184)
		m.ExcVals[0] = uint64(v185)
		m.ExcPending = 1
	}
	goto L8
L47:
	;
	goto L38
L48:
	;
	if base.B2i32(base.Ui32(v170-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v170|int32(32)-int32(97)) < base.Ui32(int32(6))) == int32(0) {
		v284 = v159
		v288 = v151
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v159 = v159 + int32(1)
	goto L35
L50:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	goto L8
L53:
	;
	goto L51
L54:
	;
	if base.Ui32(l2) <= base.Ui32(v228) {
		v284 = v228
		v288 = v118
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v242 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v242&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	goto L67
L58:
	;
	v246 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L8
	} else {
		goto L59
	}
L59:
	;
	if v246 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L61
L61:
	;
	v251 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v251
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L8
	} else {
		goto L66
	}
L63:
	;
	v253 = int32(m.ExcTag)
	v254 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L8
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	{
		m.ExcTag = uint32(v253)
		m.ExcVals[0] = uint64(v254)
		m.ExcPending = 1
	}
	goto L8
L66:
	;
	goto L57
L67:
	;
	if base.B2i32(base.Ui32(v239-int32(48)) < base.Ui32(int32(10))) == int32(0) {
		v284 = v228
		v288 = v118
		goto L9
	} else {
		goto L68
	}
L68:
	;
	v228 = v228 + int32(1)
	goto L54
L69:
	;
	v490 = v284
	goto L107
L70:
	;
	v298 = v294
	goto L72
L71:
	;
	v298 = v295
	goto L72
L72:
	;
	if v298 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 32, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v288, v284, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L8
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	if v284 == v288 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v306 + (v284 - v288)
	goto L69
L77:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4)))
	v359 = m.T0[v358].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L8
	} else {
		goto L83
	}
L78:
	;
	v312 = v284 - int32(1)
	if base.Ui32(v312) <= base.Ui32(v288) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v320 = v312
	v323 = v288
	goto L80
L80:
	;
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v332)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v331)
	v335 = int32(1)
	v336 = v323 + v335
	v338 = v320 - v335
	if base.Ui32(v336) < base.Ui32(v338) {
		v320 = v338
		v323 = v336
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L77
L82:
	;
	goto L81
L83:
	;
	v361 = int32(0)
	v369 = v288
	v372 = v361
	v375 = v361
	goto L84
L84:
	;
	if base.Ui32(v284) <= base.Ui32(v369) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v382 = l3 + (v288 - l0)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v382 == v383 {
		goto L69
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v417 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	v386 = v383 - int32(1)
	if base.Ui32(v386) <= base.Ui32(v382) {
		goto L69
	} else {
		goto L90
	}
L90:
	;
	v394 = v382
	v397 = v386
	goto L91
L91:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))) = uint8(v406)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v405)
	v409 = int32(1)
	v410 = v394 + v409
	v412 = v397 - v409
	if base.Ui32(v410) < base.Ui32(v412) {
		v394 = v410
		v397 = v412
		goto L91
	} else {
		goto L93
	}
L92:
	;
	goto L69
L93:
	;
	goto L92
L94:
	;
	v452 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 28, 4)))
	v455 = m.T0[v454].(func(*base.Module, int32, int32) int32)(m, v55, v452)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L8
	} else {
		goto L106
	}
L95:
	;
	v420 = v414
	goto L97
L96:
	;
	v420 = v20 + int32(12)
	goto L97
L97:
	;
	v422 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v375)), 0, 1))))
	if v422 <= int32(0) {
		v449 = v372
		v450 = v375
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v427 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v427 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v430 = v414
	goto L101
L100:
	;
	v430 = v20 + int32(12)
	goto L101
L101:
	;
	v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+v375)), 0, 1))))
	if v372 != v432 {
		v449 = v372
		v450 = v375
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v434 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))) = uint8(v359)
	v439 = int32(0)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v441 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v441 < v439 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v444 = v440
	goto L105
L104:
	;
	v444 = v441
	goto L105
L105:
	;
	v449 = v439
	v450 = v375 + base.B2i32(base.Ui32(v375) < base.Ui32(v444-int32(1)))
	goto L94
L106:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v458 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v457 + v458
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))) = uint8(v455)
	v369 = v369 + v458
	v372 = v449 + v458
	v375 = v450
	goto L84
L107:
	;
	if base.Ui32(v490) < base.Ui32(l2) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 28, 4)))
	v554 = m.T0[v553].(func(*base.Module, int32, int32) int32)(m, v55, v501)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L8
	} else {
		goto L126
	}
L110:
	;
	v501 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))))
	if v501 != int32(46) {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	v516 = v490
	goto L112
L112:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 32, 4)))
	v521 = m.T0[v520].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v516, l2, v518)
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L8
	} else {
		goto L115
	}
L113:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 4)))
	v506 = m.T0[v505].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L8
	} else {
		goto L114
	}
L114:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v509 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v508 + v509
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))) = uint8(v506)
	v516 = v490 + v509
	goto L112
L115:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v525 = v523 + (l2 - v516)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v525
	if l1 == l2 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v530 = v525
	goto L118
L117:
	;
	v530 = l3 + (l1 - l0)
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v530
	v532 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 23, 1))))
	if v532 < int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v536 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	goto L121
L121:
	;
	m.G0 = v20 + int32(32)
	return
L122:
	;
	goto L121
L123:
	;
	F_dlfree(m, v536)
	mBase = m.M
	goto L122
L124:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v540 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v544 = F_malloc_usable_size(m, v536)
	mBase = m.M
	v547 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v544))
	goto L123
L126:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v557 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v556 + v557
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))) = uint8(v554)
	v490 = v490 + v557
	goto L107
L127:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v588 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	{
		m.ExcTag = uint32(v580)
		m.ExcVals[0] = uint64(v581)
		m.ExcPending = 1
	}
	goto L4
L130:
	;
	goto L129
L131:
	;
	F_dlfree(m, v588)
	mBase = m.M
	goto L130
L132:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v592 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v596 = F_malloc_usable_size(m, v588)
	mBase = m.M
	v599 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v596))
	goto L131
}
