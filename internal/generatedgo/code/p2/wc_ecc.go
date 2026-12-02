package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_check_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v790 int32
	_ = v790
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v810 int32
	_ = v810
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v830 int32
	_ = v830
	var v837 int32
	_ = v837
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v865 int32
	_ = v865
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v922 int32
	_ = v922
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	v2 = int32(0)
	v9, v9__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(640)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v14, int32(16), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v2
	base.Simd_p_v128_store(m, v14, v2, v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v14 + int32(48)
	if l0 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(640)
	return v1028
L2:
	;
	v1028 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))))
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v38 = F_wc_ecc_curve_load(m, v36, v14, int32(15))
	mBase = m.M
	if v38 != 0 {
		v949 = v38
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2084, 2))))
	if v34 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v1028 = int32(-215)
	goto L1
L8:
	;
	if v14 != 0 {
		goto L318
	} else {
		goto L319
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v40 = int32(-217)
	v42 = l0 + int32(24)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v42 == v43 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v131 != int32(-1) {
		v949 = v40
		goto L8
	} else {
		goto L36
	}
L11:
	;
	v131 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v51 = int32(-1)
	if v42 == int32(0) {
		v120 = v51
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v131 = v120
	goto L10
L15:
	;
	if v43 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v131 = int32(1)
	goto L10
L17:
	;
	goto L18
L18:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
	if base.Ui32(v58) < base.Ui32(v57) {
		v120 = v51
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v60 = int32(1)
	if base.Ui32(v57) < base.Ui32(v58) {
		v120 = v60
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if base.Ui32(v63) < base.Ui32(v62) {
		v108 = v60
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v57 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L22:
	;
	if base.Ui32(v62) < base.Ui32(v63) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v108 = int32(-1)
	goto L21
L24:
	;
	v66 = int32(0)
	if v62 == v66 {
		v108 = v66
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v74 = v62<<(uint(int32(2))%32) + int32(4)
	v77 = v42 + v74
	v78 = v43 + v74
	v83 = v62 + int32(1)
	goto L26
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if base.Ui32(v85) < base.Ui32(v84) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v108 = v66
	goto L21
L28:
	;
	v108 = int32(1)
	goto L21
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v84) < base.Ui32(v85) {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v89 = int32(4)
	v94 = v83 - int32(1)
	if int32(2) <= v94 {
		v77 = v77 - v89
		v78 = v78 - v89
		v83 = v94
		goto L26
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	v116 = int32(0) - v108
	goto L35
L34:
	;
	v116 = v108
	goto L35
L35:
	;
	v120 = v116
	goto L14
L36:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v134 == int32(1) {
		v949 = v40
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v138 = l0 + int32(2084)
	if v138 == v43 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v226 != int32(-1) {
		v949 = v40
		goto L8
	} else {
		goto L64
	}
L39:
	;
	v226 = int32(0)
	goto L38
L40:
	;
	goto L41
L41:
	;
	v146 = int32(-1)
	if v138 == int32(0) {
		v215 = v146
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v226 = v215
	goto L38
L43:
	;
	if v43 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v226 = int32(1)
	goto L38
L45:
	;
	goto L46
L46:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
	if base.Ui32(v153) < base.Ui32(v152) {
		v215 = v146
		goto L42
	} else {
		goto L47
	}
L47:
	;
	v155 = int32(1)
	if base.Ui32(v152) < base.Ui32(v153) {
		v215 = v155
		goto L42
	} else {
		goto L48
	}
L48:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))))
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if base.Ui32(v158) < base.Ui32(v157) {
		v203 = v155
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v152 == int32(1) {
		goto L61
	} else {
		goto L62
	}
L50:
	;
	if base.Ui32(v157) < base.Ui32(v158) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v203 = int32(-1)
	goto L49
L52:
	;
	v161 = int32(0)
	if v157 == v161 {
		v203 = v161
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v169 = v157<<(uint(int32(2))%32) + int32(4)
	v172 = v138 + v169
	v173 = v43 + v169
	v178 = v157 + int32(1)
	goto L54
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if base.Ui32(v180) < base.Ui32(v179) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v203 = v161
	goto L49
L56:
	;
	v203 = int32(1)
	goto L49
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(v179) < base.Ui32(v180) {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	v184 = int32(4)
	v189 = v178 - int32(1)
	if int32(2) <= v189 {
		v172 = v172 - v184
		v173 = v173 - v184
		v178 = v189
		goto L54
	} else {
		goto L60
	}
L60:
	;
	goto L55
L61:
	;
	v211 = int32(0) - v203
	goto L63
L62:
	;
	v211 = v203
	goto L63
L63:
	;
	v215 = v211
	goto L42
L64:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
	if v229 == int32(1) {
		v949 = v40
		goto L8
	} else {
		goto L65
	}
L65:
	;
	v232 = int32(0)
	v234 = m.G0
	v236 = v234 - int32(4128)
	m.G0 = v236
	v244 = F_sp_init_multi(m, v236+int32(2064), v236, v232, v232, v232, v232)
	mBase = m.M
	if v244 == v232 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v337 != 0 {
		v949 = v337
		goto L8
	} else {
		goto L96
	}
L67:
	;
	v251 = F_sp_sqr(m, l0+int32(2084), v236+int32(2064))
	mBase = m.M
	if v251 != 0 {
		v328 = v251
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v337 = v244
	goto L69
L69:
	;
	m.G0 = v236 + int32(4128)
	goto L66
L70:
	;
	F_sp_clear(m, v236+int32(2064))
	mBase = m.M
	F_sp_clear(m, v236)
	mBase = m.M
	v337 = v328
	goto L69
L71:
	;
	v252 = F_sp_sqr(m, v42, v236)
	mBase = m.M
	if v252 != 0 {
		v328 = v252
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v253 = F_sp_mod(m, v236, v43, v236)
	mBase = m.M
	if v253 != 0 {
		v328 = v253
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v254 = F_sp_mul(m, v42, v236, v236)
	mBase = m.M
	if v254 != 0 {
		v328 = v254
		goto L70
	} else {
		goto L74
	}
L74:
	;
	v256 = v236 + int32(2064)
	v259 = F_sp_submod(m, v256, v236, v43, v256)
	mBase = m.M
	if v259 != 0 {
		v328 = v259
		goto L70
	} else {
		goto L75
	}
L75:
	;
	v261 = v236 + int32(2064)
	v264 = F_sp_add(m, v261, v42, v261)
	mBase = m.M
	if v264 != 0 {
		v328 = v264
		goto L70
	} else {
		goto L76
	}
L76:
	;
	v266 = v236 + int32(2064)
	v269 = F_sp_add(m, v266, v42, v266)
	mBase = m.M
	if v269 != 0 {
		v328 = v269
		goto L70
	} else {
		goto L77
	}
L77:
	;
	v271 = v236 + int32(2064)
	v274 = F_sp_add(m, v271, v42, v271)
	mBase = m.M
	if v274 != 0 {
		v328 = v274
		goto L70
	} else {
		goto L78
	}
L78:
	;
	v276 = v236 + int32(2064)
	v279 = F_sp_mod(m, v276, v43, v276)
	mBase = m.M
	if v279 != 0 {
		v300 = v279
		goto L79
	} else {
		goto L80
	}
L79:
	;
	if v300 != 0 {
		v328 = v300
		goto L70
	} else {
		goto L86
	}
L80:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 2068, 1))))
	if v280 != int32(1) {
		v300 = v279
		goto L79
	} else {
		goto L81
	}
L81:
	;
	goto L82
L82:
	;
	v289 = v236 + int32(2064)
	v292 = F_sp_add(m, v289, v43, v289)
	mBase = m.M
	if v292 != 0 {
		v300 = v292
		goto L79
	} else {
		goto L84
	}
L83:
	;
	v300 = v292
	goto L79
L84:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 2068, 1))))
	if v293 == int32(1) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	goto L87
L87:
	;
	v308 = F_sp_cmp(m, v236+int32(2064), v43)
	mBase = m.M
	if v308 != int32(-1) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v322 = F_sp_cmp(m, v236+int32(2064), v39)
	mBase = m.M
	if v322 != 0 {
		goto L93
	} else {
		goto L94
	}
L89:
	;
	v312 = v236 + int32(2064)
	v315 = F_sp_sub(m, v312, v43, v312)
	mBase = m.M
	if v315 == int32(0) {
		goto L87
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	v328 = v315
	goto L70
L93:
	;
	v323 = int32(-214)
	goto L95
L94:
	;
	v323 = int32(0)
	goto L95
L95:
	;
	v328 = v323
	goto L70
L96:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v343 = int32(-214)
	if v42 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v43 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L98:
	;
	v401 = int32(0)
	goto L97
L99:
	;
	goto L100
L100:
	;
	v350 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	if v350 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v401 = int32(0)
	goto L97
L102:
	;
	goto L103
L103:
	;
	v363 = v350<<(uint(int32(2))%32) + v42 + int32(4)
	v365 = v350 << (uint(int32(5)) % 32)
	v366 = v350 + int32(1)
	goto L105
L104:
	;
	if base.Ui32(v367) <= base.Ui32(int32(65535)) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	if v367 != 0 {
		goto L104
	} else {
		goto L107
	}
L106:
	;
	v401 = int32(0)
	goto L97
L107:
	;
	v373 = v366 - int32(1)
	if int32(2) <= v373 {
		v363 = v363 - int32(4)
		v365 = v365 - int32(32)
		v366 = v373
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v401 = v365 - base.I32_clz(v367)
	goto L97
L110:
	;
	goto L111
L111:
	;
	if int32(0) <= v367 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v384 = v367
	v385 = v365
	goto L115
L113:
	;
	v395 = v365
	goto L114
L114:
	;
	v401 = v395
	goto L97
L115:
	;
	v387 = int32(1)
	v388 = v385 - v387
	v390 = v384 << (uint(v387) % 32)
	if int32(0) <= v390 {
		v384 = v390
		v385 = v388
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v395 = v388
	goto L114
L117:
	;
	goto L116
L118:
	;
	if v459 < v401 {
		v949 = v343
		goto L8
	} else {
		goto L139
	}
L119:
	;
	v459 = int32(0)
	goto L118
L120:
	;
	goto L121
L121:
	;
	v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if v408 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v459 = int32(0)
	goto L118
L123:
	;
	goto L124
L124:
	;
	v421 = v408<<(uint(int32(2))%32) + v43 + int32(4)
	v423 = v408 << (uint(int32(5)) % 32)
	v424 = v408 + int32(1)
	goto L126
L125:
	;
	if base.Ui32(v425) <= base.Ui32(int32(65535)) {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	if v425 != 0 {
		goto L125
	} else {
		goto L128
	}
L127:
	;
	v459 = int32(0)
	goto L118
L128:
	;
	v431 = v424 - int32(1)
	if int32(2) <= v431 {
		v421 = v421 - int32(4)
		v423 = v423 - int32(32)
		v424 = v431
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v459 = v423 - base.I32_clz(v425)
	goto L118
L131:
	;
	goto L132
L132:
	;
	if int32(0) <= v425 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v442 = v425
	v443 = v423
	goto L136
L134:
	;
	v453 = v423
	goto L135
L135:
	;
	v459 = v453
	goto L118
L136:
	;
	v445 = int32(1)
	v446 = v443 - v445
	v448 = v442 << (uint(v445) % 32)
	if int32(0) <= v448 {
		v442 = v448
		v443 = v446
		goto L136
	} else {
		goto L138
	}
L137:
	;
	v453 = v446
	goto L135
L138:
	;
	goto L137
L139:
	;
	if v138 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v43 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L141:
	;
	v518 = int32(0)
	goto L140
L142:
	;
	goto L143
L143:
	;
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))))
	if v467 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v518 = int32(0)
	goto L140
L145:
	;
	goto L146
L146:
	;
	v480 = v467<<(uint(int32(2))%32) + v138 + int32(4)
	v482 = v467 << (uint(int32(5)) % 32)
	v483 = v467 + int32(1)
	goto L148
L147:
	;
	if base.Ui32(v484) <= base.Ui32(int32(65535)) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	if v484 != 0 {
		goto L147
	} else {
		goto L150
	}
L149:
	;
	v518 = int32(0)
	goto L140
L150:
	;
	v490 = v483 - int32(1)
	if int32(2) <= v490 {
		v480 = v480 - int32(4)
		v482 = v482 - int32(32)
		v483 = v490
		goto L148
	} else {
		goto L151
	}
L151:
	;
	goto L149
L152:
	;
	v518 = v482 - base.I32_clz(v484)
	goto L140
L153:
	;
	goto L154
L154:
	;
	if int32(0) <= v484 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v501 = v484
	v502 = v482
	goto L158
L156:
	;
	v512 = v482
	goto L157
L157:
	;
	v518 = v512
	goto L140
L158:
	;
	v504 = int32(1)
	v505 = v502 - v504
	v507 = v501 << (uint(v504) % 32)
	if int32(0) <= v507 {
		v501 = v507
		v502 = v505
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v512 = v505
	goto L157
L160:
	;
	goto L159
L161:
	;
	if v576 < v518 {
		v949 = v343
		goto L8
	} else {
		goto L182
	}
L162:
	;
	v576 = int32(0)
	goto L161
L163:
	;
	goto L164
L164:
	;
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if v525 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v576 = int32(0)
	goto L161
L166:
	;
	goto L167
L167:
	;
	v538 = v525<<(uint(int32(2))%32) + v43 + int32(4)
	v540 = v525 << (uint(int32(5)) % 32)
	v541 = v525 + int32(1)
	goto L169
L168:
	;
	if base.Ui32(v542) <= base.Ui32(int32(65535)) {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	if v542 != 0 {
		goto L168
	} else {
		goto L171
	}
L170:
	;
	v576 = int32(0)
	goto L161
L171:
	;
	v548 = v541 - int32(1)
	if int32(2) <= v548 {
		v538 = v538 - int32(4)
		v540 = v540 - int32(32)
		v541 = v548
		goto L169
	} else {
		goto L172
	}
L172:
	;
	goto L170
L173:
	;
	v576 = v540 - base.I32_clz(v542)
	goto L161
L174:
	;
	goto L175
L175:
	;
	if int32(0) <= v542 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v559 = v542
	v560 = v540
	goto L179
L177:
	;
	v570 = v540
	goto L178
L178:
	;
	v576 = v570
	goto L161
L179:
	;
	v562 = int32(1)
	v563 = v560 - v562
	v565 = v559 << (uint(v562) % 32)
	if int32(0) <= v565 {
		v559 = v565
		v560 = v563
		goto L179
	} else {
		goto L181
	}
L180:
	;
	v570 = v563
	goto L178
L181:
	;
	goto L180
L182:
	;
	v579 = l0 + int32(4144)
	if v579 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v43 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L184:
	;
	v637 = int32(0)
	goto L183
L185:
	;
	goto L186
L186:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 2))))
	if v586 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v637 = int32(0)
	goto L183
L188:
	;
	goto L189
L189:
	;
	v599 = v586<<(uint(int32(2))%32) + v579 + int32(4)
	v601 = v586 << (uint(int32(5)) % 32)
	v602 = v586 + int32(1)
	goto L191
L190:
	;
	if base.Ui32(v603) <= base.Ui32(int32(65535)) {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	if v603 != 0 {
		goto L190
	} else {
		goto L193
	}
L192:
	;
	v637 = int32(0)
	goto L183
L193:
	;
	v609 = v602 - int32(1)
	if int32(2) <= v609 {
		v599 = v599 - int32(4)
		v601 = v601 - int32(32)
		v602 = v609
		goto L191
	} else {
		goto L194
	}
L194:
	;
	goto L192
L195:
	;
	v637 = v601 - base.I32_clz(v603)
	goto L183
L196:
	;
	goto L197
L197:
	;
	if int32(0) <= v603 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v620 = v603
	v621 = v601
	goto L201
L199:
	;
	v631 = v601
	goto L200
L200:
	;
	v637 = v631
	goto L183
L201:
	;
	v623 = int32(1)
	v624 = v621 - v623
	v626 = v620 << (uint(v623) % 32)
	if int32(0) <= v626 {
		v620 = v626
		v621 = v624
		goto L201
	} else {
		goto L203
	}
L202:
	;
	v631 = v624
	goto L200
L203:
	;
	goto L202
L204:
	;
	if v695 < v637 {
		v949 = v343
		goto L8
	} else {
		goto L225
	}
L205:
	;
	v695 = int32(0)
	goto L204
L206:
	;
	goto L207
L207:
	;
	v644 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if v644 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v695 = int32(0)
	goto L204
L209:
	;
	goto L210
L210:
	;
	v657 = v644<<(uint(int32(2))%32) + v43 + int32(4)
	v659 = v644 << (uint(int32(5)) % 32)
	v660 = v644 + int32(1)
	goto L212
L211:
	;
	if base.Ui32(v661) <= base.Ui32(int32(65535)) {
		goto L216
	} else {
		goto L217
	}
L212:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	if v661 != 0 {
		goto L211
	} else {
		goto L214
	}
L213:
	;
	v695 = int32(0)
	goto L204
L214:
	;
	v667 = v660 - int32(1)
	if int32(2) <= v667 {
		v657 = v657 - int32(4)
		v659 = v659 - int32(32)
		v660 = v667
		goto L212
	} else {
		goto L215
	}
L215:
	;
	goto L213
L216:
	;
	v695 = v659 - base.I32_clz(v661)
	goto L204
L217:
	;
	goto L218
L218:
	;
	if int32(0) <= v661 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v678 = v661
	v679 = v659
	goto L222
L220:
	;
	v689 = v659
	goto L221
L221:
	;
	v695 = v689
	goto L204
L222:
	;
	v681 = int32(1)
	v682 = v679 - v681
	v684 = v678 << (uint(v681) % 32)
	if int32(0) <= v684 {
		v678 = v684
		v679 = v682
		goto L222
	} else {
		goto L224
	}
L223:
	;
	v689 = v682
	goto L221
L224:
	;
	goto L223
L225:
	;
	v698 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	return int32(0)
L227:
	;
	if v698 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v949 = int32(-125)
	goto L8
L229:
	;
	goto L230
L230:
	;
	base.MemoryFill(m, v698, int32(0), int32(6184))
	v708 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 6180, 1))) = uint8(v708)
	v711 = v698 + int32(2060)
	v713 = v698 + int32(4120)
	if v698 != 0 {
		goto L234
	} else {
		goto L235
	}
