package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_scanner_next_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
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
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v309 int32
	_ = v309
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v395 int32
	_ = v395
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v528
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14 + int32(2)
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if v19 != 0 {
		v528 = v19
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = v21
	goto L6
L5:
	;
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(0)
	if v22-v26 < int32(2) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 84, 4)))
	v521 = v26 + v520
	if base.Ui32(v22) < base.Ui32(v521) {
		goto L129
	} else {
		goto L130
	}
L8:
	;
	if base.Ui32(v26) < base.Ui32(v22) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v46 = v38 + v39*int32(2560) + v43*int32(10)
	v48 = v46 + int32(2)
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 2))))
	if v49 == int32(65535) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v56 = v26 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v48
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	if v60 == v52 {
		v26 = v56
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v528 = v60
	goto L1
L12:
	;
	goto L7
L13:
	;
	v348 = v347 + v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v348
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	if base.Ui32(v352) < base.Ui32(v350) {
		goto L88
	} else {
		goto L89
	}
L14:
	;
	v221 = int32(0)
	if base.Ui32(v22) <= base.Ui32(v26) {
		goto L55
	} else {
		goto L56
	}
L15:
	;
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v66 < int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v92 = int32(0)
	if base.Ui32(v22) <= base.Ui32(v26) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v66
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v70
	v72 = int32(1)
	v73 = v26 + v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v83 = v77 + v79*v66<<(uint(v72)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v83 + int32(2)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))))
	if v87 == v70 {
		v26 = v73
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v528 = v87
	goto L1
L20:
	;
	if int32(0) < v215 {
		v347 = v215
		goto L13
	} else {
		goto L53
	}
L21:
	;
	v215 = int32(-101)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v100 = v98 & int32(255)
	if int32(0) <= v98 {
		v200 = v100
		v202 = int32(1)
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v215 = v207
	goto L20
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v200
	v207 = v202
	goto L24
L26:
	;
	if base.Ui32(v98) < base.Ui32(int32(-62)) {
		v207 = v92
		goto L24
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v98) <= base.Ui32(int32(-33)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(2)) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v98) <= base.Ui32(int32(-17)) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v215 = int32(-102)
	goto L20
L32:
	;
	goto L33
L33:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v116 = (v112 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v116) {
		v207 = v92
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v200 = v100<<(uint(int32(6))%32)&int32(1984) | v116
	v202 = int32(2)
	goto L25
L35:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(3)) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v98) {
		v207 = v92
		goto L24
	} else {
		goto L44
	}
L38:
	;
	v215 = int32(-103)
	goto L20
L39:
	;
	goto L40
L40:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v131 {
		v207 = v92
		goto L24
	} else {
		goto L41
	}
L41:
	;
	v134 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	if int32(-65) < v134 {
		v207 = v92
		goto L24
	} else {
		goto L42
	}
L42:
	;
	if base.B2i32(v98 == int32(-32))&base.B2i32(base.Ui32(v131) < base.Ui32(int32(-96))) != 0 {
		v207 = v92
		goto L24
	} else {
		goto L43
	}
L43:
	;
	v142 = int32(63)
	v200 = v134&v142 | (v100<<(uint(int32(12))%32)&int32(61440) | v131&v142<<(uint(int32(6))%32))
	v202 = int32(3)
	goto L25
L44:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(4)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v215 = int32(-104)
	goto L20
L46:
	;
	goto L47
L47:
	;
	v161 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v161 {
		v207 = v92
		goto L24
	} else {
		goto L48
	}
L48:
	;
	v164 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	if int32(-65) < v164 {
		v207 = v92
		goto L24
	} else {
		goto L49
	}
L49:
	;
	v167 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))))
	if int32(-65) < v167 {
		v207 = v92
		goto L24
	} else {
		goto L50
	}
L50:
	;
	if base.B2i32(v98 == int32(-16))&base.B2i32(base.Ui32(v161) < base.Ui32(int32(-112))) != 0 {
		v207 = v92
		goto L24
	} else {
		goto L51
	}
L51:
	;
	if base.B2i32(v98 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v161)) != 0 {
		v207 = v92
		goto L24
	} else {
		goto L52
	}
L52:
	;
	v180 = int32(63)
	v200 = v167&v180 | (v100<<(uint(int32(18))%32)&int32(1835008) | v161&v180<<(uint(int32(12))%32) | v164&v180<<(uint(int32(6))%32))
	v202 = int32(4)
	goto L25
L53:
	;
	v528 = int32(-1)
	goto L1
L54:
	;
	if v344 <= int32(0) {
		goto L12
	} else {
		goto L87
	}
L55:
	;
	v344 = int32(-101)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v229 = v227 & int32(255)
	if int32(0) <= v227 {
		v329 = v229
		v331 = int32(1)
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v344 = v336
	goto L54
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(12))), 0, 4))) = v329
	v336 = v331
	goto L58
L60:
	;
	if base.Ui32(v227) < base.Ui32(int32(-62)) {
		v336 = v221
		goto L58
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(v227) <= base.Ui32(int32(-33)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(2)) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v227) <= base.Ui32(int32(-17)) {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	v344 = int32(-102)
	goto L54
L66:
	;
	goto L67
L67:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v245 = (v241 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v245) {
		v336 = v221
		goto L58
	} else {
		goto L68
	}
L68:
	;
	v329 = v229<<(uint(int32(6))%32)&int32(1984) | v245
	v331 = int32(2)
	goto L59
L69:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(3)) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v227) {
		v336 = v221
		goto L58
	} else {
		goto L78
	}
L72:
	;
	v344 = int32(-103)
	goto L54
L73:
	;
	goto L74
L74:
	;
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v260 {
		v336 = v221
		goto L58
	} else {
		goto L75
	}
