package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509V3_EXT_d2i(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v47 int32
	_ = v47
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v389 int64
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int64
	_ = v412
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v531 int32
	_ = v531
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	v2 = int32(0)
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(1424)
	m.G0 = v12
	if l0 == v2 {
		v589 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(1424)
	return v589
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v16 == int32(0) {
		v589 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
	if v19 <= int32(0) {
		v589 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v19 <= int32(2145394089) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v19
	v49, v49__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(100), v49, v49__h)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v47
	if v12 != 0 {
		goto L25
	} else {
		goto L26
	}
L6:
	;
	if v19 <= int32(2145131945) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v19 <= int32(2146311593) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	if v19 == int32(67109166) {
		v47 = v2
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v19 == int32(2145131946) {
		v47 = v2
		goto L5
	} else {
		goto L14
	}
L12:
	;
	if v19 == int32(2145000874) {
		v47 = v2
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v589 = v2
	goto L1
L14:
	;
	if v19 == int32(2145328554) {
		v47 = v2
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v589 = v2
	goto L1
L16:
	;
	if v19 == int32(2145394090) {
		v47 = v2
		goto L5
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v19 == int32(2146311594) {
		v47 = v2
		goto L5
	} else {
		goto L21
	}
L19:
	;
	if v19 == int32(2146180522) {
		v47 = v2
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v589 = v2
	goto L1
L21:
	;
	if v19 == int32(2146442666) {
		v47 = v2
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v19 != int32(2146508202) {
		v589 = v2
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v47 = int32(729)
	goto L5
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	if v96 == int32(67109166) {
		v118 = v96
		v119 = int32(0)
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v61 = int32(0)
	base.MemoryFill(m, v12, v61, int32(1420))
	v64, v64__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(1272), v64, v64__h)
	v67 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1148, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1136, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1124, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1112, 1))) = uint8(v67)
	v75 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1100, 1))) = uint8(v75)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1088, 1))) = uint8(v67)
	v79 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1006, 2))) = uint16(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 856, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 852, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 844, 4))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 1))) = uint8(v67)
	base.Simd_p_v128_store(m, v12, int32(1256), v49, v49__h)
	base.Simd_p_v128_store(m, v12, int32(1288), v49, v49__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1304, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1252, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1276, 4))) = int32(-2)
	goto L27
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	F_FreeDecodedCert(m, v12)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L33
	} else {
		goto L207
	}
L29:
	;
	if v118 <= int32(2146311593) {
		goto L42
	} else {
		goto L43
	}
L30:
	;
	if v96 == int32(2146180522) {
		v118 = v96
		v119 = int32(0)
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v96 == int32(2146311594) {
		v118 = v96
		v119 = int32(0)
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v105 = int32(0)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v110 = F_DecodeExtensionType(m, v106, v107, v96, v108, v12, v105)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	return int32(0)
L34:
	;
	if v110 != 0 {
		v578 = v105
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v118 = v114
	v119 = l0 + int32(8)
	goto L29
L36:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(128))), 0, 4)))
	if v245 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L37:
	;
	v237 = int32(0)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v238 == v237 {
		v578 = v237
		goto L28
	} else {
		goto L87
	}
L38:
	;
	v217 = int32(0)
	v219 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L33
	} else {
		goto L80
	}
L39:
	;
	v180 = int32(0)
	v182 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L33
	} else {
		goto L68
	}
L40:
	;
	v160 = int32(0)
	v162 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L33
	} else {
		goto L61
	}
L41:
	;
	v137 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L33
	} else {
		goto L51
	}
L42:
	;
	if v118 == int32(67109166) {
		goto L36
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if v118 == int32(2146311594) {
		goto L37
	} else {
		goto L48
	}
L45:
	;
	if v118 == int32(2145131946) {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	if v118 == int32(2146180522) {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	v578 = int32(0)
	goto L28
L48:
	;
	if v118 == int32(2146442666) {
		goto L38
	} else {
		goto L49
	}
L49:
	;
	if v118 == int32(2146508202) {
		goto L40
	} else {
		goto L50
	}
L50:
	;
	v578 = int32(0)
	goto L28
L51:
	;
	if v137 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v578 = int32(0)
	goto L28
L53:
	;
	goto L54
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = int64(0)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
	if v146 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4))) = int32(0)
	v578 = v137
	goto L28
L56:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 36, 4)))
	if v149 <= int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v152 = F_wolfSSL_ASN1_INTEGER_dup(m, v146)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L33
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4))) = v152
	if v152 != 0 {
		v578 = v137
		goto L28
	} else {
		goto L59
	}
L59:
	;
	F_wolfSSL_BASIC_CONSTRAINTS_free(m, v137)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L33
	} else {
		goto L60
	}
L60:
	;
	v578 = int32(0)
	goto L28
L61:
	;
	if v162 == int32(0) {
		v578 = v160
		goto L28
	} else {
		goto L62
	}