L231:
	;
	if v776 != 0 {
		v949 = v776
		goto L8
	} else {
		goto L285
	}
L232:
	;
	F_wolfSSL_Free(m, v698)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L226
	} else {
		goto L284
	}
L233:
	;
	goto L253
L234:
	;
	v717 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 2))) = uint16(v717)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v717
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 1))) = uint8(v717)
	v723 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 2, 2))) = uint16(v723)
	goto L236
L235:
	;
	goto L236
L236:
	;
	if v711 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v725 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 2))) = uint16(v725)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v725
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 1))) = uint8(v725)
	v731 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 2, 2))) = uint16(v731)
	goto L239
L238:
	;
	goto L239
L239:
	;
	if v713 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v733 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 2))) = uint16(v733)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 8, 4))) = v733
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 4, 1))) = uint8(v733)
	v739 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 2, 2))) = uint16(v739)
	goto L242
L241:
	;
	goto L242
L242:
	;
	goto L244
L244:
	;
	goto L245
L245:
	;
	goto L247
L247:
	;
	goto L248
L248:
	;
	goto L250
L250:
	;
	goto L251
L251:
	;
	goto L233
L253:
	;
	goto L254
L254:
	;
	v770 = F_wc_ecc_mulmod_ex(m, v341, v42, v698, v342, v43, int32(1), v14)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L226
	} else {
		goto L257
	}
L256:
	;
	if v698 != 0 {
		goto L263
	} else {
		goto L264
	}
L257:
	;
	if v770 != 0 {
		v776 = v770
		goto L256
	} else {
		goto L258
	}
L258:
	;
	v772 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 2))))
	if v772 != 0 {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v776 = int32(-215)
	goto L256
L260:
	;
	v773 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 2))))
	if v773 != 0 {
		goto L259
	} else {
		goto L261
	}
L261:
	;
	v776 = int32(0)
	goto L256
L262:
	;
	if v711 != 0 {
		goto L270
	} else {
		goto L271
	}
L263:
	;
	v778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 2))))
	if v778 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L264:
	;
	goto L265
L265:
	;
	goto L262
L266:
	;
	v790 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 2))) = uint16(v790)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 4))) = v790
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 1))) = uint8(v790)
	goto L265
L267:
	;
	v782 = v778 << (uint(int32(2)) % 32)
	if v782 == int32(0) {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	base.MemoryFill(m, v698+int32(8), int32(0), v782)
	goto L266
L269:
	;
	if v713 != 0 {
		goto L277
	} else {
		goto L278
	}
L270:
	;
	v798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 2))))
	if v798 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	goto L269
L273:
	;
	v810 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 2))) = uint16(v810)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v810
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 1))) = uint8(v810)
	goto L272
L274:
	;
	v802 = v798 << (uint(int32(2)) % 32)
	if v802 == int32(0) {
		goto L273
	} else {
		goto L275
	}
L275:
	;
	base.MemoryFill(m, v698+int32(2068), int32(0), v802)
	goto L273
L276:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 6180, 1))))
	if v837&int32(1) == int32(0) {
		goto L231
	} else {
		goto L283
	}