L75:
	;
	v263 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	if int32(-65) < v263 {
		v336 = v221
		goto L58
	} else {
		goto L76
	}
L76:
	;
	if base.B2i32(v227 == int32(-32))&base.B2i32(base.Ui32(v260) < base.Ui32(int32(-96))) != 0 {
		v336 = v221
		goto L58
	} else {
		goto L77
	}
L77:
	;
	v271 = int32(63)
	v329 = v263&v271 | (v229<<(uint(int32(12))%32)&int32(61440) | v260&v271<<(uint(int32(6))%32))
	v331 = int32(3)
	goto L59
L78:
	;
	if base.Ui32(v22) < base.Ui32(v26+int32(4)) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v344 = int32(-104)
	goto L54
L80:
	;
	goto L81
L81:
	;
	v290 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v290 {
		v336 = v221
		goto L58
	} else {
		goto L82
	}
L82:
	;
	v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	if int32(-65) < v293 {
		v336 = v221
		goto L58
	} else {
		goto L83
	}
L83:
	;
	v296 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))))
	if int32(-65) < v296 {
		v336 = v221
		goto L58
	} else {
		goto L84
	}
L84:
	;
	if base.B2i32(v227 == int32(-16))&base.B2i32(base.Ui32(v290) < base.Ui32(int32(-112))) != 0 {
		v336 = v221
		goto L58
	} else {
		goto L85
	}
L85:
	;
	if base.B2i32(v227 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v290)) != 0 {
		v336 = v221
		goto L58
	} else {
		goto L86
	}
L86:
	;
	v309 = int32(63)
	v329 = v296&v309 | (v229<<(uint(int32(18))%32)&int32(1835008) | v290&v309<<(uint(int32(12))%32) | v293&v309<<(uint(int32(6))%32))
	v331 = int32(4)
	goto L59
L87:
	;
	v347 = v344
	goto L13
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v528 = int32(65533)
	goto L1
L89:
	;
	goto L90
L90:
	;
	v358 = v350 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v358
	v361 = int32(base.Ui32(v350) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v361
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 8, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v361<<(uint(int32(2))%32))), 0, 4)))
	if v368 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 24, 4)))
	switch v373 {
	case 0:
		goto L100
	case 1:
		goto L99
	case 2:
		goto L98
	default:
		goto L97
	}
L92:
	;
	goto L93
L93:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+v361)), 0, 1))))
	v512 = v368 + v358*v508<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v512 + int32(2)
	v516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 2))))
	if v516 == int32(0) {
		v26 = v348
		goto L6
	} else {
		goto L128
	}
L94:
	;
	v528 = v505
	goto L1
L95:
	;
	v493 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v493)
	v496 = v491 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v505 = v492 & int32(65535)
	goto L94
L96:
	;
	v491 = v378
	v492 = int32(base.Ui32(v378)>>(uint(int32(15))%32)) | int32(64320)
	goto L95
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v505 = int32(0)
	goto L94
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v505 = int32(2)
	goto L94
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v505 = int32(32)
	goto L94
L100:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v378 = v374 + v375<<(uint(int32(8))%32)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(56))), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v387) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395<<(uint(int32(1))%32))), 13652008, 2))))
	v491 = v475
	v492 = int32(64321)
	goto L95
L102:
	;
	if base.Ui32(v378-int32(19968)) < base.Ui32(int32(20992)) {
		goto L96
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	if base.Ui32(v378-int32(19968)) < base.Ui32(int32(20902)) {
		goto L122
	} else {
		goto L123
	}
L105:
	;
	v395 = v378 - int32(64014)
	if base.B2i32(base.Ui32(v395) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v395)%32))&int32(1)) != 0 {
		goto L101
	} else {
		goto L106
	}
L106:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v378, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if base.B2i32(v378&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v378-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	v491 = v378
	v492 = int32(base.Ui32(v378)>>(uint(int32(15))%32)) + int32(64384)
	goto L95
L109:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v378-int32(183970)) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v378-int32(191457)) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	if base.Ui32(v378-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L107
	} else {
		goto L112
	}
L112:
	;
	goto L108
L113:
	;
	v491 = v378 + int32(4096)
	v492 = int32(64256)
	goto L95
L114:
	;
	goto L115
L115:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v378-int32(111360)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v491 = v378 + int32(20112)
	v492 = int32(64257)
	goto L95
L117:
	;
	goto L118
L118:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v378-int32(101632)) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v491 = v378 + int32(29952)
	v492 = int32(64258)
	goto L95
L120:
	;
	goto L121
L121:
	;
	v491 = v378
	v492 = int32(base.Ui32(v378)>>(uint(int32(15))%32)) + int32(64448)
	goto L95
L122:
	;
	v466 = int32(64320)
	goto L124
L123:
	;
	v466 = int32(64448)
	goto L124
L124:
	;
	if base.Ui32(v378-int32(13312)) < base.Ui32(int32(6582)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v471 = int32(64384)
	goto L127
L126:
	;
	v471 = v466
	goto L127
L127:
	;
	v491 = v378
	v492 = int32(base.Ui32(v378)>>(uint(int32(15))%32)) + v471
	goto L95
L128:
	;
	v528 = v516
	goto L1
L129:
	;
	v523 = v22
	goto L131
L130:
	;
	v523 = v521
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v523
	v528 = int32(65535)
	goto L1
}
func F_my_uca_scanner_next_pad_trim_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v352 int32
	_ = v352
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if l3 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v657) | base.I64_extend_i32_u(v659)<<(uint(int64(32))%64)
	if base.Ui32(v659) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L169
	}
L3:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 84, 4)))
	v646 = v75 + v645
	if base.Ui32(v76) < base.Ui32(v646) {
		goto L166
	} else {
		goto L167
	}
L4:
	;
	v657 = v58
	v659 = int32(0)
	goto L2
