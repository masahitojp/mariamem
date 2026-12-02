package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_CheckUnsupportedExtension(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 344, 4)))
	if v17 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if l1 == v8 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v12 != 0 {
		v7 = v12
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
L10:
	;
	v20 = v17
	goto L13
L11:
	;
	goto L12
L12:
	;
	return int32(1)
L13:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if l1 == v21 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	return int32(0)
L16:
	;
	goto L17
L17:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v25 != 0 {
		v20 = v25
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
}
func F_TLSX_KeyShare_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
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
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v513 int32
	_ = v513
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	switch l3 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L5
	default:
		v513 = int32(-394)
		goto L1
	case 5:
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v513
L2:
	;
	v513 = int32(0)
	goto L1
L3:
	;
	v346 = int32(8)
	v350 = v33<<(uint(v346)%32) | int32(base.Ui32(v33)>>(uint(v346)%32))
	v356 = v337
	goto L85
L4:
	;
	if l2 != int32(2) {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v26 = int32(-328)
	if base.Ui32(l2) < base.Ui32(int32(2)) {
		v513 = v26
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v22 = F_TLSX_KeyShare_Parse_ClientHello(m, l0, l1, l2, l0+int32(4496))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v513 = v22
	goto L1
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v29 | int32(268435456)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v34 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = v34
	goto L13
L11:
	;
	goto L12
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 344, 4)))
	if v60 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v45 == int32(10) {
		v337 = v38
		goto L3
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v48 != 0 {
		v38 = v48
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v513 = int32(-421)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v67 = v60
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v74 == int32(10) {
		v337 = v67
		goto L3
	} else {
		goto L22
	}
L21:
	;
	v513 = int32(-421)
	goto L1
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v77 != 0 {
		v67 = v77
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v513 = int32(-328)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v82 | int32(134217728)
	v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v87 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v142 = l0 + int32(4496)
	v143 = int32(8)
	v147 = v86<<(uint(v143)%32) | int32(base.Ui32(v86)>>(uint(v143)%32))
	v153 = v134
	goto L40
L28:
	;
	v91 = v87
	goto L31
L29:
	;
	goto L30
L30:
	;
	v112 = int32(-421)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 344, 4)))
	if v114 == int32(0) {
		v513 = v112
		goto L1
	} else {
		goto L35
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v98 == int32(10) {
		v134 = v91
		goto L27
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	if v101 != 0 {
		v91 = v101
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v120 = v114
	goto L36
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v127 == int32(10) {
		v134 = v120
		goto L27
	} else {
		goto L38
	}
L37:
	;
	v513 = v112
	goto L1
L38:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	if v130 != 0 {
		v120 = v130
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v160 = int32(-421)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	if v161 == int32(0) {
		v513 = v160
		goto L1
	} else {
		goto L42
	}
L41:
	;
	if v87 != 0 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
	if v164 != v147&int32(65535) {
		v153 = v161
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	if v87 != 0 {
		goto L65
	} else {
		goto L66
	}
L45:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
	if v218 == int32(0) {
		goto L44
	} else {
		goto L58
	}
L46:
	;
	v169 = v87
	goto L49
L47:
	;
	goto L48
L48:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 344, 4)))
	if v191 == int32(0) {
		goto L44
	} else {
		goto L53
	}
L49:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v176 == int32(51) {
		v211 = v169
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
	if v179 != 0 {
		v169 = v179
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v197 = v191
	goto L54
L54:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	if v204 == int32(51) {
		v211 = v197
		goto L45
	} else {
		goto L56
	}
L55:
	;
	goto L44
L56:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4)))
	if v207 != 0 {
		v197 = v207
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v226 = v218
	goto L59
L59:
	;
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))))
	if v233 == v147&int32(65535) {
		v513 = v160
		goto L1
	} else {
		goto L61
	}
L60:
	;
	goto L44