L277:
	;
	v818 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 2))))
	if v818 == int32(0) {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	goto L279
L279:
	;
	goto L276
L280:
	;
	v830 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 2))) = uint16(v830)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 8, 4))) = v830
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 4, 1))) = uint8(v830)
	goto L279
L281:
	;
	v822 = v818 << (uint(int32(2)) % 32)
	if v822 == int32(0) {
		goto L280
	} else {
		goto L282
	}
L282:
	;
	base.MemoryFill(m, v698+int32(4128), int32(0), v822)
	goto L280
L283:
	;
	goto L232
L284:
	;
	goto L231
L285:
	;
	v846 = int32(0)
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v847 != int32(2) {
		v949 = v846
		goto L8
	} else {
		goto L286
	}
L286:
	;
	v850 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6208, 2))))
	if v850 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v949 = int32(-216)
	goto L8
L288:
	;
	v853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
	if v853 == int32(1) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v857 = l0 + int32(6208)
	if v857 == v341 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	if v945 == int32(-1) {
		v949 = v846
		goto L8
	} else {
		goto L316
	}
L291:
	;
	v945 = int32(0)
	goto L290
L292:
	;
	goto L293
L293:
	;
	v865 = int32(-1)
	if v857 == int32(0) {
		v934 = v865
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v945 = v934
	goto L290
L295:
	;
	if v341 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v945 = int32(1)
	goto L290
L297:
	;
	goto L298
L298:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 1))))
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 1))))
	if base.Ui32(v872) < base.Ui32(v871) {
		v934 = v865
		goto L294
	} else {
		goto L299
	}
L299:
	;
	v874 = int32(1)
	if base.Ui32(v871) < base.Ui32(v872) {
		v934 = v874
		goto L294
	} else {
		goto L300
	}
L300:
	;
	v876 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 2))))
	v877 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 2))))
	if base.Ui32(v877) < base.Ui32(v876) {
		v922 = v874
		goto L301
	} else {
		goto L302
	}
L301:
	;
	if v871 == int32(1) {
		goto L313
	} else {
		goto L314
	}
L302:
	;
	if base.Ui32(v876) < base.Ui32(v877) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v922 = int32(-1)
	goto L301
L304:
	;
	v880 = int32(0)
	if v876 == v880 {
		v922 = v880
		goto L301
	} else {
		goto L305
	}
L305:
	;
	v888 = v876<<(uint(int32(2))%32) + int32(4)
	v891 = v857 + v888
	v892 = v341 + v888
	v897 = v876 + int32(1)
	goto L306
L306:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	if base.Ui32(v899) < base.Ui32(v898) {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v922 = v880
	goto L301
L308:
	;
	v922 = int32(1)
	goto L301
L309:
	;
	goto L310
L310:
	;
	if base.Ui32(v898) < base.Ui32(v899) {
		goto L303
	} else {
		goto L311
	}
L311:
	;
	v903 = int32(4)
	v908 = v897 - int32(1)
	if int32(2) <= v908 {
		v891 = v891 - v903
		v892 = v892 - v903
		v897 = v908
		goto L306
	} else {
		goto L312
	}
L312:
	;
	goto L307
L313:
	;
	v930 = int32(0) - v922
	goto L315
L314:
	;
	v930 = v922
	goto L315
L315:
	;
	v934 = v930
	goto L294
L316:
	;
	goto L287
L317:
	;
	v1028 = v949
	goto L1
L318:
	;
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	if v959&int32(1) != 0 {
		goto L321
	} else {
		goto L322
	}
L319:
	;
	goto L320
L320:
	;
	goto L317
L321:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v962 != 0 {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	v969 = v959
	goto L323
L323:
	;
	if v969&int32(2) != 0 {
		goto L327
	} else {
		goto L328
	}
L324:
	;
	F_sp_clear(m, v962)
	mBase = m.M
	v964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v965 = v964
	goto L326
L325:
	;
	v965 = v959
	goto L326
L326:
	;
	v967 = v965 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v967)
	v969 = v967
	goto L323
L327:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v973 != 0 {
		goto L330
	} else {
		goto L331
	}
L328:
	;
	v980 = v969
	goto L329
L329:
	;
	if v980&int32(4) != 0 {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	F_sp_clear(m, v973)
	mBase = m.M
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v976 = v975
	goto L332
L331:
	;
	v976 = v969
	goto L332
L332:
	;
	v978 = v976 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v978)
	v980 = v978
	goto L329
L333:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v984 != 0 {
		goto L336
	} else {
		goto L337
	}
L334:
	;
	v991 = v980
	goto L335
L335:
	;
	if v991&int32(8) != 0 {
		goto L339
	} else {
		goto L340
	}
L336:
	;
	F_sp_clear(m, v984)
	mBase = m.M
	v986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v987 = v986
	goto L338
L337:
	;
	v987 = v980
	goto L338
L338:
	;
	v989 = v987 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v989)
	v991 = v989
	goto L335
L339:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v995 != 0 {
		goto L342
	} else {
		goto L343
	}
L340:
	;
	v1002 = v991
	goto L341
L341:
	;
	if v1002&int32(16) != 0 {
		goto L345
	} else {
		goto L346
	}
L342:
	;
	F_sp_clear(m, v995)
	mBase = m.M
	v997 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v998 = v997
	goto L344
L343:
	;
	v998 = v991
	goto L344
L344:
	;
	v1000 = v998 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v1000)
	v1002 = v1000
	goto L341
L345:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v1006 != 0 {
		goto L348
	} else {
		goto L349
	}
L346:
	;
	v1013 = v1002
	goto L347
L347:
	;
	if v1013&int32(32) == int32(0) {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	F_sp_clear(m, v1006)
	mBase = m.M
	v1008 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v1009 = v1008
	goto L350
L349:
	;
	v1009 = v1002
	goto L350
L350:
	;
	v1011 = v1009 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v1011)
	v1013 = v1011
	goto L347
L351:
	;
	v1024 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v1024)
	goto L320
L352:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v1019 == int32(0) {
		goto L351
	} else {
		goto L353
	}
L353:
	;
	F_sp_clear(m, v1019)
	mBase = m.M
	goto L351
}
func F_wc_ecc_curve_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	if l0 != 0 {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
		if v4&int32(1) != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v7 != 0 {
				if v7 != 0 {
					v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
					if v9 == int32(0) {
					} else {
						v13 = v9 << (uint(int32(2)) % 32)
						if v13 == int32(0) {
						} else {
							base.MemoryFill(m, v7+int32(8), int32(0), v13)
						}
					}
					v21 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v21)
				} else {
				}
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				v29 = v28
			} else {
				v29 = v4
			}
			v31 = v29 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v31)
			v33 = v31
		} else {
			v33 = v4
		}
		if v33&int32(2) != 0 {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v37 != 0 {
				if v37 != 0 {
					v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
					if v39 == int32(0) {
					} else {
						v43 = v39 << (uint(int32(2)) % 32)
						if v43 == int32(0) {
						} else {
							base.MemoryFill(m, v37+int32(8), int32(0), v43)
						}
					}
					v51 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v51)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v51
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))) = uint8(v51)
				} else {
				}
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				v59 = v58
			} else {
				v59 = v33
			}
			v61 = v59 & int32(253)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v61)
			v63 = v61
		} else {
			v63 = v33
		}
		if v63&int32(4) != 0 {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v67 != 0 {
				if v67 != 0 {
					v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
					if v69 == int32(0) {
					} else {
						v73 = v69 << (uint(int32(2)) % 32)
						if v73 == int32(0) {
						} else {
							base.MemoryFill(m, v67+int32(8), int32(0), v73)
						}
					}
					v81 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v81)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v81
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v81)
				} else {
				}
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				v89 = v88
			} else {
				v89 = v63
			}
			v91 = v89 & int32(251)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v91)
			v93 = v91
		} else {
			v93 = v63
		}
		if v93&int32(8) != 0 {
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v97 != 0 {
				if v97 != 0 {
					v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))))
					if v99 == int32(0) {
					} else {
						v103 = v99 << (uint(int32(2)) % 32)
						if v103 == int32(0) {
						} else {
							base.MemoryFill(m, v97+int32(8), int32(0), v103)
						}
					}
					v111 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))) = uint16(v111)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v111
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))) = uint8(v111)
				} else {
				}
				v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				v119 = v118
			} else {
				v119 = v93
			}
			v121 = v119 & int32(247)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v121)
			v123 = v121
		} else {
			v123 = v93
		}
		if v123&int32(16) != 0 {
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v127 != 0 {
				if v127 != 0 {
					v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))))
					if v129 == int32(0) {
					} else {
						v133 = v129 << (uint(int32(2)) % 32)
						if v133 == int32(0) {
						} else {
							base.MemoryFill(m, v127+int32(8), int32(0), v133)
						}
					}
					v141 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v141)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4))) = v141
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 1))) = uint8(v141)
				} else {
				}
				v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				v149 = v148
			} else {
				v149 = v123
			}
			v151 = v149 & int32(239)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v151)
			v153 = v151
		} else {
			v153 = v123
		}
		if v153&int32(32) == int32(0) {
		} else {
			v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v159 == int32(0) {
			} else {
				if v159 != 0 {
					v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))))
					if v163 == int32(0) {
					} else {
						v167 = v163 << (uint(int32(2)) % 32)
						if v167 == int32(0) {
						} else {
							base.MemoryFill(m, v159+int32(8), int32(0), v167)
						}
					}
					v175 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v175)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4))) = v175
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 1))) = uint8(v175)
				} else {
				}
			}
		}
		v183 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v183)
	} else {
	}
	return
}
func F_wc_ecc_get_curve_id(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if base.Ui32(l0) <= base.Ui32(int32(4)) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(52)+int32(18535264))), 4, 4)))
		v11 = v10
	} else {
		v11 = int32(-1)
	}
	return v11
}
func F_wc_ecc_get_curve_id_from_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v6 = int32(0)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817288, 0, 1))))
	if v11 == v6 {
		v34 = l0
		v36 = v6
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196*int32(52)+int32(18535264))), 4, 4)))
	return v201
L5:
	;
	if v38-v40 == int32(0) {
		v196 = v6
		goto L4
	} else {
		goto L17
	}
L6:
	;
	v38 = F_tolower(m, v36)
	mBase = m.M
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	v40 = F_tolower(m, v39)
	mBase = m.M
	goto L5
L7:
	;
	v16 = int32(8817289)
	v17 = l0
	v18 = v11
	goto L8
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v21 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v34 = v29
	v36 = v6
	goto L6
L10:
	;
	v34 = v17
	v36 = v18
	goto L6
L11:
	;
	goto L12
L12:
	;
	if v18 == v21 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v28 = int32(1)
	v29 = v17 + v28
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v30 != 0 {
		v16 = v16 + v28
		v17 = v29
		v18 = v30
		goto L8
	} else {
		goto L16
	}
