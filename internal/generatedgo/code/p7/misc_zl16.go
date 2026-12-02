package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l3 == int32(0) {
		m.G0 = v8 + int32(16)
		return
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 1))))
		if v12&int32(128) != 0 {
			m.G0 = v8 + int32(16)
			return
		} else {
			v21 = l3
			v22 = l3 - int32(1)
			for {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
				if v24 != int32(47) {
				} else {
					v30 = v21
					v21 = v21 + int32(1)
					v22 = v30
					continue
				}
				if v24 != 0 {
					v30 = v22
					v21 = v21 + int32(1)
					v22 = v30
					continue
				} else {
					break
				}
				break
			}
			v33 = int32(32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v33)
			v38 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v42 = F__ZN6String6appendEPKcm(m, l1, v40, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return
				} else {
					v46 = F__ZN6String6appendEPKcm(m, l1, int32(8909462), int32(12))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						v48 = F__ZN6String23append_for_single_quoteEPKcm(m, l1, l3, v22-l3+int32(1))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							v50 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v50)
							v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return
							} else {
								m.G0 = v8 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL16digest_to_binaryPKcmPhPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v292 int32
	_ = v292
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v356 int32
	_ = v356
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v567 int32
	_ = v567
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v596 int32
	_ = v596
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v625 int32
	_ = v625
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	if l1 != int32(71) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v8 + int32(48)
	return v646
L2:
	;
	v646 = int32(1)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(52)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v41)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v45 = v43 - int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v45)
	v52 = l2 + int32(2)
	v66 = l0 + int32(27)
	goto L16
L4:
	;
	v33 = int32(0)
	F_my_printf_error(m, int32(1372), int32(8456710), v33, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v12) < base.Ui32(int32(52)) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v15 != int32(80) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if base.Ui32((v18-int32(52))&int32(255)) < base.Ui32(int32(252)) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v25 != int32(58) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v28 == int32(58) {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L4
L11:
	;
	return int32(0)
L12:
	;
	goto L2
L13:
	;
	if v331 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L14:
	;
	if base.Ui32(v66) <= base.Ui32(v274) {
		v321 = v279
		goto L70
	} else {
		goto L71
	}
L16:
	;
	goto L17
L17:
	;
	v75 = l0 + int32(3)
	v77 = v52
	goto L21
L18:
	;
	v274 = v66
	v276 = v77
	v279 = v263
	goto L14
L19:
	;
	v274 = v240 + int32(1)
	v276 = v77
	v279 = v95
	goto L14
L20:
	;
	v274 = v232
	v276 = v233
	v279 = int32(0)
	goto L14
L21:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16004896, 1))))
	if v88 == int32(-2) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v232 = v178 + int32(1)
	v233 = v225
	goto L20
L23:
	;
	v92 = v75 + int32(1)
	if v92 != v66 {
		v75 = v92
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v95 = int32(1)
	if v88 < int32(0) {
		v274 = v75
		v276 = v77
		v279 = v95
		goto L14
	} else {
		goto L27
	}
L26:
	;
	v263 = int32(0)
	goto L18
L27:
	;
	v99 = v75 + int32(1)
	if base.Ui32(v66) <= base.Ui32(v99) {
		v240 = v75
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v106 = v99
	goto L29
L29:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16004896, 1))))
	if v118 == int32(-2) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v118 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v122 = v106 + int32(1)
	if v66 != v122 {
		v106 = v122
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v263 = v95
	goto L18
L35:
	;
	v274 = v106
	v276 = v77
	v279 = v95
	goto L14
L36:
	;
	goto L37
L37:
	;
	v127 = v106 + int32(1)
	if base.Ui32(v66) <= base.Ui32(v127) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v274 = v106 + int32(1)
	v276 = v77
	v279 = v95
	goto L14
L39:
	;
	goto L40
L40:
	;
	v135 = v127
	goto L41
L41:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16004896, 1))))
	if v148 == int32(-2) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v158 = v118<<(uint(int32(6))%32) + v88<<(uint(int32(12))%32)
	v159 = int32(0)
	v160 = base.B2i32(v148 < v159)
	if v160 == v159 {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v152 = v135 + int32(1)
	if v66 != v152 {
		v135 = v152
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v263 = v95
	goto L18
L47:
	;
	v171 = v135 + int32(1)
	if base.Ui32(v66) <= base.Ui32(v171) {
		v240 = v135
		goto L19
	} else {
		goto L52
	}
L48:
	;
	v168 = v148 + v158
	v169 = int32(-1)
	goto L47
L49:
	;
	goto L50
L50:
	;
	if v147 != int32(61) {
		v274 = v135
		v276 = v77
		v279 = v95
		goto L14
	} else {
		goto L51
	}
L51:
	;
	v168 = v158
	v169 = int32(-2)
	goto L47
L52:
	;
	v178 = v171
	goto L53
L53:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16004896, 1))))
	if v190 == int32(-2) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v197 = v178 + int32(1)
	v199 = v168 << (uint(int32(6)) % 32)
	if int32(0) <= v190 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	v194 = v178 + int32(1)
	if v66 != v194 {
		v178 = v194
		goto L53
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	goto L54
L58:
	;
	v263 = v95
	goto L18
L59:
	;
	if base.Ui32(v197) < base.Ui32(v66) {
		v75 = v197
		v77 = v225
		goto L21
	} else {
		goto L69
	}
L60:
	;
	v216 = v190 + v199
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))) = uint8(v216)
	v219 = int32(base.Ui32(v216) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))) = uint8(v219)
	v222 = int32(base.Ui32(v216) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v222)
	v225 = v77 + int32(3)
	goto L59
