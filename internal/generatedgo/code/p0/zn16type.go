package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE17Item_typecast_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v8+int32(15), v14, v10)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v16)
		if v16 == int32(0) {
			v26 = F__ZN13Binary_string4copyEPKcm(m, l2, v8+int32(15), int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				m.G0 = v8 + int32(32)
				return v28
			}
		} else {
			v28 = v10
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			m.G0 = v8 + int32(32)
			return v28
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v263, v263__h uint64
	_, _ = v263, v263__h
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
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
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569, v569__h uint64
	_, _ = v569, v569__h
	var v578 int32
	_ = v578
	var v591 int32
	_ = v591
	var v592 int64
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v635, v635__h uint64
	_, _ = v635, v635__h
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v22&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v16 == int32(27751204) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v26 = F___cxa_guard_acquire(m, int32(27751216))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v26 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751216))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	m.G0 = v12 - int32(-64)
	return v654
L9:
	;
	if v56 != 0 {
		goto L147
	} else {
		goto L148
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(68719476752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 2))) = uint16(v42)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 2))) = uint16(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(158913789952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v10 + int32(-38)
	goto L27
L13:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L16
L15:
	;
	v58 = int32(m.ExcTag)
	v59 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v62 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 152, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l1, v51, v10+int32(-60))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v65)
	goto L21
L19:
	;
	goto L20
L20:
	;
	{
		m.ExcTag = uint32(v58)
		m.ExcVals[0] = uint64(v59)
		m.ExcPending = 1
	}
	goto L1
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v618 != int32(1) {
		v654 = v611
		goto L8
	} else {
		goto L141
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 148, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, l1, v10+int32(-60))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v611 = v578
	goto L26
L29:
	;
	v591 = int32(m.ExcTag)
	v592 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v595 == int32(1) {
		goto L133
	} else {
		goto L134
	}
L30:
	;
	if v92 == int32(0) {
		v611 = int32(1)
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v97 = m.G0
	v99 = v97 - int32(1072)
	m.G0 = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v101 != int32(18521900) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	m.G0 = v99 + int32(1072)
	goto L28
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))))
	if v106&int32(32) != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v500 != int32(16) {
		goto L120
	} else {
		goto L121
	}
L36:
	;
	if l2 == int32(0) {
		v578 = v431
		goto L32
	} else {
		goto L109
	}
L37:
	;
	v110 = v99 + int32(32)
	v117 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v99+int32(560), int32(18522012), v110, int32(37), v101, v105, v104, v104)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v104) < base.Ui32(int32(32)) {
		goto L77
	} else {
		goto L78
	}
L40:
	;
	if base.Ui32(v117) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v431 = v274
	goto L36
L42:
	;
	goto L41
L43:
	;
	v263, v263__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v263, v263__h)
	v274 = int32(1)
	goto L42