L61:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 36, 4)))
	if v235 != 0 {
		v226 = v235
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v326 = int32(0)
	v329 = F_TLSX_KeyShare_Use(m, l0, v147&int32(65535), v326, v326, v326, v142)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L7
	} else {
		goto L83
	}
L64:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v307 == int32(0) {
		goto L63
	} else {
		goto L81
	}
L65:
	;
	v248 = v87
	goto L68
L66:
	;
	goto L67
L67:
	;
	v271 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L7
	} else {
		goto L72
	}
L68:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v256 == int32(51) {
		goto L64
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4)))
	if v259 != 0 {
		v248 = v259
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	if v271 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v513 = int32(-125)
	goto L1
L74:
	;
	goto L75
L75:
	;
	v276 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 4))) = v276
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 12, 1))) = uint8(v276)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8))) = int64(51)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v271
	v288 = v271
	goto L76
L76:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 16, 4)))
	if v295 == int32(0) {
		goto L63
	} else {
		goto L78
	}
L77:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 16, 4))) = v301
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v295, v295)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L7
	} else {
		goto L80
	}
L78:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	if v298 != int32(51) {
		v288 = v295
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	goto L63
L81:
	;
	F_TLSX_KeyShare_FreeAll(m, v307)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L7
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4))) = int32(0)
	goto L63
L83:
	;
	if v329 != 0 {
		v513 = v329
		goto L1
	} else {
		goto L84
	}
L84:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v147)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 212, 2))) = uint16(v147)
	goto L2
L85:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4)))
	if v363 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v34 != 0 {
		goto L92
	} else {
		goto L93
	}
L87:
	;
	v513 = int32(-421)
	goto L1
L88:
	;
	goto L89
L89:
	;
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
	if v367 != v350&int32(65535) {
		v356 = v363
		goto L85
	} else {
		goto L90
	}
L90:
	;
	goto L86
L91:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 4, 4)))
	if v423 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L92:
	;
	v373 = v34
	goto L95
L93:
	;
	goto L94
L94:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 344, 4)))
	if v394 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if v379 == int32(51) {
		v417 = v373
		goto L91
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 16, 4)))
	if v382 != 0 {
		v373 = v382
		goto L95
	} else {
		goto L98
	}
L98:
	;
	goto L96
L99:
	;
	v513 = int32(-421)
	goto L1
L100:
	;
	goto L101
L101:
	;
	v402 = v394
	goto L102
L102:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	if v408 == int32(51) {
		v417 = v402
		goto L91
	} else {
		goto L104
	}
L103:
	;
	v513 = int32(-421)
	goto L1
L104:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 16, 4)))
	if v411 != 0 {
		v402 = v411
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v513 = int32(-421)
	goto L1
L107:
	;
	goto L108
L108:
	;
	v432 = v423
	goto L110
L109:
	;
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v513 = v26
		goto L1
	} else {
		goto L114
	}
L110:
	;
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 2))))
	if v439 == v350&int32(65535) {
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v513 = int32(-421)
	goto L1
L112:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 36, 4)))
	if v441 != 0 {
		v432 = v441
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v446 = int32(8)
	v450 = v445<<(uint(v446)%32) | int32(base.Ui32(v445)>>(uint(v446)%32))
	v452 = v450 & int32(65535)
	if v452 == int32(0) {
		v513 = v26
		goto L1
	} else {
		goto L115
	}
L115:
	;
	if base.Ui32(l2-int32(4)) < base.Ui32(v452) {
		v513 = v26
		goto L1
	} else {
		goto L116
	}
L116:
	;
	v458 = F_wolfSSL_Malloc(m, v452)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L7
	} else {
		goto L117
	}
L117:
	;
	if v458 == int32(0) {
		v513 = v26
		goto L1
	} else {
		goto L118
	}
L118:
	;
	v463 = l1 + int32(4)
	if v452 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	base.MemoryCopy(m, v458, v463, v452)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v465 = int32(65535)
	v471 = F_TLSX_KeyShare_Use(m, l0, v350&v465, v450&v465, v458, v13+int32(12), l0+int32(4496))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L7
	} else {
		goto L123
	}
