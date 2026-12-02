package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v337 int32
	_ = v337
	var v338, v338__h uint64
	_, _ = v338, v338__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v341, v341__h uint64
	_, _ = v341, v341__h
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v548 int32
	_ = v548
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = int32(-173)
	if l0 == int32(0) {
		v548 = v28
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v26 + int32(16)
	return v548
L2:
	;
	if l1 == int32(0) {
		v548 = v28
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v548 = v28
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v548 = int32(0)
	goto L1
L6:
	;
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v37
	v40 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	if v40 == v37 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v46 = l0 + int32(251)
	v47 = int32(3)
	v50 = l0 + int32(250)
	v54 = l0 + int32(249)
	v58 = l0 + int32(248)
	v62 = l1
	v63 = l2
	v76 = v40
	goto L8
L8:
	;
	if (v63|v58)&int32(3) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L5
L10:
	;
	v499 = int32(-226)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v500) {
		v548 = v499
		goto L1
	} else {
		goto L61
	}
L11:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89 ^ v90
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93 ^ v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v97 ^ v98
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v101 ^ v102
	goto L10
L12:
	;
	goto L13
L13:
	;
	if (v58^v63)&int32(3) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v58&v47 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v310 = v58
	v311 = v63
	v313 = int32(16)
	goto L16
L16:
	;
	if base.Ui32(v313) < base.Ui32(int32(16)) {
		v351 = v310
		v352 = v311
		v354 = v313
		goto L47
	} else {
		goto L48
	}
L17:
	;
	v162 = v156 + int32(4)
	if base.Ui32(v162) < base.Ui32(v158) {
		goto L34
	} else {
		goto L35
	}
L18:
	;
	v113 = int32(16)
	v155 = v58
	v156 = v63
	v157 = v113
	v158 = v63 + v113
	goto L17
L19:
	;
	goto L20
L20:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v118 = v116 ^ v117
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v118)
	if v54&v47 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v155 = v152
	v156 = v150
	v157 = v151
	v158 = v150 + int32(12)
	goto L17
L22:
	;
	v150 = v63 + int32(1)
	v151 = int32(15)
	v152 = v54
	goto L21
L23:
	;
	goto L24
L24:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v127 = v125 ^ v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v127)
	if v50&v47 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v150 = v63 + int32(2)
	v151 = int32(14)
	v152 = v50
	goto L21
L26:
	;
	goto L27
L27:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 2, 1))))
	v136 = v134 ^ v135
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v136)
	if v46&v47 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v150 = v63 + int32(3)
	v151 = int32(13)
	v152 = v46
	goto L21
L29:
	;
	goto L30
L30:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 3, 1))))
	v145 = v143 ^ v144
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v145)
	v150 = v63 + int32(4)
	v151 = int32(12)
	v152 = l0 + int32(252)
	goto L21
L31:
	;
	v304 = v157 & int32(3)
	if v304 == int32(0) {
		goto L10
	} else {
		goto L46
	}
L32:
	;
	v251 = v228
	v252 = v229
	goto L43
L33:
	;
	v228 = v155
	v229 = v156
	goto L32
L34:
	;
	v164 = v158
	goto L36
L35:
	;
	v164 = v162
	goto L36
L36:
	;
	v165 = v156 ^ int32(-1) + v164
	if base.Ui32(v165) < base.Ui32(int32(28)) {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v169 = v165 & int32(-4)
	if base.B2i32(base.Ui32(v155) < base.Ui32(v162+v169))&base.B2i32(base.Ui32(v156) < base.Ui32(v155+v169+int32(4))) != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v177 = int32(2)
	v180 = int32(base.Ui32(v165)>>(uint(v177)%32)) + int32(1)
	v182 = v180 & int32(2147483644)
	v184 = v182 << (uint(v177) % 32)
	v185 = v156 + v184
	v186 = v184 + v155
	v192 = v155
	v194 = v156
	v197 = v182
	goto L39
L39:
	;
	v210 = int32(0)
	base.Simd_p_fx40(m, v192, v194)
	v217 = int32(16)
	v222 = v197 - int32(4)
	if v222 != 0 {
		v192 = v192 + v217
		v194 = v194 + v217
		v197 = v222
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v182 == v180 {
		v283 = v186
		v284 = v185
		goto L31
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v228 = v186
	v229 = v185
	goto L32
L43:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v271 ^ v272
	v275 = int32(4)
	v276 = v251 + v275
	v278 = v252 + v275
	if base.Ui32(v278) < base.Ui32(v158) {
		v251 = v276
		v252 = v278
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v283 = v276
	v284 = v278
	goto L31
L45:
	;
	goto L44
L46:
	;
	v310 = v283
	v311 = v284
	v313 = v304
	goto L16
L47:
	;
	v358 = v354 & int32(3)
	if v358 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	if base.B2i32(base.Ui32(v311) < base.Ui32(v310+v313))&base.B2i32(base.Ui32(v310) < base.Ui32(v311+v313)) != 0 {
		v351 = v310
		v352 = v311
		v354 = v313
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v337 = int32(0)
	base.Simd_p_fx40(m, v310, v311)
	v345 = v313 & int32(16)
	if v313 == v345 {
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v351 = v310 + v345
	v352 = v311 + v345
	v354 = v313 & int32(3)
	goto L47
L51:
	;
	v364 = v351
	v365 = v352
	v366 = v358
	goto L54
L52:
	;
	v397 = v351
	v398 = v352
	v400 = v354
	goto L53
L53:
	;
	if base.Ui32(v354-int32(1)) < base.Ui32(int32(3)) {
		goto L10
	} else {
		goto L57
	}
L54:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	v386 = v384 ^ v385
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v386)
	v388 = int32(1)
	v389 = v364 + v388
	v391 = v365 + v388
	v393 = v366 - v388
	if v393 != 0 {
		v364 = v389
		v365 = v391
		v366 = v393
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v397 = v389
	v398 = v391
	v400 = v354 & int32(28)
	goto L53
L56:
	;
	goto L55
L57:
	;
	v422 = v397
	v423 = v398
	v425 = v400
	goto L58
L58:
	;
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	v444 = v442 ^ v443
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))) = uint8(v444)
	v446 = int32(1)
	v447 = v422 + v446
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v446)), 0, 1))))
	v452 = v448 ^ v451
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v452)
	v454 = int32(2)
	v455 = v422 + v454
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))))
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v454)), 0, 1))))
	v460 = v456 ^ v459
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))) = uint8(v460)
	v462 = int32(3)
	v463 = v422 + v462
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v462)), 0, 1))))
	v468 = v464 ^ v467
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v468)
	v470 = int32(4)
	v475 = v425 - v470
	if v475 != 0 {
		v422 = v422 + v470
		v423 = v423 + v470
		v425 = v475
		goto L58
	} else {
		goto L60
	}
L59:
	;
	goto L10
L60:
	;
	goto L59
L61:
	;
	v504 = int32(base.Ui32(v500) >> (uint(int32(1)) % 32))
	if v504 == int32(0) {
		v548 = v499
		goto L1
	} else {
		goto L62
	}
L62:
	;
	F_AesEncrypt_C(m, l0, v58, v58, v504, v26+int32(12))
	mBase = m.M
	v510 = int32(0)
	base.Simd_p_fx0(m, v58, v62)
	v514 = int32(16)
	v519 = v76 - int32(1)
	if v519 != 0 {
		v62 = v62 + v514
		v63 = v63 + v514
		v76 = v519
		goto L8
	} else {
		goto L63
	}