L44:
	;
	v125 = v110 + v117
	v127 = v110
	v129 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v125) <= base.Ui32(v127) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v241) < base.Ui32(v125) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if base.Ui32((v135-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v156 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v158 = v127 + int32(1)
	if base.Ui32(v125) <= base.Ui32(v158) {
		v174 = v158
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v135-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v156 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v135-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v156 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v125) <= base.Ui32(v174) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v161 = v158
	goto L54
L54:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v167 != int32(45) {
		v174 = v161
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v174 = v125
	goto L52
L56:
	;
	v171 = v161 + int32(1)
	if v171 != v125 {
		v161 = v171
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if base.Ui32((v183-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v204 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v209 = v204 + (v183 + (v135+v156)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v129)), 0, 1))) = uint8(v209)
	v212 = v174 + int32(1)
	if v129 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v183-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v204 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v183-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v204 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v125) <= base.Ui32(v212) {
		v230 = v212
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v241 = v212
	goto L65
L65:
	;
	goto L46
L66:
	;
	v237 = v129 + int32(1)
	if v237 != int32(16) {
		v127 = v230
		v129 = v237
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v217 = v212
	goto L68
L68:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	if v223 != int32(45) {
		v230 = v217
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v230 = v125
	goto L66
L70:
	;
	v227 = v217 + int32(1)
	if v227 != v125 {
		v217 = v227
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v241 = v230
	goto L65
L73:
	;
	v248 = int32(0)
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if base.Ui32(v249&(v248-v251)) < base.Ui32(int32(128)) {
		v274 = v248
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
L75:
	;
	v431 = v430
	goto L36
L76:
	;
	goto L75
L77:
	;
	v419, v419__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v419, v419__h)
	v430 = int32(1)
	goto L76
L78:
	;
	v281 = v105 + v104
	v283 = v105
	v285 = int32(0)
	goto L79
L79:
	;
	if base.Ui32(v281) <= base.Ui32(v283) {
		goto L77
	} else {
		goto L81
	}
L80:
	;
	if base.Ui32(v397) < base.Ui32(v281) {
		goto L77
	} else {
		goto L107
	}
L81:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	if base.Ui32((v291-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v312 = int32(208)
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v314 = v283 + int32(1)
	if base.Ui32(v281) <= base.Ui32(v314) {
		v330 = v314
		goto L86
	} else {
		goto L87
	}
L83:
	;
	if base.Ui32((v291-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v312 = int32(169)
		goto L82
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(int32(5)) < base.Ui32((v291-int32(65))&int32(255)) {
		goto L77
	} else {
		goto L85
	}
L85:
	;
	v312 = int32(201)
	goto L82
L86:
	;
	if base.Ui32(v281) <= base.Ui32(v330) {
		goto L77
	} else {
		goto L92
	}
L87:
	;
	v317 = v314
	goto L88
L88:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	if v323 != int32(45) {
		v330 = v317
		goto L86
	} else {
		goto L90
	}
L89:
	;
	v330 = v281
	goto L86
L90:
	;
	v327 = v317 + int32(1)
	if v327 != v281 {
		v317 = v327
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	if base.Ui32((v339-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v360 = int32(208)
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v365 = v360 + (v339 + (v291+v312)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 1))) = uint8(v365)
	v368 = v330 + int32(1)
	if v285 != int32(15) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	if base.Ui32((v339-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v360 = int32(169)
		goto L93
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(int32(5)) < base.Ui32((v339-int32(65))&int32(255)) {
		goto L77
	} else {
		goto L96
	}
L96:
	;
	v360 = int32(201)
	goto L93
L97:
	;
	if base.Ui32(v281) <= base.Ui32(v368) {
		v386 = v368
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v397 = v368
	goto L99
L99:
	;
	goto L80
L100:
	;
	v393 = v285 + int32(1)
	if v393 != int32(16) {
		v283 = v386
		v285 = v393
		goto L79
	} else {
		goto L106
	}
L101:
	;
	v373 = v368
	goto L102
L102:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	if v379 != int32(45) {
		v386 = v373
		goto L100
	} else {
		goto L104
	}
L103:
	;
	v386 = v281
	goto L100
L104:
	;
	v383 = v373 + int32(1)
	if v383 != v281 {
		v373 = v383
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v397 = v386
	goto L99
L107:
	;
	v404 = int32(0)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if base.Ui32(v405&(v404-v407)) < base.Ui32(int32(128)) {
		v430 = v404
		goto L76
	} else {
		goto L108
	}
L108:
	;
	goto L77
L109:
	;
	if v431 == int32(0) {
		v578 = v431
		goto L32
	} else {
		goto L110
	}
L110:
	;
	v436 = m.G1
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(372))), 0, 4)))
	goto L111
L111:
	;
	v440 = int32(1)
	v443 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v443&v440 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 4)))
	v463 = v99 + int32(36)
	v465 = int32(512)
	base.MemoryFill(m, v463, int32(0), v465)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16060348)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v471
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v473
	v476 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v463, v465, v469, v471, v473)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L29
	} else {
		goto L117
	}
L113:
	;
	v447 = F___cxa_guard_acquire(m, int32(27751216))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L29
	} else {
		goto L114
	}
L114:
	;
	if v447 == int32(0) {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751216))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L29
	} else {
		goto L116
	}
L116:
	;
	goto L112
L117:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 40, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 2516, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = v463
	v492 = m.T0[v480].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v99+int32(560), int32(512), v483, v99+int32(16))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L29
	} else {
		goto L118
	}
L118:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v439, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L29
	} else {
		goto L119
	}
L119:
	;
	v578 = v440
	goto L32
L120:
	;
	v503 = int32(1)
	if l2 == int32(0) {
		v578 = v503
		goto L32
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v568 = int32(0)
	base.Simd_p_fx0(m, v567, l0)
	v578 = v568
	goto L32
L123:
	;
	v506 = m.G1
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(372))), 0, 4)))
	goto L124