L61:
	;
	if v160 == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if v189 != int32(61) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v274 = v178
	v276 = v77
	v279 = v95
	goto L14
L65:
	;
	v274 = v178
	v276 = v77
	v279 = v95
	goto L14
L66:
	;
	goto L67
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 1))) = uint8(v199)
	v208 = int32(base.Ui32(v168) >> (uint(int32(2)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))) = uint8(v208)
	v211 = int32(base.Ui32(v168) >> (uint(int32(10)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v211)
	goto L68
L68:
	;
	v232 = v197
	v233 = v77 + v169 + int32(3)
	goto L20
L69:
	;
	goto L22
L70:
	;
	goto L79
L71:
	;
	v292 = v274
	goto L72
L72:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16004896, 1))))
	if v305 != int32(254) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v321 = v279
	goto L70
L74:
	;
	v321 = int32(1)
	goto L70
L75:
	;
	goto L76
L76:
	;
	v310 = v292 + int32(1)
	if v310 != v66 {
		v292 = v310
		goto L72
	} else {
		goto L77
	}
L77:
	;
	goto L73
L79:
	;
	goto L80
L80:
	;
	if v321 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v331 = int32(-1)
	goto L83
L82:
	;
	v331 = v276 - v52
	goto L83
L83:
	;
	goto L13
L84:
	;
	v336 = int32(0)
	F_my_printf_error(m, int32(1372), int32(8691315), v336, v336)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L11
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v340 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 43, 1))) = uint8(v340)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 67, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 39, 4))) = v342
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = v344
	v346 = int32(44)
	base.Simd_p_fx689(m, l0, v8)
	v356 = l2 + int32(20)
	v370 = v8 + v346
	goto L91
L87:
	;
	goto L2
L88:
	;
	if int32(0) <= v635 {
		v646 = int32(0)
		goto L1
	} else {
		goto L159
	}
L89:
	;
	if base.Ui32(v370) <= base.Ui32(v578) {
		v625 = v583
		goto L145
	} else {
		goto L146
	}
L91:
	;
	goto L92
L92:
	;
	v379 = v8
	v381 = v356
	goto L96
L93:
	;
	v578 = v370
	v580 = v381
	v583 = v567
	goto L89
L94:
	;
	v578 = v544 + int32(1)
	v580 = v381
	v583 = v399
	goto L89
L95:
	;
	v578 = v536
	v580 = v537
	v583 = int32(0)
	goto L89
L96:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
	v392 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 16004896, 1))))
	if v392 == int32(-2) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v536 = v482 + int32(1)
	v537 = v529
	goto L95
