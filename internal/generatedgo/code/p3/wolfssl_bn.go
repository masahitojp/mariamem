package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_div_word(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int64
	_ = v13
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v67 int32
	_ = v67
	var v72 int64
	_ = v72
	var v79 int32
	_ = v79
	var v81 int64
	_ = v81
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v121 int64
	_ = v121
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v171 int64
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v292 int64
	_ = v292
	var v296 int32
	_ = v296
	var v299 int64
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v348 int64
	_ = v348
	var v355 int32
	_ = v355
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v395 int64
	_ = v395
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v456 int32
	_ = v456
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v494 int64
	_ = v494
	var v495 int32
	_ = v495
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v526 int64
	_ = v526
	var v535 int32
	_ = v535
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v574 int32
	_ = v574
	var v577 int64
	_ = v577
	var v586 int32
	_ = v586
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int64
	_ = v618
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v661 int32
	_ = v661
	var v672 int32
	_ = v672
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v724 int64
	_ = v724
	var v729 int64
	_ = v729
	var v732 int64
	_ = v732
	var v733 int64
	_ = v733
	var v736 int64
	_ = v736
	var v740 int64
	_ = v740
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v754 int32
	_ = v754
	var v758 int64
	_ = v758
	var v766 int64
	_ = v766
	var v770 int64
	_ = v770
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int64
	_ = v788
	var v793 int32
	_ = v793
	var v795 int64
	_ = v795
	var v799 int64
	_ = v799
	var v801 int64
	_ = v801
	var v803 int64
	_ = v803
	var v808 int64
	_ = v808
	var v809 int64
	_ = v809
	var v812 int64
	_ = v812
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v828 int32
	_ = v828
	var v832 int64
	_ = v832
	var v838 int32
	_ = v838
	var v843 int64
	_ = v843
	var v847 int64
	_ = v847
	var v865 int32
	_ = v865
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v888 int32
	_ = v888
	var v898 int32
	_ = v898
	var v905 int32
	_ = v905
	var v937 int32
	_ = v937
	var v978 int32
	_ = v978
	var v1009 int32
	_ = v1009
	var v1013 int32
	_ = v1013
	v3 = int32(0)
	if l0 == v3 {
		v1013 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v1013
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		v1013 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = int32(0)
	v13 = int64(0)
	v24 = base.B2i32(v6 != v9) & base.B2i32(l1 != v9)
	if v24 == v9 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v1013 = base.B2i32(v1009 == int32(0))
	goto L1
L5:
	;
	switch l1 - int32(3) {
	case 0:
		goto L17
	default:
		goto L15
	case 7:
		goto L16
	}
L6:
	;
	if v24 != 0 {
		goto L5
	} else {
		goto L10
	}
L7:
	;
	if v6 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v29) <= base.Ui32(v30) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v1009 = int32(-98)
	goto L4
L10:
	;
	v1009 = int32(-98)
	goto L4
L11:
	;
	v1009 = int32(0)
	goto L4
L12:
	;
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v978)
	goto L11
L13:
	;
	if v6 == int32(0) {
		goto L11
	} else {
		goto L138
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v937
	goto L13
L15:
	;
	if base.Ui32(l1) <= base.Ui32(int32(65535)) {
		goto L77
	} else {
		goto L78
	}
L16:
	;
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v6 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L17:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v6 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if v36 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	if v36 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L21:
	;
	v130 = int64(32)
	v132 = v121&int64(4294967295) + int64(base.Ui64(v121)>>(uint(v130)%64))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v132*int64(1431655765))>>(uint(v130)%64))*int64(4294967293)+v132)+int32(15988886))), 0, 1))))
	v937 = v143
	goto L14
L22:
	;
	v121 = v13
	goto L21
L23:
	;
	goto L24
L24:
	;
	if v36 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v95 = v36 - v79
	v98 = v79<<(uint(int32(2))%32) + v6 + int32(8)
	v101 = v81
	goto L33
L26:
	;
	v79 = v9
	v81 = v13
	goto L25
L27:
	;
	goto L28
L28:
	;
	v46 = v36 & int32(65534)
	v48 = v46
	v51 = v6 + int32(8)
	v58, v58__h = 0x0, 0x0
	goto L29