L5:
	;
	v69 = int32(1)
	goto L16
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v17 + int32(2)
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v58 != 0 {
		goto L4
	} else {
		goto L15
	}
L7:
	;
	if v18&int32(65535) != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v18&int32(65535) == int32(0) {
		goto L5
	} else {
		goto L14
	}
L10:
	;
	v23 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 14, 1))))
	if v25&int32(2) == v23 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(8))), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(4))), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v38<<(uint(int32(6))%32))), 0, 2))))
	v43 = v42
	goto L13
L12:
	;
	v43 = v23
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v43
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v47 + int32(1)
	goto L1
L14:
	;
	goto L6
L15:
	;
	goto L5
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v75) < base.Ui32(v76) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v69 = v69 + int32(1)
	goto L16
L19:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626+v469)), 0, 1))))
	v632 = v476 + v466*v628<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v632 + int32(2)
	v636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 2))))
	if v636 != 0 {
		v657 = v636
		v659 = v69
		goto L2
	} else {
		goto L165
	}
L20:
	;
	v657 = v619
	v659 = v622 + v69 - int32(1)
	goto L2
L21:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4)))
	if v617 != 0 {
		goto L162
	} else {
		goto L163
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v75 + v422
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	if base.Ui32(v427) < base.Ui32(v425) {
		goto L115
	} else {
		goto L116
	}
L23:
	;
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if int32(0) <= v78 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	v264 = int32(0)
	if base.Ui32(v76) <= base.Ui32(v75) {
		goto L75
	} else {
		goto L76
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v78
	v245 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v245
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	v255 = v249 + v251*v78<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v255 + int32(2)
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))))
	if v259 == v245 {
		goto L18
	} else {
		goto L73
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v75 + int32(1)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v85 == int32(0) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v117 = int32(0)
	if base.Ui32(v76) <= base.Ui32(v75) {
		goto L40
	} else {
		goto L41
	}
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v78)), 0, 1))))
	if v90&int32(129) == int32(0) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v95 = F_my_uca_context_weight_find(m, l1, l2, v78, l3)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return
L33:
	;
	if v95 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v95 + int32(26)
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 2))))
	if v102 == int32(0) {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v106 == int32(0) {
		v619 = v102
		v622 = int32(2)
		goto L20
	} else {
		goto L36
	}
L36:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
	if v110 == int32(0) {
		v619 = v102
		v622 = int32(3)
		goto L20
	} else {
		goto L37
	}
L37:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	if v113 != 0 {
		v612 = v102
		v613 = v95
		goto L21
	} else {
		goto L38
	}
L38:
	;
	v619 = v102
	v622 = int32(4)
	goto L20
L39:
	;
	if v240 <= int32(0) {
		goto L3
	} else {
		goto L72
	}
L40:
	;
	v240 = int32(-101)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v125 = v123 & int32(255)
	if int32(0) <= v123 {
		v225 = v125
		v227 = int32(1)
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v240 = v232
	goto L39
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 4))) = v225
	v232 = v227
	goto L43
L45:
	;
	if base.Ui32(v123) < base.Ui32(int32(-62)) {
		v232 = v117
		goto L43
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32(v123) <= base.Ui32(int32(-33)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(2)) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v123) <= base.Ui32(int32(-17)) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	v240 = int32(-102)
	goto L39
L51:
	;
	goto L52
L52:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	v141 = (v137 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v141) {
		v232 = v117
		goto L43
	} else {
		goto L53
	}
L53:
	;
	v225 = v125<<(uint(int32(6))%32)&int32(1984) | v141
	v227 = int32(2)
	goto L44
L54:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(3)) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v123) {
		v232 = v117
		goto L43
	} else {
		goto L63
	}
L57:
	;
	v240 = int32(-103)
	goto L39
L58:
	;
	goto L59
L59:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	if int32(-65) < v156 {
		v232 = v117
		goto L43
	} else {
		goto L60
	}
L60:
	;
	v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 1))))
	if int32(-65) < v159 {
		v232 = v117
		goto L43
	} else {
		goto L61
	}
L61:
	;
	if base.B2i32(v123 == int32(-32))&base.B2i32(base.Ui32(v156) < base.Ui32(int32(-96))) != 0 {
		v232 = v117
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v167 = int32(63)
	v225 = v159&v167 | (v125<<(uint(int32(12))%32)&int32(61440) | v156&v167<<(uint(int32(6))%32))
	v227 = int32(3)
	goto L44
L63:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(4)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v240 = int32(-104)
	goto L39
L65:
	;
	goto L66
L66:
	;
	v186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	if int32(-65) < v186 {
		v232 = v117
		goto L43
	} else {
		goto L67
	}
L67:
	;
	v189 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 1))))
	if int32(-65) < v189 {
		v232 = v117
		goto L43
	} else {
		goto L68
	}
L68:
	;
	v192 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 3, 1))))
	if int32(-65) < v192 {
		v232 = v117
		goto L43
	} else {
		goto L69
	}
L69:
	;
	if base.B2i32(v123 == int32(-16))&base.B2i32(base.Ui32(v186) < base.Ui32(int32(-112))) != 0 {
		v232 = v117
		goto L43
	} else {
		goto L70
	}
L70:
	;
	if base.B2i32(v123 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v186)) != 0 {
		v232 = v117
		goto L43
	} else {
		goto L71
	}
L71:
	;
	v205 = int32(63)
	v225 = v192&v205 | (v125<<(uint(int32(18))%32)&int32(1835008) | v186&v205<<(uint(int32(12))%32) | v189&v205<<(uint(int32(6))%32))
	v227 = int32(4)
	goto L44
L72:
	;
	v422 = v240
	goto L22
L73:
	;
	v657 = v259
	v659 = v69
	goto L2