L124:
	;
	v512 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v512&int32(1) != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 4)))
	v532 = v99 + int32(36)
	v534 = int32(512)
	base.MemoryFill(m, v532, int32(0), v534)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16060348)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v538
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v540
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v542
	v545 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v532, v534, v538, v540, v542)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L29
	} else {
		goto L130
	}
L126:
	;
	v516 = F___cxa_guard_acquire(m, int32(27751216))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L29
	} else {
		goto L127
	}
L127:
	;
	if v516 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751216))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L29
	} else {
		goto L129
	}
L129:
	;
	goto L125
L130:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 40, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 2516, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v530
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v532
	v559 = m.T0[v549].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v99+int32(560), int32(512), v552, v99)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L29
	} else {
		goto L131
	}
L131:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v509, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L29
	} else {
		goto L132
	}
L132:
	;
	v578 = v503
	goto L32
L133:
	;
	v598 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v598)
	goto L136
L134:
	;
	goto L135
L135:
	;
	{
		m.ExcTag = uint32(v591)
		m.ExcVals[0] = uint64(v592)
		m.ExcPending = 1
	}
	goto L1
L136:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v600)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L135
L138:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L1
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v621 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v621)
	goto L142
L142:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v623)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L1
	} else {
		goto L146
	}
L145:
	;
	v654 = v611
	goto L8
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v639 != int32(1) {
		v654 = v56
		goto L8
	} else {
		goto L150
	}
L148:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v632 == l0 {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v634 = int32(0)
	base.Simd_p_fx0(m, v632, l0)
	goto L147
L150:
	;
	v642 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v642)
	goto L151
L151:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v644)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v654 = v56
	goto L8
L153:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L1
	} else {
		goto L155
	}
L154:
	;
	goto L152
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16060500)
	F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(0), v23, v23__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v263, v263__h uint64
	_, _ = v263, v263__h
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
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
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569, v569__h uint64
	_, _ = v569, v569__h
	var v578 int32
	_ = v578
	var v591 int32
	_ = v591
	var v592 int64
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v635, v635__h uint64
	_, _ = v635, v635__h
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
	if v22&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v16 == int32(27751132) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v26 = F___cxa_guard_acquire(m, int32(27751144))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v26 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751144))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	m.G0 = v12 - int32(-64)
	return v654
L9:
	;
	if v56 != 0 {
		goto L147
	} else {
		goto L148
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(68719476752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 2))) = uint16(v42)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 2))) = uint16(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(158913789952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v10 + int32(-38)
	goto L27
L13:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L16
L15:
	;
	v58 = int32(m.ExcTag)
	v59 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v62 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 152, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l1, v51, v10+int32(-60))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v65)
	goto L21
L19:
	;
	goto L20
L20:
	;
	{
		m.ExcTag = uint32(v58)
		m.ExcVals[0] = uint64(v59)
		m.ExcPending = 1
	}
	goto L1
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v618 != int32(1) {
		v654 = v611
		goto L8
	} else {
		goto L141
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 148, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, l1, v10+int32(-60))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v611 = v578
	goto L26
L29:
	;
	v591 = int32(m.ExcTag)
	v592 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v595 == int32(1) {
		goto L133
	} else {
		goto L134
	}
L30:
	;
	if v92 == int32(0) {
		v611 = int32(1)
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v97 = m.G0
	v99 = v97 - int32(1072)
	m.G0 = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v101 != int32(18521900) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	m.G0 = v99 + int32(1072)
	goto L28
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))))
	if v106&int32(32) != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v500 != int32(16) {
		goto L120
	} else {
		goto L121
	}
L36:
	;
	if l2 == int32(0) {
		v578 = v431
		goto L32
	} else {
		goto L109
	}
L37:
	;
	v110 = v99 + int32(32)
	v117 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v99+int32(560), int32(18522012), v110, int32(37), v101, v105, v104, v104)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v104) < base.Ui32(int32(32)) {
		goto L77
	} else {
		goto L78
	}
L40:
	;
	if base.Ui32(v117) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v431 = v274
	goto L36
L42:
	;
	goto L41
L43:
	;
	v263, v263__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v263, v263__h)
	v274 = int32(1)
	goto L42