L98:
	;
	v396 = v379 + int32(1)
	if v396 != v370 {
		v379 = v396
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v399 = int32(1)
	if v392 < int32(0) {
		v578 = v379
		v580 = v381
		v583 = v399
		goto L89
	} else {
		goto L102
	}
L101:
	;
	v567 = int32(0)
	goto L93
L102:
	;
	v403 = v379 + int32(1)
	if base.Ui32(v370) <= base.Ui32(v403) {
		v544 = v379
		goto L94
	} else {
		goto L103
	}
L103:
	;
	v410 = v403
	goto L104
L104:
	;
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
	v422 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 16004896, 1))))
	if v422 == int32(-2) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v422 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v426 = v410 + int32(1)
	if v370 != v426 {
		v410 = v426
		goto L104
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	goto L105
L109:
	;
	v567 = v399
	goto L93
L110:
	;
	v578 = v410
	v580 = v381
	v583 = v399
	goto L89
L111:
	;
	goto L112
L112:
	;
	v431 = v410 + int32(1)
	if base.Ui32(v370) <= base.Ui32(v431) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v578 = v410 + int32(1)
	v580 = v381
	v583 = v399
	goto L89
L114:
	;
	goto L115
L115:
	;
	v439 = v431
	goto L116
L116:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	v452 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 16004896, 1))))
	if v452 == int32(-2) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v462 = v422<<(uint(int32(6))%32) + v392<<(uint(int32(12))%32)
	v463 = int32(0)
	v464 = base.B2i32(v452 < v463)
	if v464 == v463 {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v456 = v439 + int32(1)
	if v370 != v456 {
		v439 = v456
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v567 = v399
	goto L93
L122:
	;
	v475 = v439 + int32(1)
	if base.Ui32(v370) <= base.Ui32(v475) {
		v544 = v439
		goto L94
	} else {
		goto L127
	}
L123:
	;
	v472 = v452 + v462
	v473 = int32(-1)
	goto L122
L124:
	;
	goto L125
L125:
	;
	if v451 != int32(61) {
		v578 = v439
		v580 = v381
		v583 = v399
		goto L89
	} else {
		goto L126
	}
L126:
	;
	v472 = v462
	v473 = int32(-2)
	goto L122
L127:
	;
	v482 = v475
	goto L128
L128:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	v494 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16004896, 1))))
	if v494 == int32(-2) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v501 = v482 + int32(1)
	v503 = v472 << (uint(int32(6)) % 32)
	if int32(0) <= v494 {
		goto L136
	} else {
		goto L137
	}
L130:
	;
	v498 = v482 + int32(1)
	if v370 != v498 {
		v482 = v498
		goto L128
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	goto L129
L133:
	;
	v567 = v399
	goto L93
L134:
	;
	if base.Ui32(v501) < base.Ui32(v370) {
		v379 = v501
		v381 = v529
		goto L96
	} else {
		goto L144
	}
L135:
	;
	v520 = v494 + v503
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 2, 1))) = uint8(v520)
	v523 = int32(base.Ui32(v520) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 1))) = uint8(v523)
	v526 = int32(base.Ui32(v520) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v526)
	v529 = v381 + int32(3)
	goto L134
L136:
	;
	if v464 == int32(0) {
		goto L135
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if v493 != int32(61) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v578 = v482
	v580 = v381
	v583 = v399
	goto L89
L140:
	;
	v578 = v482
	v580 = v381
	v583 = v399
	goto L89
L141:
	;
	goto L142
L142:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 2, 1))) = uint8(v503)
	v512 = int32(base.Ui32(v472) >> (uint(int32(2)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 1))) = uint8(v512)
	v515 = int32(base.Ui32(v472) >> (uint(int32(10)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v515)
	goto L143
L143:
	;
	v536 = v501
	v537 = v381 + v473 + int32(3)
	goto L95
L144:
	;
	goto L97
L145:
	;
	goto L154
L146:
	;
	v596 = v578
	goto L147
L147:
	;
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 16004896, 1))))
	if v609 != int32(254) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v625 = v583
	goto L145
L149:
	;
	v625 = int32(1)
	goto L145
L150:
	;
	goto L151
L151:
	;
	v614 = v596 + int32(1)
	if v614 != v370 {
		v596 = v614
		goto L147
	} else {
		goto L152
	}
L152:
	;
	goto L148
L154:
	;
	goto L155
L155:
	;
	if v625 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v635 = int32(-1)
	goto L158
L157:
	;
	v635 = v580 - v356
	goto L158
L158:
	;
	goto L88
L159:
	;
	v640 = int32(0)
	F_my_printf_error(m, int32(1372), int32(8691269), v640, v640)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L11
	} else {
		goto L160
	}
L160:
	;
	goto L2
}
func F__ZL16fts_select_indexPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if int32(1)<<(uint(v11)%32)&int32(285749250) != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v78
L2:
	;
	v51 = F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m, l0, l1, l2)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L11
	} else {
		goto L14
	}
L3:
	;
	v23 = int32(0)
	base.Simd_p_fx328(m, v9)
	goto L8
L4:
	;
	v19 = base.B2i32(base.Ui32(v11) <= base.Ui32(int32(28)))
	goto L6
L5:
	;
	v19 = v4
	goto L6
L6:
	;
	if v19 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	switch v11 - int32(95) {
	case 0, 2:
		goto L3
	default:
		goto L2
	}
L8:
	;
	v32 = int32(0)
	if l1 == v32 {
		v78 = v32
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if l2 == int32(0) {
		v78 = v32
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l1+l2)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	m.T0[v45].(func(*base.Module, int32, int32, int32, int32))(m, v9, l0, l1, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v50 = base.I32_rem_u_s(v48, int32(6))
	v78 = v50
	goto L1
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857488, 0, 4)))
	if v54 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v78 = int32(-1)
	goto L1
L16:
	;
	goto L17
L17:
	;
	v59 = v54
	v60 = int32(16857496)
	v64 = v4
	goto L18