L74:
	;
	if int32(0) < v387 {
		v422 = v387
		goto L22
	} else {
		goto L107
	}
L75:
	;
	v387 = int32(-101)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v272 = v270 & int32(255)
	if int32(0) <= v270 {
		v372 = v272
		v374 = int32(1)
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v387 = v379
	goto L74
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 4))) = v372
	v379 = v374
	goto L78
L80:
	;
	if base.Ui32(v270) < base.Ui32(int32(-62)) {
		v379 = v264
		goto L78
	} else {
		goto L81
	}
L81:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-33)) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(2)) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-17)) {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v387 = int32(-102)
	goto L74
L86:
	;
	goto L87
L87:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	v288 = (v284 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v288) {
		v379 = v264
		goto L78
	} else {
		goto L88
	}
L88:
	;
	v372 = v272<<(uint(int32(6))%32)&int32(1984) | v288
	v374 = int32(2)
	goto L79
L89:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(3)) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v270) {
		v379 = v264
		goto L78
	} else {
		goto L98
	}
L92:
	;
	v387 = int32(-103)
	goto L74
L93:
	;
	goto L94
L94:
	;
	v303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	if int32(-65) < v303 {
		v379 = v264
		goto L78
	} else {
		goto L95
	}
L95:
	;
	v306 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 1))))
	if int32(-65) < v306 {
		v379 = v264
		goto L78
	} else {
		goto L96
	}
L96:
	;
	if base.B2i32(v270 == int32(-32))&base.B2i32(base.Ui32(v303) < base.Ui32(int32(-96))) != 0 {
		v379 = v264
		goto L78
	} else {
		goto L97
	}
L97:
	;
	v314 = int32(63)
	v372 = v306&v314 | (v272<<(uint(int32(12))%32)&int32(61440) | v303&v314<<(uint(int32(6))%32))
	v374 = int32(3)
	goto L79
L98:
	;
	if base.Ui32(v76) < base.Ui32(v75+int32(4)) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v387 = int32(-104)
	goto L74
L100:
	;
	goto L101
L101:
	;
	v333 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	if int32(-65) < v333 {
		v379 = v264
		goto L78
	} else {
		goto L102
	}
L102:
	;
	v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 1))))
	if int32(-65) < v336 {
		v379 = v264
		goto L78
	} else {
		goto L103
	}
L103:
	;
	v339 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 3, 1))))
	if int32(-65) < v339 {
		v379 = v264
		goto L78
	} else {
		goto L104
	}
L104:
	;
	if base.B2i32(v270 == int32(-16))&base.B2i32(base.Ui32(v333) < base.Ui32(int32(-112))) != 0 {
		v379 = v264
		goto L78
	} else {
		goto L105
	}
L105:
	;
	if base.B2i32(v270 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v333)) != 0 {
		v379 = v264
		goto L78
	} else {
		goto L106
	}
L106:
	;
	v352 = int32(63)
	v372 = v339&v352 | (v272<<(uint(int32(18))%32)&int32(1835008) | v333&v352<<(uint(int32(12))%32) | v336&v352<<(uint(int32(6))%32))
	v374 = int32(4)
	goto L79
L107:
	;
	if l4&int32(1) != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(8))), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(4))), 0, 4)))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v401<<(uint(int32(6))%32))), 0, 2))))
	v407 = v405
	goto L110
L109:
	;
	v407 = int32(0)
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v407
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v410 + int32(1)
	if base.Ui32(v69) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L111
	}
L111:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 14, 1))))
	if v416&int32(2) != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L114
L113:
	;
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L1
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v657 = int32(65533)
	v659 = v69
	goto L2
L116:
	;
	goto L117
L117:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 12, 4)))
	if v432 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v466 = v425 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v466
	v469 = int32(base.Ui32(v425) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v469<<(uint(int32(2))%32))), 0, 4)))
	if v476 != 0 {
		goto L19
	} else {
		goto L127
	}
L119:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 20, 4)))
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+v425&int32(4095))), 0, 1))))
	if v439&int32(129) == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v444 = F_my_uca_context_weight_find(m, l1, l2, v425, l3)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L32
	} else {
		goto L121
	}
L121:
	;
	if v444 == int32(0) {
		goto L118
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v444 + int32(26)
	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 24, 2))))
	if v451 == int32(0) {
		goto L18
	} else {
		goto L123
	}
L123:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	if v455 == int32(0) {
		v619 = v451
		v622 = int32(2)
		goto L20
	} else {
		goto L124
	}
L124:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 4)))
	if v459 == int32(0) {
		v619 = v451
		v622 = int32(3)
		goto L20
	} else {
		goto L125
	}
L125:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	if v462 != 0 {
		v612 = v451
		v613 = v444
		goto L21
	} else {
		goto L126
	}
L126:
	;
	v619 = v451
	v622 = int32(4)
	goto L20
L127:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 24, 4)))
	switch v479 {
	case 0:
		goto L134
	case 1:
		goto L133
	case 2:
		goto L132
	default:
		goto L131
	}
L128:
	;
	v657 = v611
	v659 = v69
	goto L2
L129:
	;
	v599 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v599)
	v602 = v597 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v602)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v611 = v598 & int32(65535)
	goto L128
L130:
	;
	v597 = v484
	v598 = int32(base.Ui32(v484)>>(uint(int32(15))%32)) | int32(64320)
	goto L129
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v611 = int32(0)
	goto L128
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v611 = int32(2)
	goto L128
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v611 = int32(32)
	goto L128
L134:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v484 = v480 + v481<<(uint(int32(8))%32)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+int32(56))), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v493) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501<<(uint(int32(1))%32))), 13652008, 2))))
	v597 = v581
	v598 = int32(64321)
	goto L129