L44:
	;
	v125 = v110 + v117
	v127 = v110
	v129 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v125) <= base.Ui32(v127) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v241) < base.Ui32(v125) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if base.Ui32((v135-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v156 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v158 = v127 + int32(1)
	if base.Ui32(v125) <= base.Ui32(v158) {
		v174 = v158
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v135-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v156 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v135-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v156 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v125) <= base.Ui32(v174) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v161 = v158
	goto L54
L54:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v167 != int32(45) {
		v174 = v161
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v174 = v125
	goto L52
L56:
	;
	v171 = v161 + int32(1)
	if v171 != v125 {
		v161 = v171
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if base.Ui32((v183-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v204 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v209 = v204 + (v183 + (v135+v156)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v129)), 0, 1))) = uint8(v209)
	v212 = v174 + int32(1)
	if v129 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v183-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v204 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v183-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v204 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v125) <= base.Ui32(v212) {
		v230 = v212
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v241 = v212
	goto L65
L65:
	;
	goto L46
L66:
	;
	v237 = v129 + int32(1)
	if v237 != int32(16) {
		v127 = v230
		v129 = v237
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v217 = v212
	goto L68
L68:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	if v223 != int32(45) {
		v230 = v217
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v230 = v125
	goto L66
L70:
	;
	v227 = v217 + int32(1)
	if v227 != v125 {
		v217 = v227
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v241 = v230
	goto L65
L73:
	;
	v248 = int32(0)
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if base.Ui32(v249&(v248-v251)) < base.Ui32(int32(128)) {
		v274 = v248
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
L75:
	;
	v431 = v430
	goto L36
L76:
	;
	goto L75
L77:
	;
	v419, v419__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v419, v419__h)
	v430 = int32(1)
	goto L76
L78:
	;
	v281 = v105 + v104
	v283 = v105
	v285 = int32(0)
	goto L79
L79:
	;
	if base.Ui32(v281) <= base.Ui32(v283) {
		goto L77
	} else {
		goto L81
	}
L80:
	;
	if base.Ui32(v397) < base.Ui32(v281) {
		goto L77
	} else {
		goto L107
	}
L81:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	if base.Ui32((v291-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v312 = int32(208)
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v314 = v283 + int32(1)
	if base.Ui32(v281) <= base.Ui32(v314) {
		v330 = v314
		goto L86
	} else {
		goto L87
	}
L83:
	;
	if base.Ui32((v291-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v312 = int32(169)
		goto L82
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(int32(5)) < base.Ui32((v291-int32(65))&int32(255)) {
		goto L77
	} else {
		goto L85
	}
L85:
	;
	v312 = int32(201)
	goto L82
L86:
	;
	if base.Ui32(v281) <= base.Ui32(v330) {
		goto L77
	} else {
		goto L92
	}
L87:
	;
	v317 = v314
	goto L88
L88:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	if v323 != int32(45) {
		v330 = v317
		goto L86
	} else {
		goto L90
	}
L89:
	;
	v330 = v281
	goto L86
L90:
	;
	v327 = v317 + int32(1)
	if v327 != v281 {
		v317 = v327
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	if base.Ui32((v339-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v360 = int32(208)
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v365 = v360 + (v339 + (v291+v312)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v285)), 0, 1))) = uint8(v365)
	v368 = v330 + int32(1)
	if v285 != int32(15) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	if base.Ui32((v339-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v360 = int32(169)
		goto L93
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(int32(5)) < base.Ui32((v339-int32(65))&int32(255)) {
		goto L77
	} else {
		goto L96
	}
L96:
	;
	v360 = int32(201)
	goto L93
L97:
	;
	if base.Ui32(v281) <= base.Ui32(v368) {
		v386 = v368
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v397 = v368
	goto L99
L99:
	;
	goto L80
L100:
	;
	v393 = v285 + int32(1)
	if v393 != int32(16) {
		v283 = v386
		v285 = v393
		goto L79
	} else {
		goto L106
	}
L101:
	;
	v373 = v368
	goto L102
L102:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	if v379 != int32(45) {
		v386 = v373
		goto L100
	} else {
		goto L104
	}
L103:
	;
	v386 = v281
	goto L100
L104:
	;
	v383 = v373 + int32(1)
	if v383 != v281 {
		v373 = v383
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v397 = v386
	goto L99
L107:
	;
	v404 = int32(0)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if base.Ui32(v405&(v404-v407)) < base.Ui32(int32(128)) {
		v430 = v404
		goto L76
	} else {
		goto L108
	}
L108:
	;
	goto L77
L109:
	;
	if v431 == int32(0) {
		v578 = v431
		goto L32
	} else {
		goto L110
	}
L110:
	;
	v436 = m.G1
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(372))), 0, 4)))
	goto L111
L111:
	;
	v440 = int32(1)
	v443 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
	if v443&v440 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
	v463 = v99 + int32(36)
	v465 = int32(512)
	base.MemoryFill(m, v463, int32(0), v465)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16060348)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v471
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v473
	v476 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v463, v465, v469, v471, v473)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L29
	} else {
		goto L117
	}
L113:
	;
	v447 = F___cxa_guard_acquire(m, int32(27751144))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L29
	} else {
		goto L114
	}
L114:
	;
	if v447 == int32(0) {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751144))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L29
	} else {
		goto L116
	}
L116:
	;
	goto L112
L117:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 40, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 2516, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = v461
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = v463
	v492 = m.T0[v480].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v99+int32(560), int32(512), v483, v99+int32(16))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L29
	} else {
		goto L118
	}