L29:
	;
	v62, v62__h = base.Simd_p_v128_load32x2_u(m, v51, int32(0))
	v63, v63__h = base.Simd_p_i64x2_add(v58, v58__h, v62, v62__h)
	v67 = v48 - int32(2)
	if v67 != 0 {
		v48 = v67
		v51 = v51 + int32(8)
		v58, v58__h = v63, v63__h
		goto L29
	} else {
		goto L31
	}
L30:
	;
	__sv1, __sv1__h = base.Simd_p_fx62(m, v63, v63__h)
	v72 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
	if v46 == v36 {
		v121 = v72
		goto L21
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v79 = v46
	v81 = v72
	goto L25
L33:
	;
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))))
	v109 = v101 + v108
	v113 = v95 - int32(1)
	if v113 != 0 {
		v95 = v113
		v98 = v98 + int32(4)
		v101 = v109
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v121 = v109
	goto L21
L35:
	;
	goto L34
L36:
	;
	goto L49
L37:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v233)
	goto L36
L38:
	;
	v233 = int32(0)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v156 = v36<<(uint(int32(2))%32) + int32(4)
	v159 = int32(0)
	v160 = v36 + int32(1)
	goto L41
L41:
	;
	v169 = v156 + v6
	v171 = int64(32)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v181 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v159)<<(uint(v171)%64)|base.I64_extend_i32_u(v174))*int64(1431655765)) >> (uint(v171) % 64)))
	v184 = v174 + v181*int32(-3)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(15988880))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v181 + v187
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(15988886))), 0, 1))))
	v195 = int32(1)
	v196 = v160 - v195
	if base.Ui32(v195) < base.Ui32(v196) {
		v156 = v156 - int32(4)
		v159 = v192
		v160 = v196
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v199)
	if v199 == int32(0) {
		goto L36
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v209 = v199
	v213 = v199<<(uint(int32(2))%32) + v6 + int32(4)
	goto L45
L45:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v222 != 0 {
		v233 = v209
		goto L37
	} else {
		goto L47
	}
L46:
	;
	v233 = int32(0)
	goto L37
L47:
	;
	if base.B2i32(v209 < int32(2)) == int32(0) {
		v209 = v209 - int32(1)
		v213 = v213 - int32(4)
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	goto L12
L50:
	;
	if v261 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if v261 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L53:
	;
	v937 = int32(0)
	goto L14
L54:
	;
	goto L55
L55:
	;
	v267 = int32(0)
	if v261 != int32(1) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v278 = v6 + v261<<(uint(int32(2))%32)
	v281 = v267
	v282 = v261 & int32(65534)
	v283 = v261
	goto L59
L57:
	;
	v337 = v267
	v339 = v261
	goto L58
L58:
	;
	v348 = int64(32)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339<<(uint(int32(2))%32)+v6+int32(4))), 0, 4)))
	v367 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v337)<<(uint(v348)%64)|base.I64_extend_i32_u(v355))*int64(429496729))>>(uint(v348)%64)))*int32(-10)+v355, int32(10))
	v937 = v367
	goto L14
L59:
	;
	v292 = int64(32)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(4))), 0, 4)))
	v299 = int64(429496729)
	v304 = int32(-10)
	v307 = int32(10)
	v308 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v281)<<(uint(v292)%64)|base.I64_extend_i32_u(v296))*v299)>>(uint(v292)%64)))*v304+v296, v307)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v324 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v308)<<(uint(v292)%64)|base.I64_extend_i32_u(v312))*v299)>>(uint(v292)%64)))*v304+v312, v307)
	v327 = int32(2)
	v328 = v283 - v327
	v330 = v282 - v327
	if v330 != 0 {
		v278 = v278 - int32(8)
		v281 = v324
		v282 = v330
		v283 = v328
		goto L59
	} else {
		goto L61
	}
L60:
	;
	if v261&int32(1) == int32(0) {
		v937 = v324
		goto L14
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v337 = v324
	v339 = v328
	goto L58
L63:
	;
	goto L76
L64:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v456)
	goto L63
L65:
	;
	v456 = int32(0)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v380 = v261<<(uint(int32(2))%32) + int32(4)
	v383 = int32(0)
	v384 = v261 + int32(1)
	goto L68