L136:
	;
	if base.Ui32(v484-int32(19968)) < base.Ui32(int32(20992)) {
		goto L130
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if base.Ui32(v484-int32(19968)) < base.Ui32(int32(20902)) {
		goto L156
	} else {
		goto L157
	}
L139:
	;
	v501 = v484 - int32(64014)
	if base.B2i32(base.Ui32(v501) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v501)%32))&int32(1)) != 0 {
		goto L135
	} else {
		goto L140
	}
L140:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v484, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if base.B2i32(v484&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v484-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L147
	} else {
		goto L148
	}
L142:
	;
	v597 = v484
	v598 = int32(base.Ui32(v484)>>(uint(int32(15))%32)) + int32(64384)
	goto L129
L143:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v484-int32(183970)) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v484-int32(191457)) {
		goto L142
	} else {
		goto L145
	}
L145:
	;
	if base.Ui32(v484-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L141
	} else {
		goto L146
	}
L146:
	;
	goto L142
L147:
	;
	v597 = v484 + int32(4096)
	v598 = int32(64256)
	goto L129
L148:
	;
	goto L149
L149:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v484-int32(111360)) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v597 = v484 + int32(20112)
	v598 = int32(64257)
	goto L129
L151:
	;
	goto L152
L152:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v484-int32(101632)) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v597 = v484 + int32(29952)
	v598 = int32(64258)
	goto L129
L154:
	;
	goto L155
L155:
	;
	v597 = v484
	v598 = int32(base.Ui32(v484)>>(uint(int32(15))%32)) + int32(64448)
	goto L129
L156:
	;
	v572 = int32(64320)
	goto L158
L157:
	;
	v572 = int32(64448)
	goto L158
L158:
	;
	if base.Ui32(v484-int32(13312)) < base.Ui32(int32(6582)) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v577 = int32(64384)
	goto L161
L160:
	;
	v577 = v572
	goto L161
L161:
	;
	v597 = v484
	v598 = int32(base.Ui32(v484)>>(uint(int32(15))%32)) + v577
	goto L129
L162:
	;
	v618 = int32(6)
	goto L164
L163:
	;
	v618 = int32(5)
	goto L164
L164:
	;
	v619 = v612
	v622 = v618
	goto L20
L165:
	;
	goto L18
L166:
	;
	v648 = v76
	goto L168
L167:
	;
	v648 = v646
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v648
	v657 = int32(65535)
	v659 = v69
	goto L2
L169:
	;
	v670 = int32(0)
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 14, 1))))
	if v672&int32(2) == v670 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677+int32(8))), 0, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677+int32(4))), 0, 4)))
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))))
	v689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681+v685<<(uint(int32(6))%32))), 0, 2))))
	v690 = v689
	goto L172
L171:
	;
	v690 = v670
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v690
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v693 + int32(1)
	goto L1
}
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v182 int32
	_ = v182
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v311 int32
	_ = v311
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v573
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12 + int32(2)
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v17 != 0 {
		v573 = v17
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	goto L6
L5:
	;
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v28-v29 < int32(2) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 84, 4)))
	v566 = v29 + v565
	if base.Ui32(v28) < base.Ui32(v566) {
		goto L142
	} else {
		goto L143
	}
L8:
	;
	if base.Ui32(v29) < base.Ui32(v28) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v42 = v34 + v35*int32(2560) + v39*int32(10)
	v44 = v42 + int32(2)
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))))
	if v45 == int32(65535) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v48
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v44
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	if v56 == v48 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v573 = v56
	goto L1
L12:
	;
	goto L7
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v62
	v547 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v547
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 8, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 4)))
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 1))))
	v557 = v551 + v553*v62<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v557 + int32(2)
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 2))))
	if v561 == v547 {
		goto L6
	} else {
		goto L141
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29 + v349
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	if base.Ui32(v354) < base.Ui32(v352) {
		goto L94
	} else {
		goto L95
	}
L15:
	;
	v223 = int32(0)
	if base.Ui32(v28) <= base.Ui32(v29) {
		goto L61
	} else {
		goto L62
	}
L16:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v62 < int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v94 = int32(0)
	if base.Ui32(v28) <= base.Ui32(v29) {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	if v69 == int32(0) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v62)), 0, 1))))
	if v74&int32(129) == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v80 = F_my_uca_context_weight_find(m, l0, l1, v62, int32(6))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v80 == int32(0) {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v80 + int32(26)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 2))))
	if v89 == int32(0) {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v573 = v89
	goto L1
L26:
	;
	if int32(0) < v217 {
		v349 = v217
		goto L14
	} else {
		goto L59
	}
L27:
	;
	v217 = int32(-101)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v102 = v100 & int32(255)
	if int32(0) <= v100 {
		v202 = v102
		v204 = int32(1)
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v217 = v209
	goto L26
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v202
	v209 = v204
	goto L30
L32:
	;
	if base.Ui32(v100) < base.Ui32(int32(-62)) {
		v209 = v94
		goto L30
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32(v100) <= base.Ui32(int32(-33)) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(2)) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v100) <= base.Ui32(int32(-17)) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v217 = int32(-102)
	goto L26
L38:
	;
	goto L39
L39:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v118 = (v114 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v118) {
		v209 = v94
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v202 = v102<<(uint(int32(6))%32)&int32(1984) | v118
	v204 = int32(2)
	goto L31
L41:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(3)) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v100) {
		v209 = v94
		goto L30
	} else {
		goto L50
	}
L44:
	;
	v217 = int32(-103)
	goto L26
L45:
	;
	goto L46
L46:
	;
	v133 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v133 {
		v209 = v94
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2, 1))))
	if int32(-65) < v136 {
		v209 = v94
		goto L30
	} else {
		goto L48
	}
L48:
	;
	if base.B2i32(v100 == int32(-32))&base.B2i32(base.Ui32(v133) < base.Ui32(int32(-96))) != 0 {
		v209 = v94
		goto L30
	} else {
		goto L49
	}