L63:
	;
	goto L9
}
func F_wc_ChaCha20Poly1305_Init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v207 = v12
	} else {
		if l1 == int32(0) {
			v207 = v12
		} else {
			if l2 == int32(0) {
				v207 = v12
			} else {
				v19 = int32(0)
				base.MemoryFill(m, l0, v19, int32(160))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))) = uint8(base.B2i32(l3 != v19))
				v25, v25__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v10, int32(16), v25, v25__h)
				base.Simd_p_v128_store(m, v10, v19, v7, v7__h)
				v30 = int32(32)
				v33 = m.G0
				v35 = v33 - v30
				v36 = int32(-173)
				if l0 == v19 {
					v98 = v36
				} else {
					if l1 == int32(0) {
						v98 = v36
					} else {
						switch int32(16) {
						case 0, 16:
							if l1&int32(3) != 0 {
								base.MemoryCopy(m, v35, l1, v30)
								v46 = v35
							} else {
								v46 = l1
							}
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v47
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v49
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v53
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(16))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(20))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v68
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(24))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v74
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(28))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1797285236)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(2036477234)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(857760878)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1634760805)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v80
							v98 = int32(0)
						default:
							v98 = v36
						}
					}
				}
				if v98 != 0 {
					v200 = v98
				} else {
					v99 = int32(0)
					v102 = int32(-173)
					if l0 == v99 {
						v115 = v102
					} else {
						if l2 == int32(0) {
							v115 = v102
						} else {
							v107 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v107
							v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v111
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v99
							v115 = v107
						}
					}
					if v115 != 0 {
						v200 = v115
					} else {
						v118 = F_wc_Chacha_Process(m, l0, v10, v10, int32(32))
						mBase = m.M
						if v118 != 0 {
							v200 = v118
						} else {
							v120 = l0 + int32(68)
							v123 = int32(-173)
							if v10 == int32(0) {
								v178 = v123
							} else {
								if v120 == int32(0) {
									v178 = v123
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v130 & int32(67108863)
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = int32(base.Ui32(v134)>>(uint(int32(2))%32)) & int32(67108611)
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = int32(base.Ui32(v140)>>(uint(int32(4))%32)) & int32(67092735)
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 9, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4))) = int32(base.Ui32(v146)>>(uint(int32(6))%32)) & int32(66076671)
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v153, v153__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v120, int32(20), v153, v153__h)
									v156 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 4))) = v156
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4))) = int32(base.Ui32(v152)>>(uint(int32(8))%32)) & int32(1048575)
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 40, 4))) = v164
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 44, 4))) = v166
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 48, 4))) = v168
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 76, 1))) = uint8(v156)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 56, 4))) = v156
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 52, 4))) = v170
									v178 = v156
								}
							}
							if v178 != 0 {
								v200 = v178
							} else {
								v182 = int32(-173)
								if l0 == int32(0) {
									v195 = v182
								} else {
									if l2 == int32(0) {
										v195 = v182
									} else {
										v187 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v187
										v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v191
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v190
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(1)
										v195 = v187
									}
								}
								if v195 != 0 {
									v200 = v195
								} else {
									v197 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v197)
									v200 = int32(0)
								}
							}
						}
					}
				}
				v201 = base.AtomicFence(m)
				base.Simd_p_v128_store(m, v10, int32(16), v7, v7__h)
				base.Simd_p_v128_store(m, v10, int32(0), v7, v7__h)
				v206 = base.AtomicFence(m)
				v207 = v200
			}
		}
	}
	m.G0 = v10 + int32(32)
	return v207
}
func F_wc_DecryptPKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	v5 = int32(0)
	v12 = int32(-173)
	if l0 == v5 {
		v338 = v12
		return v338
	} else {
		if l2 == int32(0) {
			v338 = v12
			return v338
		} else {
			v17 = int32(-140)
			if l1 == int32(0) {
				v338 = v17
				return v338
			} else {
				if l1 == int32(1) {
					v338 = v17
					return v338
				} else {
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
					if v22 != int32(48) {
						v338 = v17
						return v338
					} else {
						v25 = int32(2)
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
						v27 = base.I32_extend8_s(v26)
						if v27 < int32(0) {
							v31 = v26 & int32(127)
							if v27 != int32(-128) {
								if v31 == int32(1) {
									v49 = int32(3)
									if base.Ui32(l1) < base.Ui32(v49) {
										v338 = v17
										return v338
									} else {
										v53 = int32(128)
										v54 = v49
										v55 = int32(3)
										v56 = v26 & v55
										if base.Ui32(v31-int32(1)) < base.Ui32(v55) {
											v102 = int32(0)
											v109 = int32(2)
											v115 = v102
											v116 = v109 + l0
											v117 = v56
											for {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
												v125 = v122 | v115<<(uint(int32(8))%32)
												v126 = int32(1)
												v129 = v117 - v126
												if v129 != 0 {
													v115 = v125
													v116 = v116 + v126
													v117 = v129
													continue
												} else {
													break
												}
												break
											}
											v134 = v125
										} else {
											v71 = int32(0)
											for {
												v78 = v71 + int32(4)
												if v26&int32(124) != v78 {
													v71 = v78
													continue
												} else {
													break
												}
												break
											}
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78-int32(2))), 0, 4)))
											v89 = int32(8)
											v93 = int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v89)%32)) ^ base.I32_rotr(v83, v89)
											if v56 == int32(0) {
												v134 = v93
											} else {
												v102 = v93
												v109 = v71 + int32(6)
												v115 = v102
												v116 = v109 + l0
												v117 = v56
												for {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
													v125 = v122 | v115<<(uint(int32(8))%32)
													v126 = int32(1)
													v129 = v117 - v126
													if v129 != 0 {
														v115 = v125
														v116 = v116 + v126
														v117 = v129
														continue
													} else {
														break
													}
													break
												}
												v134 = v125
											}
										}
										v145 = v134
										v146 = v54
										v149 = v53
										if v145 < int32(0) {
											v338 = v17
											return v338
										} else {
											if base.Ui32(v145) < base.Ui32(v149) {
												v338 = v17
												return v338
											} else {
												v159 = v145
												v160 = v146
												if base.Ui32(l1) < base.Ui32(v159+v160) {
													v338 = v17
													return v338
												} else {
													v168 = l0 + v160
													v170 = F_DecryptContent(m, v168, l1-v160, l2, l3)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														if v170 <= int32(0) {
															return v170
														} else {
															if v170 != 0 {
																base.MemoryCopy(m, l0, v168, v170)
															} else {
															}
															if v170 == int32(1) {
																v338 = v17
															} else {
																v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
																if v180 != int32(48) {
																	v338 = v17
																} else {
																	v183 = int32(2)
																	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
																	v185 = base.I32_extend8_s(v184)
																	if v185 < int32(0) {
																		v189 = v184 & int32(127)
																		if v185 != int32(-128) {
																			if v189 == int32(1) {
																				v208 = int32(3)
																				if base.Ui32(v170) < base.Ui32(v208) {
																					v338 = v17
																				} else {
																					v212 = int32(128)
																					v213 = v208
																					v214 = int32(3)
																					v215 = v184 & v214
																					if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																						v259 = int32(0)
																						v268 = int32(2)
																						v270 = v268 + l0
																						v272 = v259
																						v275 = v215
																						for {
																							v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																							v284 = v281 | v272<<(uint(int32(8))%32)
																							v285 = int32(1)
																							v288 = v275 - v285
																							if v288 != 0 {
																								v270 = v270 + v285
																								v272 = v284
																								v275 = v288
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v291 = v284
																					} else {
																						v229 = int32(0)
																						for {
																							v237 = v229 + int32(4)
																							if v184&int32(124) != v237 {
																								v229 = v237
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																						v248 = int32(8)
																						v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																						if v215 == int32(0) {
																							v291 = v252
																						} else {
																							v259 = v252
																							v268 = v229 + int32(6)
																							v270 = v268 + l0
																							v272 = v259
																							v275 = v215
																							for {
																								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																								v284 = v281 | v272<<(uint(int32(8))%32)
																								v285 = int32(1)
																								v288 = v275 - v285
																								if v288 != 0 {
																									v270 = v270 + v285
																									v272 = v284
																									v275 = v288
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v291 = v284
																						}
																					}
																					v302 = v291
																					v305 = v213
																					v306 = v212
																					if v302 < int32(0) {
																						v338 = v17
																					} else {
																						if base.Ui32(v302) < base.Ui32(v306) {
																							v338 = v17
																						} else {
																							v316 = v302
																							v319 = v305
																							v326 = v316 + v319
																							if base.Ui32(v170) < base.Ui32(v326) {
																								v328 = int32(-140)
																							} else {
																								v328 = v326
																							}
																							v338 = v328
																						}
																					}
																				}
																			} else {
																				if base.Ui32(int32(4)) < base.Ui32(v189) {
																					v338 = v17
																				} else {
																					v203 = int32(1) << (uint(v189<<(uint(int32(3))%32)-int32(8)) % 32)
																					v205 = v189 + int32(2)
																					if base.Ui32(v170) < base.Ui32(v205) {
																						v338 = v17
																					} else {
																						if v189 != 0 {
																							v212 = v203
																							v213 = v205
																							v214 = int32(3)
																							v215 = v184 & v214
																							if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																								v259 = int32(0)
																								v268 = int32(2)
																								v270 = v268 + l0
																								v272 = v259
																								v275 = v215
																								for {
																									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																									v284 = v281 | v272<<(uint(int32(8))%32)
																									v285 = int32(1)
																									v288 = v275 - v285
																									if v288 != 0 {
																										v270 = v270 + v285
																										v272 = v284
																										v275 = v288
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v291 = v284
																							} else {
																								v229 = int32(0)
																								for {
																									v237 = v229 + int32(4)
																									if v184&int32(124) != v237 {
																										v229 = v237
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																								v248 = int32(8)
																								v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																								if v215 == int32(0) {
																									v291 = v252
																								} else {
																									v259 = v252
																									v268 = v229 + int32(6)
																									v270 = v268 + l0
																									v272 = v259
																									v275 = v215
																									for {
																										v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																										v284 = v281 | v272<<(uint(int32(8))%32)
																										v285 = int32(1)
																										v288 = v275 - v285
																										if v288 != 0 {
																											v270 = v270 + v285
																											v272 = v284
																											v275 = v288
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v291 = v284
																								}
																							}
																							v302 = v291
																							v305 = v213
																							v306 = v212
																						} else {
																							v302 = int32(0)
																							v305 = v183
																							v306 = v203
																						}
																						if v302 < int32(0) {
																							v338 = v17
																						} else {
																							if base.Ui32(v302) < base.Ui32(v306) {
																								v338 = v17
																							} else {
																								v316 = v302
																								v319 = v305
																								v326 = v316 + v319
																								if base.Ui32(v170) < base.Ui32(v326) {
																									v328 = int32(-140)
																								} else {
																									v328 = v326
																								}
																								v338 = v328
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v203 = int32(0)
																			v205 = v189 + int32(2)
																			if base.Ui32(v170) < base.Ui32(v205) {
																				v338 = v17
																			} else {
																				if v189 != 0 {
																					v212 = v203
																					v213 = v205
																					v214 = int32(3)
																					v215 = v184 & v214
																					if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																						v259 = int32(0)
																						v268 = int32(2)
																						v270 = v268 + l0
																						v272 = v259
																						v275 = v215
																						for {
																							v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																							v284 = v281 | v272<<(uint(int32(8))%32)
																							v285 = int32(1)
																							v288 = v275 - v285
																							if v288 != 0 {
																								v270 = v270 + v285
																								v272 = v284
																								v275 = v288
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v291 = v284
																					} else {
																						v229 = int32(0)
																						for {
																							v237 = v229 + int32(4)
																							if v184&int32(124) != v237 {
																								v229 = v237
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																						v248 = int32(8)
																						v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																						if v215 == int32(0) {
																							v291 = v252
																						} else {
																							v259 = v252
																							v268 = v229 + int32(6)
																							v270 = v268 + l0
																							v272 = v259
																							v275 = v215
																							for {
																								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																								v284 = v281 | v272<<(uint(int32(8))%32)
																								v285 = int32(1)
																								v288 = v275 - v285
																								if v288 != 0 {
																									v270 = v270 + v285
																									v272 = v284
																									v275 = v288
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v291 = v284
																						}
																					}
																					v302 = v291
																					v305 = v213
																					v306 = v212
																				} else {
																					v302 = int32(0)
																					v305 = v183
																					v306 = v203
																				}
																				if v302 < int32(0) {
																					v338 = v17
																				} else {
																					if base.Ui32(v302) < base.Ui32(v306) {
																						v338 = v17
																					} else {
																						v316 = v302
																						v319 = v305
																						v326 = v316 + v319
																						if base.Ui32(v170) < base.Ui32(v326) {
																							v328 = int32(-140)
																						} else {
																							v328 = v326
																						}
																						v338 = v328
																					}
																				}
																			}
																		}
																	} else {
																		v316 = v184
																		v319 = v183
																		v326 = v316 + v319
																		if base.Ui32(v170) < base.Ui32(v326) {
																			v328 = int32(-140)
																		} else {
																			v328 = v326
																		}
																		v338 = v328
																	}
																}
															}
															return v338
														}
													}
												}
											}
										}
									}
								} else {
									if base.Ui32(int32(4)) < base.Ui32(v31) {
										v338 = v17
										return v338
									} else {
										v44 = int32(1) << (uint(v31<<(uint(int32(3))%32)-int32(8)) % 32)
										v46 = v31 + int32(2)
										if base.Ui32(l1) < base.Ui32(v46) {
											v338 = v17
											return v338
										} else {
											if v31 != 0 {
												v53 = v44
												v54 = v46
												v55 = int32(3)
												v56 = v26 & v55
												if base.Ui32(v31-int32(1)) < base.Ui32(v55) {
													v102 = int32(0)
													v109 = int32(2)
													v115 = v102
													v116 = v109 + l0
													v117 = v56
													for {
														v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
														v125 = v122 | v115<<(uint(int32(8))%32)
														v126 = int32(1)
														v129 = v117 - v126
														if v129 != 0 {
															v115 = v125
															v116 = v116 + v126
															v117 = v129
															continue
														} else {
															break
														}
														break
													}
													v134 = v125
												} else {
													v71 = int32(0)
													for {
														v78 = v71 + int32(4)
														if v26&int32(124) != v78 {
															v71 = v78
															continue
														} else {
															break
														}
														break
													}
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78-int32(2))), 0, 4)))
													v89 = int32(8)
													v93 = int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v89)%32)) ^ base.I32_rotr(v83, v89)
													if v56 == int32(0) {
														v134 = v93
													} else {
														v102 = v93
														v109 = v71 + int32(6)
														v115 = v102
														v116 = v109 + l0
														v117 = v56
														for {
															v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
															v125 = v122 | v115<<(uint(int32(8))%32)
															v126 = int32(1)
															v129 = v117 - v126
															if v129 != 0 {
																v115 = v125
																v116 = v116 + v126
																v117 = v129
																continue
															} else {
																break
															}
															break
														}
														v134 = v125
													}
												}
												v145 = v134
												v146 = v54
												v149 = v53
											} else {
												v145 = int32(0)
												v146 = v25
												v149 = v44
											}
											if v145 < int32(0) {
												v338 = v17
												return v338
											} else {
												if base.Ui32(v145) < base.Ui32(v149) {
													v338 = v17
													return v338
												} else {
													v159 = v145
													v160 = v146
													if base.Ui32(l1) < base.Ui32(v159+v160) {
														v338 = v17
														return v338
													} else {
														v168 = l0 + v160
														v170 = F_DecryptContent(m, v168, l1-v160, l2, l3)
														mBase = m.M
														v173 = m.ExcPending
														if v173 != 0 {
															return int32(0)
														} else {
															if v170 <= int32(0) {
																return v170
															} else {
																if v170 != 0 {
																	base.MemoryCopy(m, l0, v168, v170)
																} else {
																}
																if v170 == int32(1) {
																	v338 = v17
																} else {
																	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
																	if v180 != int32(48) {
																		v338 = v17
																	} else {
																		v183 = int32(2)
																		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
																		v185 = base.I32_extend8_s(v184)
																		if v185 < int32(0) {
																			v189 = v184 & int32(127)
																			if v185 != int32(-128) {
																				if v189 == int32(1) {
																					v208 = int32(3)
																					if base.Ui32(v170) < base.Ui32(v208) {
																						v338 = v17
																					} else {
																						v212 = int32(128)
																						v213 = v208
																						v214 = int32(3)
																						v215 = v184 & v214
																						if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																							v259 = int32(0)
																							v268 = int32(2)
																							v270 = v268 + l0
																							v272 = v259
																							v275 = v215
																							for {
																								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																								v284 = v281 | v272<<(uint(int32(8))%32)
																								v285 = int32(1)
																								v288 = v275 - v285
																								if v288 != 0 {
																									v270 = v270 + v285
																									v272 = v284
																									v275 = v288
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v291 = v284
																						} else {
																							v229 = int32(0)
																							for {
																								v237 = v229 + int32(4)
																								if v184&int32(124) != v237 {
																									v229 = v237
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																							v248 = int32(8)
																							v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																							if v215 == int32(0) {
																								v291 = v252
																							} else {
																								v259 = v252
																								v268 = v229 + int32(6)
																								v270 = v268 + l0
																								v272 = v259
																								v275 = v215
																								for {
																									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																									v284 = v281 | v272<<(uint(int32(8))%32)
																									v285 = int32(1)
																									v288 = v275 - v285
																									if v288 != 0 {
																										v270 = v270 + v285
																										v272 = v284
																										v275 = v288
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v291 = v284
																							}
																						}
																						v302 = v291
																						v305 = v213
																						v306 = v212
																						if v302 < int32(0) {
																							v338 = v17
																						} else {
																							if base.Ui32(v302) < base.Ui32(v306) {
																								v338 = v17
																							} else {
																								v316 = v302
																								v319 = v305
																								v326 = v316 + v319
																								if base.Ui32(v170) < base.Ui32(v326) {
																									v328 = int32(-140)
																								} else {
																									v328 = v326
																								}
																								v338 = v328
																							}
																						}
																					}
																				} else {
																					if base.Ui32(int32(4)) < base.Ui32(v189) {
																						v338 = v17
																					} else {
																						v203 = int32(1) << (uint(v189<<(uint(int32(3))%32)-int32(8)) % 32)
																						v205 = v189 + int32(2)
																						if base.Ui32(v170) < base.Ui32(v205) {
																							v338 = v17
																						} else {
																							if v189 != 0 {
																								v212 = v203
																								v213 = v205
																								v214 = int32(3)
																								v215 = v184 & v214
																								if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																									v259 = int32(0)
																									v268 = int32(2)
																									v270 = v268 + l0
																									v272 = v259
																									v275 = v215
																									for {
																										v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																										v284 = v281 | v272<<(uint(int32(8))%32)
																										v285 = int32(1)
																										v288 = v275 - v285
																										if v288 != 0 {
																											v270 = v270 + v285
																											v272 = v284
																											v275 = v288
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v291 = v284
																								} else {
																									v229 = int32(0)
																									for {
																										v237 = v229 + int32(4)
																										if v184&int32(124) != v237 {
																											v229 = v237
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																									v248 = int32(8)
																									v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																									if v215 == int32(0) {
																										v291 = v252
																									} else {
																										v259 = v252
																										v268 = v229 + int32(6)
																										v270 = v268 + l0
																										v272 = v259
																										v275 = v215
																										for {
																											v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																											v284 = v281 | v272<<(uint(int32(8))%32)
																											v285 = int32(1)
																											v288 = v275 - v285
																											if v288 != 0 {
																												v270 = v270 + v285
																												v272 = v284
																												v275 = v288
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v291 = v284
																									}
																								}
																								v302 = v291
																								v305 = v213
																								v306 = v212
																							} else {
																								v302 = int32(0)
																								v305 = v183
																								v306 = v203
																							}
																							if v302 < int32(0) {
																								v338 = v17
																							} else {
																								if base.Ui32(v302) < base.Ui32(v306) {
																									v338 = v17
																								} else {
																									v316 = v302
																									v319 = v305
																									v326 = v316 + v319
																									if base.Ui32(v170) < base.Ui32(v326) {
																										v328 = int32(-140)
																									} else {
																										v328 = v326
																									}
																									v338 = v328
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v203 = int32(0)
																				v205 = v189 + int32(2)
																				if base.Ui32(v170) < base.Ui32(v205) {
																					v338 = v17
																				} else {
																					if v189 != 0 {
																						v212 = v203
																						v213 = v205
																						v214 = int32(3)
																						v215 = v184 & v214
																						if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																							v259 = int32(0)
																							v268 = int32(2)
																							v270 = v268 + l0
																							v272 = v259
																							v275 = v215
																							for {
																								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																								v284 = v281 | v272<<(uint(int32(8))%32)
																								v285 = int32(1)
																								v288 = v275 - v285
																								if v288 != 0 {
																									v270 = v270 + v285
																									v272 = v284
																									v275 = v288
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v291 = v284
																						} else {
																							v229 = int32(0)
																							for {
																								v237 = v229 + int32(4)
																								if v184&int32(124) != v237 {
																									v229 = v237
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																							v248 = int32(8)
																							v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																							if v215 == int32(0) {
																								v291 = v252
																							} else {
																								v259 = v252
																								v268 = v229 + int32(6)
																								v270 = v268 + l0
																								v272 = v259
																								v275 = v215
																								for {
																									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																									v284 = v281 | v272<<(uint(int32(8))%32)
																									v285 = int32(1)
																									v288 = v275 - v285
																									if v288 != 0 {
																										v270 = v270 + v285
																										v272 = v284
																										v275 = v288
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v291 = v284
																							}
																						}
																						v302 = v291
																						v305 = v213
																						v306 = v212
																					} else {
																						v302 = int32(0)
																						v305 = v183
																						v306 = v203
																					}
																					if v302 < int32(0) {
																						v338 = v17
																					} else {
																						if base.Ui32(v302) < base.Ui32(v306) {
																							v338 = v17
																						} else {
																							v316 = v302
																							v319 = v305
																							v326 = v316 + v319
																							if base.Ui32(v170) < base.Ui32(v326) {
																								v328 = int32(-140)
																							} else {
																								v328 = v326
																							}
																							v338 = v328
																						}
																					}
																				}
																			}
																		} else {
																			v316 = v184
																			v319 = v183
																			v326 = v316 + v319
																			if base.Ui32(v170) < base.Ui32(v326) {
																				v328 = int32(-140)
																			} else {
																				v328 = v326
																			}
																			v338 = v328
																		}
																	}
																}
																return v338
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v44 = v5
								v46 = v31 + int32(2)
								if base.Ui32(l1) < base.Ui32(v46) {
									v338 = v17
									return v338
								} else {
									if v31 != 0 {
										v53 = v44
										v54 = v46
										v55 = int32(3)
										v56 = v26 & v55
										if base.Ui32(v31-int32(1)) < base.Ui32(v55) {
											v102 = int32(0)
											v109 = int32(2)
											v115 = v102
											v116 = v109 + l0
											v117 = v56
											for {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
												v125 = v122 | v115<<(uint(int32(8))%32)
												v126 = int32(1)
												v129 = v117 - v126
												if v129 != 0 {
													v115 = v125
													v116 = v116 + v126
													v117 = v129
													continue
												} else {
													break
												}
												break
											}
											v134 = v125
										} else {
											v71 = int32(0)
											for {
												v78 = v71 + int32(4)
												if v26&int32(124) != v78 {
													v71 = v78
													continue
												} else {
													break
												}
												break
											}
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78-int32(2))), 0, 4)))
											v89 = int32(8)
											v93 = int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v89)%32)) ^ base.I32_rotr(v83, v89)
											if v56 == int32(0) {
												v134 = v93
											} else {
												v102 = v93
												v109 = v71 + int32(6)
												v115 = v102
												v116 = v109 + l0
												v117 = v56
												for {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
													v125 = v122 | v115<<(uint(int32(8))%32)
													v126 = int32(1)
													v129 = v117 - v126
													if v129 != 0 {
														v115 = v125
														v116 = v116 + v126
														v117 = v129
														continue
													} else {
														break
													}
													break
												}
												v134 = v125
											}
										}
										v145 = v134
										v146 = v54
										v149 = v53
									} else {
										v145 = int32(0)
										v146 = v25
										v149 = v44
									}
									if v145 < int32(0) {
										v338 = v17
										return v338
									} else {
										if base.Ui32(v145) < base.Ui32(v149) {
											v338 = v17
											return v338
										} else {
											v159 = v145
											v160 = v146
											if base.Ui32(l1) < base.Ui32(v159+v160) {
												v338 = v17
												return v338
											} else {
												v168 = l0 + v160
												v170 = F_DecryptContent(m, v168, l1-v160, l2, l3)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
													return int32(0)
												} else {
													if v170 <= int32(0) {
														return v170
													} else {
														if v170 != 0 {
															base.MemoryCopy(m, l0, v168, v170)
														} else {
														}
														if v170 == int32(1) {
															v338 = v17
														} else {
															v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
															if v180 != int32(48) {
																v338 = v17
															} else {
																v183 = int32(2)
																v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
																v185 = base.I32_extend8_s(v184)
																if v185 < int32(0) {
																	v189 = v184 & int32(127)
																	if v185 != int32(-128) {
																		if v189 == int32(1) {
																			v208 = int32(3)
																			if base.Ui32(v170) < base.Ui32(v208) {
																				v338 = v17
																			} else {
																				v212 = int32(128)
																				v213 = v208
																				v214 = int32(3)
																				v215 = v184 & v214
																				if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																					v259 = int32(0)
																					v268 = int32(2)
																					v270 = v268 + l0
																					v272 = v259
																					v275 = v215
																					for {
																						v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																						v284 = v281 | v272<<(uint(int32(8))%32)
																						v285 = int32(1)
																						v288 = v275 - v285
																						if v288 != 0 {
																							v270 = v270 + v285
																							v272 = v284
																							v275 = v288
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v291 = v284
																				} else {
																					v229 = int32(0)
																					for {
																						v237 = v229 + int32(4)
																						if v184&int32(124) != v237 {
																							v229 = v237
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																					v248 = int32(8)
																					v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																					if v215 == int32(0) {
																						v291 = v252
																					} else {
																						v259 = v252
																						v268 = v229 + int32(6)
																						v270 = v268 + l0
																						v272 = v259
																						v275 = v215
																						for {
																							v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																							v284 = v281 | v272<<(uint(int32(8))%32)
																							v285 = int32(1)
																							v288 = v275 - v285
																							if v288 != 0 {
																								v270 = v270 + v285
																								v272 = v284
																								v275 = v288
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v291 = v284
																					}
																				}
																				v302 = v291
																				v305 = v213
																				v306 = v212
																				if v302 < int32(0) {
																					v338 = v17
																				} else {
																					if base.Ui32(v302) < base.Ui32(v306) {
																						v338 = v17
																					} else {
																						v316 = v302
																						v319 = v305
																						v326 = v316 + v319
																						if base.Ui32(v170) < base.Ui32(v326) {
																							v328 = int32(-140)
																						} else {
																							v328 = v326
																						}
																						v338 = v328
																					}
																				}
																			}
																		} else {
																			if base.Ui32(int32(4)) < base.Ui32(v189) {
																				v338 = v17
																			} else {
																				v203 = int32(1) << (uint(v189<<(uint(int32(3))%32)-int32(8)) % 32)
																				v205 = v189 + int32(2)
																				if base.Ui32(v170) < base.Ui32(v205) {
																					v338 = v17
																				} else {
																					if v189 != 0 {
																						v212 = v203
																						v213 = v205
																						v214 = int32(3)
																						v215 = v184 & v214
																						if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																							v259 = int32(0)
																							v268 = int32(2)
																							v270 = v268 + l0
																							v272 = v259
																							v275 = v215
																							for {
																								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																								v284 = v281 | v272<<(uint(int32(8))%32)
																								v285 = int32(1)
																								v288 = v275 - v285
																								if v288 != 0 {
																									v270 = v270 + v285
																									v272 = v284
																									v275 = v288
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v291 = v284
																						} else {
																							v229 = int32(0)
																							for {
																								v237 = v229 + int32(4)
																								if v184&int32(124) != v237 {
																									v229 = v237
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																							v248 = int32(8)
																							v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																							if v215 == int32(0) {
																								v291 = v252
																							} else {
																								v259 = v252
																								v268 = v229 + int32(6)
																								v270 = v268 + l0
																								v272 = v259
																								v275 = v215
																								for {
																									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																									v284 = v281 | v272<<(uint(int32(8))%32)
																									v285 = int32(1)
																									v288 = v275 - v285
																									if v288 != 0 {
																										v270 = v270 + v285
																										v272 = v284
																										v275 = v288
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v291 = v284
																							}
																						}
																						v302 = v291
																						v305 = v213
																						v306 = v212
																					} else {
																						v302 = int32(0)
																						v305 = v183
																						v306 = v203
																					}
																					if v302 < int32(0) {
																						v338 = v17
																					} else {
																						if base.Ui32(v302) < base.Ui32(v306) {
																							v338 = v17
																						} else {
																							v316 = v302
																							v319 = v305
																							v326 = v316 + v319
																							if base.Ui32(v170) < base.Ui32(v326) {
																								v328 = int32(-140)
																							} else {
																								v328 = v326
																							}
																							v338 = v328
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v203 = int32(0)
																		v205 = v189 + int32(2)
																		if base.Ui32(v170) < base.Ui32(v205) {
																			v338 = v17
																		} else {
																			if v189 != 0 {
																				v212 = v203
																				v213 = v205
																				v214 = int32(3)
																				v215 = v184 & v214
																				if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																					v259 = int32(0)
																					v268 = int32(2)
																					v270 = v268 + l0
																					v272 = v259
																					v275 = v215
																					for {
																						v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																						v284 = v281 | v272<<(uint(int32(8))%32)
																						v285 = int32(1)
																						v288 = v275 - v285
																						if v288 != 0 {
																							v270 = v270 + v285
																							v272 = v284
																							v275 = v288
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v291 = v284
																				} else {
																					v229 = int32(0)
																					for {
																						v237 = v229 + int32(4)
																						if v184&int32(124) != v237 {
																							v229 = v237
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																					v248 = int32(8)
																					v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																					if v215 == int32(0) {
																						v291 = v252
																					} else {
																						v259 = v252
																						v268 = v229 + int32(6)
																						v270 = v268 + l0
																						v272 = v259
																						v275 = v215
																						for {
																							v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																							v284 = v281 | v272<<(uint(int32(8))%32)
																							v285 = int32(1)
																							v288 = v275 - v285
																							if v288 != 0 {
																								v270 = v270 + v285
																								v272 = v284
																								v275 = v288
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v291 = v284
																					}
																				}
																				v302 = v291
																				v305 = v213
																				v306 = v212
																			} else {
																				v302 = int32(0)
																				v305 = v183
																				v306 = v203
																			}
																			if v302 < int32(0) {
																				v338 = v17
																			} else {
																				if base.Ui32(v302) < base.Ui32(v306) {
																					v338 = v17
																				} else {
																					v316 = v302
																					v319 = v305
																					v326 = v316 + v319
																					if base.Ui32(v170) < base.Ui32(v326) {
																						v328 = int32(-140)
																					} else {
																						v328 = v326
																					}
																					v338 = v328
																				}
																			}
																		}
																	}
																} else {
																	v316 = v184
																	v319 = v183
																	v326 = v316 + v319
																	if base.Ui32(v170) < base.Ui32(v326) {
																		v328 = int32(-140)
																	} else {
																		v328 = v326
																	}
																	v338 = v328
																}
															}
														}
														return v338
													}
												}
											}
										}
									}
								}
							}
						} else {
							v159 = v26
							v160 = v25
							if base.Ui32(l1) < base.Ui32(v159+v160) {
								v338 = v17
								return v338
							} else {
								v168 = l0 + v160
								v170 = F_DecryptContent(m, v168, l1-v160, l2, l3)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
									return int32(0)
								} else {
									if v170 <= int32(0) {
										return v170
									} else {
										if v170 != 0 {
											base.MemoryCopy(m, l0, v168, v170)
										} else {
										}
										if v170 == int32(1) {
											v338 = v17
										} else {
											v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
											if v180 != int32(48) {
												v338 = v17
											} else {
												v183 = int32(2)
												v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
												v185 = base.I32_extend8_s(v184)
												if v185 < int32(0) {
													v189 = v184 & int32(127)
													if v185 != int32(-128) {
														if v189 == int32(1) {
															v208 = int32(3)
															if base.Ui32(v170) < base.Ui32(v208) {
																v338 = v17
															} else {
																v212 = int32(128)
																v213 = v208
																v214 = int32(3)
																v215 = v184 & v214
																if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																	v259 = int32(0)
																	v268 = int32(2)
																	v270 = v268 + l0
																	v272 = v259
																	v275 = v215
																	for {
																		v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																		v284 = v281 | v272<<(uint(int32(8))%32)
																		v285 = int32(1)
																		v288 = v275 - v285
																		if v288 != 0 {
																			v270 = v270 + v285
																			v272 = v284
																			v275 = v288
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v291 = v284
																} else {
																	v229 = int32(0)
																	for {
																		v237 = v229 + int32(4)
																		if v184&int32(124) != v237 {
																			v229 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																	v248 = int32(8)
																	v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																	if v215 == int32(0) {
																		v291 = v252
																	} else {
																		v259 = v252
																		v268 = v229 + int32(6)
																		v270 = v268 + l0
																		v272 = v259
																		v275 = v215
																		for {
																			v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																			v284 = v281 | v272<<(uint(int32(8))%32)
																			v285 = int32(1)
																			v288 = v275 - v285
																			if v288 != 0 {
																				v270 = v270 + v285
																				v272 = v284
																				v275 = v288
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v291 = v284
																	}
																}
																v302 = v291
																v305 = v213
																v306 = v212
																if v302 < int32(0) {
																	v338 = v17
																} else {
																	if base.Ui32(v302) < base.Ui32(v306) {
																		v338 = v17
																	} else {
																		v316 = v302
																		v319 = v305
																		v326 = v316 + v319
																		if base.Ui32(v170) < base.Ui32(v326) {
																			v328 = int32(-140)
																		} else {
																			v328 = v326
																		}
																		v338 = v328
																	}
																}
															}
														} else {
															if base.Ui32(int32(4)) < base.Ui32(v189) {
																v338 = v17
															} else {
																v203 = int32(1) << (uint(v189<<(uint(int32(3))%32)-int32(8)) % 32)
																v205 = v189 + int32(2)
																if base.Ui32(v170) < base.Ui32(v205) {
																	v338 = v17
																} else {
																	if v189 != 0 {
																		v212 = v203
																		v213 = v205
																		v214 = int32(3)
																		v215 = v184 & v214
																		if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																			v259 = int32(0)
																			v268 = int32(2)
																			v270 = v268 + l0
																			v272 = v259
																			v275 = v215
																			for {
																				v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																				v284 = v281 | v272<<(uint(int32(8))%32)
																				v285 = int32(1)
																				v288 = v275 - v285
																				if v288 != 0 {
																					v270 = v270 + v285
																					v272 = v284
																					v275 = v288
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v291 = v284
																		} else {
																			v229 = int32(0)
																			for {
																				v237 = v229 + int32(4)
																				if v184&int32(124) != v237 {
																					v229 = v237
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																			v248 = int32(8)
																			v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																			if v215 == int32(0) {
																				v291 = v252
																			} else {
																				v259 = v252
																				v268 = v229 + int32(6)
																				v270 = v268 + l0
																				v272 = v259
																				v275 = v215
																				for {
																					v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																					v284 = v281 | v272<<(uint(int32(8))%32)
																					v285 = int32(1)
																					v288 = v275 - v285
																					if v288 != 0 {
																						v270 = v270 + v285
																						v272 = v284
																						v275 = v288
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v291 = v284
																			}
																		}
																		v302 = v291
																		v305 = v213
																		v306 = v212
																	} else {
																		v302 = int32(0)
																		v305 = v183
																		v306 = v203
																	}
																	if v302 < int32(0) {
																		v338 = v17
																	} else {
																		if base.Ui32(v302) < base.Ui32(v306) {
																			v338 = v17
																		} else {
																			v316 = v302
																			v319 = v305
																			v326 = v316 + v319
																			if base.Ui32(v170) < base.Ui32(v326) {
																				v328 = int32(-140)
																			} else {
																				v328 = v326
																			}
																			v338 = v328
																		}
																	}
																}
															}
														}
													} else {
														v203 = int32(0)
														v205 = v189 + int32(2)
														if base.Ui32(v170) < base.Ui32(v205) {
															v338 = v17
														} else {
															if v189 != 0 {
																v212 = v203
																v213 = v205
																v214 = int32(3)
																v215 = v184 & v214
																if base.Ui32(v189-int32(1)) < base.Ui32(v214) {
																	v259 = int32(0)
																	v268 = int32(2)
																	v270 = v268 + l0
																	v272 = v259
																	v275 = v215
																	for {
																		v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																		v284 = v281 | v272<<(uint(int32(8))%32)
																		v285 = int32(1)
																		v288 = v275 - v285
																		if v288 != 0 {
																			v270 = v270 + v285
																			v272 = v284
																			v275 = v288
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v291 = v284
																} else {
																	v229 = int32(0)
																	for {
																		v237 = v229 + int32(4)
																		if v184&int32(124) != v237 {
																			v229 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v237-int32(2))), 0, 4)))
																	v248 = int32(8)
																	v252 = int32(base.Ui32((v242^base.I32_rotr(v242, int32(16)))&int32(-16711936))>>(uint(v248)%32)) ^ base.I32_rotr(v242, v248)
																	if v215 == int32(0) {
																		v291 = v252
																	} else {
																		v259 = v252
																		v268 = v229 + int32(6)
																		v270 = v268 + l0
																		v272 = v259
																		v275 = v215
																		for {
																			v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
																			v284 = v281 | v272<<(uint(int32(8))%32)
																			v285 = int32(1)
																			v288 = v275 - v285
																			if v288 != 0 {
																				v270 = v270 + v285
																				v272 = v284
																				v275 = v288
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v291 = v284
																	}
																}
																v302 = v291
																v305 = v213
																v306 = v212
															} else {
																v302 = int32(0)
																v305 = v183
																v306 = v203
															}
															if v302 < int32(0) {
																v338 = v17
															} else {
																if base.Ui32(v302) < base.Ui32(v306) {
																	v338 = v17
																} else {
																	v316 = v302
																	v319 = v305
																	v326 = v316 + v319
																	if base.Ui32(v170) < base.Ui32(v326) {
																		v328 = int32(-140)
																	} else {
																		v328 = v326
																	}
																	v338 = v328
																}
															}
														}
													}
												} else {
													v316 = v184
													v319 = v183
													v326 = v316 + v319
													if base.Ui32(v170) < base.Ui32(v326) {
														v328 = int32(-140)
													} else {
														v328 = v326
													}
													v338 = v328
												}
											}
										}
										return v338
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
func F_wc_Des3Init(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = l1
		return int32(0)
	}
}
func F_wc_Des3_CbcEncryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(416)
	m.G0 = v10
	if v10 == v6 {
		v19 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 400, 4))) = v6
		v19 = int32(0)
	}
	if v19 == int32(0) {
		v22 = int32(0)
		v24 = int32(-173)
		if v10 == v22 {
			v64 = v24
		} else {
			if l3 == int32(0) {
				v64 = v24
			} else {
				v31 = int32(0)
				base.MemoryFill(m, v10, v31, int32(128))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 392, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 4))) = v31
				F_DesSetKey(m, l3+v31, v22, v10)
				mBase = m.M
				F_DesSetKey(m, l3+int32(8), int32(1), v10+int32(128))
				mBase = m.M
				F_DesSetKey(m, l3+int32(16), v22, v10+int32(256))
				mBase = m.M
				if l4 != 0 {
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					v61 = v59
				} else {
					v61 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 8))) = v61
				v64 = int32(0)
			}
		}
		if v64 == int32(0) {
			v67 = F_wc_Des3_CbcEncrypt(m, v10, l0, l1, l2)
			mBase = m.M
			v68 = v67
		} else {
			v68 = v64
		}
		v69 = v68
	} else {
		v69 = v19
	}
	m.G0 = v10 + int32(416)
	return v69
}
func F_wc_DhGeneratePublic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	v7 = int32(-173)
	if l0 == int32(0) {
		v59 = v7
	} else {
		if l1 == int32(0) {
			v59 = v7
		} else {
			if l2 == int32(0) {
				v59 = v7
			} else {
				if l3 == int32(0) {
					v59 = v7
				} else {
					if l4 == int32(0) {
						v59 = v7
					} else {
						v19 = m.G0
						v21 = v19 - int32(4128)
						m.G0 = v21
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v24 = F_sp_unsigned_bin_size(m, l0)
						mBase = m.M
						if base.Ui32(v23) < base.Ui32(v24) {
							v55 = int32(-234)
						} else {
							v29 = int32(0)
							v33 = F_sp_init_multi(m, v21+int32(2064), v21, v29, v29, v29, v29)
							mBase = m.M
							if v33 != 0 {
								v55 = int32(-110)
							} else {
								v38 = F_sp_read_unsigned_bin(m, v21+int32(2064), l1, l2)
								mBase = m.M
								if v38 != 0 {
									v50 = int32(-111)
								} else {
									v44 = F_sp_exptmod(m, l0+int32(2060), v21+int32(2064), l0, v21)
									mBase = m.M
									if v44 != 0 {
										v50 = int32(-112)
									} else {
										v46 = F_sp_to_unsigned_bin(m, v21, l3)
										mBase = m.M
										if v46 != 0 {
											v50 = int32(-113)
										} else {
											v47 = F_sp_unsigned_bin_size(m, v21)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v47
											v50 = int32(0)
										}
									}
								}
								F_sp_clear(m, v21)
								mBase = m.M
								F_sp_forcezero(m, v21+int32(2064))
								mBase = m.M
								v55 = v50
							}
						}
						m.G0 = v21 + int32(4128)
						v59 = v55
					}
				}
			}
		}
	}
	return v59
}
func F_wc_EccKeyToPKCS8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_eccToPKCS8(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_Ed25519PublicKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v8 = m.G0
	v10 = v8 - int32(144)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(32)
	if l0 == int32(0) {
		v110 = int32(-173)
	} else {
		v18 = v10 + int32(16)
		v20 = v10 + int32(12)
		v22 = int32(-173)
		if l0 == int32(0) {
			v52 = v22
			v54 = v52
		} else {
			if v18 == int32(0) {
				v52 = v22
				v54 = v52
			} else {
				if v20 == int32(0) {
					v52 = v22
					v54 = v52
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					if base.Ui32(v29) <= base.Ui32(int32(31)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(32)
						v54 = int32(-132)
					} else {
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
						if v36&int32(2) == int32(0) {
							v52 = int32(-134)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(32)
							v43 = int32(16)
							v47 = int32(0)
							base.Simd_p_fx42(m, l0, v18)
							v52 = v47
						}
						v54 = v52
					}
				}
			}
		}
		if v54 != 0 {
			v110 = v54
		} else {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v56 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4))) = v56
			v58 = int32(-132)
			if l2 != 0 {
				v60 = v56
			} else {
				v60 = l1
			}
			if v60 != 0 {
				v110 = v58
			} else {
				if l3 != 0 {
					v62 = v10 + int32(48)
					v63 = int32(0)
					base.MemoryFill(m, v62, v63, int32(80))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(15938005)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4))) = int32(3)
					v77 = F_SizeASN_Items(m, int32(15938592), v62, int32(4), v10+int32(140))
					mBase = m.M
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 140, 4)))
					if base.Ui32(l2) < base.Ui32(v80) {
						v82 = int32(-132)
					} else {
						v82 = v63
					}
					if v77 != 0 {
						v83 = v77
					} else {
						v83 = v82
					}
					if l1 != 0 {
						v84 = v83
					} else {
						v84 = v77
					}
					if l1 == int32(0) {
						v99 = l1
						v100 = v84
						v101 = v80
					} else {
						if v84 != 0 {
							v99 = l1
							v100 = v84
							v101 = v80
						} else {
							v91 = F_SetASN_Items(m, int32(15938592), v10+int32(48), int32(4), l1)
							mBase = m.M
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4)))
							v99 = v93
							v100 = int32(0)
							v101 = v80
						}
					}
					if v100 != 0 {
						if v100 != 0 {
							v109 = v100
						} else {
							v109 = v101
						}
						v110 = v109
					} else {
						if v99 == int32(0) {
							if v100 != 0 {
								v109 = v100
							} else {
								v109 = v101
							}
							v110 = v109
						} else {
							if v55 == int32(0) {
								v110 = v101
							} else {
								base.MemoryCopy(m, v99, v10+int32(16), v55)
								v110 = v101
							}
						}
					}
				} else {
					v94 = int32(0)
					if l1 == v94 {
						v99 = l1
						v100 = v94
						v101 = v55
						if v100 != 0 {
							if v100 != 0 {
								v109 = v100
							} else {
								v109 = v101
							}
							v110 = v109
						} else {
							if v99 == int32(0) {
								if v100 != 0 {
									v109 = v100
								} else {
									v109 = v101
								}
								v110 = v109
							} else {
								if v55 == int32(0) {
									v110 = v101
								} else {
									base.MemoryCopy(m, v99, v10+int32(16), v55)
									v110 = v101
								}
							}
						}
					} else {
						if base.Ui32(l2) < base.Ui32(v55) {
							v110 = v58
						} else {
							v99 = l1
							v100 = v94
							v101 = v55
							if v100 != 0 {
								if v100 != 0 {
									v109 = v100
								} else {
									v109 = v101
								}
								v110 = v109
							} else {
								if v99 == int32(0) {
									if v100 != 0 {
										v109 = v100
									} else {
										v109 = v101
									}
									v110 = v109
								} else {
									if v55 == int32(0) {
										v110 = v101
									} else {
										base.MemoryCopy(m, v99, v10+int32(16), v55)
										v110 = v101
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(144)
	return v110
}
func F_wc_EncryptPKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v16 = F_wc_EncryptPKCS8Key_ex(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, int32(0), l12, l12)
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F_wc_FileExists(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v2 = int32(0)
	v4 = m.G0
	v5 = int32(416)
	v6 = v4 - v5
	m.G0 = v6
	base.MemoryFill(m, v6, v2, v5)
	if l0 == v2 {
		v28 = v2
		m.G0 = v6 + int32(416)
		return v28
	} else {
		v16 = F_stat(m, l0, v6+int32(8))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v28 = int32(-244)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
				if v22&int32(57344) != int32(32768) {
					v27 = int32(-1)
				} else {
					v27 = int32(0)
				}
				v28 = v27
			}
			m.G0 = v6 + int32(416)
			return v28
		}
	}
}
func F_wc_GetPubKeyDerFromCert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v6 = int32(-173)
	if l0 == int32(0) {
		v36 = v6
	} else {
		if l2 == int32(0) {
			v36 = v6
		} else {
			if l1 != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v11 == int32(0) {
					v36 = v6
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v14 == int32(0) {
						v36 = v6
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v11) < base.Ui32(v17) {
							v36 = v6
						} else {
							if v17 != 0 {
								base.MemoryCopy(m, l1, v14, v17)
							} else {
							}
							v30 = int32(0)
							v32 = l0 + int32(4)
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
							v36 = v30
						}
					}
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v23 == int32(0) {
					v36 = v6
				} else {
					v30 = int32(-202)
					v32 = l0 + int32(4)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
					v36 = v30
				}
			}
		}
	}
	return v36
}
func F_wc_Gmac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v226 int32
	_ = v226
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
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
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v552 int32
	_ = v552
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v647 int32
	_ = v647
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v681 int32
	_ = v681
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v751 int32
	_ = v751
	var v760 int32
	_ = v760
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v816 int32
	_ = v816
	var v825 int32
	_ = v825
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v923 int32
	_ = v923
	var v929 int32
	_ = v929
	var v937 int32
	_ = v937
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v976 int32
	_ = v976
	var v984 int32
	_ = v984
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1031 int32
	_ = v1031
	var v1040 int32
	_ = v1040
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1064 int32
	_ = v1064
	var v1070 int32
	_ = v1070
	var v1078 int32
	_ = v1078
	var v1087 int32
	_ = v1087
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1111 int32
	_ = v1111
	var v1117 int32
	_ = v1117
	var v1125 int32
	_ = v1125
	var v1134 int32
	_ = v1134
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1151 int32
	_ = v1151
	var v1158 int32
	_ = v1158
	var v1164 int32
	_ = v1164
	var v1172 int32
	_ = v1172
	var v1181 int32
	_ = v1181
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1236 int32
	_ = v1236
	var v1245 int32
	_ = v1245
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1263 int32
	_ = v1263
	var v1284 int32
	_ = v1284
	var v1575 int32
	_ = v1575
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1587 int32
	_ = v1587
	var v1596 int32
	_ = v1596
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1610 int32
	_ = v1610
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1633 int32
	_ = v1633
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1651 int32
	_ = v1651
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1672 int32
	_ = v1672
	var v1683 int32
	_ = v1683
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(352)
	m.G0 = v16
	v18 = int32(-173)
	if l0 == int32(0) {
		v1683 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(352)
	return v1683
L2:
	;
	if l2 == int32(0) {
		v1683 = v18
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = int32(0)
	if base.B2i32(l4 == v23)&base.B2i32(l5 != v23) != 0 {
		v1683 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l6 == int32(0) {
		v1683 = v18
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l7 == int32(0) {
		v1683 = v18
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l8 == int32(0) {
		v1683 = v18
		goto L1
	} else {
		goto L7
	}
L7:
	;
	base.MemoryFill(m, v16, int32(0), int32(336))
	v37 = int32(16)
	v38 = l1 - v37
	if base.Ui32(v37) < base.Ui32(v38) {
		v1665 = v18
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v1668 = base.AtomicFence(m)
	base.MemoryFill(m, v16, int32(0), int32(336))
	v1672 = base.AtomicFence(m)
	v1683 = v1665
	goto L1
L9:
	;
	if int32(1)<<(uint(v38)%32)&int32(65793) == int32(0) {
		v1665 = v18
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 4))) = v47
	v49, v49__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(308), v49, v49__h)
	v52 = int32(336)
	base.Simd_p_v128_store(m, v16, v52, v13, v13__h)
	v55 = v16 + v52
	v68 = int32(-173)
	v69 = int32(16)
	v70 = l1 - v69
	if base.Ui32(v69) < base.Ui32(v70) {
		v1575 = v68
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v1575 != 0 {
		v1665 = v1575
		goto L8
	} else {
		goto L70
	}
L12:
	;
	goto L11
L13:
	;
	if int32(1)<<(uint(v70)%32)&int32(65793) == int32(0) {
		v1575 = v68
		goto L12
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 244, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 328, 4))) = int32(0)
	v83 = int32(base.Ui32(l1) >> (uint(int32(2)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 240, 4))) = v83 + int32(6)
	v88 = v16 + int32(248)
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 328, 4))) = v96
	v99 = base.B2i32(l1 == v96)
	if v99 == v96 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v89 = int32(0)
	base.Simd_p_fx0(m, v55, v88)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v93, v93__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v88, int32(0), v93, v93__h)
	goto L15
L19:
	;
	base.MemoryCopy(m, v16, l0, l1)
	goto L21
L20:
	;
	goto L21
L21:
	;
	if v83 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	switch l1 - int32(16) {
	case 0:
		goto L55
	default:
		goto L51
	case 8:
		goto L53
	case 16:
		goto L54
	}
L23:
	;
	if base.Ui32(int32(16)) <= base.Ui32(l1) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	if l1 == v96 {
		goto L22
	} else {
		goto L50
	}
L26:
	;
	if v99 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L27:
	;
	v106 = v83 & int32(60)
	v110 = v16
	v113 = v106
	goto L30
L28:
	;
	v142 = v47
	goto L29
L29:
	;
	v157 = v16 + v142<<(uint(int32(2))%32)
	v161 = v83 - v142
	goto L34
L30:
	;
	v123 = int32(0)
	base.Simd_p_fx41(m, v110, v49, v49__h)
	v132 = v113 - int32(4)
	if v132 != 0 {
		v110 = v110 + int32(16)
		v113 = v132
		goto L30
	} else {
		goto L32
	}
L31:
	;
	if v83 == v106 {
		goto L26
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v142 = v106
	goto L29
L34:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v176 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(base.Ui32((v170^base.I32_rotr(v170, int32(16)))&int32(-16711936))>>(uint(v176)%32)) ^ base.I32_rotr(v170, v176)
	v185 = v161 - int32(1)
	if v185 != 0 {
		v157 = v157 + int32(4)
		v161 = v185
		goto L34
	} else {
		goto L36
	}
L35:
	;
	goto L26
L36:
	;
	goto L35
L37:
	;
	base.MemoryCopy(m, v16, l0, l1)
	goto L39
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(int32(16)) <= base.Ui32(l1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v209 = v83 & int32(60)
	v213 = v16
	v216 = v209
	goto L43
L41:
	;
	v238 = int32(0)
	goto L42
L42:
	;
	v260 = v16 + v238<<(uint(int32(2))%32)
	v264 = v83 - v238
	goto L47
L43:
	;
	v226 = int32(0)
	base.Simd_p_fx41(m, v213, v49, v49__h)
	v235 = v216 - int32(4)
	if v235 != 0 {
		v213 = v213 + int32(16)
		v216 = v235
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if v209 == v83 {
		goto L22
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v238 = v209
	goto L42
L47:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v279 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = int32(base.Ui32((v273^base.I32_rotr(v273, int32(16)))&int32(-16711936))>>(uint(v279)%32)) ^ base.I32_rotr(v273, v279)
	v288 = v264 - int32(1)
	if v288 != 0 {
		v260 = v260 + int32(4)
		v264 = v288
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L22
L49:
	;
	goto L48
L50:
	;
	base.MemoryCopy(m, v16, l0, l1)
	goto L22
L51:
	;
	v1284 = base.AtomicFence(m)
	v1575 = int32(0)
	goto L12
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v1215)), 0, 4))) = v1207
	v1222 = int32(15929008)
	v1225 = int32(1020)
	v1228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+int32(base.Ui32(v1207)>>(uint(int32(6))%32))&v1225)), 3074, 1))))
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+int32(base.Ui32(v1207)>>(uint(int32(14))%32))&v1225)), 2051, 1))))
	v1245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+v1207&int32(255)<<(uint(int32(2))%32))), 1, 1))))
	v1254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+int32(base.Ui32(v1207)>>(uint(int32(22))%32))&v1225)), 1024, 1))))
	v1257 = v1212 ^ (v1228<<(uint(int32(16))%32) | v1236<<(uint(int32(24))%32) | v1245<<(uint(int32(8))%32) | v1254) ^ v1216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v1218)), 0, 4))) = v1257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v1214)), 0, 4))) = v1257 ^ v1209
	v1263 = v1257 ^ v1208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v1213)), 0, 4))) = v1263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v1211)), 0, 4))) = v1206 ^ v1263
	goto L51