L18:
	;
	if v59 == v51 {
		v78 = v64
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v78 = v64
	goto L1
L20:
	;
	if base.Ui32(v51) < base.Ui32(v59) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v78 = v64 - base.B2i32(v64 != int32(0))
	goto L1
L22:
	;
	goto L23
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v72 != 0 {
		v59 = v72
		v60 = v60 + int32(8)
		v64 = v64 + int32(1)
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L19
}
func F__ZL16get_xid_hash_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + v5 + int32(8)
	return l0 + int32(4)
}
func F__ZL16rr_from_tempfileP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	goto L2
L1:
	;
	return v42
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(v13+v14) <= base.Ui32(v16) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if v33 == int32(0) {
		v42 = v33
		goto L1
	} else {
		goto L16
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v33 = F__ZN7handler10ha_rnd_posEPhS0_(m, v30, v31, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L11
	} else {
		goto L14
	}
L5:
	;
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v22 = F__my_b_read(m, v12, v11, v14)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	base.MemoryCopy(m, v11, v13, v14)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v19 + v14
	goto L4
L11:
	;
	return int32(0)
L12:
	;
	if v22 == int32(0) {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v42 = int32(-1)
	goto L1
L14:
	;
	if v33 == int32(120) {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	goto L3
L16:
	;
	v39 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v33)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	return v39
}
func F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 float32
	_ = v152
	var v153 int32
	_ = v153
	var v154 float32
	_ = v154
	var v155 float32
	_ = v155
	var v156 float32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v177 int32
	_ = v177
	var v201 int32
	_ = v201
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v230 int64
	_ = v230
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int64
	_ = v269
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v311 int64
	_ = v311
	var v347 float32
	_ = v347
	var v408 int32
	_ = v408
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v463 int32
	_ = v463
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 float32
	_ = v488
	var v490 float32
	_ = v490
	var v491 float32
	_ = v491
	var v494 float32
	_ = v494
	var v495 int32
	_ = v495
	var v510 int32
	_ = v510
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v545 float32
	_ = v545
	var v546 float32
	_ = v546
	var v547 float32
	_ = v547
	var v548 float32
	_ = v548
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566, v566__h uint64
	_, _ = v566, v566__h
	var v567 int32
	_ = v567
	var v591 int32
	_ = v591
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v595, v595__h uint64
	_, _ = v595, v595__h
	var v598, v598__h uint64
	_, _ = v598, v598__h
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v609 int64
	_ = v609
	var v620 int64
	_ = v620
	var v627 int32
	_ = v627
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int64
	_ = v661
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v687 int64
	_ = v687
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v703 int64
	_ = v703
	var v739 float32
	_ = v739
	var v765 float32
	_ = v765
	var v767 int32
	_ = v767
	var v771 float32
	_ = v771
	var v772 float32
	_ = v772
	var v776 int32
	_ = v776
	var v780, v780__h uint64
	_, _ = v780, v780__h
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v809, v809__h uint64
	_, _ = v809, v809__h
	var v811 int32
	_ = v811
	var v815, v815__h uint64
	_, _ = v815, v815__h
	var v818 int32
	_ = v818
	var v821, v821__h uint64
	_, _ = v821, v821__h
	var v826, v826__h uint64
	_, _ = v826, v826__h
	var v830, v830__h uint64
	_, _ = v830, v830__h
	var v832 int32
	_ = v832
	var v836 float32
	_ = v836
	var v842 float32
	_ = v842
	var v844 float32
	_ = v844
	var v845 float32
	_ = v845
	var v851 float32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v861 int32
	_ = v861
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869, v869__h uint64
	_, _ = v869, v869__h
	var v894 int32
	_ = v894
	var v895, v895__h uint64
	_, _ = v895, v895__h
	var v898, v898__h uint64
	_, _ = v898, v898__h
	var v901, v901__h uint64
	_, _ = v901, v901__h
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v912 int64
	_ = v912
	var v922 int32
	_ = v922
	var v923 int64
	_ = v923
	var v952 int32
	_ = v952
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v964 int64
	_ = v964
	var v987 int64
	_ = v987
	var v988 int64
	_ = v988
	var v990 int64
	_ = v990
	var v991 int32
	_ = v991
	var v996 int32
	_ = v996
	var v1006 int64
	_ = v1006
	var v1043 float32
	_ = v1043
	var v1064 float32
	_ = v1064
	var v1065 float32
	_ = v1065
	var v1067 float32
	_ = v1067
	var v1069 float64
	_ = v1069
	var v1075 int64
	_ = v1075
	var v1077 int64
	_ = v1077
	var v1079 float64
	_ = v1079
	var v1080 float64
	_ = v1080
	var v1082 float64
	_ = v1082
	var v1085 float64
	_ = v1085
	var v1127 float32
	_ = v1127
	var v1160 float32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1180 int32
	_ = v1180
	var v1192 int32
	_ = v1192
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1238 int32
	_ = v1238
	var v1275 int32
	_ = v1275
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1281 float32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1283 float32
	_ = v1283
	var v1284 float32
	_ = v1284
	var v1285 float32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1297 int32
	_ = v1297
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305, v1305__h uint64
	_, _ = v1305, v1305__h
	var v1306 int32
	_ = v1306
	var v1330 int32
	_ = v1330
	var v1331, v1331__h uint64
	_, _ = v1331, v1331__h
	var v1334, v1334__h uint64
	_, _ = v1334, v1334__h
	var v1337, v1337__h uint64
	_, _ = v1337, v1337__h
	var v1338 int32
	_ = v1338
	var v1343 int32
	_ = v1343
	var v1348 int64
	_ = v1348
	var v1359 int64
	_ = v1359
	var v1365 int32
	_ = v1365
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1400 int64
	_ = v1400
	var v1423 int64
	_ = v1423
	var v1424 int64
	_ = v1424
	var v1426 int64
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1432 int32
	_ = v1432
	var v1442 int64
	_ = v1442
	var v1478 float32
	_ = v1478
	var v1539 int32
	_ = v1539
	var v1561 int32
	_ = v1561
	var v1574 int32
	_ = v1574
	var v1575 int64
	_ = v1575
	var v1581 int32
	_ = v1581
	var v1589 int32
	_ = v1589
	var v1596 int32
	_ = v1596
	var v1610 int32
	_ = v1610
	var v1626 int32
	_ = v1626
	var v1632 int32
	_ = v1632
	v6 = int32(0)
	v33 = m.G0
	v35 = v33 - int32(48)
	m.G0 = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v6
	goto L2
L1:
	;
	goto L136
L2:
	;
	v42 = int32(0)
	v48 = F_init_queue(m, v35+int32(12), int32(10000), v42, v42, int32(12210), v42, v42, v42)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		v1561 = v35
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v1574 = int32(m.ExcTag)
	v1575 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1561
	goto L130
L5:
	;
	if v48 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v50 = m.G1
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
	goto L9
L7:
	;
	goto L8
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4)))
	v61 = l4 << (uint(int32(2)) % 32)
	if base.Ui32(v61) <= base.Ui32(int32(4096)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v54 = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v54
	v1596 = v54
	v1610 = v35
	goto L1
L10:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v79 = v75 + v76<<(uint(int32(3))%32)
	v91 = v6
	goto L15
L11:
	;
	v68 = v35 - (v61+int32(15))&int32(-16)
	m.G0 = v68
	v73 = v68
	v74 = v68
	goto L10
L12:
	;
	goto L13
L13:
	;
	v71 = F_my_malloc(m, v61, int32(65552))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		v1561 = v35
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v73 = v35
	v74 = v71
	goto L10
L15:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(v91) < base.Ui32(v112) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v134 != 0 {
		goto L115
	} else {
		goto L116
	}
L18:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v91<<(uint(int32(2))%32))), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	if v119 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if l3 != 0 {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 36, 4)))
	v127 = F__ZN7handler10ha_rnd_posEPhS0_(m, v123, v124, v118+int32(14))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L28