L49:
	;
	v144 = int32(63)
	v202 = v136&v144 | (v102<<(uint(int32(12))%32)&int32(61440) | v133&v144<<(uint(int32(6))%32))
	v204 = int32(3)
	goto L31
L50:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(4)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v217 = int32(-104)
	goto L26
L52:
	;
	goto L53
L53:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v163 {
		v209 = v94
		goto L30
	} else {
		goto L54
	}
L54:
	;
	v166 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2, 1))))
	if int32(-65) < v166 {
		v209 = v94
		goto L30
	} else {
		goto L55
	}
L55:
	;
	v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 3, 1))))
	if int32(-65) < v169 {
		v209 = v94
		goto L30
	} else {
		goto L56
	}
L56:
	;
	if base.B2i32(v100 == int32(-16))&base.B2i32(base.Ui32(v163) < base.Ui32(int32(-112))) != 0 {
		v209 = v94
		goto L30
	} else {
		goto L57
	}
L57:
	;
	if base.B2i32(v100 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v163)) != 0 {
		v209 = v94
		goto L30
	} else {
		goto L58
	}
L58:
	;
	v182 = int32(63)
	v202 = v169&v182 | (v102<<(uint(int32(18))%32)&int32(1835008) | v163&v182<<(uint(int32(12))%32) | v166&v182<<(uint(int32(6))%32))
	v204 = int32(4)
	goto L31
L59:
	;
	v573 = int32(-1)
	goto L1
L60:
	;
	if v346 <= int32(0) {
		goto L12
	} else {
		goto L93
	}
L61:
	;
	v346 = int32(-101)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v231 = v229 & int32(255)
	if int32(0) <= v229 {
		v331 = v231
		v333 = int32(1)
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v346 = v338
	goto L60
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v331
	v338 = v333
	goto L64
L66:
	;
	if base.Ui32(v229) < base.Ui32(int32(-62)) {
		v338 = v223
		goto L64
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v229) <= base.Ui32(int32(-33)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(2)) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v229) <= base.Ui32(int32(-17)) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v346 = int32(-102)
	goto L60
L72:
	;
	goto L73
L73:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v247 = (v243 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v247) {
		v338 = v223
		goto L64
	} else {
		goto L74
	}
L74:
	;
	v331 = v231<<(uint(int32(6))%32)&int32(1984) | v247
	v333 = int32(2)
	goto L65
L75:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(3)) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v229) {
		v338 = v223
		goto L64
	} else {
		goto L84
	}
L78:
	;
	v346 = int32(-103)
	goto L60
L79:
	;
	goto L80
L80:
	;
	v262 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v262 {
		v338 = v223
		goto L64
	} else {
		goto L81
	}
L81:
	;
	v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2, 1))))
	if int32(-65) < v265 {
		v338 = v223
		goto L64
	} else {
		goto L82
	}
L82:
	;
	if base.B2i32(v229 == int32(-32))&base.B2i32(base.Ui32(v262) < base.Ui32(int32(-96))) != 0 {
		v338 = v223
		goto L64
	} else {
		goto L83
	}
L83:
	;
	v273 = int32(63)
	v331 = v265&v273 | (v231<<(uint(int32(12))%32)&int32(61440) | v262&v273<<(uint(int32(6))%32))
	v333 = int32(3)
	goto L65
L84:
	;
	if base.Ui32(v28) < base.Ui32(v29+int32(4)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v346 = int32(-104)
	goto L60
L86:
	;
	goto L87
L87:
	;
	v292 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	if int32(-65) < v292 {
		v338 = v223
		goto L64
	} else {
		goto L88
	}
L88:
	;
	v295 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2, 1))))
	if int32(-65) < v295 {
		v338 = v223
		goto L64
	} else {
		goto L89
	}
L89:
	;
	v298 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 3, 1))))
	if int32(-65) < v298 {
		v338 = v223
		goto L64
	} else {
		goto L90
	}
L90:
	;
	if base.B2i32(v229 == int32(-16))&base.B2i32(base.Ui32(v292) < base.Ui32(int32(-112))) != 0 {
		v338 = v223
		goto L64
	} else {
		goto L91
	}
L91:
	;
	if base.B2i32(v229 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v292)) != 0 {
		v338 = v223
		goto L64
	} else {
		goto L92
	}
L92:
	;
	v311 = int32(63)
	v331 = v298&v311 | (v231<<(uint(int32(18))%32)&int32(1835008) | v292&v311<<(uint(int32(12))%32) | v295&v311<<(uint(int32(6))%32))
	v333 = int32(4)
	goto L65
L93:
	;
	v349 = v346
	goto L14
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v573 = int32(65533)
	goto L1
L95:
	;
	goto L96
L96:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4)))
	if v359 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v384 = v352 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v384
	v387 = int32(base.Ui32(v352) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v387
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 8, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v387<<(uint(int32(2))%32))), 0, 4)))
	if v394 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 20, 4)))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v352&int32(4095))), 0, 1))))
	if v366&int32(129) == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v372 = F_my_uca_context_weight_find(m, l0, l1, v352, int32(6))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L22
	} else {
		goto L100
	}
L100:
	;
	if v372 == int32(0) {
		goto L97
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v372 + int32(26)
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 24, 2))))
	if v379 == int32(0) {
		goto L6
	} else {
		goto L102
	}
L102:
	;
	v573 = v379
	goto L1
L103:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 24, 4)))
	switch v399 {
	case 0:
		goto L112
	case 1:
		goto L111
	case 2:
		goto L110
	default:
		goto L109
	}
L104:
	;
	goto L105
L105:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+v387)), 0, 1))))
	v538 = v394 + v384*v534<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v538 + int32(2)
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 2))))
	if v542 == int32(0) {
		goto L6
	} else {
		goto L140
	}