L68:
	;
	v393 = v380 + v6
	v395 = int64(32)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v405 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v383)<<(uint(v395)%64)|base.I64_extend_i32_u(v398))*int64(429496729)) >> (uint(v395) % 64)))
	v408 = v405*int32(-10) + v398
	v409 = int32(10)
	v410 = base.I32_div_u_s(v408, v409)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v410 + v405
	v418 = int32(1)
	v419 = v384 - v418
	if base.Ui32(v418) < base.Ui32(v419) {
		v380 = v380 - int32(4)
		v383 = v408 - v410*v409
		v384 = v419
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v422)
	if v422 == int32(0) {
		goto L63
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v432 = v422
	v436 = v422<<(uint(int32(2))%32) + v6 + int32(4)
	goto L72
L72:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v445 != 0 {
		v456 = v432
		goto L64
	} else {
		goto L74
	}
L73:
	;
	v456 = int32(0)
	goto L64
L74:
	;
	if base.B2i32(v432 < int32(2)) == int32(0) {
		v432 = v432 - int32(1)
		v436 = v436 - int32(4)
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	goto L12
L77:
	;
	v487 = base.I32_div_u_s(int32(-1), l1)
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v6 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v700 != 0 {
		goto L109
	} else {
		goto L110
	}
L80:
	;
	if v488 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if v488 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L83:
	;
	v937 = int32(0)
	goto L14
L84:
	;
	goto L85
L85:
	;
	v494 = base.I64_extend_i32_u(v487)
	v495 = int32(0)
	if v488 != int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v509 = v495
	v510 = v6 + v488<<(uint(int32(2))%32)
	v511 = v488 & int32(65534)
	v513 = v488
	goto L89
L87:
	;
	v559 = v495
	v563 = v488
	goto L88
L88:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563<<(uint(int32(2))%32)+v6+int32(4))), 0, 4)))
	v577 = int64(32)
	v586 = base.I32_rem_u_s(v574-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v574)|base.I64_extend_i32_u(v559)<<(uint(v577)%64))*v494)>>(uint(v577)%64))), l1)
	v937 = v586
	goto L14
L89:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+int32(4))), 0, 4)))
	v526 = int64(32)
	v535 = base.I32_rem_u_s(v523-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v523)|base.I64_extend_i32_u(v509)<<(uint(v526)%64))*v494)>>(uint(v526)%64))), l1)
	v546 = base.I32_rem_u_s(v519-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v519)|base.I64_extend_i32_u(v535)<<(uint(v526)%64))*v494)>>(uint(v526)%64))), l1)
	v549 = int32(2)
	v550 = v513 - v549
	v552 = v511 - v549
	if v552 != 0 {
		v509 = v546
		v510 = v510 - int32(8)
		v511 = v552
		v513 = v550
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v488&int32(1) == int32(0) {
		v937 = v546
		goto L14
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	v559 = v546
	v563 = v550
	goto L88
L93:
	;
	goto L106
L94:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v672)
	goto L93
L95:
	;
	v672 = int32(0)
	goto L94
L96:
	;
	goto L97
L97:
	;
	v603 = int32(0)
	v604 = v488<<(uint(int32(2))%32) + int32(4)
	v605 = v488 + int32(1)
	goto L98
L98:
	;
	v613 = v6 + v604
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4)))
	v618 = int64(32)
	v624 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v615)|base.I64_extend_i32_u(v603)<<(uint(v618)%64))*base.I64_extend_i32_u(v487)) >> (uint(v618) % 64)))
	v626 = v615 - l1*v624
	v627 = base.I32_div_u_s(v626, l1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v627 + v624
	v634 = int32(1)
	v635 = v605 - v634
	if base.Ui32(v634) < base.Ui32(v635) {
		v603 = v626 - l1*v627
		v604 = v604 - int32(4)
		v605 = v635
		goto L98
	} else {
		goto L100
	}
L99:
	;
	v638 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v638)
	if v638 == int32(0) {
		goto L93
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	v648 = v638
	v652 = v638<<(uint(int32(2))%32) + v6 + int32(4)
	goto L102
L102:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	if v661 != 0 {
		v672 = v648
		goto L94
	} else {
		goto L104
	}
L103:
	;
	v672 = int32(0)
	goto L94
L104:
	;
	if base.B2i32(v648 < int32(2)) == int32(0) {
		v648 = v648 - int32(1)
		v652 = v652 - int32(4)
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	goto L12
L107:
	;
	goto L13
L108:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v905)
	goto L107
L109:
	;
	v702 = v6 + int32(8)
	v704 = v700 - int32(1)
	v705 = base.I64_extend_i32_u(l1)
	if v6 != 0 {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	goto L111
L111:
	;
	v898 = int32(0)
	if v6 == v898 {
		goto L107
	} else {
		goto L136
	}
L112:
	;
	v865 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v865)
	if v865 == int32(0) {
		goto L107
	} else {
		goto L131
	}
L113:
	;
	v838 = v828 << (uint(int32(2)) % 32)
	v843 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v702)), 0, 4))))
	v847 = base.I64_div_u_s(v843|v832<<(uint(int64(32))%64), v705)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+(v6+int32(8)))), 0, 4))) = uint32(v847)
	goto L112