L14:
	;
	v25 = F_tolower(m, v18)
	mBase = m.M
	v26 = F_tolower(m, v21)
	mBase = m.M
	if v25 == v26 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = v17
	v36 = v18
	goto L6
L16:
	;
	goto L9
L17:
	;
	v46 = int32(0)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817247, 0, 1))))
	if v49 == v46 {
		v72 = l0
		v74 = v46
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v76-v78 == int32(0) {
		v196 = int32(1)
		goto L4
	} else {
		goto L30
	}
L19:
	;
	v76 = F_tolower(m, v74)
	mBase = m.M
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v78 = F_tolower(m, v77)
	mBase = m.M
	goto L18
L20:
	;
	v54 = int32(8817248)
	v55 = l0
	v56 = v49
	goto L21
L21:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v59 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v72 = v67
	v74 = v46
	goto L19
L23:
	;
	v72 = v55
	v74 = v56
	goto L19
L24:
	;
	goto L25
L25:
	;
	if v56 == v59 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v66 = int32(1)
	v67 = v55 + v66
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v68 != 0 {
		v54 = v54 + v66
		v55 = v67
		v56 = v68
		goto L21
	} else {
		goto L29
	}
L27:
	;
	v63 = F_tolower(m, v56)
	mBase = m.M
	v64 = F_tolower(m, v59)
	mBase = m.M
	if v63 == v64 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v72 = v55
	v74 = v56
	goto L19
L29:
	;
	goto L22
L30:
	;
	v84 = int32(0)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817268, 0, 1))))
	if v87 == v84 {
		v110 = l0
		v112 = v84
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v114-v116 == int32(0) {
		v196 = int32(2)
		goto L4
	} else {
		goto L43
	}
L32:
	;
	v114 = F_tolower(m, v112)
	mBase = m.M
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v116 = F_tolower(m, v115)
	mBase = m.M
	goto L31
L33:
	;
	v92 = int32(8817269)
	v93 = l0
	v94 = v87
	goto L34
L34:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v97 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v110 = v105
	v112 = v84
	goto L32
L36:
	;
	v110 = v93
	v112 = v94
	goto L32
L37:
	;
	goto L38
L38:
	;
	if v94 == v97 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v104 = int32(1)
	v105 = v93 + v104
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v106 != 0 {
		v92 = v92 + v104
		v93 = v105
		v94 = v106
		goto L34
	} else {
		goto L42
	}
L40:
	;
	v101 = F_tolower(m, v94)
	mBase = m.M
	v102 = F_tolower(m, v97)
	mBase = m.M
	if v101 == v102 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v110 = v93
	v112 = v94
	goto L32
L42:
	;
	goto L35
L43:
	;
	v122 = int32(0)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817278, 0, 1))))
	if v125 == v122 {
		v148 = l0
		v150 = v122
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v152-v154 == int32(0) {
		v196 = int32(3)
		goto L4
	} else {
		goto L56
	}
L45:
	;
	v152 = F_tolower(m, v150)
	mBase = m.M
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v154 = F_tolower(m, v153)
	mBase = m.M
	goto L44
L46:
	;
	v130 = int32(8817279)
	v131 = l0
	v132 = v125
	goto L47
L47:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v135 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v148 = v143
	v150 = v122
	goto L45
L49:
	;
	v148 = v131
	v150 = v132
	goto L45
L50:
	;
	goto L51
L51:
	;
	if v132 == v135 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v142 = int32(1)
	v143 = v131 + v142
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v144 != 0 {
		v130 = v130 + v142
		v131 = v143
		v132 = v144
		goto L47
	} else {
		goto L55
	}
L53:
	;
	v139 = F_tolower(m, v132)
	mBase = m.M
	v140 = F_tolower(m, v135)
	mBase = m.M
	if v139 == v140 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v148 = v131
	v150 = v132
	goto L45
L55:
	;
	goto L48
L56:
	;
	v159 = int32(0)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817298, 0, 1))))
	if v162 == v159 {
		v185 = l0
		v187 = v159
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v189-v191 != 0 {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	v189 = F_tolower(m, v187)
	mBase = m.M
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	v191 = F_tolower(m, v190)
	mBase = m.M
	goto L57
L59:
	;
	v167 = int32(8817299)
	v168 = l0
	v169 = v162
	goto L60
L60:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v172 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v185 = v180
	v187 = v159
	goto L58
L62:
	;
	v185 = v168
	v187 = v169
	goto L58
L63:
	;
	goto L64
L64:
	;
	if v169 == v172 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v179 = int32(1)
	v180 = v168 + v179
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	if v181 != 0 {
		v167 = v167 + v179
		v168 = v180
		v169 = v181
		goto L60
	} else {
		goto L68
	}
L66:
	;
	v176 = F_tolower(m, v169)
	mBase = m.M
	v177 = F_tolower(m, v172)
	mBase = m.M
	if v176 == v177 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v185 = v168
	v187 = v169
	goto L58
L68:
	;
	goto L61
L69:
	;
	return int32(-1)
L70:
	;
	goto L71
L71:
	;
	v196 = int32(4)
	goto L4
}
func F_wc_ecc_get_curve_id_from_oid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = int32(-1)
		switch l1 - int32(5) {
		case 0:
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v16 = l0 + int32(4)
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			if v12^int32(295211)|(v17^int32(33)) != 0 {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v37^int32(295211)|(v33^int32(34)) == int32(0) {
					v59 = int32(18535420)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
					v63 = v60
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 1))))
					if v46^int32(295211)|(v51^int32(35)) != 0 {
						v63 = v9
					} else {
						v59 = int32(18535472)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
						v63 = v60
					}
				}
			} else {
				v59 = int32(18535264)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
				v63 = v60
			}
		default:
			v63 = v9
		case 3:
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if v25 == int64(288515415117170218) {
				v59 = int32(18535316)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
				v63 = v60
			} else {
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				if v28 != int64(504688197230954026) {
					v63 = v9
				} else {
					v59 = int32(18535368)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
					v63 = v60
				}
			}
		}
		return v63
	}
}
func F_wc_ecc_get_curve_size_from_id(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = int32(-170)
	v5 = l0 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v5) {
		v22 = v3
	} else {
		if int32(base.Ui32(int32(7177))>>(uint(v5)%32))&int32(1) == int32(0) {
			v22 = v3
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(15954432))), 0, 1))))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16*int32(52)+int32(18535264))), 0, 4)))
			v22 = v21
		}
	}
	return v22
}
func F_wc_ecc_get_curve_size_from_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v6 = int32(0)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817288, 0, 1))))
	if v11 == v6 {
		v34 = l0
		v36 = v6
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196*int32(52)+int32(18535264))), 0, 4)))
	return v201
L5:
	;
	if v38-v40 == int32(0) {
		v196 = v6
		goto L4
	} else {
		goto L17
	}
L6:
	;
	v38 = F_tolower(m, v36)
	mBase = m.M
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	v40 = F_tolower(m, v39)
	mBase = m.M
	goto L5
L7:
	;
	v16 = int32(8817289)
	v17 = l0
	v18 = v11
	goto L8
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v21 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v34 = v29
	v36 = v6
	goto L6
L10:
	;
	v34 = v17
	v36 = v18
	goto L6
L11:
	;
	goto L12
L12:
	;
	if v18 == v21 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v28 = int32(1)
	v29 = v17 + v28
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v30 != 0 {
		v16 = v16 + v28
		v17 = v29
		v18 = v30
		goto L8
	} else {
		goto L16
	}
L14:
	;
	v25 = F_tolower(m, v18)
	mBase = m.M
	v26 = F_tolower(m, v21)
	mBase = m.M
	if v25 == v26 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = v17
	v36 = v18
	goto L6
L16:
	;
	goto L9