L106:
	;
	v573 = v531
	goto L1
L107:
	;
	v519 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v519)
	v522 = v517 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v522)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v531 = v518 & int32(65535)
	goto L106
L108:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) | int32(64320)
	goto L107
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v531 = int32(0)
	goto L106
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v531 = int32(2)
	goto L106
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v531 = int32(32)
	goto L106
L112:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v404 = v400 + v401<<(uint(int32(8))%32)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+int32(56))), 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v413) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v501 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421<<(uint(int32(1))%32))), 13652008, 2))))
	v517 = v501
	v518 = int32(64321)
	goto L107
L114:
	;
	if base.Ui32(v404-int32(19968)) < base.Ui32(int32(20992)) {
		goto L108
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	if base.Ui32(v404-int32(19968)) < base.Ui32(int32(20902)) {
		goto L134
	} else {
		goto L135
	}
L117:
	;
	v421 = v404 - int32(64014)
	if base.B2i32(base.Ui32(v421) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v421)%32))&int32(1)) != 0 {
		goto L113
	} else {
		goto L118
	}
L118:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v404, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if base.B2i32(v404&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v404-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L120:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + int32(64384)
	goto L107
L121:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v404-int32(183970)) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v404-int32(191457)) {
		goto L120
	} else {
		goto L123
	}
L123:
	;
	if base.Ui32(v404-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L119
	} else {
		goto L124
	}
L124:
	;
	goto L120
L125:
	;
	v517 = v404 + int32(4096)
	v518 = int32(64256)
	goto L107
L126:
	;
	goto L127
L127:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v404-int32(111360)) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v517 = v404 + int32(20112)
	v518 = int32(64257)
	goto L107
L129:
	;
	goto L130
L130:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v404-int32(101632)) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v517 = v404 + int32(29952)
	v518 = int32(64258)
	goto L107
L132:
	;
	goto L133
L133:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + int32(64448)
	goto L107
L134:
	;
	v492 = int32(64320)
	goto L136
L135:
	;
	v492 = int32(64448)
	goto L136
L136:
	;
	if base.Ui32(v404-int32(13312)) < base.Ui32(int32(6582)) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v497 = int32(64384)
	goto L139
L138:
	;
	v497 = v492
	goto L139
L139:
	;
	v517 = v404
	v518 = int32(base.Ui32(v404)>>(uint(int32(15))%32)) + v497
	goto L107
L140:
	;
	v573 = v542
	goto L1
L141:
	;
	v573 = v561
	goto L1
L142:
	;
	v568 = v28
	goto L144
L143:
	;
	v568 = v566
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v568
	v573 = int32(65535)
	goto L1
}
func F_my_uca_strnncollsp_multilevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v171 int32
	_ = v171
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v171
L2:
	;
	v15 = v9
	v16 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v171 = int32(0)
	goto L1
L5:
	;
	if v15&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v21 = v20 + v16
	v23 = m.G0
	v25 = v23 + int32(-64)
	m.G0 = v25
	v27 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = l3 + l4
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	v42 = F_my_uca_level_booster_simple_prefix_cmp(m, v23+int32(-24), v23+int32(-48), v41)
	mBase = m.M
	if v42 != 0 {
		v143 = v42
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v154 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	if v154 != 0 {
		v15 = v154
		v16 = v16 + int32(40)
		goto L5
	} else {
		goto L41
	}
L10:
	;
	if v143 != 0 {
		v171 = v143
		goto L1
	} else {
		goto L40
	}
L11:
	;
	m.G0 = v25 - int32(-64)
	goto L10
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	if base.Ui32(v44) <= base.Ui32(v43) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
	if base.Ui32(v48) <= base.Ui32(v47) {
		v143 = int32(0)
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = l0
	goto L17
L16:
	;
	goto L15
L17:
	;
	v63 = v23 + int32(-56)
	v64 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v23+int32(-24), v63)
	mBase = m.M
	v69 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v23+int32(-48), v63)
	mBase = m.M
	if v64 <= int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v64 <= int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L18
L20:
	;
	if v64 == v69 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if int32(0) <= v64 {
		goto L31
	} else {
		goto L32
	}
L23:
	;
	if int32(0) <= v69 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v84<<(uint(int32(6))%32))), 0, 2))))
	v91 = v64
	goto L25
L25:
	;
	if v91 != v88 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v143 = v98
	goto L11
L27:
	;
	v143 = v91 - v88
	goto L11
L28:
	;
	goto L29
L29:
	;
	v98 = int32(0)
	v103 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v23+int32(-24), v23+int32(-56))
	mBase = m.M
	if v98 < v103 {
		v91 = v103
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v143 = v64 - v69
	goto L11
L32:
	;
	if v69 <= int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v117<<(uint(int32(6))%32))), 0, 2))))
	v126 = v69
	goto L34
L34:
	;
	if v121 != v126 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v143 = v131
	goto L11
L36:
	;
	v143 = v121 - v126
	goto L11
L37:
	;
	goto L38