L53:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v860 = int32(15929008)
	v861 = int32(15931056)
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v863 = int32(14)
	v865 = int32(1020)
	v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v862)>>(uint(v863)%32))&v865)), 3, 1))))
	v869 = int32(24)
	v873 = int32(15932080)
	v874 = int32(6)
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v862)>>(uint(v874)%32))&v865)), 2, 1))))
	v880 = int32(16)
	v883 = int32(255)
	v885 = int32(2)
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v862&v883<<(uint(v885)%32))), 1, 1))))
	v889 = int32(8)
	v893 = int32(15930032)
	v894 = int32(22)
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v862)>>(uint(v894)%32))&v865)), 0, 1))))
	v900 = v859 ^ v868<<(uint(v869)%32) ^ v879<<(uint(v880)%32) ^ v888<<(uint(v889)%32) ^ v899
	v902 = v900 ^ int32(16777216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v902
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v905 = v902 ^ v904
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v905
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v908 = v907 ^ v905
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v908
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v911 = v910 ^ v908
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v911
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v914 = v913 ^ v911
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v914
	v916 = v862 ^ v914
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v916
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v916)>>(uint(v894)%32))&v865)), 0, 1))))
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v916)>>(uint(v874)%32))&v865)), 2, 1))))
	v937 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v916)>>(uint(v863)%32))&v865)), 3, 1))))
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v916&v883<<(uint(v885)%32))), 1, 1))))
	v951 = v900 ^ (v923 | (v929<<(uint(v880)%32) | v937<<(uint(v869)%32) | v946<<(uint(v889)%32)))
	v953 = v951 ^ int32(50331648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v953
	v955 = v953 ^ v907
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v955
	v957 = v905 ^ v953
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v957
	v959 = v955 ^ v913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v959
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v955 ^ v911
	v963 = v916 ^ v959
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = v963
	v970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v963)>>(uint(v894)%32))&v865)), 0, 1))))
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v963)>>(uint(v874)%32))&v865)), 2, 1))))
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v963)>>(uint(v863)%32))&v865)), 3, 1))))
	v993 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v963&v883<<(uint(v885)%32))), 1, 1))))
	v998 = v951 ^ (v970 | (v976<<(uint(v880)%32) | v984<<(uint(v869)%32) | v993<<(uint(v889)%32)))
	v1000 = v998 ^ int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v1000
	v1002 = v1000 ^ v957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v1002
	v1004 = v911 ^ v1002
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4))) = v1004
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v955 ^ v1002
	v1008 = v916 ^ v1004
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4))) = v1008
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4))) = v1004 ^ v959
	v1017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v1008)>>(uint(v894)%32))&v865)), 0, 1))))
	v1023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v1008)>>(uint(v874)%32))&v865)), 2, 1))))
	v1031 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v1008)>>(uint(v863)%32))&v865)), 3, 1))))
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v1008&v883<<(uint(v885)%32))), 1, 1))))
	v1045 = v998 ^ (v1017 | (v1023<<(uint(v880)%32) | v1031<<(uint(v869)%32) | v1040<<(uint(v889)%32)))
	v1047 = v1045 ^ int32(251658240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = v1047
	v1049 = v1047 ^ v913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4))) = v1049
	v1051 = v955 ^ v1047
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v1051
	v1053 = v1002 ^ v1047
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 100, 4))) = v1053
	v1055 = v1008 ^ v1049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v1055
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v1004 ^ v1051
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v1055)>>(uint(v894)%32))&v865)), 0, 1))))
	v1070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v1055)>>(uint(v874)%32))&v865)), 2, 1))))
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v1055)>>(uint(v863)%32))&v865)), 3, 1))))
	v1087 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v1055&v883<<(uint(v885)%32))), 1, 1))))
	v1092 = v1045 ^ (v1064 | (v1070<<(uint(v880)%32) | v1078<<(uint(v869)%32) | v1087<<(uint(v889)%32)))
	v1094 = v1092 ^ int32(520093696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4))) = v1094
	v1096 = v1053 ^ v1094
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4))) = v1096
	v1098 = v916 ^ v1096
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4))) = v1098
	v1100 = v1004 ^ v1096
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4))) = v1100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v1096 ^ v1051
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4))) = v1100 ^ v1049
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v1098)>>(uint(v894)%32))&v865)), 0, 1))))
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v1098)>>(uint(v874)%32))&v865)), 2, 1))))
	v1125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v1098)>>(uint(v863)%32))&v865)), 3, 1))))
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v1098&v883<<(uint(v885)%32))), 1, 1))))
	v1139 = v1092 ^ (v1111 | (v1117<<(uint(v880)%32) | v1125<<(uint(v869)%32) | v1134<<(uint(v889)%32)))
	v1141 = v1139 ^ int32(1056964608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4))) = v1141
	v1143 = v1141 ^ v1051
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = v1143
	v1145 = v1141 ^ v1096
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v1145
	v1147 = v1143 ^ v1049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v1147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = v1143 ^ v1100
	v1151 = v1098 ^ v1147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v1151
	v1158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+int32(base.Ui32(v1151)>>(uint(v894)%32))&v865)), 0, 1))))
	v1164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(base.Ui32(v1151)>>(uint(v874)%32))&v865)), 2, 1))))
	v1172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+int32(base.Ui32(v1151)>>(uint(v863)%32))&v865)), 3, 1))))
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+v1151&v883<<(uint(v885)%32))), 1, 1))))
	v1186 = v1139 ^ (v1158 | (v1164<<(uint(v880)%32) | v1172<<(uint(v869)%32) | v1181<<(uint(v889)%32)))
	v1188 = v1186 ^ int32(2130706432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v1188
	v1190 = v1188 ^ v1145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v1190
	v1192 = v1190 ^ v1100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 4))) = v1192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v1143 ^ v1190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4))) = v1192 ^ v1147
	v1206 = v1192
	v1207 = v1192 ^ v1098
	v1208 = v1143
	v1209 = v1190
	v1211 = int32(204)
	v1212 = v1186
	v1213 = int32(200)
	v1214 = int32(196)
	v1215 = int32(188)
	v1216 = int32(-16777216)
	v1218 = int32(192)
	goto L52