L17:
	;
	v46 = int32(0)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817247, 0, 1))))
	if v49 == v46 {
		v72 = l0
		v74 = v46
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v76-v78 == int32(0) {
		v196 = int32(1)
		goto L4
	} else {
		goto L30
	}
L19:
	;
	v76 = F_tolower(m, v74)
	mBase = m.M
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v78 = F_tolower(m, v77)
	mBase = m.M
	goto L18
L20:
	;
	v54 = int32(8817248)
	v55 = l0
	v56 = v49
	goto L21
L21:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v59 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v72 = v67
	v74 = v46
	goto L19
L23:
	;
	v72 = v55
	v74 = v56
	goto L19
L24:
	;
	goto L25
L25:
	;
	if v56 == v59 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v66 = int32(1)
	v67 = v55 + v66
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v68 != 0 {
		v54 = v54 + v66
		v55 = v67
		v56 = v68
		goto L21
	} else {
		goto L29
	}
L27:
	;
	v63 = F_tolower(m, v56)
	mBase = m.M
	v64 = F_tolower(m, v59)
	mBase = m.M
	if v63 == v64 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v72 = v55
	v74 = v56
	goto L19
L29:
	;
	goto L22
L30:
	;
	v84 = int32(0)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817268, 0, 1))))
	if v87 == v84 {
		v110 = l0
		v112 = v84
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v114-v116 == int32(0) {
		v196 = int32(2)
		goto L4
	} else {
		goto L43
	}
L32:
	;
	v114 = F_tolower(m, v112)
	mBase = m.M
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v116 = F_tolower(m, v115)
	mBase = m.M
	goto L31
L33:
	;
	v92 = int32(8817269)
	v93 = l0
	v94 = v87
	goto L34
L34:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v97 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v110 = v105
	v112 = v84
	goto L32
L36:
	;
	v110 = v93
	v112 = v94
	goto L32
L37:
	;
	goto L38
L38:
	;
	if v94 == v97 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v104 = int32(1)
	v105 = v93 + v104
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v106 != 0 {
		v92 = v92 + v104
		v93 = v105
		v94 = v106
		goto L34
	} else {
		goto L42
	}
L40:
	;
	v101 = F_tolower(m, v94)
	mBase = m.M
	v102 = F_tolower(m, v97)
	mBase = m.M
	if v101 == v102 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v110 = v93
	v112 = v94
	goto L32
L42:
	;
	goto L35
L43:
	;
	v122 = int32(0)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817278, 0, 1))))
	if v125 == v122 {
		v148 = l0
		v150 = v122
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v152-v154 == int32(0) {
		v196 = int32(3)
		goto L4
	} else {
		goto L56
	}
L45:
	;
	v152 = F_tolower(m, v150)
	mBase = m.M
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v154 = F_tolower(m, v153)
	mBase = m.M
	goto L44
L46:
	;
	v130 = int32(8817279)
	v131 = l0
	v132 = v125
	goto L47
L47:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v135 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v148 = v143
	v150 = v122
	goto L45
L49:
	;
	v148 = v131
	v150 = v132
	goto L45
L50:
	;
	goto L51
L51:
	;
	if v132 == v135 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v142 = int32(1)
	v143 = v131 + v142
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v144 != 0 {
		v130 = v130 + v142
		v131 = v143
		v132 = v144
		goto L47
	} else {
		goto L55
	}
L53:
	;
	v139 = F_tolower(m, v132)
	mBase = m.M
	v140 = F_tolower(m, v135)
	mBase = m.M
	if v139 == v140 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v148 = v131
	v150 = v132
	goto L45
L55:
	;
	goto L48
L56:
	;
	v159 = int32(0)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817298, 0, 1))))
	if v162 == v159 {
		v185 = l0
		v187 = v159
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v189-v191 != 0 {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	v189 = F_tolower(m, v187)
	mBase = m.M
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	v191 = F_tolower(m, v190)
	mBase = m.M
	goto L57
L59:
	;
	v167 = int32(8817299)
	v168 = l0
	v169 = v162
	goto L60
L60:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v172 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v185 = v180
	v187 = v159
	goto L58
L62:
	;
	v185 = v168
	v187 = v169
	goto L58
L63:
	;
	goto L64
L64:
	;
	if v169 == v172 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v179 = int32(1)
	v180 = v168 + v179
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	if v181 != 0 {
		v167 = v167 + v179
		v168 = v180
		v169 = v181
		goto L60
	} else {
		goto L68
	}
L66:
	;
	v176 = F_tolower(m, v169)
	mBase = m.M
	v177 = F_tolower(m, v172)
	mBase = m.M
	if v176 == v177 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v185 = v168
	v187 = v169
	goto L58
L68:
	;
	goto L61
L69:
	;
	return int32(-1)
L70:
	;
	goto L71
L71:
	;
	v196 = int32(4)
	goto L4
}
func F_wc_ecc_import_point_der_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int64
	_ = v286
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v322 int64
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v485 int64
	_ = v485
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v518 int64
	_ = v518
	var v519 int64
	_ = v519
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int64
	_ = v528
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v615 int32
	_ = v615
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v635 int32
	_ = v635
	var v644 int32
	_ = v644
	v8 = int32(-170)
	if l2 < int32(0) {
		v644 = v8
		return v644
	} else {
		if l0 == int32(0) {
			v644 = v8
			return v644
		} else {
			if l3 == int32(0) {
				v644 = v8
				return v644
			} else {
				if base.Ui32(int32(4)) < base.Ui32(l2) {
					v644 = v8
					return v644
				} else {
					if l1&int32(1) == int32(0) {
						v644 = v8
						return v644
					} else {
						if l3 != 0 {
							v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
							if v22 == int32(0) {
							} else {
								v26 = v22 << (uint(int32(2)) % 32)
								if v26 == int32(0) {
								} else {
									base.MemoryFill(m, l3+int32(8), int32(0), v26)
								}
							}
							v34 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v34)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v34
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v34)
						} else {
						}
						v42 = l3 + int32(2060)
						if v42 != 0 {
							v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
							if v44 == int32(0) {
							} else {
								v48 = v44 << (uint(int32(2)) % 32)
								if v48 == int32(0) {
								} else {
									base.MemoryFill(m, l3+int32(2068), int32(0), v48)
								}
							}
							v56 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v56)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v56
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v56)
						} else {
						}
						v64 = l3 + int32(4120)
						if v64 != 0 {
							v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
							if v66 == int32(0) {
							} else {
								v70 = v66 << (uint(int32(2)) % 32)
								if v70 == int32(0) {
								} else {
									base.MemoryFill(m, l3+int32(4128), int32(0), v70)
								}
							}
							v78 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v78)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v78
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v78)
						} else {
						}
						if l3 != 0 {
							v88 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v88)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v88
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v88)
							v94 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))) = uint16(v94)
						} else {
						}
						if v42 != 0 {
							v96 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v96)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v96
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v96)
							v102 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 2))) = uint16(v102)
						} else {
						}
						if v64 != 0 {
							v104 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v104)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v104
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v104)
							v110 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2, 2))) = uint16(v110)
						} else {
						}
						v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						if base.Ui32((v142-int32(5))&int32(255)) < base.Ui32(int32(253)) {
							v149 = int32(-140)
						} else {
							v149 = int32(0)
						}
						if v142&int32(254) == int32(2) {
							v154 = int32(-174)
						} else {
							v154 = v149
						}
						if v154 != 0 {
							v581 = v154
							if l3 != 0 {
								v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
								if v583 == int32(0) {
								} else {
									v587 = v583 << (uint(int32(2)) % 32)
									if v587 == int32(0) {
									} else {
										base.MemoryFill(m, l3+int32(8), int32(0), v587)
									}
								}
								v595 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v595)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v595
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v595)
							} else {
							}
							if v42 != 0 {
								v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
								if v603 == int32(0) {
								} else {
									v607 = v603 << (uint(int32(2)) % 32)
									if v607 == int32(0) {
									} else {
										base.MemoryFill(m, l3+int32(2068), int32(0), v607)
									}
								}
								v615 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v615)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v615
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v615)
							} else {
							}
							if v64 != 0 {
								v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
								if v623 == int32(0) {
								} else {
									v627 = v623 << (uint(int32(2)) % 32)
									if v627 == int32(0) {
									} else {
										base.MemoryFill(m, l3+int32(4128), int32(0), v627)
									}
								}
								v635 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v635)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v635
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v635)
							} else {
							}
							v644 = v581
							return v644
						} else {
							v156 = int32(1)
							v159 = int32(base.Ui32(l1-v156) >> (uint(v156) % 32))
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(52)+int32(18535264))), 0, 4)))
							if v159 != v164 {
								v581 = int32(-170)
								if l3 != 0 {
									v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
									if v583 == int32(0) {
									} else {
										v587 = v583 << (uint(int32(2)) % 32)
										if v587 == int32(0) {
										} else {
											base.MemoryFill(m, l3+int32(8), int32(0), v587)
										}
									}
									v595 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v595)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v595
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v595)
								} else {
								}
								if v42 != 0 {
									v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
									if v603 == int32(0) {
									} else {
										v607 = v603 << (uint(int32(2)) % 32)
										if v607 == int32(0) {
										} else {
											base.MemoryFill(m, l3+int32(2068), int32(0), v607)
										}
									}
									v615 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v615)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v615
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v615)
								} else {
								}
								if v64 != 0 {
									v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
									if v623 == int32(0) {
									} else {
										v627 = v623 << (uint(int32(2)) % 32)
										if v627 == int32(0) {
										} else {
											base.MemoryFill(m, l3+int32(4128), int32(0), v627)
										}
									}
									v635 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v635)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v635
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v635)
								} else {
								}
								v644 = v581
								return v644
							} else {
								v167 = l0 + int32(1)
								v174 = m.G0
								v176 = v174 - int32(16)
								v177 = int32(-98)
								if l3 == int32(0) {
									v360 = v177
								} else {
									if v159 != 0 {
										v181 = v167
									} else {
										v181 = int32(1)
									}
									if v181 == int32(0) {
										v360 = v177
									} else {
										v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
										if base.Ui32(v184<<(uint(int32(2))%32)) < base.Ui32(v159) {
											v360 = v177
										} else {
											v189 = v159 + int32(3)
											v191 = int32(base.Ui32(v189) >> (uint(int32(2)) % 32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v191)
											v194 = v159 - int32(1)
											if base.Ui32(int32(4)) <= base.Ui32(v159) {
												v202 = v189
												v206 = l3 + int32(8)
												for {
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v202-int32(7))), 0, 4)))
													v217 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = int32(base.Ui32((v211^base.I32_rotr(v211, int32(16)))&int32(-16711936))>>(uint(v217)%32)) ^ base.I32_rotr(v211, v217)
													v223 = int32(4)
													v226 = v202 - v223
													if base.Ui32(int32(6)) < base.Ui32(v226) {
														v202 = v226
														v206 = v206 + v223
														continue
													} else {
														break
													}
													break
												}
												v236 = v226 - int32(4)
											} else {
												v236 = v194
											}
											v240 = int32(0)
											if v240 <= v236 {
												v244 = l3 + int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v191<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
												switch v236 - int32(1) {
												case 0:
													v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v244-int32(2))), 0, 1))) = uint8(v262)
												case 1:
													v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 2, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v244-int32(3))), 0, 1))) = uint8(v257)
													v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v244-int32(2))), 0, 1))) = uint8(v262)
												default:
												}
												v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v194)), 0, 1))) = uint8(v265)
												v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
												v269 = v267
											} else {
												v269 = v191
											}
											v270 = int32(65535)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))) = uint16(v270)
											v273 = v269 & v270
											if v273 == int32(0) {
												v353 = v240
											} else {
												if v269&int32(1) != 0 {
													v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
													v282 = v273 - int32(1)
													v286 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(8)+v282<<(uint(int32(2))%32))), 0, 4))))
													v292 = v278 & base.I32_wrap_i64(int64(base.Ui64(v286-int64(1))>>(uint(int64(32))%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))) = uint16(v292)
													v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
													v296 = v282
													v297 = v294 + v269
												} else {
													v296 = v273
													v297 = v269
												}
												if v269&int32(65535) == int32(1) {
													v353 = v297
												} else {
													v302 = int32(2)
													v310 = l3 + v296<<(uint(v302)%32)
													v312 = v296 + v302
													v314 = v297
													for {
														v316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
														v319 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(4))), 0, 4))))
														v320 = int64(1)
														v322 = int64(32)
														v325 = v316 & base.I32_wrap_i64(int64(base.Ui64(v319-v320)>>(uint(v322)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))) = uint16(v325)
														v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
														v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
														v329 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))))
														v335 = v328 & base.I32_wrap_i64(int64(base.Ui64(v329-v320)>>(uint(v322)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))) = uint16(v335)
														v339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 2))))
														v341 = v339 + (v327 + v314)
														v342 = int32(2)
														v343 = v312 - v342
														if v342 < v343 {
															v310 = v310 - int32(8)
															v312 = v343
															v314 = v341
															continue
														} else {
															break
														}
														break
													}
													v353 = v341
												}
											}
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v353)
											v360 = int32(0)
										}
									}
								}
								if v360 != 0 {
									v581 = v360
									if l3 != 0 {
										v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
										if v583 == int32(0) {
										} else {
											v587 = v583 << (uint(int32(2)) % 32)
											if v587 == int32(0) {
											} else {
												base.MemoryFill(m, l3+int32(8), int32(0), v587)
											}
										}
										v595 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v595)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v595
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v595)
									} else {
									}
									if v42 != 0 {
										v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
										if v603 == int32(0) {
										} else {
											v607 = v603 << (uint(int32(2)) % 32)
											if v607 == int32(0) {
											} else {
												base.MemoryFill(m, l3+int32(2068), int32(0), v607)
											}
										}
										v615 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v615)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v615
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v615)
									} else {
									}
									if v64 != 0 {
										v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
										if v623 == int32(0) {
										} else {
											v627 = v623 << (uint(int32(2)) % 32)
											if v627 == int32(0) {
											} else {
												base.MemoryFill(m, l3+int32(4128), int32(0), v627)
											}
										}
										v635 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v635)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v635
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v635)
									} else {
									}
									v644 = v581
									return v644
								} else {
									v366 = v159 + v167
									v373 = m.G0
									v375 = v373 - int32(16)
									v376 = int32(-98)
									if v42 == int32(0) {
										v559 = v376
									} else {
										if v159 != 0 {
											v380 = v366
										} else {
											v380 = int32(1)
										}
										if v380 == int32(0) {
											v559 = v376
										} else {
											v383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 2))))
											if base.Ui32(v383<<(uint(int32(2))%32)) < base.Ui32(v159) {
												v559 = v376
											} else {
												v388 = v159 + int32(3)
												v390 = int32(base.Ui32(v388) >> (uint(int32(2)) % 32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v390)
												v393 = v159 - int32(1)
												if base.Ui32(int32(4)) <= base.Ui32(v159) {
													v401 = v388
													v405 = l3 + int32(2068)
													for {
														v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+v401-int32(7))), 0, 4)))
														v416 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4))) = int32(base.Ui32((v410^base.I32_rotr(v410, int32(16)))&int32(-16711936))>>(uint(v416)%32)) ^ base.I32_rotr(v410, v416)
														v422 = int32(4)
														v425 = v401 - v422
														if base.Ui32(int32(6)) < base.Ui32(v425) {
															v401 = v425
															v405 = v405 + v422
															continue
														} else {
															break
														}
														break
													}
													v435 = v425 - int32(4)
												} else {
													v435 = v393
												}
												v439 = int32(0)
												if v439 <= v435 {
													v443 = l3 + int32(2068)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v390<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
													switch v435 - int32(1) {
													case 0:
														v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v443-int32(2))), 0, 1))) = uint8(v461)
													case 1:
														v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 2, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v443-int32(3))), 0, 1))) = uint8(v456)
														v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v443-int32(2))), 0, 1))) = uint8(v461)
													default:
													}
													v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v393)), 0, 1))) = uint8(v464)
													v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
													v468 = v466
												} else {
													v468 = v390
												}
												v469 = int32(65535)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))) = uint16(v469)
												v472 = v468 & v469
												if v472 == int32(0) {
													v552 = v439
												} else {
													if v468&int32(1) != 0 {
														v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
														v481 = v472 - int32(1)
														v485 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(2068)+v481<<(uint(int32(2))%32))), 0, 4))))
														v491 = v477 & base.I32_wrap_i64(int64(base.Ui64(v485-int64(1))>>(uint(int64(32))%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))) = uint16(v491)
														v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
														v495 = v481
														v496 = v493 + v468
													} else {
														v495 = v472
														v496 = v468
													}
													if v468&int32(65535) == int32(1) {
														v552 = v496
													} else {
														v501 = int32(2)
														v509 = v42 + v495<<(uint(v501)%32)
														v511 = v495 + v501
														v513 = v496
														for {
															v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
															v518 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509+int32(4))), 0, 4))))
															v519 = int64(1)
															v521 = int64(32)
															v524 = v515 & base.I32_wrap_i64(int64(base.Ui64(v518-v519)>>(uint(v521)%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))) = uint16(v524)
															v526 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
															v527 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
															v528 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4))))
															v534 = v527 & base.I32_wrap_i64(int64(base.Ui64(v528-v519)>>(uint(v521)%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))) = uint16(v534)
															v538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 2))))
															v540 = v538 + (v526 + v513)
															v541 = int32(2)
															v542 = v511 - v541
															if v541 < v542 {
																v509 = v509 - int32(8)
																v511 = v542
																v513 = v540
																continue
															} else {
																break
															}
															break
														}
														v552 = v540
													}
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v552)
												v559 = int32(0)
											}
										}
									}
									if v559 != 0 {
										v581 = v559
										if l3 != 0 {
											v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
											if v583 == int32(0) {
											} else {
												v587 = v583 << (uint(int32(2)) % 32)
												if v587 == int32(0) {
												} else {
													base.MemoryFill(m, l3+int32(8), int32(0), v587)
												}
											}
											v595 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v595)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v595
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v595)
										} else {
										}
										if v42 != 0 {
											v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
											if v603 == int32(0) {
											} else {
												v607 = v603 << (uint(int32(2)) % 32)
												if v607 == int32(0) {
												} else {
													base.MemoryFill(m, l3+int32(2068), int32(0), v607)
												}
											}
											v615 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v615)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v615
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v615)
										} else {
										}
										if v64 != 0 {
											v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
											if v623 == int32(0) {
											} else {
												v627 = v623 << (uint(int32(2)) % 32)
												if v627 == int32(0) {
												} else {
													base.MemoryFill(m, l3+int32(4128), int32(0), v627)
												}
											}
											v635 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v635)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v635
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v635)
										} else {
										}
										v644 = v581
										return v644
									} else {
										if v64 == int32(0) {
											v576 = int32(-98)
										} else {
											v569 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v569)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(int32(1))
											v576 = v569
										}
										if v576 != 0 {
											v581 = v576
											if l3 != 0 {
												v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
												if v583 == int32(0) {
												} else {
													v587 = v583 << (uint(int32(2)) % 32)
													if v587 == int32(0) {
													} else {
														base.MemoryFill(m, l3+int32(8), int32(0), v587)
													}
												}
												v595 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v595)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v595
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v595)
											} else {
											}
											if v42 != 0 {
												v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
												if v603 == int32(0) {
												} else {
													v607 = v603 << (uint(int32(2)) % 32)
													if v607 == int32(0) {
													} else {
														base.MemoryFill(m, l3+int32(2068), int32(0), v607)
													}
												}
												v615 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v615)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v615
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v615)
											} else {
											}
											if v64 != 0 {
												v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
												if v623 == int32(0) {
												} else {
													v627 = v623 << (uint(int32(2)) % 32)
													if v627 == int32(0) {
													} else {
														base.MemoryFill(m, l3+int32(4128), int32(0), v627)
													}
												}
												v635 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v635)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v635
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))) = uint8(v635)
											} else {
											}
											v644 = v581
											return v644
										} else {
											return int32(0)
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
func F_wc_ecc_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v70 int32
	_ = v70
	if l0 == int32(0) {
		return int32(-173)
	} else {
		base.MemoryFill(m, l0, int32(0), int32(8272))
		v10 = l0 + int32(6208)
		v12 = l0 + int32(24)
		v14 = l0 + int32(2084)
		v16 = l0 + int32(4144)
		if v10 != 0 {
			v19 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v19
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v19)
			v25 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))) = uint16(v25)
		} else {
		}
		if v12 != 0 {
			v27 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v27
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v27)
			v33 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v33)
		} else {
		}
		if v14 != 0 {
			v35 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))) = uint16(v35)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v35
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v35)
			v41 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 2))) = uint16(v41)
		} else {
		}
		if v16 != 0 {
			v43 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v43)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v43
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v43)
			v49 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v49)
		} else {
		}
		v70 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v70
		return v70
	}
}
func F_wc_ecc_key_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	if l0 != 0 {
		v5 = l0 + int32(24)
		if v5 != 0 {
			v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
			if v7 == int32(0) {
			} else {
				v11 = v7 << (uint(int32(2)) % 32)
				if v11 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(32), int32(0), v11)
				}
			}
			v19 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v19
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))) = uint8(v19)
		} else {
		}
		v27 = l0 + int32(2084)
		if v27 != 0 {
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
			if v29 == int32(0) {
			} else {
				v33 = v29 << (uint(int32(2)) % 32)
				if v33 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(2092), int32(0), v33)
				}
			}
			v41 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v41)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v41
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))) = uint8(v41)
		} else {
		}
		v49 = l0 + int32(4144)
		if v49 != 0 {
			v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 2))))
			if v51 == int32(0) {
			} else {
				v55 = v51 << (uint(int32(2)) % 32)
				if v55 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(4152), int32(0), v55)
				}
			}
			v63 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 2))) = uint16(v63)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v63
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))) = uint8(v63)
		} else {
		}
		v71 = l0 + int32(6208)
		if v71 != 0 {
			v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2, 2))))
			v77 = v75 << (uint(int32(2)) % 32)
			v78 = base.AtomicFence(m)
			v80 = l0 + int32(6216)
			if v80&int32(3) == int32(0) {
				v123 = v77
				v124 = v80
				if base.Ui32(int32(4)) <= base.Ui32(v123) {
					v128 = v123 & int32(-4)
					if v128 != 0 {
						base.MemoryFill(m, v124, int32(0), v128)
					} else {
					}
					v134 = v123 & int32(3)
					v135 = v124 + v128
				} else {
					v134 = v123
					v135 = v124
				}
				if v134 == int32(0) {
				} else {
					if v134 == int32(0) {
					} else {
						base.MemoryFill(m, v135, int32(0), v134)
					}
				}
				v143 = base.AtomicFence(m)
			} else {
				if v75 == int32(0) {
				} else {
					v87 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 1))) = uint8(v87)
					v90 = l0 + int32(6217)
					if v90&int32(3) == v87 {
						v123 = v77 - int32(1)
						v124 = v90
					} else {
						v97 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 9, 1))) = uint8(v97)
						v100 = l0 + int32(6218)
						if v100&int32(3) == v97 {
							v123 = v77 - int32(2)
							v124 = v100
						} else {
							v107 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 10, 1))) = uint8(v107)
							v110 = l0 + int32(6219)
							if v110&int32(3) == v107 {
								v123 = v77 - int32(3)
								v124 = v110
							} else {
								v117 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 11, 1))) = uint8(v117)
								v123 = v77 - int32(4)
								v124 = l0 + int32(6220)
							}
						}
					}
					if base.Ui32(int32(4)) <= base.Ui32(v123) {
						v128 = v123 & int32(-4)
						if v128 != 0 {
							base.MemoryFill(m, v124, int32(0), v128)
						} else {
						}
						v134 = v123 & int32(3)
						v135 = v124 + v128
					} else {
						v134 = v123
						v135 = v124
					}
					if v134 == int32(0) {
					} else {
						if v134 == int32(0) {
						} else {
							base.MemoryFill(m, v135, int32(0), v134)
						}
					}
					v143 = base.AtomicFence(m)
				}
			}
			v147 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))) = uint16(v147)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4))) = v147
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 1))) = uint8(v147)
		} else {
		}
		v156 = base.AtomicFence(m)
		v158 = l0 & int32(3)
		if v158 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(8272))
		} else {
			v165 = int32(4) - v158
			if v165 != 0 {
				base.MemoryFill(m, l0, int32(0), v165)
			} else {
			}
			v168 = l0 + v165
			v169 = int32(0)
			base.MemoryFill(m, v168, v169, int32(8268))
			if v158 == v169 {
			} else {
				if v158 == int32(0) {
				} else {
					base.MemoryFill(m, v168+int32(8268), int32(0), v158)
				}
			}
		}
		v181 = base.AtomicFence(m)
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v183 = m.ExcPending
		if v183 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wc_ecc_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	if l0 == int32(0) {
		v42 = F_wc_ecc_mulmod_ex(m, l0, l1, l2, l3, l4, l5, l0)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			return v42
		}
	} else {
		if l2 == int32(0) {
			v42 = F_wc_ecc_mulmod_ex(m, l0, l1, l2, l3, l4, l5, l0)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				return v42
			}
		} else {
			v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			if v11 != 0 {
				v42 = F_wc_ecc_mulmod_ex(m, l0, l1, l2, l3, l4, l5, l0)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					return v42
				}
			} else {
				if l2 != 0 {
					v12 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v12
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v12)
				} else {
				}
				v19 = l2 + int32(2060)
				if v19 != 0 {
					v20 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v20
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v20)
				} else {
				}
				v27 = l2 + int32(4120)
				if v27 == int32(0) {
				} else {
					v32 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))) = uint8(v32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(int32(1))
				}
				return int32(0)
			}
		}
	}
}
func F_wc_ecc_mulmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v721 int32
	_ = v721
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v765 int32
	_ = v765
	var v772 int32
	_ = v772
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v795 int32
	_ = v795
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v817 int32
	_ = v817
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v839 int32
	_ = v839
	var v846 int32
	_ = v846
	var v852 int32
	_ = v852
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v8
	v21 = int32(-170)
	if l0 == v8 {
		v701 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	if v705 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L2:
	;
	if l1 == int32(0) {
		v701 = v21
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v701 = v21
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(0) {
		v701 = v21
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l0 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if l4 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	v87 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v36 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v87 = int32(0)
	goto L6
L11:
	;
	goto L12
L12:
	;
	v49 = v36<<(uint(int32(2))%32) + l0 + int32(4)
	v51 = v36 << (uint(int32(5)) % 32)
	v52 = v36 + int32(1)
	goto L14
L13:
	;
	if base.Ui32(v53) <= base.Ui32(int32(65535)) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v53 != 0 {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v87 = int32(0)
	goto L6
L16:
	;
	v59 = v52 - int32(1)
	if int32(2) <= v59 {
		v49 = v49 - int32(4)
		v51 = v51 - int32(32)
		v52 = v59
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v87 = v51 - base.I32_clz(v53)
	goto L6
L19:
	;
	goto L20
L20:
	;
	if int32(0) <= v53 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v70 = v53
	v71 = v51
	goto L24
L22:
	;
	v81 = v51
	goto L23
L23:
	;
	v87 = v81
	goto L6
L24:
	;
	v73 = int32(1)
	v74 = v71 - v73
	v76 = v70 << (uint(v73) % 32)
	if int32(0) <= v76 {
		v70 = v76
		v71 = v74
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v81 = v74
	goto L23
L26:
	;
	goto L25
L27:
	;
	if v145+int32(1) < v87 {
		goto L48
	} else {
		goto L49
	}
L28:
	;
	v145 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v94 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v145 = int32(0)
	goto L27
L32:
	;
	goto L33
L33:
	;
	v107 = v94<<(uint(int32(2))%32) + l4 + int32(4)
	v109 = v94 << (uint(int32(5)) % 32)
	v110 = v94 + int32(1)
	goto L35
L34:
	;
	if base.Ui32(v111) <= base.Ui32(int32(65535)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v111 != 0 {
		goto L34
	} else {
		goto L37
	}
L36:
	;
	v145 = int32(0)
	goto L27
L37:
	;
	v117 = v110 - int32(1)
	if int32(2) <= v117 {
		v107 = v107 - int32(4)
		v109 = v109 - int32(32)
		v110 = v117
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v145 = v109 - base.I32_clz(v111)
	goto L27
L40:
	;
	goto L41
L41:
	;
	if int32(0) <= v111 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v128 = v111
	v129 = v109
	goto L45
L43:
	;
	v139 = v109
	goto L44
L44:
	;
	v145 = v139
	goto L27
L45:
	;
	v131 = int32(1)
	v132 = v129 - v131
	v134 = v128 << (uint(v131) % 32)
	if int32(0) <= v134 {
		v128 = v134
		v129 = v132
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v139 = v132
	goto L44
L47:
	;
	goto L46
L48:
	;
	v701 = int32(-217)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v151 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return int32(0)
L52:
	;
	if v151 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v701 = int32(-125)
	goto L1
L54:
	;
	goto L55
L55:
	;
	base.MemoryFill(m, v151, int32(0), int32(6184))
	v161 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 6180, 1))) = uint8(v161)
	v166 = v151 + int32(2060)
	v168 = v151 + int32(4120)
	if v151 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	if v151 != 0 {
		goto L218
	} else {
		goto L219
	}
L58:
	;
	goto L78
L59:
	;
	v172 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))) = v172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 1))) = uint8(v172)
	v178 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2, 2))) = uint16(v178)
	goto L61