L114:
	;
	v777 = v6 + v700<<(uint(int32(2))%32)
	v780 = v777
	v783 = v777
	v784 = v704
	v785 = v700 & int32(65534)
	v788 = v13
	goto L127
L115:
	;
	if v704 != 0 {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	if v704 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v828 = v704
	v832 = v13
	goto L113
L119:
	;
	v766 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v754<<(uint(int32(2))%32))), 0, 4))))
	v770 = base.I64_rem_u_s(v766|v758<<(uint(int64(32))%64), v705)
	goto L107
L120:
	;
	v754 = v704
	v758 = v13
	goto L119
L121:
	;
	goto L122
L122:
	;
	v716 = v700 & int32(65534)
	v719 = v6 + v700<<(uint(int32(2))%32)
	v720 = v704
	v724 = v13
	goto L123
L123:
	;
	v729 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))))
	v732 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(4))), 0, 4))))
	v733 = int64(32)
	v736 = base.I64_rem_u_s(v732|v724<<(uint(v733)%64), v705)
	v740 = base.I64_rem_u_s(v729|v736<<(uint(v733)%64), v705)
	v743 = int32(2)
	v744 = v720 - v743
	v746 = v716 - v743
	if v746 != 0 {
		v716 = v746
		v719 = v719 - int32(8)
		v720 = v744
		v724 = v740
		goto L123
	} else {
		goto L125
	}
L124:
	;
	if v700&int32(1) == int32(0) {
		goto L107
	} else {
		goto L126
	}
L125:
	;
	goto L124
L126:
	;
	v754 = v744
	v758 = v740
	goto L119
L127:
	;
	v793 = int32(4)
	v795 = int64(32)
	v799 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783+v793)), 0, 4))))
	v801 = base.I64_div_u_s(v788<<(uint(v795)%64)|v799, v705)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+v793)), 0, 4))) = uint32(v801)
	v803 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 4))))
	v808 = v803 | (v799-v705*v801)<<(uint(v795)%64)
	v809 = base.I64_div_u_s(v808, v705)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4))) = uint32(v809)
	v812 = v808 - v705*v809
	v813 = int32(8)
	v817 = int32(2)
	v818 = v784 - v817
	v820 = v785 - v817
	if v820 != 0 {
		v780 = v780 - v813
		v783 = v783 - v813
		v784 = v818
		v785 = v820
		v788 = v812
		goto L127
	} else {
		goto L129
	}
L128:
	;
	if v700&int32(1) == int32(0) {
		goto L112
	} else {
		goto L130
	}
L129:
	;
	goto L128
L130:
	;
	v828 = v818
	v832 = v812
	goto L113
L131:
	;
	v875 = v865<<(uint(int32(2))%32) + v6 + int32(4)
	v878 = v865
	goto L132
L132:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 4)))
	if v888 != 0 {
		v905 = v878
		goto L108
	} else {
		goto L134
	}
L133:
	;
	v905 = int32(0)
	goto L108