L54:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v714 = v711
	v715 = int32(-192)
	v721 = int32(15933104)
	goto L56
L55:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v309 = int32(15929008)
	v310 = int32(15931056)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v312 = int32(14)
	v314 = int32(1020)
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v311)>>(uint(v312)%32))&v314)), 3, 1))))
	v318 = int32(24)
	v322 = int32(15932080)
	v323 = int32(6)
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v311)>>(uint(v323)%32))&v314)), 2, 1))))
	v329 = int32(16)
	v332 = int32(255)
	v334 = int32(2)
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v311&v332<<(uint(v334)%32))), 1, 1))))
	v338 = int32(8)
	v342 = int32(15930032)
	v343 = int32(22)
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v311)>>(uint(v343)%32))&v314)), 0, 1))))
	v349 = v308 ^ v317<<(uint(v318)%32) ^ v328<<(uint(v329)%32) ^ v337<<(uint(v338)%32) ^ v348
	v351 = v349 ^ int32(16777216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v351
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v354 = v351 ^ v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v354
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v357 = v356 ^ v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v357
	v359 = v311 ^ v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v359
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v359)>>(uint(v343)%32))&v314)), 0, 1))))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v359)>>(uint(v323)%32))&v314)), 2, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v359)>>(uint(v312)%32))&v314)), 3, 1))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v359&v332<<(uint(v334)%32))), 1, 1))))
	v394 = v349 ^ (v366 | (v372<<(uint(v329)%32) | v380<<(uint(v318)%32) | v389<<(uint(v338)%32)))
	v396 = v394 ^ int32(50331648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v396
	v398 = v396 ^ v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v398
	v400 = v354 ^ v396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v400
	v402 = v359 ^ v398
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v402
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v402)>>(uint(v343)%32))&v314)), 0, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v402)>>(uint(v323)%32))&v314)), 2, 1))))
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v402)>>(uint(v312)%32))&v314)), 3, 1))))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v402&v332<<(uint(v334)%32))), 1, 1))))
	v437 = v394 ^ (v409 | (v415<<(uint(v329)%32) | v423<<(uint(v318)%32) | v432<<(uint(v338)%32)))
	v439 = v437 ^ int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v439
	v441 = v439 ^ v400
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v441
	v443 = v441 ^ v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v441 ^ v398
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v443)>>(uint(v343)%32))&v314)), 0, 1))))
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v443)>>(uint(v323)%32))&v314)), 2, 1))))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v443)>>(uint(v312)%32))&v314)), 3, 1))))
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v443&v332<<(uint(v334)%32))), 1, 1))))
	v480 = v437 ^ (v452 | (v458<<(uint(v329)%32) | v466<<(uint(v318)%32) | v475<<(uint(v338)%32)))
	v482 = v480 ^ int32(251658240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v482
	v484 = v398 ^ v482
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v484
	v486 = v441 ^ v482
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = v486
	v488 = v443 ^ v484
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v488
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v488)>>(uint(v343)%32))&v314)), 0, 1))))
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v488)>>(uint(v323)%32))&v314)), 2, 1))))
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v488)>>(uint(v312)%32))&v314)), 3, 1))))
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v488&v332<<(uint(v334)%32))), 1, 1))))
	v523 = v480 ^ (v495 | (v501<<(uint(v329)%32) | v509<<(uint(v318)%32) | v518<<(uint(v338)%32)))
	v525 = v523 ^ int32(520093696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v525
	v527 = v525 ^ v486
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4))) = v527
	v529 = v527 ^ v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4))) = v529
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4))) = v527 ^ v484
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v529)>>(uint(v343)%32))&v314)), 0, 1))))
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v529)>>(uint(v323)%32))&v314)), 2, 1))))
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v529)>>(uint(v312)%32))&v314)), 3, 1))))
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v529&v332<<(uint(v334)%32))), 1, 1))))
	v566 = v523 ^ (v538 | (v544<<(uint(v329)%32) | v552<<(uint(v318)%32) | v561<<(uint(v338)%32)))
	v568 = v566 ^ int32(1056964608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = v568
	v570 = v484 ^ v568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v570
	v572 = v527 ^ v568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 100, 4))) = v572
	v574 = v529 ^ v570
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v574
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v574)>>(uint(v343)%32))&v314)), 0, 1))))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v574)>>(uint(v323)%32))&v314)), 2, 1))))
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v574)>>(uint(v312)%32))&v314)), 3, 1))))
	v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v574&v332<<(uint(v334)%32))), 1, 1))))
	v609 = v566 ^ (v581 | (v587<<(uint(v329)%32) | v595<<(uint(v318)%32) | v604<<(uint(v338)%32)))
	v611 = v609 ^ int32(2130706432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4))) = v611
	v613 = v611 ^ v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v613
	v615 = v529 ^ v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4))) = v615
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4))) = v570 ^ v613
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v615)>>(uint(v343)%32))&v314)), 0, 1))))
	v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v615)>>(uint(v323)%32))&v314)), 2, 1))))
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v615)>>(uint(v312)%32))&v314)), 3, 1))))
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v615&v332<<(uint(v334)%32))), 1, 1))))
	v652 = v609 ^ (v624 | (v630<<(uint(v329)%32) | v638<<(uint(v318)%32) | v647<<(uint(v338)%32)))
	v654 = v652 ^ int32(-16777216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v654
	v656 = v570 ^ v654
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4))) = v656
	v658 = v613 ^ v654
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4))) = v658
	v660 = v615 ^ v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4))) = v660
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(base.Ui32(v660)>>(uint(v343)%32))&v314)), 0, 1))))
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v660)>>(uint(v323)%32))&v314)), 2, 1))))
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v660)>>(uint(v312)%32))&v314)), 3, 1))))
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v660&v332<<(uint(v334)%32))), 1, 1))))
	v695 = v652 ^ (v667 | (v673<<(uint(v329)%32) | v681<<(uint(v318)%32) | v690<<(uint(v338)%32)))
	v697 = v695 ^ int32(-469762048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4))) = v697
	v699 = v697 ^ v658
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v699
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = v656 ^ v699
	v708 = v615 ^ v699
	v1206 = v708
	v1207 = v708
	v1208 = v656
	v1209 = v699
	v1211 = int32(172)
	v1212 = v695
	v1213 = int32(168)
	v1214 = int32(164)
	v1215 = int32(156)
	v1216 = int32(-771751936)
	v1218 = int32(160)
	goto L52
L56:
	;
	v729 = v16 + v715
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	v733 = int32(15929008)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(220))), 0, 4)))
	v739 = int32(1020)
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+int32(base.Ui32(v736)>>(uint(int32(14))%32))&v739)), 2051, 1))))
	v751 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+int32(base.Ui32(v736)>>(uint(int32(6))%32))&v739)), 3074, 1))))
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+v736&int32(255)<<(uint(int32(2))%32))), 1, 1))))
	v769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+int32(base.Ui32(v736)>>(uint(int32(22))%32))&v739)), 1024, 1))))
	v771 = v732 ^ (v742<<(uint(int32(24))%32) ^ v714 ^ v751<<(uint(int32(16))%32) ^ v760<<(uint(int32(8))%32) ^ v769)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(224))), 0, 4))) = v771
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(196))), 0, 4)))
	v778 = v777 ^ v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(228))), 0, 4))) = v778
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(200))), 0, 4)))
	v785 = v784 ^ v778
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(232))), 0, 4))) = v785
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(204))), 0, 4)))
	v792 = v791 ^ v785
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(236))), 0, 4))) = v792
	if v715 == int32(0) {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(208))), 0, 4)))
	v801 = int32(15929008)
	v804 = int32(1020)
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+int32(base.Ui32(v792)>>(uint(int32(22))%32))&v804)), 2051, 1))))
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+int32(base.Ui32(v792)>>(uint(int32(14))%32))&v804)), 3074, 1))))
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+int32(base.Ui32(v792)>>(uint(int32(6))%32))&v804)), 1, 1))))
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+v792&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
	v835 = v800 ^ v807<<(uint(int32(24))%32) ^ v816<<(uint(int32(16))%32) ^ v825<<(uint(int32(8))%32) ^ v834
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(240))), 0, 4))) = v835
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(212))), 0, 4)))
	v842 = v841 ^ v835
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(244))), 0, 4))) = v842
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(216))), 0, 4)))
	v849 = v848 ^ v842
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(248))), 0, 4))) = v849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(252))), 0, 4))) = v736 ^ v849
	v714 = v771
	v715 = v715 + int32(32)
	v721 = v721 + int32(4)
	goto L56
L70:
	;
	v1582 = int32(-226)
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v1583) {
		v1665 = v1582
		goto L8
	} else {
		goto L71
	}
L71:
	;
	v1587 = int32(base.Ui32(v1583) >> (uint(int32(1)) % 32))
	if v1587 == int32(0) {
		v1665 = v1582
		goto L8
	} else {
		goto L72
	}
L72:
	;
	F_AesEncrypt_C(m, v16, v16+int32(336), v16+int32(292), v1587, int32(18995896))
	mBase = m.M
	v1596 = int32(-173)
	if base.Ui32(int32(16)) < base.Ui32(l3) {
		v1665 = v1596
		goto L8
	} else {
		goto L73
	}
L73:
	;
	if int32(1)<<(uint(l3)%32)&int32(69888) == int32(0) {
		v1665 = v1596
		goto L8
	} else {
		goto L74
	}
L74:
	;
	v1606 = v16 + int32(248)
	v1607 = F_wc_RNG_GenerateBlock(m, l8, v1606, l3)
	mBase = m.M
	v1610 = m.ExcPending
	if v1610 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	return int32(0)
L76:
	;
	if v1607 != 0 {
		v1665 = v1607
		goto L8
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 288, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 4))) = int32(1)
	if l3 != int32(12) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v1618 = int32(-1)
	goto L80
L79:
	;
	v1618 = int32(0)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 284, 4))) = v1618
	if l3 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, l2, v1606, l3)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v1621 = int32(0)
	v1624 = F_wc_AesGcmEncrypt(m, v16, v1621, v1621, v1621, v1606, l3, l6, l7, l4, l5)
	mBase = m.M
	if v1624 != 0 {
		v1665 = v1624
		goto L8
	} else {
		goto L84
	}
L84:
	;
	v1625 = int32(0)
	if l3 <= v1625 {
		v1665 = v1625
		goto L8
	} else {
		goto L85
	}
L85:
	;
	v1633 = l3
	goto L86
L86:
	;
	v1643 = v16 + int32(247) + v1633
	v1644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 0, 1))))
	v1646 = v1644 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 0, 1))) = uint8(v1646)
	if v1646&int32(255) == v1646 {
		v1665 = v1625
		goto L8
	} else {
		goto L88
	}
L87:
	;
	v1665 = v1625
	goto L8