L60:
	;
	goto L61
L61:
	;
	if v166 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v180 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))) = uint16(v180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4))) = v180
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 1))) = uint8(v180)
	v186 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 2, 2))) = uint16(v186)
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v168 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v188 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))) = uint16(v188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = v188
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 1))) = uint8(v188)
	v194 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2, 2))) = uint16(v194)
	goto L67
L66:
	;
	goto L67
L67:
	;
	goto L69
L69:
	;
	goto L70
L70:
	;
	goto L72
L72:
	;
	goto L73
L73:
	;
	goto L75
L75:
	;
	goto L76
L76:
	;
	goto L58
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v151
	v223 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L51
	} else {
		goto L80
	}
L80:
	;
	if v223 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v625 = int32(-125)
	goto L56
L82:
	;
	goto L83
L83:
	;
	base.MemoryFill(m, v223, int32(0), int32(6184))
	v231 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 6180, 1))) = uint8(v231)
	v234 = v223 + int32(2060)
	v236 = v223 + int32(4120)
	if v223 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L104
L85:
	;
	v240 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))) = uint16(v240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4))) = v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 1))) = uint8(v240)
	v246 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 2, 2))) = uint16(v246)
	goto L87
L86:
	;
	goto L87
L87:
	;
	if v234 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v248 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 2))) = uint16(v248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4))) = v248
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 1))) = uint8(v248)
	v254 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 2, 2))) = uint16(v254)
	goto L90