L118:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v439, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L29
	} else {
		goto L119
	}
L119:
	;
	v578 = v440
	goto L32
L120:
	;
	v503 = int32(1)
	if l2 == int32(0) {
		v578 = v503
		goto L32
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v568 = int32(0)
	base.Simd_p_fx0(m, v567, l0)
	v578 = v568
	goto L32
L123:
	;
	v506 = m.G1
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(372))), 0, 4)))
	goto L124
L124:
	;
	v512 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
	if v512&int32(1) != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
	v532 = v99 + int32(36)
	v534 = int32(512)
	base.MemoryFill(m, v532, int32(0), v534)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 32, 4))) = int32(16060348)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 548, 4))) = v538
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4))) = v540
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 556, 4))) = v542
	v545 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v532, v534, v538, v540, v542)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L29
	} else {
		goto L130
	}
L126:
	;
	v516 = F___cxa_guard_acquire(m, int32(27751144))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L29
	} else {
		goto L127
	}
L127:
	;
	if v516 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751144))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L29
	} else {
		goto L129
	}
L129:
	;
	goto L125
L130:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 40, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 2516, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v530
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v532
	v559 = m.T0[v549].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v99+int32(560), int32(512), v552, v99)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L29
	} else {
		goto L131
	}
L131:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v509, int32(1), int32(1292), v99+int32(560))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L29
	} else {
		goto L132
	}
L132:
	;
	v578 = v503
	goto L32
L133:
	;
	v598 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v598)
	goto L136
L134:
	;
	goto L135
L135:
	;
	{
		m.ExcTag = uint32(v591)
		m.ExcVals[0] = uint64(v592)
		m.ExcPending = 1
	}
	goto L1
L136:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v600)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L135
L138:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L1
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v621 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v621)
	goto L142
L142:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v623)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L1
	} else {
		goto L146
	}
L145:
	;
	v654 = v611
	goto L8
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))))
	if v639 != int32(1) {
		v654 = v56
		goto L8
	} else {
		goto L150
	}
L148:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v632 == l0 {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v634 = int32(0)
	base.Simd_p_fx0(m, v632, l0)
	goto L147
L150:
	;
	v642 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v642)
	goto L151
L151:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_my_free(m, v644)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v654 = v56
	goto L8
L153:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L1
	} else {
		goto L155
	}
L154:
	;
	goto L152
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt10store_textEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v325, v325__h uint64
	_, _ = v325, v325__h
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
	if v10&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 547, 1))) = uint8(v337)
	base.MemoryFill(m, v8+int32(4), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 520, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 516, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16060348)
	v351 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m, l0, v8+int32(531), v8)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L5
	} else {
		goto L75
	}
L2:
	;
	v14 = v8 + int32(531)
	v19 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(548), int32(18522012), v8, int32(37), l3, l1, l2, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v180 = v8 + int32(531)
	if base.Ui32(l2) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	return int32(0)
L6:
	;
	if base.Ui32(v19) < base.Ui32(int32(32)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v337 = v178
	goto L1
L8:
	;
	goto L7
L9:
	;
	v167, v167__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(0), v167, v167__h)
	v178 = int32(1)
	goto L8