L24:
	;
	if v127 != 0 {
		v1596 = v127
		v1610 = v73
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v129 = F__ZN11FVectorNode16load_from_recordEP5TABLE(m, v118, v122)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L26
	}
L26:
	;
	if v129 != 0 {
		v1596 = v129
		v1610 = v73
		goto L1
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	v134 = F_alloc_root(m, v59, int32(8))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v73
	F__ZSt9terminatev(m)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L32
	}
L31:
	;
	goto L17
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	goto L36
L34:
	;
	goto L35
L35:
	;
	v441 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v441
	v445 = l0 + int32(16)
	v463 = v441
	goto L56
L36:
	;
	v143 = F_alloc_root(m, v59, int32(8))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v143 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v73
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v152 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v154 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	v155 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v156 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 460, 4)))
	switch v161 {
	case 0:
		v347 = float32(0)
		goto L44
	case 1:
		v223 = int32(0)
		v230 = int64(0)
		goto L46
	default:
		goto L47
	}
L42:
	;
	goto L43
L43:
	;
	F_queue_insert(m, v35+int32(12), v143)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L55
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = l3
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = base.F32_sub(base.F32_add(v156, v155), base.F32_mul(base.F32_mul(v154, v152), v347))
	goto L43
L45:
	;
	v347 = base.F32_convert_i64_s(v311)
	goto L44