L89:
	;
	goto L90
L90:
	;
	if v236 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v256 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))) = uint16(v256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v256
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 1))) = uint8(v256)
	v262 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 2, 2))) = uint16(v262)
	goto L93
L92:
	;
	goto L93
L93:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	goto L98
L98:
	;
	goto L99
L99:
	;
	goto L101
L101:
	;
	goto L102
L102:
	;
	goto L84
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v223
	v295 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L51
	} else {
		goto L106
	}
L106:
	;
	if v295 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v625 = int32(-125)
	goto L56
L108:
	;
	goto L109
L109:
	;
	base.MemoryFill(m, v295, int32(0), int32(6184))
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 6180, 1))) = uint8(v303)
	v306 = v295 + int32(2060)
	v308 = v295 + int32(4120)
	if v295 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L130
L111:
	;
	v312 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 8, 4))) = v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 1))) = uint8(v312)
	v318 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 2, 2))) = uint16(v318)
	goto L113
L112:
	;
	goto L113
L113:
	;
	if v306 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v320 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 2))) = uint16(v320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4))) = v320
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 1))) = uint8(v320)
	v326 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 2, 2))) = uint16(v326)
	goto L116
L115:
	;
	goto L116
L116:
	;
	if v308 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v328 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 2))) = uint16(v328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4))) = v328
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 1))) = uint8(v328)
	v334 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 2, 2))) = uint16(v334)
	goto L119
L118:
	;
	goto L119
L119:
	;
	goto L121
L121:
	;
	goto L122
L122:
	;
	goto L124
L124:
	;
	goto L125
L125:
	;
	goto L127
L127:
	;
	goto L128
L128:
	;
	goto L110
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v295
	v365 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L51
	} else {
		goto L132
	}
L132:
	;
	if v365 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v625 = int32(-125)
	goto L56
L134:
	;
	goto L135
L135:
	;
	base.MemoryFill(m, v365, int32(0), int32(6184))
	v373 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 6180, 1))) = uint8(v373)
	v376 = v365 + int32(2060)
	v378 = v365 + int32(4120)
	if v365 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	F_wolfSSL_Free(m, v365)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L51
	} else {
		goto L211
	}
L137:
	;
	goto L157
L138:
	;
	v382 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))) = uint16(v382)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v382
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))) = uint8(v382)
	v388 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 2, 2))) = uint16(v388)
	goto L140
L139:
	;
	goto L140
L140:
	;
	if v376 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v390 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4))) = v390
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 1))) = uint8(v390)
	v396 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 2, 2))) = uint16(v396)
	goto L143
L142:
	;
	goto L143
L143:
	;
	if v378 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v398 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))) = uint16(v398)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))) = v398
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))) = uint8(v398)
	v404 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 2, 2))) = uint16(v404)
	goto L146
L145:
	;
	goto L146
L146:
	;
	goto L148
L148:
	;
	goto L149
L149:
	;
	goto L151
L151:
	;
	goto L152
L152:
	;
	goto L154
L154:
	;
	goto L155
L155:
	;
	goto L137
L157:
	;
	goto L158
L158:
	;
	v438 = m.G0
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v441 = v439 << (uint(int32(3)) % 32)
	v446 = v438 - (v441+int32(27))&int32(1048560)
	m.G0 = v446
	v449 = v441 + int32(12)
	if v449 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	if v365 != 0 {
		goto L190
	} else {
		goto L191
	}
L161:
	;
	if v488 != 0 {
		v542 = v488
		goto L160
	} else {
		goto L177
	}