L134:
	;
	if base.B2i32(v878 < int32(2)) == int32(0) {
		v875 = v875 - int32(4)
		v878 = v878 - int32(1)
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	v905 = v898
	goto L108
L138:
	;
	goto L12
}
func F_wolfSSL_BN_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v4 = m.ExcPending
		if v4 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_BN_generate_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v7 {
		v72 = v7
		m.G0 = v10 + int32(16)
		return v72
	} else {
		if l2 == int32(1) {
			v72 = v7
			m.G0 = v10 + int32(16)
			return v72
		} else {
			if l3 != 0 {
				v72 = v7
				m.G0 = v10 + int32(16)
				return v72
			} else {
				if l4 != 0 {
					v72 = v7
					m.G0 = v10 + int32(16)
					return v72
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v16 == int32(0) {
						v72 = v7
						m.G0 = v10 + int32(16)
						return v72
					} else {
						v19 = F_wc_InitRng(m, v10)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							if v19 == int32(0) {
								v57 = v10
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v62 = base.I32_div_s(l1+int32(7), int32(8))
								v64 = F_sp_rand_prime(m, v58, v62, v57, int32(0))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v67 = base.B2i32(v64 == int32(0))
									if v19 != 0 {
										v72 = v67
										m.G0 = v10 + int32(16)
										return v72
									} else {
										v68 = F_wc_FreeRng(m, v57)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											v72 = v67
											m.G0 = v10 + int32(16)
											return v72
										}
									}
								}
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v29 != 0 {
									v57 = int32(18995684)
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v62 = base.I32_div_s(l1+int32(7), int32(8))
									v64 = F_sp_rand_prime(m, v58, v62, v57, int32(0))
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v67 = base.B2i32(v64 == int32(0))
										if v19 != 0 {
											v72 = v67
											m.G0 = v10 + int32(16)
											return v72
										} else {
											v68 = F_wc_FreeRng(m, v57)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												v72 = v67
												m.G0 = v10 + int32(16)
												return v72
											}
										}
									}
								} else {
									v33 = F___pthread_mutex_lock(m, int32(18995844))
									mBase = m.M
									if v33 != 0 {
										v34 = int32(-106)
									} else {
										v34 = int32(0)
									}
									if v34 == int32(0) {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
										if v38 != 0 {
											v48 = F___pthread_mutex_unlock(m, int32(18995844))
											mBase = m.M
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
											if v51 == int32(0) {
												v72 = v7
												m.G0 = v10 + int32(16)
												return v72
											} else {
												v57 = int32(18995684)
												v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v62 = base.I32_div_s(l1+int32(7), int32(8))
												v64 = F_sp_rand_prime(m, v58, v62, v57, int32(0))
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													return int32(0)
												} else {
													v67 = base.B2i32(v64 == int32(0))
													if v19 != 0 {
														v72 = v67
														m.G0 = v10 + int32(16)
														return v72
													} else {
														v68 = F_wc_FreeRng(m, v57)
														mBase = m.M
														v69 = m.ExcPending
														if v69 != 0 {
															return int32(0)
														} else {
															v72 = v67
															m.G0 = v10 + int32(16)
															return v72
														}
													}
												}
											}
										} else {
											v40 = F_wc_InitRng(m, int32(18995684))
											mBase = m.M
											v41 = m.ExcPending
											if v41 != 0 {
												return int32(0)
											} else {
												if v40 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
												}
												v48 = F___pthread_mutex_unlock(m, int32(18995844))
												mBase = m.M
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
												if v51 == int32(0) {
													v72 = v7
													m.G0 = v10 + int32(16)
													return v72
												} else {
													v57 = int32(18995684)
													v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v62 = base.I32_div_s(l1+int32(7), int32(8))
													v64 = F_sp_rand_prime(m, v58, v62, v57, int32(0))
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														return int32(0)
													} else {
														v67 = base.B2i32(v64 == int32(0))
														if v19 != 0 {
															v72 = v67
															m.G0 = v10 + int32(16)
															return v72
														} else {
															v68 = F_wc_FreeRng(m, v57)
															mBase = m.M
															v69 = m.ExcPending
															if v69 != 0 {
																return int32(0)
															} else {
																v72 = v67
																m.G0 = v10 + int32(16)
																return v72
															}
														}
													}
												}
											}
										}
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
										if v51 == int32(0) {
											v72 = v7
											m.G0 = v10 + int32(16)
											return v72
										} else {
											v57 = int32(18995684)
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v62 = base.I32_div_s(l1+int32(7), int32(8))
											v64 = F_sp_rand_prime(m, v58, v62, v57, int32(0))
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												return int32(0)
											} else {
												v67 = base.B2i32(v64 == int32(0))
												if v19 != 0 {
													v72 = v67
													m.G0 = v10 + int32(16)
													return v72
												} else {
													v68 = F_wc_FreeRng(m, v57)
													mBase = m.M
													v69 = m.ExcPending
													if v69 != 0 {
														return int32(0)
													} else {
														v72 = v67
														m.G0 = v10 + int32(16)
														return v72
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
		}
	}
}
func F_wolfSSL_BN_mod_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	v6 = int32(0)
	if l0 == v6 {
		v125 = v6
	} else {
		if l1 == int32(0) {
			v125 = v6
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v11 == int32(0) {
				v125 = v6
			} else {
				if l2 == int32(0) {
					v125 = v6
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v16 == int32(0) {
						v125 = v6
					} else {
						if l3 == int32(0) {
							v125 = v6
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if v21 == int32(0) {
								v125 = v6
							} else {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v24 == int32(0) {
									v125 = v6
								} else {
									v31 = int32(-98)
									if v16 == int32(0) {
										v115 = v31
									} else {
										if v21 == int32(0) {
											v115 = v31
										} else {
											if v24 == int32(0) {
												v115 = v31
											} else {
												if v11 == int32(0) {
													v115 = v31
												} else {
													v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
													if base.Ui32(int32(512)) < base.Ui32(v40) {
														v115 = v31
													} else {
														v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
														if base.Ui32(int32(512)) < base.Ui32(v43) {
															v115 = v31
														} else {
															v46 = m.G0
															v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
															v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
															if base.Ui32(v49) < base.Ui32(v48) {
																v51 = v48
															} else {
																v51 = v49
															}
															v53 = v51 + int32(1)
															v55 = v53 & int32(65535)
															v56 = int32(2)
															if base.Ui32(v55) < base.Ui32(v56) {
																v60 = int32(3)
															} else {
																v60 = v55 + v56
															}
															v67 = v46 - (v60<<(uint(int32(2))%32)+int32(15))&int32(1048560)
															m.G0 = v67
															if base.Ui32(int32(513)) < base.Ui32(v55) {
																m.G0 = v46
																v113 = int32(-98)
															} else {
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v53)
																v74 = F_sp_add(m, v16, v21, v67)
																mBase = m.M
																if v74 != 0 {
																	v109 = v74
																	m.G0 = v46
																	v113 = v109
																} else {
																	if v24 == int32(0) {
																		m.G0 = v46
																		v113 = int32(-98)
																	} else {
																		if v11 == int32(0) {
																			m.G0 = v46
																			v113 = int32(-98)
																		} else {
																			v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
																			if v24 == v11 {
																				if base.Ui32(int32(512)) < base.Ui32(v83&int32(65535)) {
																					v109 = int32(-98)
																				} else {
																					v107 = F__sp_mod(m, v67, v24, v11)
																					mBase = m.M
																					v109 = v107
																				}
																				m.G0 = v46
																				v113 = v109
																			} else {
																				if base.Ui32(int32(512)) < base.Ui32(v83&int32(65535)) {
																					if base.Ui32(int32(512)) < base.Ui32(v83&int32(65535)) {
																						v109 = int32(-98)
																					} else {
																						v107 = F__sp_mod(m, v67, v24, v11)
																						mBase = m.M
																						v109 = v107
																					}
																					m.G0 = v46
																					v113 = v109
																				} else {
																					v90 = F_sp_div_2(m, v67, v24, int32(0), v11)
																					mBase = m.M
																					if v90 != 0 {
																						v109 = v90
																						m.G0 = v46
																						v113 = v109
																					} else {
																						v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
																						if v91 == int32(0) {
																							m.G0 = v46
																							v113 = int32(0)
																						} else {
																							v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))))
																							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))))
																							if v97 == v98 {
																								v109 = int32(0)
																								m.G0 = v46
																								v113 = v109
																							} else {
																								v100 = F_sp_add(m, v11, v24, v11)
																								mBase = m.M
																								m.G0 = v46
																								v113 = v100
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
															v115 = v113
														}
													}
												}
											}
										}
									}
									v125 = base.B2i32(v115 == int32(0))
								}
							}
						}
					}
				}
			}
		}
	}
	return v125
}
func F_wolfSSL_BN_mul_word(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	v3 = int32(0)
	if l0 == v3 {
		v127 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v127
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		v127 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = int32(0)
	v15 = int32(-98)
	if v6 == v9 {
		v121 = v15
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v127 = base.B2i32(v121 == int32(0))
	goto L1
L5:
	;
	goto L4
L6:
	;
	if v6 == int32(0) {
		v121 = v15
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v21) < base.Ui32(v20) {
		v121 = v15
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v20 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if l1 != 0 {
		goto L27
	} else {
		goto L28
	}
L10:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v95)
	v108 = v98
	goto L9
L11:
	;
	v25 = int32(0)
	v95 = v25
	v98 = v25
	goto L10
L12:
	;
	goto L13
L13:
	;
	v32 = int32(8)
	v33 = v9
	v34 = int64(0)
	goto L14
L14:
	;
	v38 = v6 + v32
	v40 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))))
	v42 = v40*base.I64_extend_i32_u(l1) + v34
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = uint32(v42)
	v45 = v32 + int32(4)
	v47 = int64(base.Ui64(v42) >> (uint(int64(32)) % 64))
	v49 = v33 + int32(1)
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v49) < base.Ui32(v50) {
		v32 = v45
		v33 = v49
		v34 = v47
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v52 = int32(0)
	if v47 == int64(0) {
		v61 = v49
		v62 = v52
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v61)
	v65 = v61 & int32(65535)
	if v65 == int32(0) {
		v108 = v62
		goto L9
	} else {
		goto L22
	}
L18:
	;
	if v49 == v21 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = v49
	v62 = int32(-98)
	goto L17
L20:
	;
	goto L21
L21:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v45)), 0, 4))) = uint32(v47)
	v61 = v33 + int32(2)
	v62 = v52
	goto L17