L62:
	;
	base.MemoryFill(m, v162, int32(0), int32(88))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 960, 4)))
	v172 = F_wolfSSL_ASN1_STRING_set(m, v162, v12+int32(940), v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L33
	} else {
		goto L63
	}
L63:
	;
	if v172 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	F_wolfSSL_ASN1_STRING_free(m, v162)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L33
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 68, 4))) = v178
	v578 = v162
	goto L28
L67:
	;
	v578 = v160
	goto L28
L68:
	;
	if v182 == int32(0) {
		v578 = v180
		goto L28
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 8))) = int64(0)
	v191 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L33
	} else {
		goto L70
	}
L70:
	;
	if v191 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = int32(0)
	F_wolfSSL_AUTHORITY_KEYID_free(m, v182)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L33
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	base.MemoryFill(m, v191, int32(0), int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v191
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 984, 4)))
	v206 = F_wolfSSL_ASN1_STRING_set(m, v191, v12+int32(964), v205)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L33
	} else {
		goto L75
	}
L74:
	;
	v578 = v180
	goto L28
L75:
	;
	if v206 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	F_wolfSSL_AUTHORITY_KEYID_free(m, v182)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L33
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 68, 4))) = v213
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 8))) = int64(0)
	v578 = v182
	goto L28
L79:
	;
	v578 = v180
	goto L28
L80:
	;
	if v219 == int32(0) {
		v578 = v217
		goto L28
	} else {
		goto L81
	}
L81:
	;
	base.MemoryFill(m, v219, int32(0), int32(88))
	v229 = F_wolfSSL_ASN1_STRING_set(m, v219, v12+int32(1010), int32(2))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L33
	} else {
		goto L82
	}
L82:
	;
	if v229 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	F_wolfSSL_ASN1_STRING_free(m, v219)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L33
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 68, 4))) = v235
	v578 = v219
	goto L28
L86:
	;
	v578 = v217
	goto L28
L87:
	;
	v241 = F_wolfSSL_sk_dup(m, v238)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L33
	} else {
		goto L88
	}
L88:
	;
	v578 = v241
	goto L28
L89:
	;
	v578 = int32(0)
	goto L28
L90:
	;
	goto L91
L91:
	;
	v251 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L33
	} else {
		goto L92
	}
L92:
	;
	if v251 == int32(0) {
		v578 = int32(0)
		goto L28
	} else {
		goto L93
	}
L93:
	;
	base.Simd_p_v128_store(m, v251, int32(0), v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 8))) = int64(25769803776)
	v266 = v245
	goto L97
L94:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v531) {
		goto L192
	} else {
		goto L193
	}
L95:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	if v515 != 0 {
		goto L186
	} else {
		goto L187
	}
L96:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	if v470 == int32(0) {
		goto L95
	} else {
		goto L168
	}
L97:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 20, 4)))
	if v268 != int32(3) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v578 = v251
	goto L28
L99:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	if v460 != 0 {
		v266 = v460
		goto L97
	} else {
		goto L167
	}
L100:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	v273 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L33
	} else {
		goto L101
	}
L101:
	;
	if v273 == int32(0) {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 8))) = int64(0)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 56, 4)))
	v281 = F_wolfSSL_OBJ_nid2obj_ex(m, v279, int32(0))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L33
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v281
	if v281 == int32(0) {
		goto L95
	} else {
		goto L104
	}
L104:
	;
	v287 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L33
	} else {
		goto L106
	}
L105:
	;
	base.MemoryFill(m, v292, int32(0), int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4))) = v287
	F_wolfSSL_GENERAL_NAME_type_free(m, v287)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L33
	} else {
		goto L114
	}
L106:
	;
	if v287 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 8))) = int64(0)
	v292 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L33
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4))) = int32(0)
	goto L96
L110:
	;
	if v292 != 0 {
		goto L105
	} else {
		goto L111
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = int32(0)
	F_wolfSSL_GENERAL_NAME_type_free(m, v287)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L33
	} else {
		goto L112
	}
L112:
	;
	F_wolfSSL_Free(m, v287)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L33
	} else {
		goto L113
	}
L113:
	;
	goto L109
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(6)
	v315 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L33
	} else {
		goto L115
	}
L115:
	;
	if v315 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = int32(0)
	goto L96
L117:
	;
	goto L118
L118:
	;
	v321 = int32(0)
	base.MemoryFill(m, v315, v321, int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v315
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v326 == v321 {
		goto L96
	} else {
		goto L119
	}
L119:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 60, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4)))
	if v329 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v332 = v330
	goto L122
L121:
	;
	v332 = int32(1)
	goto L122
L122:
	;
	if v332 == int32(0) {
		goto L96
	} else {
		goto L123
	}
L123:
	;
	if v329 < int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v337 = F_strlen(m, v330)
	mBase = m.M
	if v337 < int32(0) {
		goto L96
	} else {
		goto L127
	}
L125:
	;
	v340 = v329
	goto L126
L126:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 84, 1))))
	if v341&int32(1) != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v340 = v337
	goto L126