L10:
	;
	v29 = v8 + v19
	v31 = v8
	v33 = int32(0)
	goto L11
L11:
	;
	if base.Ui32(v29) <= base.Ui32(v31) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v145) < base.Ui32(v29) {
		goto L9
	} else {
		goto L39
	}
L13:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if base.Ui32((v39-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v60 = int32(208)
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = v31 + int32(1)
	if base.Ui32(v29) <= base.Ui32(v62) {
		v78 = v62
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if base.Ui32((v39-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v60 = int32(169)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(5)) < base.Ui32((v39-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v60 = int32(201)
	goto L14
L18:
	;
	if base.Ui32(v29) <= base.Ui32(v78) {
		goto L9
	} else {
		goto L24
	}
L19:
	;
	v65 = v62
	goto L20
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v71 != int32(45) {
		v78 = v65
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v78 = v29
	goto L18
L22:
	;
	v75 = v65 + int32(1)
	if v75 != v29 {
		v65 = v75
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if base.Ui32((v87-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v108 = int32(208)
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v113 = v108 + (v87 + (v39+v60)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v33)), 0, 1))) = uint8(v113)
	v116 = v78 + int32(1)
	if v33 != int32(15) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if base.Ui32((v87-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v108 = int32(169)
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(int32(5)) < base.Ui32((v87-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v108 = int32(201)
	goto L25
L29:
	;
	if base.Ui32(v29) <= base.Ui32(v116) {
		v134 = v116
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v145 = v116
	goto L31
L31:
	;
	goto L12
L32:
	;
	v141 = v33 + int32(1)
	if v141 != int32(16) {
		v31 = v134
		v33 = v141
		goto L11
	} else {
		goto L38
	}
L33:
	;
	v121 = v116
	goto L34
L34:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v127 != int32(45) {
		v134 = v121
		goto L32
	} else {
		goto L36
	}
L35:
	;
	v134 = v29
	goto L32
L36:
	;
	v131 = v121 + int32(1)
	if v131 != v29 {
		v121 = v131
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v145 = v134
	goto L31
L39:
	;
	v152 = int32(0)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
	if base.Ui32(v153&(v152-v155)) < base.Ui32(int32(128)) {
		v178 = v152
		goto L8
	} else {
		goto L40
	}
L40:
	;
	goto L9
L41:
	;
	v337 = v336
	goto L1
L42:
	;
	goto L41
L43:
	;
	v325, v325__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v180, int32(0), v325, v325__h)
	v336 = int32(1)
	goto L42
L44:
	;
	v187 = l1 + l2
	v189 = l1
	v191 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v187) <= base.Ui32(v189) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v303) < base.Ui32(v187) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if base.Ui32((v197-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v218 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v220 = v189 + int32(1)
	if base.Ui32(v187) <= base.Ui32(v220) {
		v236 = v220
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v197-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v218 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v197-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v218 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v187) <= base.Ui32(v236) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v223 = v220
	goto L54
L54:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	if v229 != int32(45) {
		v236 = v223
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v236 = v187
	goto L52
L56:
	;
	v233 = v223 + int32(1)
	if v233 != v187 {
		v223 = v233
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	if base.Ui32((v245-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v266 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v271 = v266 + (v245 + (v197+v218)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v191)), 0, 1))) = uint8(v271)
	v274 = v236 + int32(1)
	if v191 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v245-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v266 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v245-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v266 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v187) <= base.Ui32(v274) {
		v292 = v274
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v303 = v274
	goto L65
L65:
	;
	goto L46
L66:
	;
	v299 = v191 + int32(1)
	if v299 != int32(16) {
		v189 = v292
		v191 = v299
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v279 = v274
	goto L68
L68:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	if v285 != int32(45) {
		v292 = v279
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v292 = v187
	goto L66
L70:
	;
	v289 = v279 + int32(1)
	if v289 != v187 {
		v279 = v289
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v303 = v292
	goto L65
L73:
	;
	v310 = int32(0)
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 6, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 1))))
	if base.Ui32(v311&(v310-v313)) < base.Ui32(int32(128)) {
		v336 = v310
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
L75:
	;
	m.G0 = v8 + int32(560)
	return v351
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v40 = v17
			m.G0 = v7 + int32(32)
			return v40
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(100))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v40 = v17
				} else {
					v30 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16936752)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = int32(16937624)
					base.Simd_p_fx200(m, v7, v30)
					v40 = v30
				}
				m.G0 = v7 + int32(32)
				return v40
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	v3 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
	if v3&int32(1) != 0 {
		return int32(27751132)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27751144))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(27751132)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
				F___cxa_guard_release(m, int32(27751144))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(27751132)
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 == int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 876, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int64(0)
		} else {
			return int64(0)
		}
	} else {
		return int64(0)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt11get_mm_leafEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	v7 = int32(0)
	v10 = m.G0
	v11 = F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v91 = v7
			return v91
		} else {
			v15 = F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m, l5, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if l4 != int32(1) {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v19 != 0 {
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
						v25 = base.B2i32(v20&v21 != int32(0))
					} else {
						v25 = v7
					}
					v26 = int32(18561072)
					if v15 < int32(0) {
						v91 = v26
						return v91
					} else {
						if v25 != 0 {
							v91 = v26
							return v91
						} else {
							if v15 == int32(0) {
								v41 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									v91 = v41
									return v91
								}
							} else {
								if l4 == int32(0) {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v47 = F_alloc_root(m, v45, int32(64))
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v55 = int32(0)
										if v47 == v55 {
											v91 = v55
											return v91
										} else {
											v58 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))) = uint8(v58)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v58)
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 8))) = int64(4294967299)
											v68 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 8))) = v68
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 8))) = v68
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = l0
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = int64(4294967297)
											v77 = int32(18561072)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v77
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v77
											v81 = int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v81)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))) = uint8(base.B2i32(v65 != v58))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4))) = int32(0)
											return v47
										}
									}
								} else {
									return int32(0)
								}
							}
						}
					}
				} else {
					if v15 < int32(0) {
						return int32(18561072)
					} else {
						if v15 != 0 {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
							v47 = F_alloc_root(m, v45, int32(64))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v55 = int32(0)
								if v47 == v55 {
									v91 = v55
									return v91
								} else {
									v58 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))) = uint8(v58)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v58)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 8))) = int64(4294967299)
									v68 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 8))) = v68
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 8))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = l0
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = int64(4294967297)
									v77 = int32(18561072)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v77
									v81 = int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v81)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))) = uint8(base.B2i32(v65 != v58))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4))) = int32(0)
									return v47
								}
							}
						} else {
							v41 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v91 = v41
								return v91
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt12store_binaryEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	if l2 == int32(4) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v12
		v52 = int32(0)
		m.G0 = v7 + int32(528)
		return v52
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v7+int32(4), v17, int32(512))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 524, 4))) = int32(18521900)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 520, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 516, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16060348)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v26 == v17 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 484, 4)))
			if v30 == int32(0) {
				F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(0)
					v52 = int32(1)
					m.G0 = v7 + int32(528)
					return v52
				}
			} else {
				v33 = int32(1)
				F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v38 == int32(0) {
						v52 = v33
					} else {
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v43 = v41 | v42
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
						v52 = v33
					}
					m.G0 = v7 + int32(528)
					return v52
				}
			}
		} else {
			v33 = int32(1)
			F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v38 == int32(0) {
					v52 = v33
				} else {
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v43 = v41 | v42
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
					v52 = v33
				}
				m.G0 = v7 + int32(528)
				return v52
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 444, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != int32(18521900) {
			v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v88 = v72
				m.G0 = v7 + int32(32)
				return v88
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v88 = v72
						m.G0 = v7 + int32(32)
						return v88
					}
				} else {
					v26 = F___dynamic_cast(m, v19, int32(16952276), int32(16952344), int32(0))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 == int32(0) {
							v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v88 = v72
								m.G0 = v7 + int32(32)
								return v88
							}
						} else {
							v30 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v30
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 2))) = uint16(v30)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = int64(21474836480)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(26)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4)))
							v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l0, v7+int32(8))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
								if v56 == int32(1) {
									v59 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v59)
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
									F_my_free(m, v61)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
								v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v45, v46, int32(18521900))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									v52 = int32(m.ExcTag)
									v53 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v56 == int32(1) {
										v59 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v59)
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v61)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v52)
												m.ExcVals[0] = uint64(v53)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v74 != int32(1) {
										v88 = v50
										m.G0 = v7 + int32(32)
										return v88
									} else {
										v77 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v77)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v79)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v88 = v50
											m.G0 = v7 + int32(32)
											return v88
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt7val_strEP6StringS5_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v13) <= base.Ui32(int32(15)) {
		v20 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v31 = int32(0)
				m.G0 = v6 + int32(16)
				return v31
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v28 = F__ZNK5Inet49to_stringEPcm(m, v6+int32(12), v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v28
					v31 = l1
					m.G0 = v6 + int32(16)
					return v31
				}
			}
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v28 = F__ZNK5Inet49to_stringEPcm(m, v6+int32(12), v27)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v28
			v31 = l1
			m.G0 = v6 + int32(16)
			return v31
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE12cmp_item_fbt11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v6, l1, int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v9)
		base.Simd_p_fx197(m, v6, l0)
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE13Item_copy_fbtD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16923024)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE14Item_cache_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v44 = v3
			m.G0 = v8 + int32(32)
			return v44
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if v18 != int32(16) {
				v44 = v3
				m.G0 = v8 + int32(32)
				return v44
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v22 = int32(0)
				v23, v23__h = base.Simd_p_v128_load(m, v21, v22)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v22)
				base.Simd_p_v128_store(m, v8, int32(8), v23, v23__h)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v30) <= base.Ui32(int32(39)) {
					v36 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(40))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							v44 = v3
							m.G0 = v8 + int32(32)
							return v44
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v41 = F__ZNK5Inet69to_stringEPcm(m, v8+int32(8), v40)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41
								v44 = l1
								m.G0 = v8 + int32(32)
								return v44
							}
						}
					}
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v41 = F__ZNK5Inet69to_stringEPcm(m, v8+int32(8), v40)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41
						v44 = l1
						m.G0 = v8 + int32(32)
						return v44
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v44 = v3
					m.G0 = v8 + int32(32)
					return v44
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					if v18 != int32(16) {
						v44 = v3
						m.G0 = v8 + int32(32)
						return v44
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v22 = int32(0)
						v23, v23__h = base.Simd_p_v128_load(m, v21, v22)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v22)
						base.Simd_p_v128_store(m, v8, int32(8), v23, v23__h)
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if base.Ui32(v30) <= base.Ui32(int32(39)) {
							v36 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(40))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								if v36 != 0 {
									v44 = v3
									m.G0 = v8 + int32(32)
									return v44
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v41 = F__ZNK5Inet69to_stringEPcm(m, v8+int32(8), v40)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41
										v44 = l1
										m.G0 = v8 + int32(32)
										return v44
									}
								}
							}
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v41 = F__ZNK5Inet69to_stringEPcm(m, v8+int32(8), v40)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41
								v44 = l1
								m.G0 = v8 + int32(32)
								return v44
							}
						}
					}
				}
			} else {
				v44 = v3
				m.G0 = v8 + int32(32)
				return v44
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE6in_fbt13value_to_itemEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.Simd_p_fx198(m, v4, l1, l2)
	return
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt12store_binaryEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	if l2 == int32(16) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v12 = int32(0)
		base.Simd_p_fx0(m, l1, v11)
		v55 = v12
		m.G0 = v7 + int32(528)
		return v55
	} else {
		v19 = int32(0)
		base.MemoryFill(m, v7+int32(4), v19, int32(512))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 524, 4))) = int32(18521900)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 520, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 516, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16060348)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v28 == v19 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 484, 4)))
			if v32 == int32(0) {
				F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v51, v51__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v50, int32(0), v51, v51__h)
					v55 = int32(1)
					m.G0 = v7 + int32(528)
					return v55
				}
			} else {
				v35 = int32(1)
				F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v40 == int32(0) {
						v55 = v35
					} else {
						v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v45 = v43 | v44
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v45)
						v55 = v35
					}
					m.G0 = v7 + int32(528)
					return v55
				}
			}
		} else {
			v35 = int32(1)
			F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v7)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v40 == int32(0) {
					v55 = v35
				} else {
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v45 = v43 | v44
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v45)
					v55 = v35
				}
				m.G0 = v7 + int32(528)
				return v55
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt12store_nativeERK6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = int32(0)
	base.Simd_p_fx0(m, v4, v3)
	return v5
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6, int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16060452)
	F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v19, v19__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v18, int32(0), v19, v19__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