L46:
	;
	v257 = v223<<(uint(int32(1))%32) + int32(12)
	v265 = v153 + v257
	v266 = v257 + v151
	v268 = v161 - v223
	v269 = v230
	goto L52
L47:
	;
	v162 = int32(12)
	v168 = v161 & int32(-2)
	v174 = v151 + v162
	v175 = v153 + v162
	v176, v176__h = 0x0, 0x0
	v177 = v168
	goto L48
L48:
	;
	v201 = int32(0)
	v208, v208__h = base.Simd_p_fx594(m, v174, v175, v176, v176__h)
	v209 = int32(4)
	v214 = v177 - int32(2)
	if v214 != 0 {
		v174 = v174 + v209
		v175 = v175 + v209
		v176, v176__h = v208, v208__h
		v177 = v214
		goto L48
	} else {
		goto L50
	}
L49:
	;
	__sv1, __sv1__h = base.Simd_p_fx62(m, v208, v208__h)
	v219 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
	if v168 == v161 {
		v311 = v219
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v223 = v168
	v230 = v219
	goto L46
L52:
	;
	v292 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))))
	v293 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 2))))
	v295 = v292*v293 + v269
	v296 = int32(2)
	v301 = v268 - int32(1)
	if v301 != 0 {
		v265 = v265 + v296
		v266 = v266 + v296
		v268 = v301
		v269 = v295
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v311 = v295
	goto L45
L54:
	;
	goto L53
L55:
	;
	goto L35
L56:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	if v478 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v1275 = int32(0)
	if base.Ui32(v61) <= base.Ui32(int32(4096)) {
		v1596 = v1275
		v1610 = v73
		goto L1
	} else {
		goto L113
	}
L58:
	;
	goto L57
L59:
	;
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1233 = v1229 + v1230<<(uint(int32(3))%32)
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 4, 4))) = v1234 + int32(1)
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238+v1234<<(uint(int32(2))%32))), 0, 4))) = v495
	goto L56
L60:
	;
	if v463 == int32(0) {
		goto L58
	} else {
		goto L108
	}
L61:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if base.Ui32(l4) <= base.Ui32(v481) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v486 = F_queue_remove(m, v35+int32(12), int32(1))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L63
	}
L63:
	;
	v488 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4)))
	v490 = base.F32_div(v488, float32(1.1))
	v491 = float32(3.8146973e-06)
	if base.F32_gt(v490, v491) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v494 = v490
	goto L66
L65:
	;
	v494 = v491
	goto L66
L66:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v510 = int32(0)
	goto L67
L67:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if base.Ui32(v529) <= base.Ui32(v510) {
		goto L59
	} else {
		goto L69
	}
L68:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if base.Ui32(l4) <= base.Ui32(v1164+v463) {
		goto L56
	} else {
		goto L107
	}
L69:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+v510<<(uint(int32(2))%32))), 0, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 460, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v542 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if base.F32_le(v1160, v494) == int32(0) {
		v510 = v510 + int32(1)
		goto L67
	} else {
		goto L106
	}
L71:
	;
	v545 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4)))
	v546 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4)))
	v547 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	v548 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	switch v539 {
	case 0:
		v739 = float32(0)
		goto L74
	case 1:
		v620 = int64(0)
		v627 = int32(0)
		goto L76
	default:
		goto L77
	}
L72:
	;
	goto L73
L73:
	;
	v765 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542<<(uint(int32(2))%32))), 16853032, 4)))
	v767 = int32(0)
	v771 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4)))
	v772 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4)))
	v776 = v767
	v780, v780__h = 0x0, 0x0
	goto L86
L74:
	;
	v1160 = base.F32_sub(base.F32_add(v548, v547), base.F32_mul(base.F32_mul(v546, v545), v739))
	goto L70
L75:
	;
	v739 = base.F32_convert_i64_s(v703)
	goto L74
L76:
	;
	v645 = v627 << (uint(int32(1)) % 32)
	v647 = int32(12)
	v657 = v537 + v645 + v647
	v658 = v645 + v536 + v647
	v660 = v539 - v627
	v661 = v620
	goto L82
L77:
	;
	v552 = int32(12)
	v558 = v539 & int32(-2)
	v564 = v536 + v552
	v565 = v537 + v552
	v566, v566__h = 0x0, 0x0
	v567 = v558
	goto L78
L78:
	;
	v591 = int32(0)
	v598, v598__h = base.Simd_p_fx594(m, v564, v565, v566, v566__h)
	v599 = int32(4)
	v604 = v567 - int32(2)
	if v604 != 0 {
		v564 = v564 + v599
		v565 = v565 + v599
		v566, v566__h = v598, v598__h
		v567 = v604
		goto L78
	} else {
		goto L80
	}