L38:
	;
	v131 = int32(0)
	v136 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v23+int32(-48), v23+int32(-56))
	mBase = m.M
	if v131 < v136 {
		v126 = v136
		goto L34
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	goto L9
L41:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l4 + l5
	v28 = l6
	v32 = l6
	goto L2
L1:
	;
	m.G0 = v12 + int32(80)
	return v83
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	F_my_uca_scanner_next_pad_trim_utf8mb4(m, v12+int32(12), v12+int32(56), v12+int32(24), v28, l7, v12+int32(20))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v83 = int32(0)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_utf8mb4(m, v12+int32(12), v12+int32(32), v12+int32(24), v32, l7, v12+int32(20))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v62 = v50 - v61
	if v62 != 0 {
		v83 = v62
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v63 == int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L3
L9:
	;
	if l7&int32(1) == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v28 = v28 - v49
	v32 = v32 - v79
	goto L2
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v70&int32(131072) == int32(0) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v83 = int32(-1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v83 = int32(1)
	goto L1
}
func F_my_uca_strnncollsp_nchars_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = F_my_uca_strnncollsp_nchars_onelevel_utf8mb3(m, l0, v8, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_uca_strnncollsp_nopad_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v177 int32
	_ = v177
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v13 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	v24 = v8 + int32(-24)
	v26 = v8 + int32(-48)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v40 = v38 - v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v43 = v41 - v42
	if base.Ui32(v40) < base.Ui32(v43) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v232
L2:
	;
	if v195 != 0 {
		v232 = v195
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v195 = v177
	goto L2
L4:
	;
	v45 = v40
	goto L6
L5:
	;
	v45 = v43
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v45) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v49 = v27 + int32(655360)
	v53 = v42
	v55 = v45
	goto L10
L8:
	;
	v124 = v42
	v126 = v45
	goto L9
L9:
	;
	if v126 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v69 = int32(2)
	v71 = v49 + v64<<(uint(int32(10))%32) + v68<<(uint(v69)%32)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v74 = v72 << (uint(int32(16)) % 32)
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v69)), 0, 2))))
	v78 = v74 | v77
	if v78 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v124 = v115
	v126 = v118
	goto L9
L12:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))))
	v86 = int32(2)
	v88 = v49 + v81<<(uint(int32(10))%32) + v85<<(uint(v86)%32)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	v91 = v89 << (uint(int32(16)) % 32)
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v86)), 0, 2))))
	v95 = v91 | v94
	if v95 != v78 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v95 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v110 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v63 + v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v115 = v113 + v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v115
	v118 = v55 - v110
	if base.Ui32(int32(1)) < base.Ui32(v118) {
		v53 = v115
		v55 = v118
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v100 = int32(0)
	if base.B2i32(v74 == v91)&base.B2i32(base.B2i32(v77 == v100) != base.B2i32(v94 == v100)) != 0 {
		v177 = v6
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v78) < base.Ui32(v95) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v109 = int32(-1)
	goto L20
L19:
	;
	v109 = int32(1)
	goto L20
L20:
	;
	v195 = v109
	goto L2
L21:
	;
	goto L11
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v136-v137 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v141-v124 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v146 = v27 + int32(917504)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v147<<(uint(int32(1))%32))), 0, 2))))
	if v151 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v154<<(uint(int32(1))%32))), 0, 2))))
	if v158 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v137 + v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v164 + v161
	v177 = v151 - v158
	goto L3
L27:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v197) <= base.Ui32(v196) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		v232 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v217 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v232 = v217 - v225
	goto L1
L34:
	;
	goto L33
L35:
	;
	return int32(0)
L36:
	;
	v225 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v217 <= int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	if v217 == v225 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
}
func F_my_uca_strnncollsp_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = F_my_uca_strnncollsp_onelevel_utf16(m, l0, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_uca_strnxfrm_multilevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v9 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v26 = l2 + l3
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	if v27 == v9 {
		v105 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7&int32(128) == int32(0) {
		v123 = v105
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v35 = v27
	v40 = l2
	v42 = v26
	v45 = v9
	v46 = v9
	goto L3
L3:
	;
	if v35&int32(1) == int32(0) {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v105 = v87
	goto L1
L5:
	;
	v93 = int32(1)
	v96 = int32(base.Ui32(v35) >> (uint(v93) % 32))
	if v96 != 0 {
		v35 = v96
		v40 = v87
		v42 = v88
		v45 = v45 + int32(40)
		v46 = v46 + v93
		goto L3
	} else {
		goto L25
	}
L6:
	;
	if int32(base.Ui32(l7)>>(uint(v46)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v57 = int32(0)
	goto L9
L8:
	;
	v57 = l7 & int32(63)
	goto L9
L9:
	;
	if v57 != 0 {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v59 = v58 + v45
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	if v60&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 + v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v75 | v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v80 = v40 + v79
	v84 = int32(base.Ui32(v75&int32(2)) >> (uint(int32(1)) % 32))
	if v84 != 0 {
		v105 = v80
		goto L1
	} else {
		goto L18
	}
L12:
	;
	F_my_uca_strnxfrm_nopad_onelevel_utf32(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_my_uca_strnxfrm_onelevel_utf32(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L17
	}
L15:
	;
	return
L16:
	;
	goto L11
L17:
	;
	goto L11
L18:
	;
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = v42
	goto L21
L20:
	;
	v85 = v80
	goto L21
L21:
	;
	if v75 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = v85
	goto L24
L23:
	;
	v86 = v42
	goto L24
L24:
	;
	v87 = v80
	v88 = v86
	goto L5
L25:
	;
	goto L4
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v123 - l2
	m.G0 = v20 + int32(16)
	return
L27:
	;
	if base.Ui32(v26) <= base.Ui32(v105) {
		v123 = v105
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v119 = v26 - v105
	if v119 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryFill(m, v105, int32(0), v119)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v123 = v26
	goto L26
}
func F_my_uca_strnxfrm_nopad_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = l2 + l3
	F_my_uca_strnxfrm_nopad_onelevel_utf8mb3(m, l0, l1, v10, l2, v11, l4, l5, l6, l7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = l2 + v14
		if l7&int32(128) == int32(0) {
			v27 = v15
		} else {
			if base.Ui32(l3) <= base.Ui32(v14) {
				v27 = v15
			} else {
				v21 = l3 - v14
				if v21 == int32(0) {
					v27 = v11
				} else {
					base.MemoryFill(m, v15, int32(0), v21)
					v27 = v11
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27 - l2
		return
	}
}