L128:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 76, 4)))
	if v344 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v340) {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	F_wolfSSL_Free(m, v344)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L33
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 76, 4))) = int32(0)
	goto L130
L134:
	;
	goto L133
L135:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 84, 1))) = uint8(v375)
	if v330 != 0 {
		goto L141
	} else {
		goto L142
	}
L136:
	;
	v354 = F_wolfSSL_Malloc(m, v340+int32(1))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L33
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	base.Simd_p_v128_store(m, v326, int32(48), v9, v9__h)
	base.Simd_p_v128_store(m, v326, int32(32), v9, v9__h)
	base.Simd_p_v128_store(m, v326, int32(16), v9, v9__h)
	base.Simd_p_v128_store(m, v326, int32(0), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 76, 4))) = v326
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 84, 1))))
	v374 = v326
	v375 = v371 & int32(-2)
	goto L135
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 76, 4))) = v354
	if v354 == int32(0) {
		goto L96
	} else {
		goto L140
	}
L140:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 84, 1))))
	v374 = v354
	v375 = v359 | int32(1)
	goto L135
L141:
	;
	if v340 != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 64, 4))) = v340
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v383 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	base.MemoryCopy(m, v374, v330, v340)
	goto L146
L145:
	;
	goto L146
L146:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 76, 4)))
	v380 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v340)), 0, 1))) = uint8(v380)
	goto L143
L147:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4)))
	if v386 == int32(5) {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	goto L149
L149:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
	v398 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L33
	} else {
		goto L153
	}
L150:
	;
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 8))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(1)
	goto L99
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(1)
	goto L99
L153:
	;
	if v398 == int32(0) {
		goto L96
	} else {
		goto L154
	}
L154:
	;
	base.Simd_p_v128_store(m, v398, int32(0), v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 12, 4))) = v396
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 20, 4))) = v408
	if v408 == int32(5) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v415 + int32(1)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
	if v419 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 8))) = v412
	goto L155
L157:
	;
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4))) = v273
	goto L155
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v436
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 16, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 16, 4))) = v398
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v448 <= int32(0) {
		goto L96
	} else {
		goto L166
	}
L160:
	;
	v436 = v407
	v437 = v251
	goto L159
L161:
	;
	goto L162
L162:
	;
	v423 = v407
	v425 = v419
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v423
	v433 = v423 - int32(1)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 16, 4)))
	if v434 != 0 {
		v423 = v433
		v425 = v434
		goto L163
	} else {
		goto L165
	}
L164:
	;
	v436 = v433
	v437 = v425
	goto L159
L165:
	;
	goto L164
L166:
	;
	goto L99
L167:
	;
	goto L98
L168:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 72, 1))))
	if v473&int32(2) != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4)))
	if v476 != 0 {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 68, 4)))
	if v482 != 0 {
		goto L176
	} else {
		goto L177
	}
L172:
	;
	F_wolfSSL_Free(m, v476)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L33
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4))) = int32(0)
	goto L171
L175:
	;
	goto L174
L176:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 32, 1))))
	if v483&int32(1) == int32(0) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 72, 1))))
	if v499&int32(1) == int32(0) {
		goto L95
	} else {
		goto L184
	}
L179:
	;
	F_wolfSSL_Free(m, v482)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L33
	} else {
		goto L183
	}
L180:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 24, 4)))
	if v488 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	F_wolfSSL_Free(m, v488)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L33
	} else {
		goto L182
	}
L182:
	;
	goto L179
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 68, 4))) = int32(0)
	goto L178
L184:
	;
	F_wolfSSL_Free(m, v470)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L33
	} else {
		goto L185
	}
L185:
	;
	goto L95
L186:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v515)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L33
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	F_wolfSSL_Free(m, v273)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L33
	} else {
		goto L191
	}
L189:
	;
	F_wolfSSL_Free(m, v515)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L33
	} else {
		goto L190
	}
L190:
	;
	goto L188
L191:
	;
	goto L94
L192:
	;
	v564 = v251
	goto L203
L193:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v531)%32))&int32(1) == int32(0) {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v545 = v251
	goto L195
L195:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 16, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 20, 4)))
	if v555 != int32(5) {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	v578 = int32(0)
	goto L28
L197:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 4, 4)))
	m.T0[v544].(func(*base.Module, int32))(m, v558)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L33
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	F_wolfSSL_Free(m, v545)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L33
	} else {
		goto L201
	}
L200:
	;
	goto L199
L201:
	;
	if v554 != 0 {
		v545 = v554
		goto L195
	} else {
		goto L202
	}
L202:
	;
	goto L196
L203:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 16, 4)))
	F_wolfSSL_Free(m, v564)
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L33
	} else {
		goto L205
	}
L204:
	;
	v578 = int32(0)
	goto L28
L205:
	;
	if v573 != 0 {
		v564 = v573
		goto L203
	} else {
		goto L206
	}
L206:
	;
	goto L204
L207:
	;
	v589 = v578
	goto L1
}