L162:
	;
	base.MemoryFill(m, v446, int32(0), v449)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v452 = int32(1)
	v456 = F_sp_init_size(m, v446, v439<<(uint(v452)%32)|v452)
	mBase = m.M
	if v456 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v459 = F_sp_mont_norm(m, v446, l4)
	mBase = m.M
	if v459 != 0 {
		v486 = v459
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v488 = v456
	goto L167
L167:
	;
	m.G0 = v438
	goto L161
L168:
	;
	F_sp_clear(m, v446)
	mBase = m.M
	v488 = v486
	goto L167
L169:
	;
	v461 = F_sp_cmp_d(m, v446, int32(1))
	mBase = m.M
	if v461 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v464 = F_sp_copy(m, l1, v365)
	mBase = m.M
	if v464 != 0 {
		v486 = v464
		goto L168
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v475 = F_sp_mulmod(m, l1, v446, l4, v365)
	mBase = m.M
	if v475 != 0 {
		v486 = v475
		goto L168
	} else {
		goto L175
	}
L173:
	;
	v465 = int32(2060)
	v469 = F_sp_copy(m, l1+v465, v365+v465)
	mBase = m.M
	if v469 != 0 {
		v486 = v469
		goto L168
	} else {
		goto L174
	}
L174:
	;
	v470 = int32(4120)
	v474 = F_sp_copy(m, l1+v470, v365+v470)
	mBase = m.M
	v486 = v474
	goto L168
L175:
	;
	v476 = int32(2060)
	v480 = F_sp_mulmod(m, l1+v476, v446, l4, v365+v476)
	mBase = m.M
	if v480 != 0 {
		v486 = v480
		goto L168
	} else {
		goto L176
	}
L176:
	;
	v481 = int32(4120)
	v485 = F_sp_mulmod(m, l1+v481, v446, l4, v365+v481)
	mBase = m.M
	v486 = v485
	goto L168
L177:
	;
	v491 = v15 + int32(12)
	v493 = int32(-98)
	if l4 == int32(0) {
		v529 = v493
		goto L179
	} else {
		goto L180
	}
L178:
	;
	if v529 != 0 {
		v542 = v529
		goto L160
	} else {
		goto L184
	}
L179:
	;
	goto L178
L180:
	;
	if v491 == int32(0) {
		v529 = v493
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v498 == int32(0) {
		v529 = v493
		goto L179
	} else {
		goto L182
	}
L182:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(8))), 0, 4)))
	if v503&int32(1) == int32(0) {
		v529 = v493
		goto L179
	} else {
		goto L183
	}
L183:
	;
	v508 = int32(2)
	v512 = v503*int32(3) ^ v508
	v513 = v512 * v503
	v516 = int32(1)
	v517 = v516 - v513
	v518 = v517 * v517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = (v508 - v513) * v512 * (v518 | v516) * (v518*v518 ^ int32(-1))
	v529 = int32(0)
	goto L179
L184:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v534 = F_ecc_mulmod(m, l0, v365, l2, v15+int32(16), l4, v532, int32(0))
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L51
	} else {
		goto L185
	}
L185:
	;
	if l5 == int32(0) {
		v542 = v534
		goto L160
	} else {
		goto L186
	}
L186:
	;
	if v534 != 0 {
		v542 = v534
		goto L160
	} else {
		goto L187
	}
L187:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v540 = F_ecc_map_ex(m, l2, l4, v538, int32(0))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L51
	} else {
		goto L188
	}
L188:
	;
	v542 = v540
	goto L160
L189:
	;
	if v376 != 0 {
		goto L197
	} else {
		goto L198
	}
L190:
	;
	v544 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))))
	if v544 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	goto L192
L192:
	;
	goto L189
L193:
	;
	v556 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 2))) = uint16(v556)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v556
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 1))) = uint8(v556)
	goto L192
L194:
	;
	v548 = v544 << (uint(int32(2)) % 32)
	if v548 == int32(0) {
		goto L193
	} else {
		goto L195
	}
L195:
	;
	base.MemoryFill(m, v365+int32(8), int32(0), v548)
	goto L193
L196:
	;
	if v378 != 0 {
		goto L204
	} else {
		goto L205
	}
L197:
	;
	v564 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))))
	if v564 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	v576 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4))) = v576
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 1))) = uint8(v576)
	goto L199
L201:
	;
	v568 = v564 << (uint(int32(2)) % 32)
	if v568 == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	base.MemoryFill(m, v365+int32(2068), int32(0), v568)
	goto L200
L203:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 6180, 1))))
	if v603&int32(1) == int32(0) {
		v625 = v542
		goto L56
	} else {
		goto L210
	}
L204:
	;
	v584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
	if v584 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	goto L206
L206:
	;
	goto L203
L207:
	;
	v596 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))) = uint16(v596)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))) = v596
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))) = uint8(v596)
	goto L206
L208:
	;
	v588 = v584 << (uint(int32(2)) % 32)
	if v588 == int32(0) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	base.MemoryFill(m, v365+int32(4128), int32(0), v588)
	goto L207
L210:
	;
	goto L136
L211:
	;
	v625 = v542
	goto L56
L217:
	;
	v650 = v151 + int32(2060)
	if v650 != 0 {
		goto L225
	} else {
		goto L226
	}
L218:
	;
	v630 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
	if v630 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	goto L220
L220:
	;
	goto L217
L221:
	;
	v642 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v642)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))) = v642
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 1))) = uint8(v642)
	goto L220
L222:
	;
	v634 = v630 << (uint(int32(2)) % 32)
	if v634 == int32(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	base.MemoryFill(m, v151+int32(8), int32(0), v634)
	goto L221
L224:
	;
	v672 = v151 + int32(4120)
	if v672 != 0 {
		goto L232
	} else {
		goto L233
	}
L225:
	;
	v652 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 2))))
	if v652 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	goto L224
L228:
	;
	v664 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 2))) = uint16(v664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 8, 4))) = v664
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 4, 1))) = uint8(v664)
	goto L227
L229:
	;
	v656 = v652 << (uint(int32(2)) % 32)
	if v656 == int32(0) {
		goto L228
	} else {
		goto L230
	}
L230:
	;
	base.MemoryFill(m, v151+int32(2068), int32(0), v656)
	goto L228
L231:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 6180, 1))))
	if v693&int32(1) == int32(0) {
		v701 = v625
		goto L1
	} else {
		goto L238
	}
L232:
	;
	v674 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 2))))
	if v674 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	goto L234
L234:
	;
	goto L231
L235:
	;
	v686 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 2))) = uint16(v686)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4))) = v686
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 4, 1))) = uint8(v686)
	goto L234
L236:
	;
	v678 = v674 << (uint(int32(2)) % 32)
	if v678 == int32(0) {
		goto L235
	} else {
		goto L237
	}
L237:
	;
	base.MemoryFill(m, v151+int32(4128), int32(0), v678)
	goto L235
L238:
	;
	F_wolfSSL_Free(m, v151)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L51
	} else {
		goto L239
	}
L239:
	;
	v701 = v625
	goto L1
L240:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if v779 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L241:
	;
	if v705 != 0 {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	v729 = v705 + int32(2060)
	if v729 != 0 {
		goto L250
	} else {
		goto L251
	}
L243:
	;
	v709 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 2))))
	if v709 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	goto L245
L245:
	;
	goto L242
L246:
	;
	v721 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 2))) = uint16(v721)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 8, 4))) = v721
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4, 1))) = uint8(v721)
	goto L245
L247:
	;
	v713 = v709 << (uint(int32(2)) % 32)
	if v713 == int32(0) {
		goto L246
	} else {
		goto L248
	}
L248:
	;
	base.MemoryFill(m, v705+int32(8), int32(0), v713)
	goto L246
L249:
	;
	v751 = v705 + int32(4120)
	if v751 != 0 {
		goto L257
	} else {
		goto L258
	}
L250:
	;
	v731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 2))))
	if v731 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L251:
	;
	goto L252
L252:
	;
	goto L249
L253:
	;
	v743 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 2))) = uint16(v743)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 8, 4))) = v743
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 4, 1))) = uint8(v743)
	goto L252
L254:
	;
	v735 = v731 << (uint(int32(2)) % 32)
	if v735 == int32(0) {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	base.MemoryFill(m, v705+int32(2068), int32(0), v735)
	goto L253
L256:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 6180, 1))))
	if v772&int32(1) == int32(0) {
		goto L240
	} else {
		goto L263
	}
L257:
	;
	v753 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 2))))
	if v753 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L258:
	;
	goto L259
L259:
	;
	goto L256
L260:
	;
	v765 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 2))) = uint16(v765)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 8, 4))) = v765
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 4, 1))) = uint8(v765)
	goto L259
L261:
	;
	v757 = v753 << (uint(int32(2)) % 32)
	if v757 == int32(0) {
		goto L260
	} else {
		goto L262
	}
L262:
	;
	base.MemoryFill(m, v705+int32(4128), int32(0), v757)
	goto L260
L263:
	;
	F_wolfSSL_Free(m, v705)
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		goto L51
	} else {
		goto L264
	}
L264:
	;
	goto L240
L265:
	;
	m.G0 = v15 + int32(32)
	return v701
L266:
	;
	if v779 != 0 {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	v803 = v779 + int32(2060)
	if v803 != 0 {
		goto L275
	} else {
		goto L276
	}
L268:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 2))))
	if v783 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L269:
	;
	goto L270
L270:
	;
	goto L267
L271:
	;
	v795 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 2))) = uint16(v795)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 8, 4))) = v795
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 4, 1))) = uint8(v795)
	goto L270
L272:
	;
	v787 = v783 << (uint(int32(2)) % 32)
	if v787 == int32(0) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	base.MemoryFill(m, v779+int32(8), int32(0), v787)
	goto L271
L274:
	;
	v825 = v779 + int32(4120)
	if v825 != 0 {
		goto L282
	} else {
		goto L283
	}
L275:
	;
	v805 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 2))))
	if v805 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L276:
	;
	goto L277
L277:
	;
	goto L274
L278:
	;
	v817 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 2))) = uint16(v817)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 8, 4))) = v817
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 4, 1))) = uint8(v817)
	goto L277
L279:
	;
	v809 = v805 << (uint(int32(2)) % 32)
	if v809 == int32(0) {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	base.MemoryFill(m, v779+int32(2068), int32(0), v809)
	goto L278
L281:
	;
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 6180, 1))))
	if v846&int32(1) == int32(0) {
		goto L265
	} else {
		goto L288
	}
L282:
	;
	v827 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 2))))
	if v827 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L283:
	;
	goto L284
L284:
	;
	goto L281
L285:
	;
	v839 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 2))) = uint16(v839)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 8, 4))) = v839
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 4, 1))) = uint8(v839)
	goto L284
L286:
	;
	v831 = v827 << (uint(int32(2)) % 32)
	if v831 == int32(0) {
		goto L285
	} else {
		goto L287
	}
L287:
	;
	base.MemoryFill(m, v779+int32(4128), int32(0), v831)
	goto L285
L288:
	;
	F_wolfSSL_Free(m, v779)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L51
	} else {
		goto L289
	}
L289:
	;
	goto L265
}
func F_wc_ecc_new_point_h(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	v3 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(0) {
			return int32(0)
		} else {
			base.MemoryFill(m, v3, int32(0), int32(6184))
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 6180, 1))) = uint8(v14)
			v17 = v3 + int32(2060)
			v19 = v3 + int32(4120)
			if v3 != 0 {
				v23 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v23)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))) = v23
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v23)
				v29 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 2))) = uint16(v29)
			} else {
			}
			if v17 != 0 {
				v31 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v31)
				v37 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v37)
			} else {
			}
			if v19 != 0 {
				v39 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v39)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v39
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v39)
				v45 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 2))) = uint16(v45)
			} else {
			}
			return v3
		}
	}
}