L79:
	;
	__sv2, __sv2__h = base.Simd_p_fx62(m, v598, v598__h)
	v609 = base.Simd_p_i64x2_extract_lane(__sv2, __sv2__h, int32(0))
	if v539 == v558 {
		v703 = v609
		goto L75
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	v620 = v609
	v627 = v558
	goto L76
L82:
	;
	v684 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 2))))
	v685 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 2))))
	v687 = v684*v685 + v661
	v688 = int32(2)
	v693 = v660 - int32(1)
	if v693 != 0 {
		v657 = v657 + v688
		v658 = v658 + v688
		v660 = v693
		v661 = v687
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v703 = v687
	goto L75
L84:
	;
	goto L83
L85:
	;
	v1160 = v1127
	goto L70
L86:
	;
	v805 = v776 + v536
	v806 = int32(16)
	v808 = int32(0)
	v811 = v776 + v537
	v818 = int32(12)
	v830, v830__h = base.Simd_p_fx839(m, v805, v811, v780, v780__h)
	v832 = v776 + int32(8)
	if v832 != int32(384) {
		v776 = v832
		v780, v780__h = v830, v830__h
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v836 = base.F32_mul(v772, base.F32_neg(v771))
	__sv3, __sv3__h = base.Simd_p_fx62(m, v830, v830__h)
	v842 = base.F32_convert_i64_s(base.Simd_p_i64x2_extract_lane(__sv3, __sv3__h, int32(0)))
	v844 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4)))
	v845 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 4, 4)))
	v851 = base.F32_mul(base.F32_div(base.F32_add(base.F32_mul(v836, v842), base.F32_add(v844, v845)), float32(192)), base.F32_convert_i32_u(v539))
	if base.F32_lt(base.F32_mul(v494, v765), v851) != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L87
L89:
	;
	v1127 = v851
	goto L85
L90:
	;
	goto L91
L91:
	;
	v854 = v539 - int32(192)
	switch v854 {
	case 0:
		v1043 = v842
		goto L92
	case 1:
		v922 = v767
		v923 = int64(0)
		goto L94
	default:
		goto L95
	}
L92:
	;
	v1064 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	v1065 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	v1067 = base.F32_add(base.F32_mul(v836, v1043), base.F32_add(v1064, v1065))
	v1069 = base.F64_promote_f32(base.F32_div(v851, v1067))
	if base.Ui64(base.I64_reinterpret_f64(v1069)<<(uint(int64(1))%64)) <= base.Ui64(int64(-9007199254740993)) {
		goto L103
	} else {
		goto L104
	}
L93:
	;
	v1043 = base.F32_add(v842, base.F32_convert_i64_s(v1006))
	goto L92
L94:
	;
	v952 = v922<<(uint(int32(1))%32) + int32(396)
	v958 = v537 + v952
	v960 = v952 + v536
	v961 = v539 - v922 - int32(192)
	v964 = v923
	goto L100
L95:
	;
	v855 = int32(396)
	v861 = v854 & int32(-2)
	v865 = v536 + v855
	v867 = v537 + v855
	v868 = v861
	v869, v869__h = 0x0, 0x0
	goto L96
L96:
	;
	v894 = int32(0)
	v901, v901__h = base.Simd_p_fx594(m, v865, v867, v869, v869__h)
	v902 = int32(4)
	v907 = v868 - int32(2)
	if v907 != 0 {
		v865 = v865 + v902
		v867 = v867 + v902
		v868 = v907
		v869, v869__h = v901, v901__h
		goto L96
	} else {
		goto L98
	}
L97:
	;
	__sv4, __sv4__h = base.Simd_p_fx62(m, v901, v901__h)
	v912 = base.Simd_p_i64x2_extract_lane(__sv4, __sv4__h, int32(0))
	if v861 == v854 {
		v1006 = v912
		goto L93
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	v922 = v861
	v923 = v912
	goto L94
L100:
	;
	v987 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 0, 2))))
	v988 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 0, 2))))
	v990 = v987*v988 + v964
	v991 = int32(2)
	v996 = v961 - int32(1)
	if v996 != 0 {
		v958 = v958 + v991
		v960 = v960 + v991
		v961 = v996
		v964 = v990
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v1006 = v990
	goto L93
L102:
	;
	goto L101
L103:
	;
	v1075 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 8)))
	v1077 = v1075 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 8))) = v1077
	v1079 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 24, 8)))
	v1080 = base.F64_sub(v1069, v1079)
	v1082 = base.F64_div(v1080, base.F64_convert_i64_u(v1077))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 24, 8))) = base.F64_add(v1079, v1082)
	v1085 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 32, 8))) = base.F64_add(v1085, base.F64_mul(base.F64_mul(v1080, v1082), base.F64_convert_i64_u(v1075)))
	goto L105
