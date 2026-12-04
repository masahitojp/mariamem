package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467588, 0, 4)))
	if l0 != 0 {
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v8)
	} else {
	}
	v12 = F_my_b_flush_io_cache(m, int32(27467464), int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v46 = int32(1)
			return v46
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469524, 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			if v19 == int32(0) {
				v39 = v2
				v46 = base.B2i32(v39 != int32(0))
				return v46
			} else {
				v22 = int32(27469528)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4)))
				v26 = v24 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4))) = v26
				if base.Ui32(v26) < base.Ui32(v19) {
					v39 = v2
					v46 = base.B2i32(v39 != int32(0))
					return v46
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4))) = int32(0)
					v33 = F_my_sync(m, v7, int32(16))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if l0 == int32(0) {
							v39 = v33
						} else {
							v37 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v37)
							v39 = v33
						}
						v46 = base.B2i32(v39 != int32(0))
						return v46
					}
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v411 int32
	_ = v411
	var v419 int32
	_ = v419
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v513 int32
	_ = v513
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	v19 = m.G0
	v21 = v19 - int32(1136)
	m.G0 = v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
	v27 = F_fn_format(m, l1, l3, v24, int32(8953159), int32(4))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v33 = F_strrchr(m, l3, int32(47))
	mBase = m.M
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v21 + int32(1136)
	return v559
L4:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v39 != 0 {
		v559 = int32(0)
		goto L3
	} else {
		goto L11
	}
L5:
	;
	v34 = v33
	goto L7
L6:
	;
	v34 = l3
	goto L7
L7:
	;
	v36 = F_strchr(m, v34, int32(46))
	mBase = m.M
	if v36 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v38 = v36
	goto L10
L9:
	;
	v37 = F_strend(m, v34)
	mBase = m.M
	v38 = v37
	goto L10
L10:
	;
	goto L4
L11:
	;
	v41 = v21 + int32(624)
	v52 = l1 - int32(1)
	v54 = l1
	goto L14
L12:
	;
	v82 = v61 + l1
	v83 = F_strlen(m, v82)
	mBase = m.M
	v84 = v83 + v82
	goto L30
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(108))), 0, 4))) = v79 - v41
	goto L12
L14:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v55 != int32(47) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if v69 == int32(47) {
		goto L27
	} else {
		goto L28
	}
L16:
	;
	goto L15
L17:
	;
	v52 = v70
	v54 = v54 + int32(1)
	goto L14
L18:
	;
	if v55 != 0 {
		v70 = v52
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v70 = v54
	goto L17
L21:
	;
	v58 = int32(510)
	v61 = v52 - l1 + int32(1)
	if v58 <= v61 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v64 = v58
	goto L24
L23:
	;
	v64 = v61
	goto L24
L24:
	;
	v65 = F_strmake(m, v41, l1, v64)
	mBase = m.M
	if v65 == v41 {
		v79 = v41
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(1))), 0, 1))))
	if v69 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v79 = v65
	goto L13
L27:
	;
	v79 = v65
	goto L13
L28:
	;
	goto L29
L29:
	;
	v75 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v75)
	v79 = v65 + int32(1)
	goto L13
L30:
	;
	v85 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v85)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2716, 4)))
	if v87 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v533 = m.G1
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+int32(372))), 0, 4)))
	goto L120
L32:
	;
	v93 = F_my_dir(m, v21+int32(624), int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	v439 = v87
	goto L34
L34:
	;
	if base.Ui32(int32(2147483647)) <= base.Ui32(v439) {
		goto L104
	} else {
		goto L105
	}
L35:
	;
	if v93 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8820058, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))) = uint8(v98)
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8820056, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))) = uint16(v101)
	goto L31
L37:
	;
	goto L38
L38:
	;
	v105 = l4 - base.B2i32(l4 != int32(0))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v106 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v109 = v84 - v82 + int32(1)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v120 = v105
	v124 = v112
	v127 = v106
	goto L42
L40:
	;
	v419 = v105
	goto L41
L41:
	;
	F_my_dirend(m, v93)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L1
	} else {
		goto L103
	}
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v109 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v419 = v397
	goto L41
L44:
	;
	v411 = v127 - int32(1)
	if v411 != 0 {
		v120 = v397
		v124 = v124 + int32(8)
		v127 = v411
		goto L42
	} else {
		goto L102
	}
L45:
	;
	if v180 != 0 {
		v397 = v120
		goto L44
	} else {
		goto L60
	}
L46:
	;
	v180 = int32(0)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v137 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	v180 = v171 - v173
	goto L45