L22:
	;
	v76 = v65
	v77 = v65<<(uint(int32(2))%32) + v6 + int32(4)
	goto L23
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v82 != 0 {
		v95 = v76
		v98 = v62
		goto L10
	} else {
		goto L25
	}
L24:
	;
	v95 = int32(0)
	v98 = v62
	goto L10
L25:
	;
	if base.B2i32(v76 < int32(2)) == int32(0) {
		v76 = v76 - int32(1)
		v77 = v77 - int32(4)
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))))
	v113 = v111
	goto L29
L28:
	;
	v113 = int32(0)
	goto L29
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v113)
	v121 = v108
	goto L5
}
func F_wolfSSL_BN_num_bits(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v2 = int32(0)
	if l0 == v2 {
		v67 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v67
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 == int32(0) {
		v67 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v5 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v67 = v65
	goto L1
L5:
	;
	v65 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
	if v14 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v65 = int32(0)
	goto L4
L9:
	;
	goto L10
L10:
	;
	v27 = v14<<(uint(int32(2))%32) + v5 + int32(4)
	v29 = v14 << (uint(int32(5)) % 32)
	v30 = v14 + int32(1)
	goto L12
L11:
	;
	if base.Ui32(v31) <= base.Ui32(int32(65535)) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v31 != 0 {
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v65 = int32(0)
	goto L4
L14:
	;
	v37 = v30 - int32(1)
	if int32(2) <= v37 {
		v27 = v27 - int32(4)
		v29 = v29 - int32(32)
		v30 = v37
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v65 = v29 - base.I32_clz(v31)
	goto L4
L17:
	;
	goto L18
L18:
	;
	if int32(0) <= v31 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v48 = v31
	v49 = v29
	goto L22
L20:
	;
	v59 = v29
	goto L21
L21:
	;
	v65 = v59
	goto L4
L22:
	;
	v51 = int32(1)
	v52 = v49 - v51
	v54 = v48 << (uint(v51) % 32)
	if int32(0) <= v54 {
		v48 = v54
		v49 = v52
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v59 = v52
	goto L21
L24:
	;
	goto L23
}
func F_wolfSSL_BN_set_bit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v3 = int32(0)
	if l0 == v3 {
		v80 = v3
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v6 == int32(0) {
			v80 = v3
		} else {
			v14 = int32(-98)
			if v6 == int32(0) {
				v65 = v14
				v76 = v65
			} else {
				if l1 < int32(0) {
					v65 = v14
					v76 = v65
				} else {
					v20 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
					v22 = v20 & int32(65535)
					v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
					if base.Ui32(v23) <= base.Ui32(v22) {
						v65 = v14
						v76 = v65
					} else {
						v26 = l1 & int32(31)
						v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
						if base.Ui32(v22) < base.Ui32(v27) {
							v31 = v6 + v22<<(uint(int32(2))%32)
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v32 | int32(1)<<(uint(v26)%32)
							v76 = int32(0)
						} else {
							v43 = (v22-v27)<<(uint(int32(2))%32) + int32(4)
							if v43 != 0 {
								base.MemoryFill(m, v6+v27<<(uint(int32(2))%32)+int32(8), int32(0), v43)
							} else {
							}
							v51 = int32(1)
							v52 = v20 + v51
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v52)
							v56 = v6 + v22<<(uint(int32(2))%32)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57 | v51<<(uint(v26)%32)
							v65 = int32(0)
							v76 = v65
						}
					}
				}
			}
			v80 = base.B2i32(v76 == int32(0))
		}
	}
	return v80
}