L104:
	;
	goto L105
L105:
	;
	v1127 = v1067
	goto L85
L106:
	;
	goto L68
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v463<<(uint(int32(2))%32))), 0, 4))) = v486
	v463 = v463 + int32(1)
	goto L56
L108:
	;
	v1180 = v74
	v1192 = v463
	goto L109
L109:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if base.Ui32(l4) <= base.Ui32(v1207) {
		goto L58
	} else {
		goto L111
	}
L110:
	;
	goto L58
L111:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 4)))
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1215 = v1211 + v1212<<(uint(int32(3))%32)
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 4, 4)))
	v1217 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 4, 4))) = v1216 + v1217
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220+v1216<<(uint(int32(2))%32))), 0, 4))) = v1210
	v1228 = v1192 - v1217
	if v1228 != 0 {
		v1180 = v1180 + int32(4)
		v1192 = v1228
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	F_my_free(m, v74)
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L114
	}
L114:
	;
	v1596 = v1275
	v1610 = v73
	goto L1
L115:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1281 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 8, 4)))
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v1283 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 8, 4)))
	v1284 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 4)))
	v1285 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4)))
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 460, 4)))
	switch v1290 {
	case 0:
		v1478 = float32(0)
		goto L118
	case 1:
		v1359 = int64(0)
		v1365 = int32(0)
		goto L120
	default:
		goto L121
	}
L116:
	;
	goto L117
L117:
	;
	F_queue_insert(m, v35+int32(12), v134)
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		v1561 = v73
		goto L4
	} else {
		goto L129
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v118
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = base.F32_sub(base.F32_add(v1285, v1284), base.F32_mul(base.F32_mul(v1283, v1281), v1478))
	goto L117
L119:
	;
	v1478 = base.F32_convert_i64_s(v1442)
	goto L118
L120:
	;
	v1384 = v1365 << (uint(int32(1)) % 32)
	v1386 = int32(12)
	v1396 = v1282 + v1384 + v1386
	v1397 = v1384 + v1280 + v1386
	v1399 = v1290 - v1365
	v1400 = v1359
	goto L126
L121:
	;
	v1291 = int32(12)
	v1297 = v1290 & int32(-2)
	v1303 = v1280 + v1291
	v1304 = v1282 + v1291
	v1305, v1305__h = 0x0, 0x0
	v1306 = v1297
	goto L122
L122:
	;
	v1330 = int32(0)
	v1337, v1337__h = base.Simd_p_fx594(m, v1303, v1304, v1305, v1305__h)
	v1338 = int32(4)
	v1343 = v1306 - int32(2)
	if v1343 != 0 {
		v1303 = v1303 + v1338
		v1304 = v1304 + v1338
		v1305, v1305__h = v1337, v1337__h
		v1306 = v1343
		goto L122
	} else {
		goto L124
	}
L123:
	;
	__sv5, __sv5__h = base.Simd_p_fx62(m, v1337, v1337__h)
	v1348 = base.Simd_p_i64x2_extract_lane(__sv5, __sv5__h, int32(0))
	if v1297 == v1290 {
		v1442 = v1348
		goto L119
	} else {
		goto L125
	}
L124:
	;
	goto L123
L125:
	;
	v1359 = v1348
	v1365 = v1297
	goto L120
L126:
	;
	v1423 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 2))))
	v1424 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 2))))
	v1426 = v1423*v1424 + v1400
	v1427 = int32(2)
	v1432 = v1399 - int32(1)
	if v1432 != 0 {
		v1396 = v1396 + v1427
		v1397 = v1397 + v1427
		v1399 = v1432
		v1400 = v1426
		goto L126
	} else {
		goto L128
	}
L127:
	;
	v1442 = v1426
	goto L119
L128:
	;
	goto L127
L129:
	;
	v91 = v91 + int32(1)
	goto L15
L130:
	;
	F_delete_queue(m, v35+int32(12))
	mBase = m.M
	v1581 = m.ExcPending
	if v1581 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	{
		m.ExcTag = uint32(v1574)
		m.ExcVals[0] = uint64(v1575)
		m.ExcPending = 1
	}
	goto L134
L132:
	;
	m.ExcPending = 0
	m.G0 = v1561
	F__ZSt9terminatev(m)
	mBase = m.M
	v1589 = m.ExcPending
	if v1589 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	return int32(0)
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	F_delete_queue(m, v35+int32(12))
	mBase = m.M
	v1626 = m.ExcPending
	if v1626 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	m.G0 = v35 + int32(48)
	return v1596
L138:
	;
	m.ExcPending = 0
	m.G0 = v1610
	F__ZSt9terminatev(m)
	mBase = m.M
	v1632 = m.ExcPending
	if v1632 != 0 {
		goto L134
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
}