L50:
	;
	v169 = v82
	v171 = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v141 = int32(1)
	v145 = v131 + v141
	v146 = v82
	v147 = v109 - v141
	v148 = v137
	goto L54
L53:
	;
	v169 = v165
	v171 = v167
	goto L49
L54:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v148 != v150 {
		v165 = v146
		v167 = v148
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v165 = v159
	v167 = int32(0)
	goto L53
L56:
	;
	if v150 == int32(0) {
		v165 = v146
		v167 = v148
		goto L53
	} else {
		goto L57
	}
L57:
	;
	if v147 == int32(0) {
		v165 = v146
		v167 = v148
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v156 = int32(1)
	v159 = v146 + v156
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	if v160 != 0 {
		v145 = v145 + v156
		v146 = v159
		v147 = v147 - v156
		v148 = v160
		goto L54
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	v181 = v131 + v109
	v187 = v181
	goto L61
L61:
	;
	v201 = v187 + int32(1)
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v202 == int32(32) {
		v187 = v201
		goto L61
	} else {
		goto L63
	}
L62:
	;
	switch v202 - int32(43) {
	case 0, 2:
		goto L66
	default:
		goto L65
	}
L63:
	;
	goto L62
L64:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 40, 4)))
	v215 = v213 + int32(1)
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v210&int32(255))), 0, 1))))
	if v219&int32(4) != 0 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v210 = v202
	v211 = v201 - int32(1)
	goto L64
L66:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v210 = v207
	v211 = v201
	goto L64
L67:
	;
	v227 = v211
	goto L70
L68:
	;
	v252 = v210
	v253 = v211
	v257 = int32(0)
	goto L69
L69:
	;
	if v252&int32(255) != int32(46) {
		v309 = v252
		v314 = v257
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v240 = int32(1)
	v242 = v227 + v240
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v243)), 0, 1))))
	if v245&int32(4) != 0 {
		v227 = v242
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v252 = v243
	v253 = v242
	v257 = v240
	goto L69
L72:
	;
	goto L71
L73:
	;
	if v309&int32(255) != 0 {
		v397 = v120
		goto L44
	} else {
		goto L79
	}
L74:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 1, 1))))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v270)), 0, 1))))
	if v272&int32(4) == int32(0) {
		v309 = v270
		v314 = v257
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v284 = v253 + int32(2)
	goto L76
L76:
	;
	v297 = int32(1)
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v215)), 0, 1))))
	if v302&int32(4) != 0 {
		v284 = v284 + v297
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v309 = v298
	v314 = v297
	goto L73
L78:
	;
	goto L77
L79:
	;
	if v314 == int32(0) {
		v397 = v120
		goto L44
	} else {
		goto L80
	}
L80:
	;
	v331 = v181
	goto L82
L81:
	;
	if base.Ui32(v387) < base.Ui32(v120) {
		goto L99
	} else {
		goto L100
	}
L82:
	;
	v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	v340 = v331 + int32(1)
	v342 = v336 & int32(255)
	if v342 == int32(32) {
		v331 = v340
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v347 = int32(1)
	switch v342 - int32(43) {
	case 0:
		v353 = v347
		goto L87
	default:
		goto L89
	case 2:
		goto L88
	}
L84:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v336-int32(14)) {
		v331 = v340
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v358 = int32(0)
	v360 = v356 - int32(48)
	if base.Ui32(v360) <= base.Ui32(int32(9)) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	v354 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v355 = v340
	v356 = v354
	v357 = v353
	goto L86
L88:
	;
	v353 = int32(0)
	goto L87
L89:
	;
	v355 = v340 - int32(1)
	v356 = v336
	v357 = v347
	goto L86
L90:
	;
	v365 = v355 + int32(1)
	v366 = v360
	v367 = v358
	goto L93
L91:
	;
	v382 = v358
	goto L92
L92:
	;
	if v357 != 0 {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	v370 = int32(10)
	v372 = v367*v370 - v366
	v373 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	v377 = v373 - int32(48)
	if base.Ui32(v377) < base.Ui32(v370) {
		v365 = v365 + int32(1)
		v366 = v377
		v367 = v372
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v382 = v372
	goto L92
L95:
	;
	goto L94
L96:
	;
	v387 = int32(0) - v382
	goto L98
L97:
	;
	v387 = v382
	goto L98
L98:
	;
	goto L81
L99:
	;
	v389 = v120
	goto L101
L100:
	;
	v389 = v387
	goto L101
L101:
	;
	v397 = v389
	goto L44
L102:
	;
	goto L43
L103:
	;
	v439 = v419
	goto L34
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v439
	F__Z15sql_print_errorPKcz(m, int32(8835777), v21+int32(32))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v459 = v439 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v459
	v467 = F_snprintf(m, v21+int32(112), int32(512), int32(8427369), v21+int32(96))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L1
	} else {
		goto L108
	}
L107:
	;
	goto L31
L108:
	;
	if v467 < int32(0) {
		goto L31
	} else {
		goto L109
	}
L109:
	;
	v471 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v471)
	v475 = F_strlen(m, v21+int32(112))
	mBase = m.M
	v477 = v84 + int32(1)
	v479 = v475 + (v477 - l1)
	if base.Ui32(int32(512)) <= base.Ui32(v479) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = v21 + int32(112)
	F__Z15sql_print_errorPKcz(m, int32(8835893), v21+int32(48))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L1
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v459
	v498 = F_snprintf(m, v477, l1+l2-v477, int32(8427369), v21+int32(80))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L1
	} else {
		goto L114
	}
L113:
	;
	goto L31
L114:
	;
	if v498 < int32(0) {
		goto L31
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2716, 4))) = v459
	if base.Ui32(int32(2147482647)) <= base.Ui32(v439) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4))) = v459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4))) = int32(2147483646) - v439
	F__Z17sql_print_warningPKcz(m, int32(8835460), v21-int32(-64))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L1
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v559 = int32(0)
	goto L3