L88:
	;
	v1651 = int32(1)
	if v1651 < v1633 {
		v1633 = v1633 - v1651
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
}
func F_wc_Hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v6 = int32(0)
	v7 = int32(-2)
	switch l0 - int32(1) {
	case 0, 1, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v40 = int32(-232)
		v43 = v40
	case 2:
		v21 = int32(16)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 3:
		v21 = int32(20)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 4, 15:
		v21 = int32(28)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 5, 16:
		v21 = int32(32)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 6:
		v21 = int32(48)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 7:
		v21 = int32(64)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	case 8:
		v21 = int32(36)
		if base.Ui32(l4) < base.Ui32(v21) {
			v40 = int32(-132)
			v43 = v40
		} else {
			switch l0 - int32(4) {
			case 0:
				v28 = F_wc_ShaHash_ex(m, l1, l2, l3, v6, v7)
				v43 = v28
			case 1:
				v29 = F_wc_Sha224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v29
			case 2:
				v30 = F_wc_Sha256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v30
			case 3:
				v31 = F_wc_Sha384Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v31
			case 4:
				v32 = F_wc_Sha512Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v32
			case 5:
				v35 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				if v35 != 0 {
					v40 = v35
				} else {
					v38 = F_wc_ShaHash_ex(m, l1, l2, l3+int32(16), v6, v7)
					v40 = v38
				}
				v43 = v40
			case 6, 7, 8, 9, 10, 11:
				v40 = int32(-232)
				v43 = v40
			case 12:
				v33 = F_wc_Sha512_224Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v33
			case 13:
				v34 = F_wc_Sha512_256Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v34
			default:
				v27 = F_wc_Md5Hash_ex(m, l1, l2, l3, v6, v7)
				v43 = v27
			}
		}
	default:
		v43 = int32(-173)
	}
	return v43
}
func F_wc_InitSha512_224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v10, int32(160))
		v13, v13__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
		base.Simd_p_v128_store(m, l0, int32(48), v13, v13__h)
		v16, v16__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
		base.Simd_p_v128_store(m, l0, int32(32), v16, v16__h)
		v19, v19__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
		base.Simd_p_v128_store(m, l0, int32(16), v19, v19__h)
		v22, v22__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
		base.Simd_p_v128_store(m, l0, v10, v22, v22__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
		v26, v26__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v26, v26__h)
		return v10
	}
}
func F_wc_LockMutex(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = F___pthread_mutex_lock(m, l0)
	if v4 != 0 {
		v5 = int32(-106)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wc_NewRsaKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	v7 = F_wolfSSL_Malloc(m, int32(16508))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
			v184 = int32(-125)
			v185 = int32(0)
		} else {
			base.MemoryFill(m, v7, int32(0), int32(16508))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16480, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16488, 4))) = int32(-1)
			v21 = v7 + int32(2060)
			if v7 != 0 {
				v26 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v26)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v26)
				v32 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v32)
			} else {
			}
			if v21 != 0 {
				v34 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))) = uint16(v34)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v34
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))) = uint8(v34)
				v40 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 2))) = uint16(v40)
			} else {
			}
			v78 = v7 + int32(4120)
			v80 = v7 + int32(6180)
			v82 = v7 + int32(8240)
			v84 = v7 + int32(10300)
			v86 = v7 + int32(12360)
			v88 = v7 + int32(14420)
			if v78 != 0 {
				v89 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v89)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v89
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))) = uint8(v89)
				v95 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2, 2))) = uint16(v95)
			} else {
			}
			if v80 != 0 {
				v97 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v97)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v97
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))) = uint8(v97)
				v103 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 2))) = uint16(v103)
			} else {
			}
			if v82 != 0 {
				v105 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(v105)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v105
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v105)
				v111 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 2))) = uint16(v111)
			} else {
			}
			if v84 != 0 {
				v113 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))) = uint16(v113)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = v113
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 1))) = uint8(v113)
				v119 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 2))) = uint16(v119)
			} else {
			}
			if v86 != 0 {
				v121 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 2))) = uint16(v121)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v121
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 1))) = uint8(v121)
				v127 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2, 2))) = uint16(v127)
			} else {
			}
			if v88 != 0 {
				v129 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))) = uint16(v129)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = v129
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v129)
				v135 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))) = uint16(v135)
			} else {
			}
			v184 = int32(0)
			v185 = v7
		}
		if l2 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v184
		} else {
		}
		return v185
	}
}
func F_wc_PemCertToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
	v16 = F_wc_PemCertToDer_ex(m, l0, v10+int32(12))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
			if base.Ui32(v24) < base.Ui32(l2) {
				if v24 != 0 {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					base.MemoryCopy(m, l1, v26, v24)
				} else {
				}
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				v29 = v28
				v30 = v28
			} else {
				v29 = int32(-132)
				v30 = v24
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
			v32 = int32(1)
			if base.Ui32(v32) < base.Ui32(v31-v32) {
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				if v36 == int32(0) {
				} else {
					v39 = base.AtomicFence(m)
					if v36&int32(3) == int32(0) {
						v89 = v36
						v90 = v30
						if base.Ui32(int32(4)) <= base.Ui32(v90) {
							v95 = v90 & int32(-4)
							if v95 != 0 {
								base.MemoryFill(m, v89, int32(0), v95)
							} else {
							}
							v102 = v95 + v89
							v103 = v90 & int32(3)
						} else {
							v102 = v89
							v103 = v90
						}
						if v103 == int32(0) {
						} else {
							if v103 == int32(0) {
							} else {
								base.MemoryFill(m, v102, int32(0), v103)
							}
						}
						v110 = base.AtomicFence(m)
					} else {
						if v30 == int32(0) {
						} else {
							v46 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v46)
							v48 = int32(1)
							v49 = v30 - v48
							v51 = v36 + v48
							if v51&int32(3) == v46 {
								v89 = v51
								v90 = v49
								if base.Ui32(int32(4)) <= base.Ui32(v90) {
									v95 = v90 & int32(-4)
									if v95 != 0 {
										base.MemoryFill(m, v89, int32(0), v95)
									} else {
									}
									v102 = v95 + v89
									v103 = v90 & int32(3)
								} else {
									v102 = v89
									v103 = v90
								}
								if v103 == int32(0) {
								} else {
									if v103 == int32(0) {
									} else {
										base.MemoryFill(m, v102, int32(0), v103)
									}
								}
								v110 = base.AtomicFence(m)
							} else {
								if v49 == int32(0) {
								} else {
									v58 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v58)
									v60 = int32(2)
									v61 = v30 - v60
									v63 = v36 + v60
									if v63&int32(3) == v58 {
										v89 = v63
										v90 = v61
										if base.Ui32(int32(4)) <= base.Ui32(v90) {
											v95 = v90 & int32(-4)
											if v95 != 0 {
												base.MemoryFill(m, v89, int32(0), v95)
											} else {
											}
											v102 = v95 + v89
											v103 = v90 & int32(3)
										} else {
											v102 = v89
											v103 = v90
										}
										if v103 == int32(0) {
										} else {
											if v103 == int32(0) {
											} else {
												base.MemoryFill(m, v102, int32(0), v103)
											}
										}
										v110 = base.AtomicFence(m)
									} else {
										if v61 == int32(0) {
										} else {
											v70 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))) = uint8(v70)
											v72 = int32(3)
											v73 = v30 - v72
											v75 = v36 + v72
											if v75&v72 == v70 {
												v89 = v75
												v90 = v73
												if base.Ui32(int32(4)) <= base.Ui32(v90) {
													v95 = v90 & int32(-4)
													if v95 != 0 {
														base.MemoryFill(m, v89, int32(0), v95)
													} else {
													}
													v102 = v95 + v89
													v103 = v90 & int32(3)
												} else {
													v102 = v89
													v103 = v90
												}
												if v103 == int32(0) {
												} else {
													if v103 == int32(0) {
													} else {
														base.MemoryFill(m, v102, int32(0), v103)
													}
												}
												v110 = base.AtomicFence(m)
											} else {
												if v73 == int32(0) {
												} else {
													v82 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))) = uint8(v82)
													v84 = int32(4)
													v89 = v36 + v84
													v90 = v30 - v84
													if base.Ui32(int32(4)) <= base.Ui32(v90) {
														v95 = v90 & int32(-4)
														if v95 != 0 {
															base.MemoryFill(m, v89, int32(0), v95)
														} else {
														}
														v102 = v95 + v89
														v103 = v90 & int32(3)
													} else {
														v102 = v89
														v103 = v90
													}
													if v103 == int32(0) {
													} else {
														if v103 == int32(0) {
														} else {
															base.MemoryFill(m, v102, int32(0), v103)
														}
													}
													v110 = base.AtomicFence(m)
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
			v115 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v115
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v115
			F_wolfSSL_Free(m, v23)
			mBase = m.M
			v120 = m.ExcPending
			if v120 != 0 {
				return int32(0)
			} else {
				v121 = v29
				m.G0 = v10 + int32(16)
				return v121
			}
		} else {
			v121 = v16
			m.G0 = v10 + int32(16)
			return v121
		}
	}
}
func F_wc_PkcsPad(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v8 = (l2 - int32(1)) & l1
	v9 = l2 - v8
	if l0 == int32(0) {
	} else {
		if l2 == v8 {
		} else {
			if v9 == int32(0) {
			} else {
				base.MemoryFill(m, l0+l1, v9, v9)
			}
		}
	}
	return l1 + v9
}
func F_wc_Poly1305SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v5 = int32(-173)
	if l1 == int32(0) {
		v60 = v5
	} else {
		if l0 == int32(0) {
			v60 = v5
		} else {
			if l2 != int32(32) {
				v60 = v5
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12 & int32(67108863)
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32(v16)>>(uint(int32(2))%32)) & int32(67108611)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32(v22)>>(uint(int32(4))%32)) & int32(67092735)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32(v28)>>(uint(int32(6))%32)) & int32(66076671)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v35, v35__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(20), v35, v35__h)
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32(v34)>>(uint(int32(8))%32)) & int32(1048575)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v46
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v48
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v38)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v52
				v60 = v38
			}
		}
	}
	return v60
}
func F_wc_RsaEncryptSize(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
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
	if l0 == v6 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v66
L5:
	;
	v66 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v12 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v66 = (v56 + int32(7)) >> (uint(int32(3)) % 32)
	goto L4
L9:
	;
	v56 = v6
	goto L8
L10:
	;
	goto L11
L11:
	;
	v24 = v12<<(uint(int32(2))%32) + l0 + int32(4)
	v26 = v12 << (uint(int32(5)) % 32)
	v27 = v12 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v28) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v28 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v56 = int32(0)
	goto L8