L122:
	;
	if l2 != v478 {
		v513 = v26
		goto L1
	} else {
		goto L129
	}
L123:
	;
	if v471 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v463 == v458 {
		v478 = v471
		goto L122
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v478 = v452 + int32(4)
	goto L122
L127:
	;
	F_wolfSSL_Free(m, v458)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L7
	} else {
		goto L128
	}
L128:
	;
	v478 = v471
	goto L122
L129:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v480 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v513 = int32(-421)
	goto L1
L131:
	;
	goto L132
L132:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 12, 4)))
	if v484 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 28, 4)))
	if v488 == int32(0) {
		v513 = int32(-421)
		goto L1
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v492 = F_TLSX_KeyShare_Process(m, l0, v480)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L7
	} else {
		goto L137
	}
L136:
	;
	goto L135
L137:
	;
	if v492 != 0 {
		v513 = v492
		goto L1
	} else {
		goto L138
	}
L138:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v350)
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 212, 2))) = uint16(v350)
	goto L2
}
func F_TLSX_ParseVersion(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	v18 = v6
	goto L2
L1:
	;
	return v68
L2:
	;
	if l2 <= v18 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v62 = F_TLSX_SupportedVersions_Parse(m, l0, l1+v28, v36&int32(65535), l3, l0+int32(494), l0+int32(800), l0+int32(4496))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v26 = int32(-328)
	v28 = v18 + int32(4)
	if l2 < v28 {
		v68 = v26
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = l1 + v18
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	v32 = int32(8)
	v36 = v31<<(uint(v32)%32) | int32(base.Ui32(v31)>>(uint(v32)%32))
	v39 = v28 + v36&int32(65535)
	if l2 < v39 {
		v68 = v26
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
	v42 = int32(8)
	if (v41<<(uint(v42)%32)|int32(base.Ui32(v41)>>(uint(v42)%32)))&int32(65535) != int32(43) {
		v18 = v39
		goto L2
	} else {
		goto L9
	}
L9:
	;
	goto L3
L10:
	;
	return int32(0)
L11:
	;
	v68 = v62
	goto L1
}
func F_TLSX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	v2 = l1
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
	if int32(1)<<(uint(v2)%32)&int32(60817408) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v17 = base.B2i32(base.Ui32(v2) <= base.Ui32(int32(25)))
	goto L7
L6:
	;
	v17 = int32(0)
	goto L7
L7:
	;
	if v17 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if v2 == int32(256) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	return int32(-173)
L10:
	;
	return v115
L11:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v86 = v85
	goto L32
L12:
	;
	v25 = v22
	goto L15
L13:
	;
	goto L14
L14:
	;
	v39 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v28 == int32(10) {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	if v31 != 0 {
		v25 = v31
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
	if v39 == int32(0) {
		v115 = int32(-125)
		goto L10
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v2)
	v49 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if v49 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v51
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))) = uint8(v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(10)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
	v63 = v49
	goto L26
L24:
	;
	goto L25
L25:
	;
	F_wolfSSL_Free(m, v39)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L19
	} else {
		goto L31
	}
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	if v67 == int32(0) {
		v115 = int32(1)
		goto L10
	} else {
		goto L28
	}
L27:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v67, v67)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L19
	} else {
		goto L30
	}
L28:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v70 != int32(10) {
		v63 = v67
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	return int32(1)
L31:
	;
	return int32(-125)
L32:
	;
	if v86 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v100 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L19
	} else {
		goto L39
	}
L34:
	;
	return int32(-173)
L35:
	;
	goto L36
L36:
	;
	v95 = int32(1)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 2))))
	if v96 == v2 {
		v115 = v95
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v98 != 0 {
		v86 = v98
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v100
	if v100 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(-125)
L41:
	;
	goto L42
L42:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))) = uint16(v2)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = int32(0)
	v115 = v95
	goto L10
}