L119:
	;
	goto L118
L120:
	;
	if v536 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = l3
	F_my_error(m, int32(1098), int32(4096), v21+int32(16))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L1
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 60, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = l3
	F__Z15sql_print_errorPKcz(m, v549, v21)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L1
	} else {
		goto L125
	}
L124:
	;
	goto L123
L125:
	;
	v559 = int32(1)
	goto L3
}
func F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	switch v8 - int32(1024) {
	case 0:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = v23
		F_my_error(m, int32(1024), int32(64), v6+int32(32))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1214, 1))))
			if v40 != int32(1) {
				m.G0 = v6 + int32(48)
				return
			} else {
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1216, 8)))
				if v43 == int64(0) {
					m.G0 = v6 + int32(48)
					return
				} else {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1224, 1))))
					if v46 != int32(1) {
						m.G0 = v6 + int32(48)
						return
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1228, 4)))
						F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27466688), v50, int32(1))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							m.G0 = v6 + int32(48)
							return
						}
					}
				}
			}
		}
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v8
		F_my_printf_error(m, v8, int32(8697965), int32(64), v6)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1214, 1))))
			if v40 != int32(1) {
				m.G0 = v6 + int32(48)
				return
			} else {
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1216, 8)))
				if v43 == int64(0) {
					m.G0 = v6 + int32(48)
					return
				} else {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1224, 1))))
					if v46 != int32(1) {
						m.G0 = v6 + int32(48)
						return
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1228, 4)))
						F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27466688), v50, int32(1))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							m.G0 = v6 + int32(48)
							return
						}
					}
				}
			}
		}
	case 2:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466728, 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v12
		F_my_error(m, int32(1026), int32(64), v6+int32(16))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1214, 1))))
			if v40 != int32(1) {
				m.G0 = v6 + int32(48)
				return
			} else {
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1216, 8)))
				if v43 == int64(0) {
					m.G0 = v6 + int32(48)
					return
				} else {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1224, 1))))
					if v46 != int32(1) {
						m.G0 = v6 + int32(48)
						return
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1228, 4)))
						F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27466688), v50, int32(1))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							m.G0 = v6 + int32(48)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOG5unlogEP3THDmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	if l3 == int64(0) {
		return int32(0)
	} else {
		v10 = int32(1)
		v11 = int32(base.Ui32(l2) >> (uint(v10) % 32))
		switch v11 - v10 {
		case 0:
			return l2 & int32(1)
		case 1:
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v15<<(uint(int32(5))%32))), 7552, 4)))
			if v19 == int32(0) {
				return l2 & int32(1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 560, 8))) = l3
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 548, 8))) = int64(7235411361152596301)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 544, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 536, 8))) = int64(85899345921)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 556, 4))) = v30
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 224, 4)))
				m.T0[v38].(func(*base.Module, int32, int32))(m, v19+int32(536), v19+int32(448))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					return l2 & int32(1)
				}
			}
		default:
			F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, l0, v11-int32(3), int32(1))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				return l2 & int32(1)
			}
		}
	}
}