L15:
	;
	v34 = v27 - int32(1)
	if int32(2) <= v34 {
		v24 = v24 - int32(4)
		v26 = v26 - int32(32)
		v27 = v34
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v56 = v26 - base.I32_clz(v28)
	goto L8
L18:
	;
	goto L19
L19:
	;
	if v28 < int32(0) {
		v56 = v26
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v45 = v28
	v46 = v26
	goto L21
L21:
	;
	v48 = int32(1)
	v49 = v46 - v48
	v51 = v45 << (uint(v48) % 32)
	if int32(0) <= v51 {
		v45 = v51
		v46 = v49
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v56 = v49
	goto L8
L23:
	;
	goto L22
}
func F_wc_RsaPublicKeyDerSize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	v4 = m.G0
	v6 = v4 - int32(208)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
	if l0 != 0 {
		v12 = int32(0)
		base.MemoryFill(m, v6+int32(16), v12, int32(180))
		v15 = int32(8)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 172, 1))) = uint8(v15)
		v17 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 113, 1))) = uint8(v17)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4))) = int32(15937980)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 192, 1))) = uint8(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 164, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 184, 4))) = l0 + int32(2060)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4))) = int32(9)
		if l1 != 0 {
			v31 = v12
		} else {
			v31 = int32(6)
		}
		if l1 != 0 {
			v40 = int32(0)
		} else {
			v40 = int32(120)
		}
		v46 = F_SizeASN_Items(m, v31<<(uint(int32(2))%32)+int32(15938528), v6+int32(16)+v40, int32(9)-v31, v6+int32(12))
		mBase = m.M
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		if v46 != 0 {
			v48 = v46
		} else {
			v48 = v47
		}
		v51 = v48
	} else {
		v51 = int32(-173)
	}
	m.G0 = v6 + int32(208)
	return v51
}
func F_wc_Sha256Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v125 int32
	_ = v125
	v4 = int32(-173)
	if l0 == int32(0) {
		v125 = v4
	} else {
		if l1 == int32(0) {
			v125 = v4
		} else {
			v9 = F_Sha256Final(m, l0)
			mBase = m.M
			if v9 != 0 {
				v125 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v94^base.I32_rotr(v94, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v94, v16)
				v110 = int32(0)
				v114, v114__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				v117, v117__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_fx59(m, l0, l1, v114, v114__h, v117, v117__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v110
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
				v125 = v110
			}
		}
	}
	return v125
}
func F_wc_Sha384FinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v47 int64
	_ = v47
	var v84 int64
	_ = v84
	var v121 int64
	_ = v121
	var v158 int64
	_ = v158
	var v195 int64
	_ = v195
	var v234 int32
	_ = v234
	v5 = int32(-173)
	if l0 == int32(0) {
		v234 = v5
	} else {
		if l1 == int32(0) {
			v234 = v5
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v11 = int64(56)
			v13 = int64(65280)
			v15 = int64(40)
			v18 = int64(16711680)
			v20 = int64(24)
			v22 = int64(4278190080)
			v24 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v10<<(uint(v11)%64) | v10&v13<<(uint(v15)%64) | (v10&v18<<(uint(v20)%64) | v10&v22<<(uint(v24)%64)) | (int64(base.Ui64(v10)>>(uint(v24)%64))&v22 | int64(base.Ui64(v10)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v10)>>(uint(v15)%64))&v13 | int64(base.Ui64(v10)>>(uint(v11)%64))))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v47<<(uint(v11)%64) | v47&v13<<(uint(v15)%64) | (v47&v18<<(uint(v20)%64) | v47&v22<<(uint(v24)%64)) | (int64(base.Ui64(v47)>>(uint(v24)%64))&v22 | int64(base.Ui64(v47)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v47)>>(uint(v15)%64))&v13 | int64(base.Ui64(v47)>>(uint(v11)%64))))
			v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v84<<(uint(v11)%64) | v84&v13<<(uint(v15)%64) | (v84&v18<<(uint(v20)%64) | v84&v22<<(uint(v24)%64)) | (int64(base.Ui64(v84)>>(uint(v24)%64))&v22 | int64(base.Ui64(v84)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v84)>>(uint(v15)%64))&v13 | int64(base.Ui64(v84)>>(uint(v11)%64))))
			v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v121<<(uint(v11)%64) | v121&v13<<(uint(v15)%64) | (v121&v18<<(uint(v20)%64) | v121&v22<<(uint(v24)%64)) | (int64(base.Ui64(v121)>>(uint(v24)%64))&v22 | int64(base.Ui64(v121)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v121)>>(uint(v15)%64))&v13 | int64(base.Ui64(v121)>>(uint(v11)%64))))
			v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v158<<(uint(v11)%64) | v158&v13<<(uint(v15)%64) | (v158&v18<<(uint(v20)%64) | v158&v22<<(uint(v24)%64)) | (int64(base.Ui64(v158)>>(uint(v24)%64))&v22 | int64(base.Ui64(v158)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v158)>>(uint(v15)%64))&v13 | int64(base.Ui64(v158)>>(uint(v11)%64))))
			v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v195<<(uint(v11)%64) | v195&v13<<(uint(v15)%64) | (v195&v18<<(uint(v20)%64) | v195&v22<<(uint(v24)%64)) | (int64(base.Ui64(v195)>>(uint(v24)%64))&v22 | int64(base.Ui64(v195)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v195)>>(uint(v15)%64))&v13 | int64(base.Ui64(v195)>>(uint(v11)%64))))
			v234 = int32(0)
		}
	}
	return v234
}
func F_wc_Sha512Free(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	if l0 != 0 {
		v4 = base.AtomicFence(m)
		v6 = l0 & int32(3)
		if v6 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(224))
		} else {
			v13 = int32(4) - v6
			if v13 != 0 {
				base.MemoryFill(m, l0, int32(0), v13)
			} else {
			}
			v16 = l0 + v13
			v17 = int32(0)
			base.MemoryFill(m, v16, v17, int32(220))
			if v6 == v17 {
			} else {
				if v6 == int32(0) {
				} else {
					base.MemoryFill(m, v16+int32(220), int32(0), v6)
				}
			}
		}
		v30 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_Time(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995900, 0, 4)))
	if v4 != 0 {
		v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int64(0)
		} else {
			return v5
		}
	} else {
		v12 = m.G0
		v14 = v12 - int32(16)
		m.G0 = v14
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(0)
		v19 = int64(1000000000)
		v22 = F___wasi_clock_time_get(m, int32(0), v19, v14+int32(8))
		mBase = m.M
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v25 = base.I64_div_u_s(v23, v19)
		if l0 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v25
		} else {
		}
		m.G0 = v14 + int32(16)
		return v25
	}
}
func F_wc_ed25519ctx_sign_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	v9 = F_wc_ed25519_sign_msg_ex(m, l0, l1, l2, l3, l4, int32(0), l5, l6)
	return v9
}
func F_wc_i2d_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v219 int32
	_ = v219
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v275, v275__h uint64
	_, _ = v275, v275__h
	var v277, v277__h uint64
	_, _ = v277, v277__h
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v326 int32
	_ = v326
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v779 int32
	_ = v779
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v820, v820__h uint64
	_, _ = v820, v820__h
	var v822, v822__h uint64
	_, _ = v822, v822__h
	var v823 int32
	_ = v823
	var v825, v825__h uint64
	_, _ = v825, v825__h
	var v827, v827__h uint64
	_, _ = v827, v827__h
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v850 int32
	_ = v850
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v876 int32
	_ = v876
	var v879, v879__h uint64
	_, _ = v879, v879__h
	var v881, v881__h uint64
	_, _ = v881, v881__h
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v906 int32
	_ = v906
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v930 int32
	_ = v930
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1044 int32
	_ = v1044
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1143 int32
	_ = v1143
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1212 int32
	_ = v1212
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1222 int64
	_ = v1222
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1258 int32
	_ = v1258
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1282 int32
	_ = v1282
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1335 int32
	_ = v1335
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1353 int32
	_ = v1353
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1380 int32
	_ = v1380
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = int32(-173)
	if l0 == v4 {
		v1398 = v16
		m.G0 = v14 - int32(-64)
		return v1398
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v19 == int32(0) {
			v1398 = v16
			m.G0 = v14 - int32(-64)
			return v1398
		} else {
			if l1|l2 == int32(0) {
				v1398 = v16
				m.G0 = v14 - int32(-64)
				return v1398
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v25 == int32(0) {
					v950 = v19
					v953 = v4
					v955 = v4
					v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 16, 4)))
					v957 = int32(3)
					if v12+int32(-48) == int32(0) {
						v977 = int32(-173)
					} else {
						v969 = v12 + int32(-48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 2, 1))) = uint8(v957)
						v971 = int32(258)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 2))) = uint16(v971)
						v977 = int32(3)
					}
					if v977 <= int32(0) {
						v1380 = int32(-125)
						if v953 == int32(0) {
							v1398 = v1380
							m.G0 = v14 - int32(-64)
							return v1398
						} else {
							v1388 = v1380
							v1390 = v953
							F_wolfSSL_Free(m, v1390)
							mBase = m.M
							v1394 = m.ExcPending
							if v1394 != 0 {
								return int32(0)
							} else {
								v1398 = v1388
								m.G0 = v14 - int32(-64)
								return v1398
							}
						}
					} else {
						v984 = v956 + v955 + v977 + int32(23)
						v986 = v12 + int32(-6)
						v987 = int32(0)
						if v986 == v987 {
							v992 = int32(1)
							if base.Ui32(v984) < base.Ui32(int32(128)) {
								v1044 = v992
							} else {
								v1003 = v992
								v1004 = v987
								if base.Ui32(int32(16777215)) < base.Ui32(v984) {
									v1016 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v984) {
										v1016 = int32(3)
									} else {
										if base.Ui32(v984) < base.Ui32(int32(256)) {
											v1015 = int32(1)
										} else {
											v1015 = int32(2)
										}
										v1016 = v1015
									}
								}
								if v986 != 0 {
									v1018 = v1016 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1018)
									v1022 = v1003
									v1023 = v1016
									for {
										v1026 = int32(255)
										v1032 = int32(base.Ui32(v984) >> (uint(v1023&v1026<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022+v1004)), 0, 1))) = uint8(v1032)
										v1034 = int32(1)
										v1035 = v1022 + v1034
										v1037 = v1023 - v1034
										if v1037&v1026 != 0 {
											v1022 = v1035
											v1023 = v1037
											continue
										} else {
											break
										}
										break
									}
									v1044 = v1035
								} else {
									v1044 = v1016 + int32(1)
								}
							}
						} else {
							v995 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))) = uint8(v995)
							v997 = int32(1)
							v999 = v12 + int32(-5)
							if base.Ui32(int32(127)) < base.Ui32(v984) {
								v1003 = v997
								v1004 = v999
								if base.Ui32(int32(16777215)) < base.Ui32(v984) {
									v1016 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v984) {
										v1016 = int32(3)
									} else {
										if base.Ui32(v984) < base.Ui32(int32(256)) {
											v1015 = int32(1)
										} else {
											v1015 = int32(2)
										}
										v1016 = v1015
									}
								}
								if v986 != 0 {
									v1018 = v1016 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1018)
									v1022 = v1003
									v1023 = v1016
									for {
										v1026 = int32(255)
										v1032 = int32(base.Ui32(v984) >> (uint(v1023&v1026<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022+v1004)), 0, 1))) = uint8(v1032)
										v1034 = int32(1)
										v1035 = v1022 + v1034
										v1037 = v1023 - v1034
										if v1037&v1026 != 0 {
											v1022 = v1035
											v1023 = v1037
											continue
										} else {
											break
										}
										break
									}
									v1044 = v1035
								} else {
									v1044 = v1016 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 1))) = uint8(v984)
								v1044 = v997
							}
						}
						v1048 = v1044 + int32(1)
						v1049 = v1048 + v984
						if l1 == int32(0) {
							if l2 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1049
							} else {
							}
							v1053 = int32(-202)
							if v953 != 0 {
								v1388 = v1053
								v1390 = v953
								F_wolfSSL_Free(m, v1390)
								mBase = m.M
								v1394 = m.ExcPending
								if v1394 != 0 {
									return int32(0)
								} else {
									v1398 = v1388
									m.G0 = v14 - int32(-64)
									return v1398
								}
							} else {
								v1398 = v1053
								m.G0 = v14 - int32(-64)
								return v1398
							}
						} else {
							v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v1054 == int32(0) {
								v1058 = F_wolfSSL_Malloc(m, v1049)
								mBase = m.M
								v1059 = m.ExcPending
								if v1059 != 0 {
									return int32(0)
								} else {
									v1068 = v1058
									v1069 = int32(0)
									if v1068 != 0 {
										v1071 = v1069
									} else {
										v1071 = int32(-125)
									}
									if v1071 != 0 {
										v1380 = v1071
									} else {
										if v1048 != 0 {
											base.MemoryCopy(m, v1068, v12+int32(-6), v1048)
										} else {
										}
										if v977 != 0 {
											base.MemoryCopy(m, v1068+v1048, v12+int32(-48), v977)
										} else {
										}
										v1079 = v1049 - v955
										v1080 = v977 + v1048
										v1083 = v1079 - v1080 - int32(4)
										v1085 = v12 + int32(-6)
										v1086 = int32(0)
										if v1085 == v1086 {
											v1091 = int32(1)
											if base.Ui32(v1083) < base.Ui32(int32(128)) {
												v1143 = v1091
											} else {
												v1102 = v1091
												v1103 = v1086
												if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
													v1115 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v1083) {
														v1115 = int32(3)
													} else {
														if base.Ui32(v1083) < base.Ui32(int32(256)) {
															v1114 = int32(1)
														} else {
															v1114 = int32(2)
														}
														v1115 = v1114
													}
												}
												if v1085 != 0 {
													v1117 = v1115 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
													v1121 = v1102
													v1122 = v1115
													for {
														v1125 = int32(255)
														v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
														v1133 = int32(1)
														v1134 = v1121 + v1133
														v1136 = v1122 - v1133
														if v1136&v1125 != 0 {
															v1121 = v1134
															v1122 = v1136
															continue
														} else {
															break
														}
														break
													}
													v1143 = v1134
												} else {
													v1143 = v1115 + int32(1)
												}
											}
										} else {
											v1094 = int32(48)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 1))) = uint8(v1094)
											v1096 = int32(1)
											v1098 = v12 + int32(-5)
											if base.Ui32(int32(127)) < base.Ui32(v1083) {
												v1102 = v1096
												v1103 = v1098
												if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
													v1115 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v1083) {
														v1115 = int32(3)
													} else {
														if base.Ui32(v1083) < base.Ui32(int32(256)) {
															v1114 = int32(1)
														} else {
															v1114 = int32(2)
														}
														v1115 = v1114
													}
												}
												if v1085 != 0 {
													v1117 = v1115 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
													v1121 = v1102
													v1122 = v1115
													for {
														v1125 = int32(255)
														v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
														v1133 = int32(1)
														v1134 = v1121 + v1133
														v1136 = v1122 - v1133
														if v1136&v1125 != 0 {
															v1121 = v1134
															v1122 = v1136
															continue
														} else {
															break
														}
														break
													}
													v1143 = v1134
												} else {
													v1143 = v1115 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 1))) = uint8(v1083)
												v1143 = v1096
											}
										}
										v1147 = v1143 + int32(1)
										if v1147 != 0 {
											base.MemoryCopy(m, v1080+v1068, v12+int32(-6), v1147)
										} else {
										}
										v1152 = int32(9)
										v1153 = v1080 + v1147
										v1154 = v1068 + v1153
										if v1154 == int32(0) {
											v1212 = int32(1)
										} else {
											v1163 = int32(6)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1163)
											v1165 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154+v1165)), 0, 1))) = uint8(v1152)
											v1212 = v1165
										}
										v1217 = v1212 + int32(1) + v1153
										v1218 = v1068 + v1217
										v1219 = int32(15986350)
										v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 1))) = uint8(v1220)
										v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 8))) = v1222
										v1226 = int32(160)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(9))), 0, 1))) = uint8(v1226)
										v1230 = v1079 - v1217 - int32(13)
										v1232 = v1217 + int32(10)
										v1233 = v1068 + v1232
										if base.Ui32(v1230) <= base.Ui32(int32(127)) {
											if v1233 == int32(0) {
												v1282 = int32(1)
												v1290 = v1282
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1230)
												v1290 = int32(1)
											}
										} else {
											if base.Ui32(int32(16777215)) < base.Ui32(v1230) {
												v1254 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v1230) {
													v1254 = int32(3)
												} else {
													if base.Ui32(v1230) < base.Ui32(int32(256)) {
														v1253 = int32(1)
													} else {
														v1253 = int32(2)
													}
													v1254 = v1253
												}
											}
											if v1233 == int32(0) {
												v1290 = v1254 + int32(1)
											} else {
												v1258 = v1254 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1258)
												v1263 = int32(1)
												v1264 = v1254
												for {
													v1266 = int32(255)
													v1272 = int32(base.Ui32(v1230) >> (uint(v1264&v1266<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+v1263)), 0, 1))) = uint8(v1272)
													v1274 = int32(1)
													v1275 = v1263 + v1274
													v1277 = v1264 - v1274
													if v1277&v1266 != 0 {
														v1263 = v1275
														v1264 = v1277
														continue
													} else {
														break
													}
													break
												}
												v1282 = v1275
												v1290 = v1282
											}
										}
										v1291 = v1290 + v1232
										v1292 = v1068 + v1291
										v1295 = v1079 - v1291 - int32(4)
										v1296 = int32(0)
										if v1292 == v1296 {
											v1301 = int32(1)
											if base.Ui32(v1295) < base.Ui32(int32(128)) {
												v1353 = v1301
											} else {
												v1312 = v1301
												v1313 = v1296
												if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
													v1325 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v1295) {
														v1325 = int32(3)
													} else {
														if base.Ui32(v1295) < base.Ui32(int32(256)) {
															v1324 = int32(1)
														} else {
															v1324 = int32(2)
														}
														v1325 = v1324
													}
												}
												if v1292 != 0 {
													v1327 = v1325 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
													v1331 = v1312
													v1332 = v1325
													for {
														v1335 = int32(255)
														v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
														v1343 = int32(1)
														v1344 = v1331 + v1343
														v1346 = v1332 - v1343
														if v1346&v1335 != 0 {
															v1331 = v1344
															v1332 = v1346
															continue
														} else {
															break
														}
														break
													}
													v1353 = v1344
												} else {
													v1353 = v1325 + int32(1)
												}
											}
										} else {
											v1304 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 1))) = uint8(v1304)
											v1306 = int32(1)
											v1308 = v1292 + v1306
											if base.Ui32(int32(127)) < base.Ui32(v1295) {
												v1312 = v1306
												v1313 = v1308
												if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
													v1325 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v1295) {
														v1325 = int32(3)
													} else {
														if base.Ui32(v1295) < base.Ui32(int32(256)) {
															v1324 = int32(1)
														} else {
															v1324 = int32(2)
														}
														v1325 = v1324
													}
												}
												if v1292 != 0 {
													v1327 = v1325 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
													v1331 = v1312
													v1332 = v1325
													for {
														v1335 = int32(255)
														v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
														v1343 = int32(1)
														v1344 = v1331 + v1343
														v1346 = v1332 - v1343
														if v1346&v1335 != 0 {
															v1331 = v1344
															v1332 = v1346
															continue
														} else {
															break
														}
														break
													}
													v1353 = v1344
												} else {
													v1353 = v1325 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))) = uint8(v1295)
												v1353 = v1306
											}
										}
										v1358 = v1353 + int32(1) + v1292
										v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 16, 4)))
										if v1360 != 0 {
											v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 4, 4)))
											base.MemoryCopy(m, v1358, v1361, v1360)
										} else {
										}
										v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v1363 == int32(0) {
										} else {
											if v955 == int32(0) {
											} else {
												v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 16, 4)))
												base.MemoryCopy(m, v1358+v1369, v953, v955)
											}
										}
										v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v1373 != 0 {
											v1374 = v1049
										} else {
											v1374 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1068 + v1374
										v1380 = v1049
									}
									if v953 == int32(0) {
										v1398 = v1380
										m.G0 = v14 - int32(-64)
										return v1398
									} else {
										v1388 = v1380
										v1390 = v953
										F_wolfSSL_Free(m, v1390)
										mBase = m.M
										v1394 = m.ExcPending
										if v1394 != 0 {
											return int32(0)
										} else {
											v1398 = v1388
											m.G0 = v14 - int32(-64)
											return v1398
										}
									}
								}
							} else {
								if l2 == int32(0) {
									v1068 = v1054
									v1069 = int32(0)
								} else {
									v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if v1065 < v1049 {
										v1067 = int32(-132)
									} else {
										v1067 = int32(0)
									}
									v1068 = v1054
									v1069 = v1067
								}
								if v1068 != 0 {
									v1071 = v1069
								} else {
									v1071 = int32(-125)
								}
								if v1071 != 0 {
									v1380 = v1071
								} else {
									if v1048 != 0 {
										base.MemoryCopy(m, v1068, v12+int32(-6), v1048)
									} else {
									}
									if v977 != 0 {
										base.MemoryCopy(m, v1068+v1048, v12+int32(-48), v977)
									} else {
									}
									v1079 = v1049 - v955
									v1080 = v977 + v1048
									v1083 = v1079 - v1080 - int32(4)
									v1085 = v12 + int32(-6)
									v1086 = int32(0)
									if v1085 == v1086 {
										v1091 = int32(1)
										if base.Ui32(v1083) < base.Ui32(int32(128)) {
											v1143 = v1091
										} else {
											v1102 = v1091
											v1103 = v1086
											if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
												v1115 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v1083) {
													v1115 = int32(3)
												} else {
													if base.Ui32(v1083) < base.Ui32(int32(256)) {
														v1114 = int32(1)
													} else {
														v1114 = int32(2)
													}
													v1115 = v1114
												}
											}
											if v1085 != 0 {
												v1117 = v1115 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
												v1121 = v1102
												v1122 = v1115
												for {
													v1125 = int32(255)
													v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
													v1133 = int32(1)
													v1134 = v1121 + v1133
													v1136 = v1122 - v1133
													if v1136&v1125 != 0 {
														v1121 = v1134
														v1122 = v1136
														continue
													} else {
														break
													}
													break
												}
												v1143 = v1134
											} else {
												v1143 = v1115 + int32(1)
											}
										}
									} else {
										v1094 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 1))) = uint8(v1094)
										v1096 = int32(1)
										v1098 = v12 + int32(-5)
										if base.Ui32(int32(127)) < base.Ui32(v1083) {
											v1102 = v1096
											v1103 = v1098
											if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
												v1115 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v1083) {
													v1115 = int32(3)
												} else {
													if base.Ui32(v1083) < base.Ui32(int32(256)) {
														v1114 = int32(1)
													} else {
														v1114 = int32(2)
													}
													v1115 = v1114
												}
											}
											if v1085 != 0 {
												v1117 = v1115 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
												v1121 = v1102
												v1122 = v1115
												for {
													v1125 = int32(255)
													v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
													v1133 = int32(1)
													v1134 = v1121 + v1133
													v1136 = v1122 - v1133
													if v1136&v1125 != 0 {
														v1121 = v1134
														v1122 = v1136
														continue
													} else {
														break
													}
													break
												}
												v1143 = v1134
											} else {
												v1143 = v1115 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 1))) = uint8(v1083)
											v1143 = v1096
										}
									}
									v1147 = v1143 + int32(1)
									if v1147 != 0 {
										base.MemoryCopy(m, v1080+v1068, v12+int32(-6), v1147)
									} else {
									}
									v1152 = int32(9)
									v1153 = v1080 + v1147
									v1154 = v1068 + v1153
									if v1154 == int32(0) {
										v1212 = int32(1)
									} else {
										v1163 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1163)
										v1165 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154+v1165)), 0, 1))) = uint8(v1152)
										v1212 = v1165
									}
									v1217 = v1212 + int32(1) + v1153
									v1218 = v1068 + v1217
									v1219 = int32(15986350)
									v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 1))) = uint8(v1220)
									v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 8))) = v1222
									v1226 = int32(160)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(9))), 0, 1))) = uint8(v1226)
									v1230 = v1079 - v1217 - int32(13)
									v1232 = v1217 + int32(10)
									v1233 = v1068 + v1232
									if base.Ui32(v1230) <= base.Ui32(int32(127)) {
										if v1233 == int32(0) {
											v1282 = int32(1)
											v1290 = v1282
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1230)
											v1290 = int32(1)
										}
									} else {
										if base.Ui32(int32(16777215)) < base.Ui32(v1230) {
											v1254 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v1230) {
												v1254 = int32(3)
											} else {
												if base.Ui32(v1230) < base.Ui32(int32(256)) {
													v1253 = int32(1)
												} else {
													v1253 = int32(2)
												}
												v1254 = v1253
											}
										}
										if v1233 == int32(0) {
											v1290 = v1254 + int32(1)
										} else {
											v1258 = v1254 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1258)
											v1263 = int32(1)
											v1264 = v1254
											for {
												v1266 = int32(255)
												v1272 = int32(base.Ui32(v1230) >> (uint(v1264&v1266<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+v1263)), 0, 1))) = uint8(v1272)
												v1274 = int32(1)
												v1275 = v1263 + v1274
												v1277 = v1264 - v1274
												if v1277&v1266 != 0 {
													v1263 = v1275
													v1264 = v1277
													continue
												} else {
													break
												}
												break
											}
											v1282 = v1275
											v1290 = v1282
										}
									}
									v1291 = v1290 + v1232
									v1292 = v1068 + v1291
									v1295 = v1079 - v1291 - int32(4)
									v1296 = int32(0)
									if v1292 == v1296 {
										v1301 = int32(1)
										if base.Ui32(v1295) < base.Ui32(int32(128)) {
											v1353 = v1301
										} else {
											v1312 = v1301
											v1313 = v1296
											if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
												v1325 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v1295) {
													v1325 = int32(3)
												} else {
													if base.Ui32(v1295) < base.Ui32(int32(256)) {
														v1324 = int32(1)
													} else {
														v1324 = int32(2)
													}
													v1325 = v1324
												}
											}
											if v1292 != 0 {
												v1327 = v1325 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
												v1331 = v1312
												v1332 = v1325
												for {
													v1335 = int32(255)
													v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
													v1343 = int32(1)
													v1344 = v1331 + v1343
													v1346 = v1332 - v1343
													if v1346&v1335 != 0 {
														v1331 = v1344
														v1332 = v1346
														continue
													} else {
														break
													}
													break
												}
												v1353 = v1344
											} else {
												v1353 = v1325 + int32(1)
											}
										}
									} else {
										v1304 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 1))) = uint8(v1304)
										v1306 = int32(1)
										v1308 = v1292 + v1306
										if base.Ui32(int32(127)) < base.Ui32(v1295) {
											v1312 = v1306
											v1313 = v1308
											if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
												v1325 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v1295) {
													v1325 = int32(3)
												} else {
													if base.Ui32(v1295) < base.Ui32(int32(256)) {
														v1324 = int32(1)
													} else {
														v1324 = int32(2)
													}
													v1325 = v1324
												}
											}
											if v1292 != 0 {
												v1327 = v1325 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
												v1331 = v1312
												v1332 = v1325
												for {
													v1335 = int32(255)
													v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
													v1343 = int32(1)
													v1344 = v1331 + v1343
													v1346 = v1332 - v1343
													if v1346&v1335 != 0 {
														v1331 = v1344
														v1332 = v1346
														continue
													} else {
														break
													}
													break
												}
												v1353 = v1344
											} else {
												v1353 = v1325 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))) = uint8(v1295)
											v1353 = v1306
										}
									}
									v1358 = v1353 + int32(1) + v1292
									v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 16, 4)))
									if v1360 != 0 {
										v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 4, 4)))
										base.MemoryCopy(m, v1358, v1361, v1360)
									} else {
									}
									v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v1363 == int32(0) {
									} else {
										if v955 == int32(0) {
										} else {
											v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 16, 4)))
											base.MemoryCopy(m, v1358+v1369, v953, v955)
										}
									}
									v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v1373 != 0 {
										v1374 = v1049
									} else {
										v1374 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1068 + v1374
									v1380 = v1049
								}
								if v953 == int32(0) {
									v1398 = v1380
									m.G0 = v14 - int32(-64)
									return v1398
								} else {
									v1388 = v1380
									v1390 = v953
									F_wolfSSL_Free(m, v1390)
									mBase = m.M
									v1394 = m.ExcPending
									if v1394 != 0 {
										return int32(0)
									} else {
										v1398 = v1388
										m.G0 = v14 - int32(-64)
										return v1398
									}
								}
							}
						}
					}
				} else {
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v28
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
					v36 = F_SetAlgoIDImpl(m, v30, v12+int32(-48), v28, v28, v28)
					mBase = m.M
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					v39 = v12 + int32(-11)
					if base.Ui32(v37) <= base.Ui32(int32(127)) {
						if v39 == int32(0) {
							v88 = int32(1)
							v96 = v88
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v37)
							v96 = int32(1)
						}
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v37) {
							v60 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v37) {
								v60 = int32(3)
							} else {
								if base.Ui32(v37) < base.Ui32(int32(256)) {
									v59 = int32(1)
								} else {
									v59 = int32(2)
								}
								v60 = v59
							}
						}
						if v39 == int32(0) {
							v96 = v60 + int32(1)
						} else {
							v64 = v60 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v64)
							v69 = int32(1)
							v70 = v60
							for {
								v72 = int32(255)
								v78 = int32(base.Ui32(v37) >> (uint(v70&v72<<(uint(int32(3))%32)-int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v69)), 0, 1))) = uint8(v78)
								v80 = int32(1)
								v81 = v69 + v80
								v83 = v70 - v80
								if v83&v72 != 0 {
									v69 = v81
									v70 = v83
									continue
								} else {
									break
								}
								break
							}
							v88 = v81
							v96 = v88
						}
					}
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
					v100 = v12 + int32(-11)
					if base.Ui32(v98) <= base.Ui32(int32(127)) {
						if v100 == int32(0) {
							v149 = int32(1)
							v157 = v149
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v98)
							v157 = int32(1)
						}
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v98) {
							v121 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v98) {
								v121 = int32(3)
							} else {
								if base.Ui32(v98) < base.Ui32(int32(256)) {
									v120 = int32(1)
								} else {
									v120 = int32(2)
								}
								v121 = v120
							}
						}
						if v100 == int32(0) {
							v157 = v121 + int32(1)
						} else {
							v125 = v121 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v125)
							v130 = int32(1)
							v131 = v121
							for {
								v133 = int32(255)
								v139 = int32(base.Ui32(v98) >> (uint(v131&v133<<(uint(int32(3))%32)-int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v130)), 0, 1))) = uint8(v139)
								v141 = int32(1)
								v142 = v130 + v141
								v144 = v131 - v141
								if v144&v133 != 0 {
									v130 = v142
									v131 = v144
									continue
								} else {
									break
								}
								break
							}
							v149 = v142
							v157 = v149
						}
					}
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
					v160 = v12 + int32(-20)
					v162 = v12 + int32(-52)
					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
					if v163 == int32(0) {
						v191 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v163) {
							v191 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v163) {
								v191 = int32(3)
							} else {
								if base.Ui32(v163) < base.Ui32(int32(256)) {
									v190 = int32(1)
								} else {
									v190 = int32(2)
								}
								v191 = v190
							}
						}
					}
					v196 = int32(base.Ui32(v163) >> (uint(v191<<(uint(int32(3))%32)-int32(1)) % 32))
					v199 = base.B2i32(v196 != int32(0)) + v191
					v201 = v175 + int32(2)
					if base.Ui32(v199+v201) <= base.Ui32(int32(7)) {
						v204 = v160 + v175
						v205 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v205)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+int32(1))), 0, 1))) = uint8(v199)
						if v196 != 0 {
							v211 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v201)), 0, 1))) = uint8(v211)
							v215 = v175 + int32(3)
						} else {
							v215 = v201
						}
						v219 = int32(1)
						v216, v216__h, v218, v218__h, v221, v221__h, v223, v223__h = base.Simd_p_fx57(m, v191, v191-v219, 0xfffffffeffffffff, 0xfffffffcfffffffd, 0x100000000, 0x300000002)
						if base.Simd_p_i32x4_extract_lane(v223, v223__h, int32(0))&v219 != 0 {
							v233 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v218, v218__h, int32(0))<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215)), 0, 1))) = uint8(v233)
						} else {
						}
						v235 = int32(1)
						if base.Simd_p_i32x4_extract_lane(v223, v223__h, v235)&v235 != 0 {
							v240 = int32(1)
							v246 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v218, v218__h, v240)<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+v240)), 0, 1))) = uint8(v246)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v223, v223__h, int32(2))&int32(1) != 0 {
							v253 = int32(2)
							v259 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v218, v218__h, v253)<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+v253)), 0, 1))) = uint8(v259)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v223, v223__h, int32(3))&int32(1) != 0 {
							v266 = int32(3)
							v272 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v218, v218__h, v266)<<(uint(v266)%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+v266)), 0, 1))) = uint8(v272)
						} else {
						}
						v275, v275__h = base.Simd_p_i32x4_add(v216, v216__h, 0xfffffffafffffffb, 0xfffffff9)
						v277, v277__h = base.Simd_p_i32x4_ge_u(v221, v221__h, 0x500000004, 0x700000006)
						if base.Simd_p_i32x4_extract_lane(v277, v277__h, int32(0))&int32(1) != 0 {
							v289 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v275, v275__h, int32(0))<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+int32(4))), 0, 1))) = uint8(v289)
						} else {
						}
						v291 = int32(1)
						if base.Simd_p_i32x4_extract_lane(v277, v277__h, v291)&v291 != 0 {
							v302 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v275, v275__h, int32(1))<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+int32(5))), 0, 1))) = uint8(v302)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v277, v277__h, int32(2))&int32(1) != 0 {
							v315 = int32(base.Ui32(v163) >> (uint(base.Simd_p_i32x4_extract_lane(v275, v275__h, int32(2))<<(uint(int32(3))%32)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+int32(6))), 0, 1))) = uint8(v315)
						} else {
						}
						v317 = v215 + v191
						if base.Simd_p_i32x4_extract_lane(v277, v277__h, int32(3))&int32(1) != 0 {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v215+int32(7))), 0, 1))) = uint8(v163)
						} else {
						}
						v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v317
						v337 = v317 - v326
					} else {
						v337 = int32(-132)
					}
					if v337 < int32(0) {
						v1398 = v337
						m.G0 = v14 - int32(-64)
						return v1398
					} else {
						v343 = v36 + v96 + v97 + int32(1)
						v348 = v12 + int32(-6)
						v349 = int32(0)
						if v348 == v349 {
							v354 = int32(1)
							if base.Ui32(v343) < base.Ui32(int32(128)) {
								v406 = v354
							} else {
								v365 = v354
								v366 = v349
								if base.Ui32(int32(16777215)) < base.Ui32(v343) {
									v378 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v343) {
										v378 = int32(3)
									} else {
										if base.Ui32(v343) < base.Ui32(int32(256)) {
											v377 = int32(1)
										} else {
											v377 = int32(2)
										}
										v378 = v377
									}
								}
								if v348 != 0 {
									v380 = v378 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))) = uint8(v380)
									v384 = v365
									v385 = v378
									for {
										v388 = int32(255)
										v394 = int32(base.Ui32(v343) >> (uint(v385&v388<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v366)), 0, 1))) = uint8(v394)
										v396 = int32(1)
										v397 = v384 + v396
										v399 = v385 - v396
										if v399&v388 != 0 {
											v384 = v397
											v385 = v399
											continue
										} else {
											break
										}
										break
									}
									v406 = v397
								} else {
									v406 = v378 + int32(1)
								}
							}
						} else {
							v357 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v357)
							v359 = int32(1)
							v361 = v12 + int32(-5)
							if base.Ui32(int32(127)) < base.Ui32(v343) {
								v365 = v359
								v366 = v361
								if base.Ui32(int32(16777215)) < base.Ui32(v343) {
									v378 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v343) {
										v378 = int32(3)
									} else {
										if base.Ui32(v343) < base.Ui32(int32(256)) {
											v377 = int32(1)
										} else {
											v377 = int32(2)
										}
										v378 = v377
									}
								}
								if v348 != 0 {
									v380 = v378 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))) = uint8(v380)
									v384 = v365
									v385 = v378
									for {
										v388 = int32(255)
										v394 = int32(base.Ui32(v343) >> (uint(v385&v388<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v366)), 0, 1))) = uint8(v394)
										v396 = int32(1)
										v397 = v384 + v396
										v399 = v385 - v396
										if v399&v388 != 0 {
											v384 = v397
											v385 = v399
											continue
										} else {
											break
										}
										break
									}
									v406 = v397
								} else {
									v406 = v378 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))) = uint8(v343)
								v406 = v359
							}
						}
						v413 = v343 + v157 + v158 + v337 + (v406 + int32(1)) + int32(1)
						v415 = v12 + int32(-6)
						v416 = int32(0)
						if v415 == v416 {
							v421 = int32(1)
							if base.Ui32(v413) < base.Ui32(int32(128)) {
								v473 = v421
							} else {
								v432 = v421
								v433 = v416
								if base.Ui32(int32(16777215)) < base.Ui32(v413) {
									v445 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v413) {
										v445 = int32(3)
									} else {
										if base.Ui32(v413) < base.Ui32(int32(256)) {
											v444 = int32(1)
										} else {
											v444 = int32(2)
										}
										v445 = v444
									}
								}
								if v415 != 0 {
									v447 = v445 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v447)
									v451 = v432
									v452 = v445
									for {
										v455 = int32(255)
										v461 = int32(base.Ui32(v413) >> (uint(v452&v455<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v433)), 0, 1))) = uint8(v461)
										v463 = int32(1)
										v464 = v451 + v463
										v466 = v452 - v463
										if v466&v455 != 0 {
											v451 = v464
											v452 = v466
											continue
										} else {
											break
										}
										break
									}
									v473 = v464
								} else {
									v473 = v445 + int32(1)
								}
							}
						} else {
							v424 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))) = uint8(v424)
							v426 = int32(1)
							v428 = v12 + int32(-5)
							if base.Ui32(int32(127)) < base.Ui32(v413) {
								v432 = v426
								v433 = v428
								if base.Ui32(int32(16777215)) < base.Ui32(v413) {
									v445 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v413) {
										v445 = int32(3)
									} else {
										if base.Ui32(v413) < base.Ui32(int32(256)) {
											v444 = int32(1)
										} else {
											v444 = int32(2)
										}
										v445 = v444
									}
								}
								if v415 != 0 {
									v447 = v445 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v447)
									v451 = v432
									v452 = v445
									for {
										v455 = int32(255)
										v461 = int32(base.Ui32(v413) >> (uint(v452&v455<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v433)), 0, 1))) = uint8(v461)
										v463 = int32(1)
										v464 = v451 + v463
										v466 = v452 - v463
										if v466&v455 != 0 {
											v451 = v464
											v452 = v466
											continue
										} else {
											break
										}
										break
									}
									v473 = v464
								} else {
									v473 = v445 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))) = uint8(v413)
								v473 = v426
							}
						}
						v478 = v473 + int32(1) + v413
						v479 = F_wolfSSL_Malloc(m, v478)
						mBase = m.M
						v482 = m.ExcPending
						if v482 != 0 {
							return int32(0)
						} else {
							if v479 == int32(0) {
								v1398 = int32(-125)
								m.G0 = v14 - int32(-64)
								return v1398
							} else {
								v486 = int32(0)
								if v479 == v486 {
									v491 = int32(1)
									if base.Ui32(v413) < base.Ui32(int32(128)) {
										v543 = v491
									} else {
										v502 = v491
										v503 = v486
										if base.Ui32(int32(16777215)) < base.Ui32(v413) {
											v515 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v413) {
												v515 = int32(3)
											} else {
												if base.Ui32(v413) < base.Ui32(int32(256)) {
													v514 = int32(1)
												} else {
													v514 = int32(2)
												}
												v515 = v514
											}
										}
										if v479 != 0 {
											v517 = v515 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v517)
											v521 = v502
											v522 = v515
											for {
												v525 = int32(255)
												v531 = int32(base.Ui32(v413) >> (uint(v522&v525<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+v503)), 0, 1))) = uint8(v531)
												v533 = int32(1)
												v534 = v521 + v533
												v536 = v522 - v533
												if v536&v525 != 0 {
													v521 = v534
													v522 = v536
													continue
												} else {
													break
												}
												break
											}
											v543 = v534
										} else {
											v543 = v515 + int32(1)
										}
									}
								} else {
									v494 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))) = uint8(v494)
									v496 = int32(1)
									v498 = v479 + v496
									if base.Ui32(int32(127)) < base.Ui32(v413) {
										v502 = v496
										v503 = v498
										if base.Ui32(int32(16777215)) < base.Ui32(v413) {
											v515 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v413) {
												v515 = int32(3)
											} else {
												if base.Ui32(v413) < base.Ui32(int32(256)) {
													v514 = int32(1)
												} else {
													v514 = int32(2)
												}
												v515 = v514
											}
										}
										if v479 != 0 {
											v517 = v515 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v517)
											v521 = v502
											v522 = v515
											for {
												v525 = int32(255)
												v531 = int32(base.Ui32(v413) >> (uint(v522&v525<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+v503)), 0, 1))) = uint8(v531)
												v533 = int32(1)
												v534 = v521 + v533
												v536 = v522 - v533
												if v536&v525 != 0 {
													v521 = v534
													v522 = v536
													continue
												} else {
													break
												}
												break
											}
											v543 = v534
										} else {
											v543 = v515 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 1))) = uint8(v413)
										v543 = v496
									}
								}
								v547 = v543 + int32(1)
								v548 = v479 + v547
								v549 = int32(0)
								if v548 == v549 {
									v554 = int32(1)
									if base.Ui32(v343) < base.Ui32(int32(128)) {
										v606 = v554
									} else {
										v565 = v554
										v566 = v549
										if base.Ui32(int32(16777215)) < base.Ui32(v343) {
											v578 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v343) {
												v578 = int32(3)
											} else {
												if base.Ui32(v343) < base.Ui32(int32(256)) {
													v577 = int32(1)
												} else {
													v577 = int32(2)
												}
												v578 = v577
											}
										}
										if v548 != 0 {
											v580 = v578 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))) = uint8(v580)
											v584 = v565
											v585 = v578
											for {
												v588 = int32(255)
												v594 = int32(base.Ui32(v343) >> (uint(v585&v588<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584+v566)), 0, 1))) = uint8(v594)
												v596 = int32(1)
												v597 = v584 + v596
												v599 = v585 - v596
												if v599&v588 != 0 {
													v584 = v597
													v585 = v599
													continue
												} else {
													break
												}
												break
											}
											v606 = v597
										} else {
											v606 = v578 + int32(1)
										}
									}
								} else {
									v557 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))) = uint8(v557)
									v559 = int32(1)
									v561 = v548 + v559
									if base.Ui32(int32(127)) < base.Ui32(v343) {
										v565 = v559
										v566 = v561
										if base.Ui32(int32(16777215)) < base.Ui32(v343) {
											v578 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v343) {
												v578 = int32(3)
											} else {
												if base.Ui32(v343) < base.Ui32(int32(256)) {
													v577 = int32(1)
												} else {
													v577 = int32(2)
												}
												v578 = v577
											}
										}
										if v548 != 0 {
											v580 = v578 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))) = uint8(v580)
											v584 = v565
											v585 = v578
											for {
												v588 = int32(255)
												v594 = int32(base.Ui32(v343) >> (uint(v585&v588<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584+v566)), 0, 1))) = uint8(v594)
												v596 = int32(1)
												v597 = v584 + v596
												v599 = v585 - v596
												if v599&v588 != 0 {
													v584 = v597
													v585 = v599
													continue
												} else {
													break
												}
												break
											}
											v606 = v597
										} else {
											v606 = v578 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))) = uint8(v343)
										v606 = v559
									}
								}
								v611 = int32(-125)
								v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
								v613 = v606 + int32(1) + v547
								v615 = int32(0)
								v618 = F_SetAlgoIDImpl(m, v612, v479+v613, v615, v615, v615)
								mBase = m.M
								if v618 == int32(0) {
									v1388 = v611
									v1390 = v479
									F_wolfSSL_Free(m, v1390)
									mBase = m.M
									v1394 = m.ExcPending
									if v1394 != 0 {
										return int32(0)
									} else {
										v1398 = v1388
										m.G0 = v14 - int32(-64)
										return v1398
									}
								} else {
									v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
									v622 = v613 + v618
									v623 = v479 + v622
									v624 = int32(0)
									if v623 == v624 {
										v629 = int32(1)
										if base.Ui32(v621) < base.Ui32(int32(128)) {
											v681 = v629
										} else {
											v640 = v629
											v641 = v624
											if base.Ui32(int32(16777215)) < base.Ui32(v621) {
												v653 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v621) {
													v653 = int32(3)
												} else {
													if base.Ui32(v621) < base.Ui32(int32(256)) {
														v652 = int32(1)
													} else {
														v652 = int32(2)
													}
													v653 = v652
												}
											}
											if v623 != 0 {
												v655 = v653 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))) = uint8(v655)
												v659 = v640
												v660 = v653
												for {
													v663 = int32(255)
													v669 = int32(base.Ui32(v621) >> (uint(v660&v663<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659+v641)), 0, 1))) = uint8(v669)
													v671 = int32(1)
													v672 = v659 + v671
													v674 = v660 - v671
													if v674&v663 != 0 {
														v659 = v672
														v660 = v674
														continue
													} else {
														break
													}
													break
												}
												v681 = v672
											} else {
												v681 = v653 + int32(1)
											}
										}
									} else {
										v632 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))) = uint8(v632)
										v634 = int32(1)
										v636 = v623 + v634
										if base.Ui32(int32(127)) < base.Ui32(v621) {
											v640 = v634
											v641 = v636
											if base.Ui32(int32(16777215)) < base.Ui32(v621) {
												v653 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v621) {
													v653 = int32(3)
												} else {
													if base.Ui32(v621) < base.Ui32(int32(256)) {
														v652 = int32(1)
													} else {
														v652 = int32(2)
													}
													v653 = v652
												}
											}
											if v623 != 0 {
												v655 = v653 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))) = uint8(v655)
												v659 = v640
												v660 = v653
												for {
													v663 = int32(255)
													v669 = int32(base.Ui32(v621) >> (uint(v660&v663<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659+v641)), 0, 1))) = uint8(v669)
													v671 = int32(1)
													v672 = v659 + v671
													v674 = v660 - v671
													if v674&v663 != 0 {
														v659 = v672
														v660 = v674
														continue
													} else {
														break
													}
													break
												}
												v681 = v672
											} else {
												v681 = v653 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 1))) = uint8(v621)
											v681 = v634
										}
									}
									v687 = v479 + (v681 + int32(1) + v622)
									v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
									if v688 != 0 {
										v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
										base.MemoryCopy(m, v687, v689, v688)
									} else {
									}
									v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
									v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
									v693 = v687 + v692
									v694 = int32(0)
									if v693 == v694 {
										v699 = int32(1)
										if base.Ui32(v691) < base.Ui32(int32(128)) {
											v751 = v699
										} else {
											v710 = v699
											v711 = v694
											if base.Ui32(int32(16777215)) < base.Ui32(v691) {
												v723 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v691) {
													v723 = int32(3)
												} else {
													if base.Ui32(v691) < base.Ui32(int32(256)) {
														v722 = int32(1)
													} else {
														v722 = int32(2)
													}
													v723 = v722
												}
											}
											if v693 != 0 {
												v725 = v723 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 1))) = uint8(v725)
												v729 = v710
												v730 = v723
												for {
													v733 = int32(255)
													v739 = int32(base.Ui32(v691) >> (uint(v730&v733<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+v711)), 0, 1))) = uint8(v739)
													v741 = int32(1)
													v742 = v729 + v741
													v744 = v730 - v741
													if v744&v733 != 0 {
														v729 = v742
														v730 = v744
														continue
													} else {
														break
													}
													break
												}
												v751 = v742
											} else {
												v751 = v723 + int32(1)
											}
										}
									} else {
										v702 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 1))) = uint8(v702)
										v704 = int32(1)
										v706 = v693 + v704
										if base.Ui32(int32(127)) < base.Ui32(v691) {
											v710 = v704
											v711 = v706
											if base.Ui32(int32(16777215)) < base.Ui32(v691) {
												v723 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v691) {
													v723 = int32(3)
												} else {
													if base.Ui32(v691) < base.Ui32(int32(256)) {
														v722 = int32(1)
													} else {
														v722 = int32(2)
													}
													v723 = v722
												}
											}
											if v693 != 0 {
												v725 = v723 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 1))) = uint8(v725)
												v729 = v710
												v730 = v723
												for {
													v733 = int32(255)
													v739 = int32(base.Ui32(v691) >> (uint(v730&v733<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+v711)), 0, 1))) = uint8(v739)
													v741 = int32(1)
													v742 = v729 + v741
													v744 = v730 - v741
													if v744&v733 != 0 {
														v729 = v742
														v730 = v744
														continue
													} else {
														break
													}
													break
												}
												v751 = v742
											} else {
												v751 = v723 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 1))) = uint8(v691)
											v751 = v704
										}
									}
									v756 = v751 + int32(1) + v693
									v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
									if v757 != 0 {
										v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
										base.MemoryCopy(m, v756, v758, v757)
									} else {
									}
									v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
									v761 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v761
									v764 = v12 + int32(-48)
									v766 = v12 + int32(-20)
									v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
									v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4)))
									if v767 == v761 {
										v795 = int32(1)
									} else {
										if base.Ui32(int32(16777215)) < base.Ui32(v767) {
											v795 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v767) {
												v795 = int32(3)
											} else {
												if base.Ui32(v767) < base.Ui32(int32(256)) {
													v794 = int32(1)
												} else {
													v794 = int32(2)
												}
												v795 = v794
											}
										}
									}
									v800 = int32(base.Ui32(v767) >> (uint(v795<<(uint(int32(3))%32)-int32(1)) % 32))
									v803 = base.B2i32(v800 != int32(0)) + v795
									v805 = v779 + int32(2)
									if base.Ui32(v803+v805) <= base.Ui32(int32(7)) {
										v808 = v764 + v779
										v809 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 0, 1))) = uint8(v809)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+int32(1))), 0, 1))) = uint8(v803)
										if v800 != 0 {
											v815 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v805)), 0, 1))) = uint8(v815)
											v819 = v779 + int32(3)
										} else {
											v819 = v805
										}
										v823 = int32(1)
										v820, v820__h, v822, v822__h, v825, v825__h, v827, v827__h = base.Simd_p_fx57(m, v795, v795-v823, 0xfffffffeffffffff, 0xfffffffcfffffffd, 0x100000000, 0x300000002)
										if base.Simd_p_i32x4_extract_lane(v827, v827__h, int32(0))&v823 != 0 {
											v837 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v822, v822__h, int32(0))<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819)), 0, 1))) = uint8(v837)
										} else {
										}
										v839 = int32(1)
										if base.Simd_p_i32x4_extract_lane(v827, v827__h, v839)&v839 != 0 {
											v844 = int32(1)
											v850 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v822, v822__h, v844)<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+v844)), 0, 1))) = uint8(v850)
										} else {
										}
										if base.Simd_p_i32x4_extract_lane(v827, v827__h, int32(2))&int32(1) != 0 {
											v857 = int32(2)
											v863 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v822, v822__h, v857)<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+v857)), 0, 1))) = uint8(v863)
										} else {
										}
										if base.Simd_p_i32x4_extract_lane(v827, v827__h, int32(3))&int32(1) != 0 {
											v870 = int32(3)
											v876 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v822, v822__h, v870)<<(uint(v870)%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+v870)), 0, 1))) = uint8(v876)
										} else {
										}
										v879, v879__h = base.Simd_p_i32x4_add(v820, v820__h, 0xfffffffafffffffb, 0xfffffff9)
										v881, v881__h = base.Simd_p_i32x4_ge_u(v825, v825__h, 0x500000004, 0x700000006)
										if base.Simd_p_i32x4_extract_lane(v881, v881__h, int32(0))&int32(1) != 0 {
											v893 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v879, v879__h, int32(0))<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+int32(4))), 0, 1))) = uint8(v893)
										} else {
										}
										v895 = int32(1)
										if base.Simd_p_i32x4_extract_lane(v881, v881__h, v895)&v895 != 0 {
											v906 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v879, v879__h, int32(1))<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+int32(5))), 0, 1))) = uint8(v906)
										} else {
										}
										if base.Simd_p_i32x4_extract_lane(v881, v881__h, int32(2))&int32(1) != 0 {
											v919 = int32(base.Ui32(v767) >> (uint(base.Simd_p_i32x4_extract_lane(v879, v879__h, int32(2))<<(uint(int32(3))%32)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+int32(6))), 0, 1))) = uint8(v919)
										} else {
										}
										v921 = v819 + v795
										if base.Simd_p_i32x4_extract_lane(v881, v881__h, int32(3))&int32(1) != 0 {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v819+int32(7))), 0, 1))) = uint8(v767)
										} else {
										}
										v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4))) = v921
										v941 = v921 - v930
									} else {
										v941 = int32(-132)
									}
									if v941 < int32(0) {
										v1388 = v611
										v1390 = v479
										F_wolfSSL_Free(m, v1390)
										mBase = m.M
										v1394 = m.ExcPending
										if v1394 != 0 {
											return int32(0)
										} else {
											v1398 = v1388
											m.G0 = v14 - int32(-64)
											return v1398
										}
									} else {
										if v941 != 0 {
											base.MemoryCopy(m, v756+v760, v12+int32(-48), v941)
										} else {
										}
										v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v950 = v948
										v953 = v479
										v955 = v478
										v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 16, 4)))
										v957 = int32(3)
										if v12+int32(-48) == int32(0) {
											v977 = int32(-173)
										} else {
											v969 = v12 + int32(-48)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 2, 1))) = uint8(v957)
											v971 = int32(258)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 2))) = uint16(v971)
											v977 = int32(3)
										}
										if v977 <= int32(0) {
											v1380 = int32(-125)
											if v953 == int32(0) {
												v1398 = v1380
												m.G0 = v14 - int32(-64)
												return v1398
											} else {
												v1388 = v1380
												v1390 = v953
												F_wolfSSL_Free(m, v1390)
												mBase = m.M
												v1394 = m.ExcPending
												if v1394 != 0 {
													return int32(0)
												} else {
													v1398 = v1388
													m.G0 = v14 - int32(-64)
													return v1398
												}
											}
										} else {
											v984 = v956 + v955 + v977 + int32(23)
											v986 = v12 + int32(-6)
											v987 = int32(0)
											if v986 == v987 {
												v992 = int32(1)
												if base.Ui32(v984) < base.Ui32(int32(128)) {
													v1044 = v992
												} else {
													v1003 = v992
													v1004 = v987
													if base.Ui32(int32(16777215)) < base.Ui32(v984) {
														v1016 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v984) {
															v1016 = int32(3)
														} else {
															if base.Ui32(v984) < base.Ui32(int32(256)) {
																v1015 = int32(1)
															} else {
																v1015 = int32(2)
															}
															v1016 = v1015
														}
													}
													if v986 != 0 {
														v1018 = v1016 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1018)
														v1022 = v1003
														v1023 = v1016
														for {
															v1026 = int32(255)
															v1032 = int32(base.Ui32(v984) >> (uint(v1023&v1026<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022+v1004)), 0, 1))) = uint8(v1032)
															v1034 = int32(1)
															v1035 = v1022 + v1034
															v1037 = v1023 - v1034
															if v1037&v1026 != 0 {
																v1022 = v1035
																v1023 = v1037
																continue
															} else {
																break
															}
															break
														}
														v1044 = v1035
													} else {
														v1044 = v1016 + int32(1)
													}
												}
											} else {
												v995 = int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))) = uint8(v995)
												v997 = int32(1)
												v999 = v12 + int32(-5)
												if base.Ui32(int32(127)) < base.Ui32(v984) {
													v1003 = v997
													v1004 = v999
													if base.Ui32(int32(16777215)) < base.Ui32(v984) {
														v1016 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v984) {
															v1016 = int32(3)
														} else {
															if base.Ui32(v984) < base.Ui32(int32(256)) {
																v1015 = int32(1)
															} else {
																v1015 = int32(2)
															}
															v1016 = v1015
														}
													}
													if v986 != 0 {
														v1018 = v1016 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 1))) = uint8(v1018)
														v1022 = v1003
														v1023 = v1016
														for {
															v1026 = int32(255)
															v1032 = int32(base.Ui32(v984) >> (uint(v1023&v1026<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022+v1004)), 0, 1))) = uint8(v1032)
															v1034 = int32(1)
															v1035 = v1022 + v1034
															v1037 = v1023 - v1034
															if v1037&v1026 != 0 {
																v1022 = v1035
																v1023 = v1037
																continue
															} else {
																break
															}
															break
														}
														v1044 = v1035
													} else {
														v1044 = v1016 + int32(1)
													}
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 1))) = uint8(v984)
													v1044 = v997
												}
											}
											v1048 = v1044 + int32(1)
											v1049 = v1048 + v984
											if l1 == int32(0) {
												if l2 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1049
												} else {
												}
												v1053 = int32(-202)
												if v953 != 0 {
													v1388 = v1053
													v1390 = v953
													F_wolfSSL_Free(m, v1390)
													mBase = m.M
													v1394 = m.ExcPending
													if v1394 != 0 {
														return int32(0)
													} else {
														v1398 = v1388
														m.G0 = v14 - int32(-64)
														return v1398
													}
												} else {
													v1398 = v1053
													m.G0 = v14 - int32(-64)
													return v1398
												}
											} else {
												v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v1054 == int32(0) {
													v1058 = F_wolfSSL_Malloc(m, v1049)
													mBase = m.M
													v1059 = m.ExcPending
													if v1059 != 0 {
														return int32(0)
													} else {
														v1068 = v1058
														v1069 = int32(0)
														if v1068 != 0 {
															v1071 = v1069
														} else {
															v1071 = int32(-125)
														}
														if v1071 != 0 {
															v1380 = v1071
														} else {
															if v1048 != 0 {
																base.MemoryCopy(m, v1068, v12+int32(-6), v1048)
															} else {
															}
															if v977 != 0 {
																base.MemoryCopy(m, v1068+v1048, v12+int32(-48), v977)
															} else {
															}
															v1079 = v1049 - v955
															v1080 = v977 + v1048
															v1083 = v1079 - v1080 - int32(4)
															v1085 = v12 + int32(-6)
															v1086 = int32(0)
															if v1085 == v1086 {
																v1091 = int32(1)
																if base.Ui32(v1083) < base.Ui32(int32(128)) {
																	v1143 = v1091
																} else {
																	v1102 = v1091
																	v1103 = v1086
																	if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
																		v1115 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1083) {
																			v1115 = int32(3)
																		} else {
																			if base.Ui32(v1083) < base.Ui32(int32(256)) {
																				v1114 = int32(1)
																			} else {
																				v1114 = int32(2)
																			}
																			v1115 = v1114
																		}
																	}
																	if v1085 != 0 {
																		v1117 = v1115 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
																		v1121 = v1102
																		v1122 = v1115
																		for {
																			v1125 = int32(255)
																			v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
																			v1133 = int32(1)
																			v1134 = v1121 + v1133
																			v1136 = v1122 - v1133
																			if v1136&v1125 != 0 {
																				v1121 = v1134
																				v1122 = v1136
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1143 = v1134
																	} else {
																		v1143 = v1115 + int32(1)
																	}
																}
															} else {
																v1094 = int32(48)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 1))) = uint8(v1094)
																v1096 = int32(1)
																v1098 = v12 + int32(-5)
																if base.Ui32(int32(127)) < base.Ui32(v1083) {
																	v1102 = v1096
																	v1103 = v1098
																	if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
																		v1115 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1083) {
																			v1115 = int32(3)
																		} else {
																			if base.Ui32(v1083) < base.Ui32(int32(256)) {
																				v1114 = int32(1)
																			} else {
																				v1114 = int32(2)
																			}
																			v1115 = v1114
																		}
																	}
																	if v1085 != 0 {
																		v1117 = v1115 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
																		v1121 = v1102
																		v1122 = v1115
																		for {
																			v1125 = int32(255)
																			v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
																			v1133 = int32(1)
																			v1134 = v1121 + v1133
																			v1136 = v1122 - v1133
																			if v1136&v1125 != 0 {
																				v1121 = v1134
																				v1122 = v1136
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1143 = v1134
																	} else {
																		v1143 = v1115 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 1))) = uint8(v1083)
																	v1143 = v1096
																}
															}
															v1147 = v1143 + int32(1)
															if v1147 != 0 {
																base.MemoryCopy(m, v1080+v1068, v12+int32(-6), v1147)
															} else {
															}
															v1152 = int32(9)
															v1153 = v1080 + v1147
															v1154 = v1068 + v1153
															if v1154 == int32(0) {
																v1212 = int32(1)
															} else {
																v1163 = int32(6)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1163)
																v1165 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154+v1165)), 0, 1))) = uint8(v1152)
																v1212 = v1165
															}
															v1217 = v1212 + int32(1) + v1153
															v1218 = v1068 + v1217
															v1219 = int32(15986350)
															v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 1))) = uint8(v1220)
															v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 8))) = v1222
															v1226 = int32(160)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(9))), 0, 1))) = uint8(v1226)
															v1230 = v1079 - v1217 - int32(13)
															v1232 = v1217 + int32(10)
															v1233 = v1068 + v1232
															if base.Ui32(v1230) <= base.Ui32(int32(127)) {
																if v1233 == int32(0) {
																	v1282 = int32(1)
																	v1290 = v1282
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1230)
																	v1290 = int32(1)
																}
															} else {
																if base.Ui32(int32(16777215)) < base.Ui32(v1230) {
																	v1254 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v1230) {
																		v1254 = int32(3)
																	} else {
																		if base.Ui32(v1230) < base.Ui32(int32(256)) {
																			v1253 = int32(1)
																		} else {
																			v1253 = int32(2)
																		}
																		v1254 = v1253
																	}
																}
																if v1233 == int32(0) {
																	v1290 = v1254 + int32(1)
																} else {
																	v1258 = v1254 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1258)
																	v1263 = int32(1)
																	v1264 = v1254
																	for {
																		v1266 = int32(255)
																		v1272 = int32(base.Ui32(v1230) >> (uint(v1264&v1266<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+v1263)), 0, 1))) = uint8(v1272)
																		v1274 = int32(1)
																		v1275 = v1263 + v1274
																		v1277 = v1264 - v1274
																		if v1277&v1266 != 0 {
																			v1263 = v1275
																			v1264 = v1277
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v1282 = v1275
																	v1290 = v1282
																}
															}
															v1291 = v1290 + v1232
															v1292 = v1068 + v1291
															v1295 = v1079 - v1291 - int32(4)
															v1296 = int32(0)
															if v1292 == v1296 {
																v1301 = int32(1)
																if base.Ui32(v1295) < base.Ui32(int32(128)) {
																	v1353 = v1301
																} else {
																	v1312 = v1301
																	v1313 = v1296
																	if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
																		v1325 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1295) {
																			v1325 = int32(3)
																		} else {
																			if base.Ui32(v1295) < base.Ui32(int32(256)) {
																				v1324 = int32(1)
																			} else {
																				v1324 = int32(2)
																			}
																			v1325 = v1324
																		}
																	}
																	if v1292 != 0 {
																		v1327 = v1325 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
																		v1331 = v1312
																		v1332 = v1325
																		for {
																			v1335 = int32(255)
																			v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
																			v1343 = int32(1)
																			v1344 = v1331 + v1343
																			v1346 = v1332 - v1343
																			if v1346&v1335 != 0 {
																				v1331 = v1344
																				v1332 = v1346
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1353 = v1344
																	} else {
																		v1353 = v1325 + int32(1)
																	}
																}
															} else {
																v1304 = int32(4)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 1))) = uint8(v1304)
																v1306 = int32(1)
																v1308 = v1292 + v1306
																if base.Ui32(int32(127)) < base.Ui32(v1295) {
																	v1312 = v1306
																	v1313 = v1308
																	if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
																		v1325 = int32(4)
																	} else {
																		if base.Ui32(int32(65535)) < base.Ui32(v1295) {
																			v1325 = int32(3)
																		} else {
																			if base.Ui32(v1295) < base.Ui32(int32(256)) {
																				v1324 = int32(1)
																			} else {
																				v1324 = int32(2)
																			}
																			v1325 = v1324
																		}
																	}
																	if v1292 != 0 {
																		v1327 = v1325 | int32(128)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
																		v1331 = v1312
																		v1332 = v1325
																		for {
																			v1335 = int32(255)
																			v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
																			v1343 = int32(1)
																			v1344 = v1331 + v1343
																			v1346 = v1332 - v1343
																			if v1346&v1335 != 0 {
																				v1331 = v1344
																				v1332 = v1346
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v1353 = v1344
																	} else {
																		v1353 = v1325 + int32(1)
																	}
																} else {
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))) = uint8(v1295)
																	v1353 = v1306
																}
															}
															v1358 = v1353 + int32(1) + v1292
															v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 16, 4)))
															if v1360 != 0 {
																v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 4, 4)))
																base.MemoryCopy(m, v1358, v1361, v1360)
															} else {
															}
															v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															if v1363 == int32(0) {
															} else {
																if v955 == int32(0) {
																} else {
																	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 16, 4)))
																	base.MemoryCopy(m, v1358+v1369, v953, v955)
																}
															}
															v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															if v1373 != 0 {
																v1374 = v1049
															} else {
																v1374 = int32(0)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1068 + v1374
															v1380 = v1049
														}
														if v953 == int32(0) {
															v1398 = v1380
															m.G0 = v14 - int32(-64)
															return v1398
														} else {
															v1388 = v1380
															v1390 = v953
															F_wolfSSL_Free(m, v1390)
															mBase = m.M
															v1394 = m.ExcPending
															if v1394 != 0 {
																return int32(0)
															} else {
																v1398 = v1388
																m.G0 = v14 - int32(-64)
																return v1398
															}
														}
													}
												} else {
													if l2 == int32(0) {
														v1068 = v1054
														v1069 = int32(0)
													} else {
														v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v1065 < v1049 {
															v1067 = int32(-132)
														} else {
															v1067 = int32(0)
														}
														v1068 = v1054
														v1069 = v1067
													}
													if v1068 != 0 {
														v1071 = v1069
													} else {
														v1071 = int32(-125)
													}
													if v1071 != 0 {
														v1380 = v1071
													} else {
														if v1048 != 0 {
															base.MemoryCopy(m, v1068, v12+int32(-6), v1048)
														} else {
														}
														if v977 != 0 {
															base.MemoryCopy(m, v1068+v1048, v12+int32(-48), v977)
														} else {
														}
														v1079 = v1049 - v955
														v1080 = v977 + v1048
														v1083 = v1079 - v1080 - int32(4)
														v1085 = v12 + int32(-6)
														v1086 = int32(0)
														if v1085 == v1086 {
															v1091 = int32(1)
															if base.Ui32(v1083) < base.Ui32(int32(128)) {
																v1143 = v1091
															} else {
																v1102 = v1091
																v1103 = v1086
																if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
																	v1115 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v1083) {
																		v1115 = int32(3)
																	} else {
																		if base.Ui32(v1083) < base.Ui32(int32(256)) {
																			v1114 = int32(1)
																		} else {
																			v1114 = int32(2)
																		}
																		v1115 = v1114
																	}
																}
																if v1085 != 0 {
																	v1117 = v1115 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
																	v1121 = v1102
																	v1122 = v1115
																	for {
																		v1125 = int32(255)
																		v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
																		v1133 = int32(1)
																		v1134 = v1121 + v1133
																		v1136 = v1122 - v1133
																		if v1136&v1125 != 0 {
																			v1121 = v1134
																			v1122 = v1136
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v1143 = v1134
																} else {
																	v1143 = v1115 + int32(1)
																}
															}
														} else {
															v1094 = int32(48)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 1))) = uint8(v1094)
															v1096 = int32(1)
															v1098 = v12 + int32(-5)
															if base.Ui32(int32(127)) < base.Ui32(v1083) {
																v1102 = v1096
																v1103 = v1098
																if base.Ui32(int32(16777215)) < base.Ui32(v1083) {
																	v1115 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v1083) {
																		v1115 = int32(3)
																	} else {
																		if base.Ui32(v1083) < base.Ui32(int32(256)) {
																			v1114 = int32(1)
																		} else {
																			v1114 = int32(2)
																		}
																		v1115 = v1114
																	}
																}
																if v1085 != 0 {
																	v1117 = v1115 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 1))) = uint8(v1117)
																	v1121 = v1102
																	v1122 = v1115
																	for {
																		v1125 = int32(255)
																		v1131 = int32(base.Ui32(v1083) >> (uint(v1122&v1125<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121+v1103)), 0, 1))) = uint8(v1131)
																		v1133 = int32(1)
																		v1134 = v1121 + v1133
																		v1136 = v1122 - v1133
																		if v1136&v1125 != 0 {
																			v1121 = v1134
																			v1122 = v1136
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v1143 = v1134
																} else {
																	v1143 = v1115 + int32(1)
																}
															} else {
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 1))) = uint8(v1083)
																v1143 = v1096
															}
														}
														v1147 = v1143 + int32(1)
														if v1147 != 0 {
															base.MemoryCopy(m, v1080+v1068, v12+int32(-6), v1147)
														} else {
														}
														v1152 = int32(9)
														v1153 = v1080 + v1147
														v1154 = v1068 + v1153
														if v1154 == int32(0) {
															v1212 = int32(1)
														} else {
															v1163 = int32(6)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1163)
															v1165 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154+v1165)), 0, 1))) = uint8(v1152)
															v1212 = v1165
														}
														v1217 = v1212 + int32(1) + v1153
														v1218 = v1068 + v1217
														v1219 = int32(15986350)
														v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 8, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 1))) = uint8(v1220)
														v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15986350, 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 8))) = v1222
														v1226 = int32(160)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(9))), 0, 1))) = uint8(v1226)
														v1230 = v1079 - v1217 - int32(13)
														v1232 = v1217 + int32(10)
														v1233 = v1068 + v1232
														if base.Ui32(v1230) <= base.Ui32(int32(127)) {
															if v1233 == int32(0) {
																v1282 = int32(1)
																v1290 = v1282
															} else {
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1230)
																v1290 = int32(1)
															}
														} else {
															if base.Ui32(int32(16777215)) < base.Ui32(v1230) {
																v1254 = int32(4)
															} else {
																if base.Ui32(int32(65535)) < base.Ui32(v1230) {
																	v1254 = int32(3)
																} else {
																	if base.Ui32(v1230) < base.Ui32(int32(256)) {
																		v1253 = int32(1)
																	} else {
																		v1253 = int32(2)
																	}
																	v1254 = v1253
																}
															}
															if v1233 == int32(0) {
																v1290 = v1254 + int32(1)
															} else {
																v1258 = v1254 | int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 1))) = uint8(v1258)
																v1263 = int32(1)
																v1264 = v1254
																for {
																	v1266 = int32(255)
																	v1272 = int32(base.Ui32(v1230) >> (uint(v1264&v1266<<(uint(int32(3))%32)-int32(8)) % 32))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+v1263)), 0, 1))) = uint8(v1272)
																	v1274 = int32(1)
																	v1275 = v1263 + v1274
																	v1277 = v1264 - v1274
																	if v1277&v1266 != 0 {
																		v1263 = v1275
																		v1264 = v1277
																		continue
																	} else {
																		break
																	}
																	break
																}
																v1282 = v1275
																v1290 = v1282
															}
														}
														v1291 = v1290 + v1232
														v1292 = v1068 + v1291
														v1295 = v1079 - v1291 - int32(4)
														v1296 = int32(0)
														if v1292 == v1296 {
															v1301 = int32(1)
															if base.Ui32(v1295) < base.Ui32(int32(128)) {
																v1353 = v1301
															} else {
																v1312 = v1301
																v1313 = v1296
																if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
																	v1325 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v1295) {
																		v1325 = int32(3)
																	} else {
																		if base.Ui32(v1295) < base.Ui32(int32(256)) {
																			v1324 = int32(1)
																		} else {
																			v1324 = int32(2)
																		}
																		v1325 = v1324
																	}
																}
																if v1292 != 0 {
																	v1327 = v1325 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
																	v1331 = v1312
																	v1332 = v1325
																	for {
																		v1335 = int32(255)
																		v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
																		v1343 = int32(1)
																		v1344 = v1331 + v1343
																		v1346 = v1332 - v1343
																		if v1346&v1335 != 0 {
																			v1331 = v1344
																			v1332 = v1346
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v1353 = v1344
																} else {
																	v1353 = v1325 + int32(1)
																}
															}
														} else {
															v1304 = int32(4)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 1))) = uint8(v1304)
															v1306 = int32(1)
															v1308 = v1292 + v1306
															if base.Ui32(int32(127)) < base.Ui32(v1295) {
																v1312 = v1306
																v1313 = v1308
																if base.Ui32(int32(16777215)) < base.Ui32(v1295) {
																	v1325 = int32(4)
																} else {
																	if base.Ui32(int32(65535)) < base.Ui32(v1295) {
																		v1325 = int32(3)
																	} else {
																		if base.Ui32(v1295) < base.Ui32(int32(256)) {
																			v1324 = int32(1)
																		} else {
																			v1324 = int32(2)
																		}
																		v1325 = v1324
																	}
																}
																if v1292 != 0 {
																	v1327 = v1325 | int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1327)
																	v1331 = v1312
																	v1332 = v1325
																	for {
																		v1335 = int32(255)
																		v1341 = int32(base.Ui32(v1295) >> (uint(v1332&v1335<<(uint(int32(3))%32)-int32(8)) % 32))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1313)), 0, 1))) = uint8(v1341)
																		v1343 = int32(1)
																		v1344 = v1331 + v1343
																		v1346 = v1332 - v1343
																		if v1346&v1335 != 0 {
																			v1331 = v1344
																			v1332 = v1346
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v1353 = v1344
																} else {
																	v1353 = v1325 + int32(1)
																}
															} else {
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))) = uint8(v1295)
																v1353 = v1306
															}
														}
														v1358 = v1353 + int32(1) + v1292
														v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 16, 4)))
														if v1360 != 0 {
															v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359)), 4, 4)))
															base.MemoryCopy(m, v1358, v1361, v1360)
														} else {
														}
														v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v1363 == int32(0) {
														} else {
															if v955 == int32(0) {
															} else {
																v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 16, 4)))
																base.MemoryCopy(m, v1358+v1369, v953, v955)
															}
														}
														v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v1373 != 0 {
															v1374 = v1049
														} else {
															v1374 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1068 + v1374
														v1380 = v1049
													}
													if v953 == int32(0) {
														v1398 = v1380
														m.G0 = v14 - int32(-64)
														return v1398
													} else {
														v1388 = v1380
														v1390 = v953
														F_wolfSSL_Free(m, v1390)
														mBase = m.M
														v1394 = m.ExcPending
														if v1394 != 0 {
															return int32(0)
														} else {
															v1398 = v1388
															m.G0 = v14 - int32(-64)
															return v1398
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
}
