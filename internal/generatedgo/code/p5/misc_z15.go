package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v141 int32
	_ = v141
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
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
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v219 int64
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v252 int64
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v288 int64
	_ = v288
	var v291 int64
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	var v334 int64
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v362 int32
	_ = v362
	var v365 int64
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 42, 1))))
	v13 = base.B2i32(int32(0) <= v11)
	if int32(0) <= v11 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(116)
	goto L3
L2:
	;
	v14 = int32(112)
	goto L3
L3:
	;
	v15 = v8 + v14
	if int32(0) <= v11 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = int32(101)
	goto L6
L5:
	;
	v18 = int32(99)
	goto L6
L6:
	;
	v19 = v8 + v18
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 2))))
	if v20 == int32(4608) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	if v57 == int32(0) {
		goto L7
	} else {
		goto L17
	}
L9:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	if v23 != int64(30809885241667177) {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(50))), 0, 2))))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l2, l0, v8+int32(24), int32(18))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v26 == int64(7887330604888388979) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L7
L14:
	;
	return
L15:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v45 = int32(8)
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l2, l0, v37+int32(50), (int32(base.Ui32(v40)>>(uint(int32(17))%32))&int32(8184)|(v31<<(uint(v45)%32)|int32(base.Ui32(v31)>>(uint(v45)%32))))&int32(65535))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	goto L8
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = int64(0)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v67) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v141&int32(1) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L19:
	;
	v70 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v70))
	goto L18
L20:
	;
	goto L21
L21:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v75 = v73 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v75)
	if v73&int32(3) == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	goto L18
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v81 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v89 = v86
	v90 = v81 << (uint(int32(3)) % 32)
	goto L25
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v93 != l0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L22
L27:
	;
	v125 = int32(8)
	v128 = v90 - v125
	if v128 != 0 {
		v89 = v89 + v125
		v90 = v128
		goto L25
	} else {
		goto L35
	}
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4)))
	if v97&int32(6) == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v97&int32(16) != 0 {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4))) = v97 | int32(16)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v109&int32(8) != 0 {
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v113 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v113) < base.Ui64(int64(2)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v121 = int32(8)
	goto L34
L33:
	;
	v121 = int32(0)
	goto L34
L34:
	;
	v122 = v114&int32(247) | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v122)
	goto L18
L35:
	;
	goto L26
L36:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v148 = v19 - v60
	v149 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v146, l0, int32(2), v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L14
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v165
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v173) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v151 = int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 2))) = uint16(v151)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 516, 4))) = v149 - v153 - int32(6)
	v159 = v148 + v151
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v159)
	goto L38
L40:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v247&int32(1) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L41:
	;
	v176 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v176))
	goto L40
L42:
	;
	goto L43
L43:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v181 = v179 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v181)
	if v179&int32(3) == int32(1) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	goto L40
L45:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v187 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v195 = v192
	v196 = v187 << (uint(int32(3)) % 32)
	goto L47
L47:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v199 != l0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L44
L49:
	;
	v231 = int32(8)
	v234 = v196 - v231
	if v234 != 0 {
		v195 = v195 + v231
		v196 = v234
		goto L47
	} else {
		goto L57
	}
L50:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(4))), 0, 4)))
	if v203&int32(6) == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	if v203&int32(16) != 0 {
		goto L44
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(4))), 0, 4))) = v203 | int32(16)
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v215&int32(8) != 0 {
		goto L44
	} else {
		goto L53
	}
L53:
	;
	v219 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v219) < base.Ui64(int64(2)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v227 = int32(8)
	goto L56
L55:
	;
	v227 = int32(0)
	goto L56
L56:
	;
	v228 = v220&int32(247) | v227
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v228)
	goto L40
L57:
	;
	goto L48
L58:
	;
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v254 = v15 - v164
	v255 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v252, l0, int32(2), v254)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L14
	} else {
		goto L61
	}
L59:
	;
	v269 = v247
	goto L60
L60:
	;
	v272 = v15 + int32(7)
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
	if v269&int32(1) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v257 = int32(7)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))) = uint16(v257)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 516, 4))) = v255 - v259 - int32(6)
	v265 = v254 + v257
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v265)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v269 = v267
	goto L60
L62:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	if v278 == v273&int32(255) {
		goto L7
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v273)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v288) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L64
L66:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v362&int32(1) != 0 {
		goto L7
	} else {
		goto L84
	}
L67:
	;
	v291 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v291))
	goto L66
L68:
	;
	goto L69
L69:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v296 = v294 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v296)
	if v294&int32(3) == int32(1) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	goto L66
L71:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v302 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v310 = v307
	v311 = v302 << (uint(int32(3)) % 32)
	goto L73
L73:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v314 != l0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L70
L75:
	;
	v346 = int32(8)
	v349 = v311 - v346
	if v349 != 0 {
		v310 = v310 + v346
		v311 = v349
		goto L73
	} else {
		goto L83
	}
L76:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(4))), 0, 4)))
	if v318&int32(6) == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	if v318&int32(16) != 0 {
		goto L70
	} else {
		goto L78
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(4))), 0, 4))) = v318 | int32(16)
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v330&int32(8) != 0 {
		goto L70
	} else {
		goto L79
	}
L79:
	;
	v334 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v334) < base.Ui64(int64(2)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v342 = int32(8)
	goto L82
L81:
	;
	v342 = int32(0)
	goto L82
L82:
	;
	v343 = v335&int32(247) | v342
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v343)
	goto L66
L83:
	;
	goto L74
L84:
	;
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v366 = int32(1)
	v368 = v272 - v283
	v371 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v365, l0, v366, v366, v368&int32(65535))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L14
	} else {
		goto L85
	}
L85:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v373)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 516, 4))) = v371 - v375 - int32(7)
	v381 = v368 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v381)
	goto L7
}
func F__Z15buf_flush_aheadyb(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v10 int64
	_ = v10
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v84 int32
	_ = v84
	v1 = l0
	goto L2
L1:
	;
	return
L2:
	;
	if l1 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L1
L5:
	;
	v84 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L3
L6:
	;
	v50 = int32(0)
	base.AtomicStore32_8(m, int32(18742592), v50, v50)
	v53 = int32(18742600)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
	if v55 == v50 {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	v10 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618928), int32(0), 8)))))
	if base.Ui64(v1) <= base.Ui64(v10) {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v30 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8)))))
	if base.Ui64(v1) <= base.Ui64(v30) {
		goto L1
	} else {
		goto L18
	}
L10:
	;
	v14 = v10
	goto L11
L11:
	;
	v18 = base.AtomicRmwCmpxchg64(m, int32(0), int32(27618928), v14, v1)
	if v14 != v18 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v23 = base.AtomicLoad32_8u(m, int32(18742592), int32(0))
	if v23 != int32(1) {
		goto L1
	} else {
		goto L17
	}
L13:
	;
	if base.Ui64(v18) < base.Ui64(v1) {
		v14 = v18
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	goto L1
L17:
	;
	v27 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	goto L6
L18:
	;
	v33 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v36 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8)))))
	if base.Ui64(v1) <= base.Ui64(v36) {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v39 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8))), uint64(v1))
	v42 = int32(1)
	base.AtomicStore32_8(m, int32(27746204), v39, v42)
	goto L6
L20:
	;
	goto L5
L21:
	;
	v59 = F___private_cond_signal(m, v53, int32(1))
	mBase = m.M
	goto L20
L22:
	;
	goto L23
L23:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
	if v60 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v62 = int32(18742608)
	goto L27
L25:
	;
	goto L26
L26:
	;
	goto L20
L27:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
	v69 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v65, v65+int32(1))
	if v65 != v69 {
		goto L27
	} else {
		goto L29
	}
L28:
	;
	F___wasilibc_futex_wake_wasix(m, v62, int32(1))
	mBase = m.M
	goto L26
L29:
	;
	goto L28
}
func F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	F__ZN11fil_space_t9free_pageILb0EEEvj(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
		v15 = F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t(m, base.I64_extend_i32_u(l1)|v11<<(uint(int64(32))%64), l2, l3, l4)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__Z15comp_eq_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18547136)
	} else {
		v4 = int32(18547132)
	}
	return v4
}
func F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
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
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 288, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 284, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 284, 4)))
					v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							v158 = v7
							m.G0 = v11 + int32(32)
							return v158
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
							v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l1, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v43 != 0 {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
									if l3 != 0 {
										v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1882, 1))))
										if v46&int32(16) != 0 {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
											v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v49, v45, v45+v50)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												if v54 != int32(1) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
													F_my_error(m, int32(1210), int32(0), v11)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
														return int32(0)
													} else {
														v158 = int32(1)
														m.G0 = v11 + int32(32)
														return v158
													}
												} else {
													v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
													v60 = v58
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
													v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4)))
													v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
													v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v61, v60, v60+v62)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														return int32(0)
													} else {
														if base.Ui32(int32(1)) < base.Ui32(v66) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
															F_my_error(m, int32(1210), int32(0), v11)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
																return int32(0)
															} else {
																v158 = int32(1)
																m.G0 = v11 + int32(32)
																return v158
															}
														} else {
															v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
															if base.Ui32(int32(2)) <= base.Ui32(v72) {
																v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
																v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
																mBase = m.M
																v83 = m.ExcPending
																if v83 != 0 {
																	return int32(0)
																} else {
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																	if v82 <= int32(0) {
																		v88 = int32(92)
																	} else {
																		v88 = v85
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
																	v158 = v7
																	m.G0 = v11 + int32(32)
																	return v158
																}
															} else {
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																v93 = v11 + int32(28)
																v94 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
																if v91 == l4 {
																	v119 = v94
																} else {
																	if l4 == int32(0) {
																		v119 = v94
																	} else {
																		if l4 == int32(18521900) {
																			v119 = v94
																		} else {
																			v102 = int32(16)
																			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
																			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
																			if v104 == v107 {
																				v119 = v94
																			} else {
																				if v91 == int32(18521900) {
																					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																					v112 = base.I32_rem_u_s(v90, v111)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																					if v112 == int32(0) {
																						v119 = v94
																					} else {
																						v119 = int32(1)
																					}
																				} else {
																					v119 = int32(1)
																				}
																			}
																		}
																	}
																}
																if v119 != 0 {
																	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																	v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
																		if v127 != 0 {
																			v131 = v129
																		} else {
																			v131 = int32(92)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
																		v158 = v7
																		m.G0 = v11 + int32(32)
																		return v158
																	}
																} else {
																	if v45 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
																		v158 = v7
																	} else {
																		v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
																		v158 = v7
																	}
																	m.G0 = v11 + int32(32)
																	return v158
																}
															}
														}
													}
												}
											}
										} else {
											v60 = v45
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
											v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v61, v60, v60+v62)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												if base.Ui32(int32(1)) < base.Ui32(v66) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
													F_my_error(m, int32(1210), int32(0), v11)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
														return int32(0)
													} else {
														v158 = int32(1)
														m.G0 = v11 + int32(32)
														return v158
													}
												} else {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
													if base.Ui32(int32(2)) <= base.Ui32(v72) {
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
														v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
														mBase = m.M
														v83 = m.ExcPending
														if v83 != 0 {
															return int32(0)
														} else {
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															if v82 <= int32(0) {
																v88 = int32(92)
															} else {
																v88 = v85
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
															v158 = v7
															m.G0 = v11 + int32(32)
															return v158
														}
													} else {
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
														v93 = v11 + int32(28)
														v94 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
														if v91 == l4 {
															v119 = v94
														} else {
															if l4 == int32(0) {
																v119 = v94
															} else {
																if l4 == int32(18521900) {
																	v119 = v94
																} else {
																	v102 = int32(16)
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
																	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
																	if v104 == v107 {
																		v119 = v94
																	} else {
																		if v91 == int32(18521900) {
																			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																			v112 = base.I32_rem_u_s(v90, v111)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																			if v112 == int32(0) {
																				v119 = v94
																			} else {
																				v119 = int32(1)
																			}
																		} else {
																			v119 = int32(1)
																		}
																	}
																}
															}
														}
														if v119 != 0 {
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
															v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
															v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
															mBase = m.M
															v128 = m.ExcPending
															if v128 != 0 {
																return int32(0)
															} else {
																v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
																if v127 != 0 {
																	v131 = v129
																} else {
																	v131 = int32(92)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
																v158 = v7
																m.G0 = v11 + int32(32)
																return v158
															}
														} else {
															if v45 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
																v158 = v7
															} else {
																v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
																v158 = v7
															}
															m.G0 = v11 + int32(32)
															return v158
														}
													}
												}
											}
										}
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
										if base.Ui32(int32(2)) <= base.Ui32(v72) {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
											v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
												if v82 <= int32(0) {
													v88 = int32(92)
												} else {
													v88 = v85
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
												v158 = v7
												m.G0 = v11 + int32(32)
												return v158
											}
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
											v93 = v11 + int32(28)
											v94 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
											if v91 == l4 {
												v119 = v94
											} else {
												if l4 == int32(0) {
													v119 = v94
												} else {
													if l4 == int32(18521900) {
														v119 = v94
													} else {
														v102 = int32(16)
														v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
														v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
														if v104 == v107 {
															v119 = v94
														} else {
															if v91 == int32(18521900) {
																v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																v112 = base.I32_rem_u_s(v90, v111)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																if v112 == int32(0) {
																	v119 = v94
																} else {
																	v119 = int32(1)
																}
															} else {
																v119 = int32(1)
															}
														}
													}
												}
											}
											if v119 != 0 {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
												v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
													if v127 != 0 {
														v131 = v129
													} else {
														v131 = int32(92)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
													v158 = v7
													m.G0 = v11 + int32(32)
													return v158
												}
											} else {
												if v45 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
													v158 = v7
												} else {
													v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
													v158 = v7
												}
												m.G0 = v11 + int32(32)
												return v158
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
									v158 = v7
									m.G0 = v11 + int32(32)
									return v158
								}
							}
						}
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4162, 1))))
					if v24&int32(251) != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 284, 4)))
						v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 == int32(0) {
								v158 = v7
								m.G0 = v11 + int32(32)
								return v158
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
								v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l1, l2)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									if v43 != 0 {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
										if l3 != 0 {
											v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1882, 1))))
											if v46&int32(16) != 0 {
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
												v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
												v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v49, v45, v45+v50)
												mBase = m.M
												v55 = m.ExcPending
												if v55 != 0 {
													return int32(0)
												} else {
													if v54 != int32(1) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
														F_my_error(m, int32(1210), int32(0), v11)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return int32(0)
														} else {
															v158 = int32(1)
															m.G0 = v11 + int32(32)
															return v158
														}
													} else {
														v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
														v60 = v58
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
														v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4)))
														v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
														v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v61, v60, v60+v62)
														mBase = m.M
														v67 = m.ExcPending
														if v67 != 0 {
															return int32(0)
														} else {
															if base.Ui32(int32(1)) < base.Ui32(v66) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
																F_my_error(m, int32(1210), int32(0), v11)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																	return int32(0)
																} else {
																	v158 = int32(1)
																	m.G0 = v11 + int32(32)
																	return v158
																}
															} else {
																v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
																if base.Ui32(int32(2)) <= base.Ui32(v72) {
																	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
																	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
																	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
																	mBase = m.M
																	v83 = m.ExcPending
																	if v83 != 0 {
																		return int32(0)
																	} else {
																		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																		if v82 <= int32(0) {
																			v88 = int32(92)
																		} else {
																			v88 = v85
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
																		v158 = v7
																		m.G0 = v11 + int32(32)
																		return v158
																	}
																} else {
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																	v93 = v11 + int32(28)
																	v94 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
																	if v91 == l4 {
																		v119 = v94
																	} else {
																		if l4 == int32(0) {
																			v119 = v94
																		} else {
																			if l4 == int32(18521900) {
																				v119 = v94
																			} else {
																				v102 = int32(16)
																				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
																				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
																				if v104 == v107 {
																					v119 = v94
																				} else {
																					if v91 == int32(18521900) {
																						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																						v112 = base.I32_rem_u_s(v90, v111)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																						if v112 == int32(0) {
																							v119 = v94
																						} else {
																							v119 = int32(1)
																						}
																					} else {
																						v119 = int32(1)
																					}
																				}
																			}
																		}
																	}
																	if v119 != 0 {
																		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																		v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
																			if v127 != 0 {
																				v131 = v129
																			} else {
																				v131 = int32(92)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
																			v158 = v7
																			m.G0 = v11 + int32(32)
																			return v158
																		}
																	} else {
																		if v45 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
																			v158 = v7
																		} else {
																			v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
																			v158 = v7
																		}
																		m.G0 = v11 + int32(32)
																		return v158
																	}
																}
															}
														}
													}
												}
											} else {
												v60 = v45
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
												v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v61, v60, v60+v62)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return int32(0)
												} else {
													if base.Ui32(int32(1)) < base.Ui32(v66) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8776655)
														F_my_error(m, int32(1210), int32(0), v11)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return int32(0)
														} else {
															v158 = int32(1)
															m.G0 = v11 + int32(32)
															return v158
														}
													} else {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
														if base.Ui32(int32(2)) <= base.Ui32(v72) {
															v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
															v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
															mBase = m.M
															v83 = m.ExcPending
															if v83 != 0 {
																return int32(0)
															} else {
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																if v82 <= int32(0) {
																	v88 = int32(92)
																} else {
																	v88 = v85
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
																v158 = v7
																m.G0 = v11 + int32(32)
																return v158
															}
														} else {
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
															v93 = v11 + int32(28)
															v94 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
															if v91 == l4 {
																v119 = v94
															} else {
																if l4 == int32(0) {
																	v119 = v94
																} else {
																	if l4 == int32(18521900) {
																		v119 = v94
																	} else {
																		v102 = int32(16)
																		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
																		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
																		if v104 == v107 {
																			v119 = v94
																		} else {
																			if v91 == int32(18521900) {
																				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																				v112 = base.I32_rem_u_s(v90, v111)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																				if v112 == int32(0) {
																					v119 = v94
																				} else {
																					v119 = int32(1)
																				}
																			} else {
																				v119 = int32(1)
																			}
																		}
																	}
																}
															}
															if v119 != 0 {
																v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
																v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
																v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
																mBase = m.M
																v128 = m.ExcPending
																if v128 != 0 {
																	return int32(0)
																} else {
																	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
																	if v127 != 0 {
																		v131 = v129
																	} else {
																		v131 = int32(92)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
																	v158 = v7
																	m.G0 = v11 + int32(32)
																	return v158
																}
															} else {
																if v45 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
																	v158 = v7
																} else {
																	v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
																	v158 = v7
																}
																m.G0 = v11 + int32(32)
																return v158
															}
														}
													}
												}
											}
										} else {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
											if base.Ui32(int32(2)) <= base.Ui32(v72) {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
												v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v11+int32(28), v45, v45+v78)
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int32(0)
												} else {
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													if v82 <= int32(0) {
														v88 = int32(92)
													} else {
														v88 = v85
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v88
													v158 = v7
													m.G0 = v11 + int32(32)
													return v158
												}
											} else {
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
												v93 = v11 + int32(28)
												v94 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94
												if v91 == l4 {
													v119 = v94
												} else {
													if l4 == int32(0) {
														v119 = v94
													} else {
														if l4 == int32(18521900) {
															v119 = v94
														} else {
															v102 = int32(16)
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v102)), 0, 4)))
															v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v102)), 0, 4)))
															if v104 == v107 {
																v119 = v94
															} else {
																if v91 == int32(18521900) {
																	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
																	v112 = base.I32_rem_u_s(v90, v111)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v112
																	if v112 == int32(0) {
																		v119 = v94
																	} else {
																		v119 = int32(1)
																	}
																} else {
																	v119 = int32(1)
																}
															}
														}
													}
												}
												if v119 != 0 {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
													v127 = F_my_convert(m, v11+int32(27), int32(1), l4, v45, v123, v124, v11+int32(20))
													mBase = m.M
													v128 = m.ExcPending
													if v128 != 0 {
														return int32(0)
													} else {
														v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
														if v127 != 0 {
															v131 = v129
														} else {
															v131 = int32(92)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v131
														v158 = v7
														m.G0 = v11 + int32(32)
														return v158
													}
												} else {
													if v45 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
														v158 = v7
													} else {
														v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
														v158 = v7
													}
													m.G0 = v11 + int32(32)
													return v158
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(92)
										v158 = v7
										m.G0 = v11 + int32(32)
										return v158
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8776655)
						F_my_error(m, int32(1210), int32(0), v11+int32(16))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v158 = int32(1)
							m.G0 = v11 + int32(32)
							return v158
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8776655)
			F_my_error(m, int32(1210), int32(0), v11+int32(16))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v158 = int32(1)
				m.G0 = v11 + int32(32)
				return v158
			}
		}
	}
}
func F__Z15innodb_shutdownv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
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
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int64
	_ = v255
	var v259 int64
	_ = v259
	var v263 int64
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v325 int32
	_ = v325
	var v346 int32
	_ = v346
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v426 int64
	_ = v426
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int64
	_ = v456
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int64
	_ = v469
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int64
	_ = v724
	var v728 int32
	_ = v728
	var v730 int64
	_ = v730
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int64
	_ = v829
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v887 int32
	_ = v887
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v945 int64
	_ = v945
	var v950 int32
	_ = v950
	var v961 int32
	_ = v961
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1034 int32
	_ = v1034
	var v1038 int32
	_ = v1038
	var v1042 int32
	_ = v1042
	var v1045 int64
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1056 int32
	_ = v1056
	var v1059 int64
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1073 int64
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1087 int64
	_ = v1087
	var v1092 int32
	_ = v1092
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1128 int64
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1145 int64
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1155 int32
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1162 int64
	_ = v1162
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1213 int32
	_ = v1213
	var v1217 int32
	_ = v1217
	var v1227 int32
	_ = v1227
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1246 int32
	_ = v1246
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1269 int32
	_ = v1269
	var v1275 int32
	_ = v1275
	var v1280 int32
	_ = v1280
	var v1284 int32
	_ = v1284
	var v1291 int32
	_ = v1291
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1306 int32
	_ = v1306
	var v1310 int32
	_ = v1310
	var v1313 int64
	_ = v1313
	var v1315, v1315__h uint64
	_, _ = v1315, v1315__h
	var v1318 int32
	_ = v1318
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1330 int64
	_ = v1330
	var v1335 int32
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1342 int64
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1419 int32
	_ = v1419
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1470 int32
	_ = v1470
	var v1474 int32
	_ = v1474
	var v1477 int64
	_ = v1477
	var v1483 int32
	_ = v1483
	var v1494 int32
	_ = v1494
	var v1499 int32
	_ = v1499
	var v1504 int32
	_ = v1504
	var v1509 int32
	_ = v1509
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1520 int32
	_ = v1520
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1540 int32
	_ = v1540
	var v1544 int32
	_ = v1544
	var v1547 int64
	_ = v1547
	var v1553 int32
	_ = v1553
	var v1560 int32
	_ = v1560
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1572 int64
	_ = v1572
	var v1596 int32
	_ = v1596
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1631 int32
	_ = v1631
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1648 int32
	_ = v1648
	var v1669 int32
	_ = v1669
	var v1674 int32
	_ = v1674
	var v1678 int32
	_ = v1678
	var v1681 int64
	_ = v1681
	var v1686 int32
	_ = v1686
	var v1690 int32
	_ = v1690
	var v1693 int64
	_ = v1693
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1720 int32
	_ = v1720
	var v1727 int32
	_ = v1727
	var v1732 int32
	_ = v1732
	var v1735 int32
	_ = v1735
	var v1738 int32
	_ = v1738
	var v1742 int32
	_ = v1742
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1769 int32
	_ = v1769
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1789 int32
	_ = v1789
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1799 int32
	_ = v1799
	var v1814 int32
	_ = v1814
	var v1830 int32
	_ = v1830
	var v1834 int32
	_ = v1834
	var v1837 int64
	_ = v1837
	var v1840 int32
	_ = v1840
	var v1843 int32
	_ = v1843
	var v1847 int32
	_ = v1847
	var v1851 int32
	_ = v1851
	var v1854 int64
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1860 int32
	_ = v1860
	var v1864 int32
	_ = v1864
	var v1868 int32
	_ = v1868
	var v1871 int64
	_ = v1871
	var v1876 int32
	_ = v1876
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1892 int32
	_ = v1892
	var v1895 int32
	_ = v1895
	var v1899 int32
	_ = v1899
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1915 int32
	_ = v1915
	var v1920 int32
	_ = v1920
	var v1925 int32
	_ = v1925
	var v1931 int32
	_ = v1931
	var v1936 int32
	_ = v1936
	var v1955 int32
	_ = v1955
	var v1976 int32
	_ = v1976
	var v1978 int32
	_ = v1978
	var v1983 int32
	_ = v1983
	var v1991 int32
	_ = v1991
	var v1995 int32
	_ = v1995
	var v1999 int32
	_ = v1999
	var v2006 int32
	_ = v2006
	var v2013 int32
	_ = v2013
	var v2018 int32
	_ = v2018
	var v2022 int32
	_ = v2022
	var v2026 int32
	_ = v2026
	var v2029 int64
	_ = v2029
	var v2032 int32
	_ = v2032
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2040 int32
	_ = v2040
	var v2044 int32
	_ = v2044
	var v2047 int64
	_ = v2047
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2087 int32
	_ = v2087
	var v2103 int32
	_ = v2103
	var v2104 int32
	_ = v2104
	var v2108 int32
	_ = v2108
	var v2112 int32
	_ = v2112
	var v2115 int64
	_ = v2115
	var v2120 int32
	_ = v2120
	var v2124 int32
	_ = v2124
	var v2140 int32
	_ = v2140
	var v2141 int32
	_ = v2141
	var v2145 int32
	_ = v2145
	var v2149 int32
	_ = v2149
	var v2152 int64
	_ = v2152
	var v2157 int32
	_ = v2157
	var v2161 int32
	_ = v2161
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2182 int32
	_ = v2182
	var v2186 int32
	_ = v2186
	var v2189 int64
	_ = v2189
	var v2194 int32
	_ = v2194
	var v2198 int32
	_ = v2198
	var v2199 int32
	_ = v2199
	var v2200 int32
	_ = v2200
	var v2202 int32
	_ = v2202
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2239 int32
	_ = v2239
	var v2241 int32
	_ = v2241
	var v2247 int32
	_ = v2247
	var v2251 int32
	_ = v2251
	var v2254 int64
	_ = v2254
	var v2262 int32
	_ = v2262
	var v2266 int32
	_ = v2266
	var v2269 int32
	_ = v2269
	var v2272 int32
	_ = v2272
	var v2276 int32
	_ = v2276
	var v2280 int32
	_ = v2280
	var v2284 int32
	_ = v2284
	var v2287 int32
	_ = v2287
	var v2291 int32
	_ = v2291
	var v2295 int32
	_ = v2295
	var v2297 int32
	_ = v2297
	var v2299 int32
	_ = v2299
	var v2305 int32
	_ = v2305
	var v2309 int32
	_ = v2309
	var v2319 int32
	_ = v2319
	var v2328 int32
	_ = v2328
	var v2330 int32
	_ = v2330
	var v2333 int32
	_ = v2333
	var v2338 int32
	_ = v2338
	var v2339 int32
	_ = v2339
	var v2343 int32
	_ = v2343
	var v2347 int32
	_ = v2347
	var v2350 int64
	_ = v2350
	var v2355 int32
	_ = v2355
	var v2359 int32
	_ = v2359
	var v2362 int64
	_ = v2362
	var v2368 int32
	_ = v2368
	var v2372 int32
	_ = v2372
	var v2375 int64
	_ = v2375
	var v2378 int32
	_ = v2378
	var v2399 int32
	_ = v2399
	var v2403 int32
	_ = v2403
	var v2407 int32
	_ = v2407
	var v2410 int64
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2422 int32
	_ = v2422
	var v2424 int32
	_ = v2424
	var v2425 int32
	_ = v2425
	var v2429 int32
	_ = v2429
	var v2436 int32
	_ = v2436
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2457 int32
	_ = v2457
	var v2458 int32
	_ = v2458
	var v2464 int32
	_ = v2464
	var v2468 int32
	_ = v2468
	var v2472 int32
	_ = v2472
	var v2475 int64
	_ = v2475
	var v2494 int32
	_ = v2494
	var v2496 int32
	_ = v2496
	var v2498 int32
	_ = v2498
	var v2500 int32
	_ = v2500
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2514 int32
	_ = v2514
	var v2520 int32
	_ = v2520
	var v2521 int32
	_ = v2521
	var v2534 int32
	_ = v2534
	var v2539 int32
	_ = v2539
	var v2545 int32
	_ = v2545
	var v2564 int32
	_ = v2564
	var v2569 int32
	_ = v2569
	var v2572 int32
	_ = v2572
	var v2575 int32
	_ = v2575
	var v2579 int32
	_ = v2579
	var v2583 int32
	_ = v2583
	var v2587 int32
	_ = v2587
	var v2590 int32
	_ = v2590
	var v2594 int32
	_ = v2594
	var v2598 int32
	_ = v2598
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2608 int32
	_ = v2608
	var v2612 int32
	_ = v2612
	var v2623 int32
	_ = v2623
	var v2626 int32
	_ = v2626
	var v2629 int32
	_ = v2629
	var v2633 int32
	_ = v2633
	var v2637 int32
	_ = v2637
	var v2641 int32
	_ = v2641
	var v2644 int32
	_ = v2644
	var v2648 int32
	_ = v2648
	var v2652 int32
	_ = v2652
	var v2654 int32
	_ = v2654
	var v2656 int32
	_ = v2656
	var v2662 int32
	_ = v2662
	var v2666 int32
	_ = v2666
	var v2695 int32
	_ = v2695
	var v2698 int32
	_ = v2698
	var v2717 int32
	_ = v2717
	var v2719 int32
	_ = v2719
	var v2721 int32
	_ = v2721
	var v2723 int32
	_ = v2723
	var v2725 int32
	_ = v2725
	var v2727 int32
	_ = v2727
	var v2731 int32
	_ = v2731
	var v2735 int32
	_ = v2735
	var v2738 int64
	_ = v2738
	var v2743 int32
	_ = v2743
	var v2746 int32
	_ = v2746
	var v2749 int32
	_ = v2749
	var v2753 int32
	_ = v2753
	var v2757 int32
	_ = v2757
	var v2761 int32
	_ = v2761
	var v2764 int32
	_ = v2764
	var v2768 int32
	_ = v2768
	var v2772 int32
	_ = v2772
	var v2774 int32
	_ = v2774
	var v2776 int32
	_ = v2776
	var v2782 int32
	_ = v2782
	var v2786 int32
	_ = v2786
	var v2793 int32
	_ = v2793
	var v2796 int32
	_ = v2796
	var v2799 int32
	_ = v2799
	var v2803 int32
	_ = v2803
	var v2807 int32
	_ = v2807
	var v2811 int32
	_ = v2811
	var v2814 int32
	_ = v2814
	var v2818 int32
	_ = v2818
	var v2822 int32
	_ = v2822
	var v2824 int32
	_ = v2824
	var v2826 int32
	_ = v2826
	var v2832 int32
	_ = v2832
	var v2836 int32
	_ = v2836
	var v2843 int32
	_ = v2843
	var v2846 int32
	_ = v2846
	var v2849 int32
	_ = v2849
	var v2853 int32
	_ = v2853
	var v2857 int32
	_ = v2857
	var v2861 int32
	_ = v2861
	var v2864 int32
	_ = v2864
	var v2868 int32
	_ = v2868
	var v2872 int32
	_ = v2872
	var v2874 int32
	_ = v2874
	var v2876 int32
	_ = v2876
	var v2882 int32
	_ = v2882
	var v2886 int32
	_ = v2886
	var v2893 int32
	_ = v2893
	var v2896 int32
	_ = v2896
	var v2899 int32
	_ = v2899
	var v2903 int32
	_ = v2903
	var v2907 int32
	_ = v2907
	var v2911 int32
	_ = v2911
	var v2914 int32
	_ = v2914
	var v2918 int32
	_ = v2918
	var v2922 int32
	_ = v2922
	var v2924 int32
	_ = v2924
	var v2926 int32
	_ = v2926
	var v2932 int32
	_ = v2932
	var v2936 int32
	_ = v2936
	var v2963 int32
	_ = v2963
	var v2965 int32
	_ = v2965
	var v2969 int32
	_ = v2969
	var v2973 int32
	_ = v2973
	var v2976 int64
	_ = v2976
	var v2982 int32
	_ = v2982
	var v2984 int32
	_ = v2984
	var v2989 int32
	_ = v2989
	var v2990 int32
	_ = v2990
	var v3006 int32
	_ = v3006
	var v3010 int32
	_ = v3010
	var v3014 int32
	_ = v3014
	var v3017 int64
	_ = v3017
	var v3019 int32
	_ = v3019
	var v3023 int32
	_ = v3023
	var v3027 int32
	_ = v3027
	var v3030 int64
	_ = v3030
	var v3032 int32
	_ = v3032
	var v3035 int32
	_ = v3035
	var v3037 int32
	_ = v3037
	var v3053 int32
	_ = v3053
	var v3057 int32
	_ = v3057
	var v3061 int32
	_ = v3061
	var v3064 int64
	_ = v3064
	var v3072 int32
	_ = v3072
	var v3073 int32
	_ = v3073
	var v3089 int32
	_ = v3089
	var v3090 int32
	_ = v3090
	var v3091 int32
	_ = v3091
	var v3098 int32
	_ = v3098
	var v3099 int32
	_ = v3099
	var v3113 int32
	_ = v3113
	var v3117 int32
	_ = v3117
	var v3121 int32
	_ = v3121
	var v3124 int64
	_ = v3124
	var v3126 int32
	_ = v3126
	var v3130 int32
	_ = v3130
	var v3134 int32
	_ = v3134
	var v3137 int64
	_ = v3137
	var v3139 int32
	_ = v3139
	var v3142 int32
	_ = v3142
	var v3143 int32
	_ = v3143
	var v3159 int32
	_ = v3159
	var v3163 int32
	_ = v3163
	var v3167 int32
	_ = v3167
	var v3170 int64
	_ = v3170
	var v3175 int32
	_ = v3175
	var v3179 int32
	_ = v3179
	var v3182 int64
	_ = v3182
	var v3200 int32
	_ = v3200
	var v3208 int32
	_ = v3208
	var v3210 int32
	_ = v3210
	var v3217 int32
	_ = v3217
	var v3218 int32
	_ = v3218
	var v3232 int32
	_ = v3232
	var v3236 int32
	_ = v3236
	var v3240 int32
	_ = v3240
	var v3243 int64
	_ = v3243
	var v3245 int32
	_ = v3245
	var v3249 int32
	_ = v3249
	var v3253 int32
	_ = v3253
	var v3256 int64
	_ = v3256
	var v3258 int32
	_ = v3258
	var v3261 int32
	_ = v3261
	var v3263 int32
	_ = v3263
	var v3279 int32
	_ = v3279
	var v3283 int32
	_ = v3283
	var v3287 int32
	_ = v3287
	var v3290 int64
	_ = v3290
	var v3298 int32
	_ = v3298
	var v3306 int32
	_ = v3306
	var v3310 int32
	_ = v3310
	var v3314 int32
	_ = v3314
	var v3317 int64
	_ = v3317
	var v3339 int32
	_ = v3339
	var v3341 int32
	_ = v3341
	var v3345 int32
	_ = v3345
	var v3347 int32
	_ = v3347
	var v3349 int32
	_ = v3349
	var v3353 int32
	_ = v3353
	var v3356 int32
	_ = v3356
	var v3365 int32
	_ = v3365
	var v3374 int32
	_ = v3374
	var v3375 int32
	_ = v3375
	var v3379 int32
	_ = v3379
	var v3383 int32
	_ = v3383
	var v3387 int32
	_ = v3387
	var v3391 int32
	_ = v3391
	var v3393 int32
	_ = v3393
	var v3399 int32
	_ = v3399
	var v3403 int32
	_ = v3403
	var v3409 int32
	_ = v3409
	var v3414 int64
	_ = v3414
	var v3419 int32
	_ = v3419
	var v3421 int32
	_ = v3421
	var v3422 int32
	_ = v3422
	var v3423 int32
	_ = v3423
	var v3425 int32
	_ = v3425
	var v3427 int32
	_ = v3427
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	F__Z18innodb_preshutdownv(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v22 = F__Z37logs_empty_and_mark_files_at_shutdownv(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F__Z19innodb_binlog_closeb(m, int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4)))
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = F__ZN8io_slotsD2Ev(m, v28)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4)))
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if v29 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	F_dlfree(m, v29)
	mBase = m.M
	goto L9
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v34 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v38 = F_malloc_usable_size(m, v29)
	mBase = m.M
	v41 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v38))
	goto L10
L13:
	;
	v45 = F__ZN8io_slotsD2Ev(m, v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v62
	if v61 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	if v45 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	F_dlfree(m, v45)
	mBase = m.M
	goto L17
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v50 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v54 = F_malloc_usable_size(m, v45)
	mBase = m.M
	v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
	goto L18
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4)))
	m.T0[v71].(func(*base.Module, int32))(m, v61)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v74 = m.G0
	v76 = v74 - int32(16)
	m.G0 = v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	if v79 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L23
L25:
	;
	F__Z21fil_flush_file_spacesv(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	m.G0 = v76 + int32(16)
	v365 = int32(27746568)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746568, 0, 4))) = int32(0)
	if v366 != 0 {
		goto L97
	} else {
		goto L98
	}
L28:
	;
	goto L29
L29:
	;
	v83 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	goto L32
L30:
	;
	goto L27
L31:
	;
	m.ExcPending = 0
	m.G0 = v76
	F__ZSt9terminatev(m)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L1
	} else {
		goto L96
	}
L32:
	;
	v99 = int32(18741656)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741656, 0, 4)))
	if v100 != v99 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v325 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L30
L34:
	;
	v106 = v100 - int32(16)
	v107 = v100 + int32(36)
	goto L37
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v122 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v126 = F__ZN12fil_system_t6detachEP11fil_space_tb(m, v106, int32(0))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L31
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	if v134 == int32(-1) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v129 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	F__ZL18fil_space_free_lowP11fil_space_t(m, v106)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L31
	} else {
		goto L43
	}
L43:
	;
	v133 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	goto L32
L44:
	;
	v107 = v122 + int32(32)
	goto L37
L45:
	;
	v138 = int32(10000)
	goto L46
L46:
	;
	if v138 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v299 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v100, int32(76), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v299 & int32(268435455)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v297
	F__Z15sql_print_errorPKcz(m, int32(8473573), v76)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L31
	} else {
		goto L95
	}
L48:
	;
	v155 = base.AtomicRmwOr32(m, v100, int32(76), int32(536870912))
	if base.Ui32(int32(1073741823)) < base.Ui32(v155) {
		goto L44
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L47
L51:
	;
	if v155&int32(536870911) == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L56
L53:
	;
	goto L54
L54:
	;
	v242 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8))) = int64(100000)
	v251 = m.G0
	v253 = v251 - int32(16)
	m.G0 = v253
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(8))), 0, 8)))
	if v255 <= int64(0) {
		goto L85
	} else {
		goto L86
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741632, 0, 4))) = v206 - int32(1)
	goto L77
L56:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	if v162 == int32(-1) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v76
	F__ZSt9terminatev(m)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L31
	} else {
		goto L75
	}
L59:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894852), int32(8704221), int32(498))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L58
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v171 = base.AtomicLoad32_8u(m, v122, int32(24))
	if v171 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8691530), int32(8704221), int32(499))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L58
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v181 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v179, int32(92), 4)))))
	if v181&int32(805306367) == int32(536870912) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741632, 0, 4)))
	if v206 != 0 {
		goto L55
	} else {
		goto L73
	}
L68:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 32, 4)))
	if v187 == int32(-2) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744912, 0, 4)))
	if v191 == int32(2) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v195&int32(1) == int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8671272), int32(8704221), int32(501))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L58
	} else {
		goto L72
	}
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824328), int32(8704221), int32(503))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L58
	} else {
		goto L74
	}
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4))) = int32(-1)
	v107 = v122 + int32(32)
	goto L37
L77:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	v224 = F__Z18os_file_close_funci(m, v223)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	m.ExcPending = 0
	m.G0 = v76
	F__ZSt9terminatev(m)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L31
	} else {
		goto L83
	}
L80:
	;
	if v224 != 0 {
		goto L76
	} else {
		goto L81
	}
L81:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8454260), int32(8704221), int32(480))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v291 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	if v294 != int32(-1) {
		v138 = v138 - int32(1)
		goto L46
	} else {
		goto L94
	}
L85:
	;
	m.G0 = v253 + int32(16)
	goto L84
L86:
	;
	v259 = base.I64_div_u_s(v255, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8))) = v259
	v263 = v259*int64(3294967296) + v255
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4))) = uint32(v263)
	v265 = m.G1
	goto L87
L87:
	;
	v271 = F_clock_nanosleep(m, v253)
	mBase = m.M
	if v271 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L85
L89:
	;
	v272 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v271
	v276 = int32(-1)
	goto L91
L90:
	;
	v276 = int32(0)
	goto L91
L91:
	;
	if v276 != int32(-1) {
		goto L85
	} else {
		goto L92
	}
L92:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v279 == int32(27) {
		goto L87
	} else {
		goto L93
	}
L93:
	;
	goto L88
L94:
	;
	goto L44
L95:
	;
	goto L44
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4)))
	m.T0[v371].(func(*base.Module, int32))(m, v366)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L1
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v374 = int32(27746572)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746572, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746572, 0, 4))) = int32(0)
	if v375 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L99
L101:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 12, 4)))
	m.T0[v380].(func(*base.Module, int32))(m, v375)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L1
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4))) = int32(4)
	v388 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v388 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L103
L105:
	;
	F__Z18srv_purge_shutdownv(m)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L1
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if v394 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	F__Z24fil_crypt_set_thread_cntj(m, int32(0))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L1
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4)))
	if v399 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745068, 0, 4)))
	if v430 != 0 {
		goto L122
	} else {
		goto L123
	}
L114:
	;
	F_my_fclose(m, v399, int32(16))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v406 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745036, 0, 4))) = v406
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746580, 0, 4)))
	if v409 == v406 {
		goto L113
	} else {
		goto L116
	}
L116:
	;
	v412 = F_unlink(m, v409)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746580, 0, 4)))
	if v415 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L113
L119:
	;
	F_dlfree(m, v415)
	mBase = m.M
	goto L118
L120:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v419 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v423 = F_malloc_usable_size(m, v415)
	mBase = m.M
	v426 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v423))
	goto L119
L122:
	;
	F_my_fclose(m, v430, int32(16))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L1
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27569624, 0, 1))))
	if v438 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745068, 0, 4))) = int32(0)
	goto L124
L126:
	;
	v439 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 8))) = int64(0)
	v444 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27569624, 0, 1))) = uint8(v444)
	v446 = int32(27569536)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4))) = v444
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569632, 0, 4)))
	if v452 != 0 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	goto L128
L128:
	;
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746576, 0, 1))))
	if v545 != 0 {
		goto L168
	} else {
		goto L169
	}
L129:
	;
	goto L132
L130:
	;
	goto L131
L131:
	;
	if v447 != 0 {
		goto L143
	} else {
		goto L144
	}
L132:
	;
	F__Z22destroy_background_thdP3THD(m, v452)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	v455 = int32(m.ExcTag)
	v456 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v439
	if v447 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L133
L136:
	;
	if v447 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	goto L138
L138:
	;
	{
		m.ExcTag = uint32(v455)
		m.ExcVals[0] = uint64(v456)
		m.ExcPending = 1
	}
	goto L1
L139:
	;
	goto L138
L140:
	;
	F_dlfree(m, v447)
	mBase = m.M
	goto L139
L141:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v462 == int32(0) {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v466 = F_malloc_usable_size(m, v447)
	mBase = m.M
	v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
	goto L140
L143:
	;
	if v447 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	goto L145
L145:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569548, 0, 4)))
	goto L151
L146:
	;
	goto L145
L147:
	;
	F_dlfree(m, v447)
	mBase = m.M
	goto L146
L148:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v475 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v479 = F_malloc_usable_size(m, v447)
	mBase = m.M
	v482 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v479))
	goto L147
L150:
	;
	v491 = int32(27569576)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569576, 0, 4)))
	if v494 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L151:
	;
	goto L153
L153:
	;
	goto L150
L154:
	;
	goto L128
L155:
	;
	goto L154
L156:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569576, 12, 4)))
	if v497 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v501 = int32(27569588)
	goto L158
L158:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569588, 0, 4)))
	v509 = base.AtomicRmwCmpxchg32(m, v501, int32(0), v505, v505|int32(-2147483648))
	if v505 != v509 {
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v512 = int32(27569584)
	goto L161
L160:
	;
	goto L159
L161:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569584, 0, 4)))
	v520 = base.AtomicRmwCmpxchg32(m, v512, int32(0), v516, v516+int32(1))
	if v516 != v520 {
		goto L161
	} else {
		goto L163
	}
L162:
	;
	v522 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v512, v522)
	mBase = m.M
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569588, 0, 4)))
	if v524&v522 == int32(0) {
		goto L155
	} else {
		goto L164
	}
L163:
	;
	goto L162
L164:
	;
	v530 = v524
	goto L165
L165:
	;
	F___wait(m, v501, int32(0), v530)
	mBase = m.M
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569588, 0, 4)))
	if v534&int32(2147483647) != 0 {
		v530 = v534
		goto L165
	} else {
		goto L167
	}
L166:
	;
	goto L155
L167:
	;
	goto L166
L168:
	;
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))))
	if v547 != 0 {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	goto L170
L170:
	;
	v717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741932, 0, 1))))
	if v717 == int32(1) {
		goto L224
	} else {
		goto L225
	}
L171:
	;
	goto L170
L172:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8671239), int32(8702263), int32(2537))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L1
	} else {
		goto L223
	}
L173:
	;
	v550 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v550 != 0 {
		goto L172
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	goto L171
L176:
	;
	v551 = int32(27589252)
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 0, 4)))
	if v554 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v601 = int32(27589076)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 4)))
	if v604 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L178:
	;
	goto L177
L179:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 12, 4)))
	if v557 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v561 = int32(27589264)
	goto L181
L181:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589264, 0, 4)))
	v569 = base.AtomicRmwCmpxchg32(m, v561, int32(0), v565, v565|int32(-2147483648))
	if v565 != v569 {
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v572 = int32(27589260)
	goto L184
L183:
	;
	goto L182
L184:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589260, 0, 4)))
	v580 = base.AtomicRmwCmpxchg32(m, v572, int32(0), v576, v576+int32(1))
	if v576 != v580 {
		goto L184
	} else {
		goto L186
	}
L185:
	;
	v582 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v572, v582)
	mBase = m.M
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589264, 0, 4)))
	if v584&v582 == int32(0) {
		goto L178
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v590 = v584
	goto L188
L188:
	;
	F___wait(m, v561, int32(0), v590)
	mBase = m.M
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589264, 0, 4)))
	if v594&int32(2147483647) != 0 {
		v590 = v594
		goto L188
	} else {
		goto L190
	}
L189:
	;
	goto L178
L190:
	;
	goto L189
L191:
	;
	v651 = int32(27589204)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v654 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L192:
	;
	goto L191
L193:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 12, 4)))
	if v607 == int32(0) {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v611 = int32(27589088)
	goto L195
L195:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589088, 0, 4)))
	v619 = base.AtomicRmwCmpxchg32(m, v611, int32(0), v615, v615|int32(-2147483648))
	if v615 != v619 {
		goto L195
	} else {
		goto L197
	}
L196:
	;
	v622 = int32(27589084)
	goto L198
L197:
	;
	goto L196
L198:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 4)))
	v630 = base.AtomicRmwCmpxchg32(m, v622, int32(0), v626, v626+int32(1))
	if v626 != v630 {
		goto L198
	} else {
		goto L200
	}
L199:
	;
	v632 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v622, v632)
	mBase = m.M
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589088, 0, 4)))
	if v634&v632 == int32(0) {
		goto L192
	} else {
		goto L201
	}
L200:
	;
	goto L199
L201:
	;
	v640 = v634
	goto L202
L202:
	;
	F___wait(m, v611, int32(0), v640)
	mBase = m.M
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589088, 0, 4)))
	if v644&int32(2147483647) != 0 {
		v640 = v644
		goto L202
	} else {
		goto L204
	}
L203:
	;
	goto L192
L204:
	;
	goto L203
L205:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589048, 0, 4)))
	goto L220
L206:
	;
	goto L205
L207:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
	if v657 == int32(0) {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v661 = int32(27589216)
	goto L209
L209:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589216, 0, 4)))
	v669 = base.AtomicRmwCmpxchg32(m, v661, int32(0), v665, v665|int32(-2147483648))
	if v665 != v669 {
		goto L209
	} else {
		goto L211
	}
L210:
	;
	v672 = int32(27589212)
	goto L212
L211:
	;
	goto L210
L212:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
	v680 = base.AtomicRmwCmpxchg32(m, v672, int32(0), v676, v676+int32(1))
	if v676 != v680 {
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v682 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v672, v682)
	mBase = m.M
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589216, 0, 4)))
	if v684&v682 == int32(0) {
		goto L206
	} else {
		goto L215
	}
L214:
	;
	goto L213
L215:
	;
	v690 = v684
	goto L216
L216:
	;
	F___wait(m, v661, int32(0), v690)
	mBase = m.M
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589216, 0, 4)))
	if v694&int32(2147483647) != 0 {
		v690 = v694
		goto L216
	} else {
		goto L218
	}
L217:
	;
	goto L206
L218:
	;
	goto L217
L219:
	;
	v709 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))) = uint8(v709)
	goto L175
L220:
	;
	goto L222
L222:
	;
	goto L219
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	v720 = F__ZN7btr_sea7disableEv(m)
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		goto L1
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v724 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	if v724 != int64(0) {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	goto L226
L228:
	;
	F__ZN5log_t10close_fileEb(m)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L1
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587080, 0, 1))))
	if v736 == int32(1) {
		goto L233
	} else {
		goto L234
	}
L231:
	;
	v730 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8))), uint64(v730))
	F__ZN10recv_sys_t5closeEv(m)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L1
	} else {
		goto L232
	}
L232:
	;
	goto L230
L233:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587228, 0, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 40, 4)))
	F__Z14que_graph_freeP10que_fork_t(m, v740)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L1
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v762 = m.G0
	v764 = v762 - int32(160)
	m.G0 = v764
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18639816, 0, 1))))
	if v767 != int32(1) {
		goto L242
	} else {
		goto L243
	}
L236:
	;
	v744 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v741, int32(112), 4))), uint32(v744))
	F__ZN5trx_t4freeEv(m, v741)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L1
	} else {
		goto L237
	}
L237:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587300, 0, 4)))
	goto L239
L238:
	;
	v757 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587080, 0, 1))) = uint8(v757)
	goto L235
L239:
	;
	goto L241
L241:
	;
	goto L238
L242:
	;
	m.G0 = v764 + int32(160)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	if v981 != 0 {
		goto L294
	} else {
		goto L295
	}
L243:
	;
	v771 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	v772 = int32(18640128)
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	if v773 != v772 {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673036, 0, 4))) = int32(12437)
	F_lf_hash_destroy(m, int32(18672960))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L1
	} else {
		goto L262
	}
L245:
	;
	F__ZN2ib5errorD2Ev(m, v809)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L1
	} else {
		goto L261
	}
L246:
	;
	v777 = int32(0)
	v778 = v773
	goto L249
L247:
	;
	goto L248
L248:
	;
	v836 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	goto L244
L249:
	;
	v792 = base.AtomicLoad32_8u(m, v778, int32(1384))
	v793 = v777 + v792
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	if v794 != int32(18640128) {
		v777 = v793
		v778 = v794
		goto L249
	} else {
		goto L251
	}
L250:
	;
	v798 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 152, 4))) = v793
	if v793 == int32(0) {
		goto L244
	} else {
		goto L252
	}
L251:
	;
	goto L250
L252:
	;
	v803 = v764 + int32(12)
	base.MemoryFill(m, v803, int32(0), int32(140))
	v809 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v803)
	mBase = m.M
	v810 = m.ExcPending
	if v810 != 0 {
		goto L1
	} else {
		goto L253
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 156, 4))) = int32(8928956)
	goto L254
L254:
	;
	v815 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v809, v764+int32(156))
	mBase = m.M
	v816 = m.ExcPending
	if v816 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v828 = int32(m.ExcTag)
	v829 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v764
	F__ZN2ib5errorD2Ev(m, v809)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L1
	} else {
		goto L260
	}
L257:
	;
	v819 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v815, v764+int32(152))
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		goto L256
	} else {
		goto L258
	}
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 156, 4))) = int32(8568101)
	v825 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v819, v764+int32(156))
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L256
	} else {
		goto L259
	}
L259:
	;
	goto L245
L260:
	;
	{
		m.ExcTag = uint32(v828)
		m.ExcVals[0] = uint64(v829)
		m.ExcPending = 1
	}
	goto L1
L261:
	;
	goto L244
L262:
	;
	v863 = int32(448)
	goto L263
L263:
	;
	F__ZN10trx_rseg_t7destroyEv(m, v863+int32(18639744))
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L1
	} else {
		goto L265
	}
L264:
	;
	v887 = int32(16832)
	goto L267
L265:
	;
	v881 = v863 + int32(128)
	if v881 != int32(16832) {
		v863 = v881
		goto L263
	} else {
		goto L266
	}
L266:
	;
	goto L264
L267:
	;
	F__ZN10trx_rseg_t7destroyEv(m, v887+int32(18639744))
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L1
	} else {
		goto L269
	}
L268:
	;
	v908 = int32(18640064)
	v909 = F___pthread_mutex_lock(m, v908)
	mBase = m.M
	v910 = int32(18640128)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	v913 = F___pthread_mutex_unlock(m, v908)
	mBase = m.M
	if v911 == v910 {
		goto L271
	} else {
		goto L272
	}
L269:
	;
	v905 = v887 + int32(128)
	if v905 != int32(33216) {
		v887 = v905
		goto L267
	} else {
		goto L270
	}
L270:
	;
	goto L268
L271:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640064, 0, 4)))
	goto L275
L272:
	;
	goto L273
L273:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894056), int32(8702667), int32(372))
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L1
	} else {
		goto L293
	}
L274:
	;
	v924 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18639816, 0, 1))) = uint8(v924)
	v926 = int32(18640024)
	v928 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v926, int32(0), 4)))))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v926, int32(0), 4))), uint32(v924))
	if v928 != 0 {
		goto L278
	} else {
		goto L279
	}
L275:
	;
	goto L277
L277:
	;
	goto L274
L278:
	;
	v933 = F__ZN12recovery_mdlD2Ev(m, v928)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L1
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	goto L286
L281:
	;
	if v933 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	goto L280
L283:
	;
	F_dlfree(m, v933)
	mBase = m.M
	goto L282
L284:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v938 == int32(0) {
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v942 = F_malloc_usable_size(m, v933)
	mBase = m.M
	v945 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v942))
	goto L283
L286:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640000, 0, 4)))
	goto L290
L289:
	;
	goto L242
L290:
	;
	goto L292
L292:
	;
	goto L289
L293:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L294:
	;
	goto L297
L295:
	;
	goto L296
L296:
	;
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587520, 0, 1))))
	if v1105 == int32(1) {
		goto L334
	} else {
		goto L335
	}
L297:
	;
	v983 = int32(27588916)
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588916, 0, 4)))
	if v986 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	base.MemoryFill(m, int32(27588872), int32(0), int32(152))
	goto L296
L300:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588988, 0, 4)))
	if v1034 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L301:
	;
	goto L300
L302:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588916, 12, 4)))
	if v989 == int32(0) {
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v993 = int32(27588928)
	goto L304
L304:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588928, 0, 4)))
	v1001 = base.AtomicRmwCmpxchg32(m, v993, int32(0), v997, v997|int32(-2147483648))
	if v997 != v1001 {
		goto L304
	} else {
		goto L306
	}
L305:
	;
	v1004 = int32(27588924)
	goto L307
L306:
	;
	goto L305
L307:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588924, 0, 4)))
	v1012 = base.AtomicRmwCmpxchg32(m, v1004, int32(0), v1008, v1008+int32(1))
	if v1008 != v1012 {
		goto L307
	} else {
		goto L309
	}
L308:
	;
	v1014 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1004, v1014)
	mBase = m.M
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588928, 0, 4)))
	if v1016&v1014 == int32(0) {
		goto L301
	} else {
		goto L310
	}
L309:
	;
	goto L308
L310:
	;
	v1022 = v1016
	goto L311
L311:
	;
	F___wait(m, v993, int32(0), v1022)
	mBase = m.M
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588928, 0, 4)))
	if v1026&int32(2147483647) != 0 {
		v1022 = v1026
		goto L311
	} else {
		goto L313
	}
L312:
	;
	goto L301
L313:
	;
	goto L312
L314:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588992, 0, 4)))
	if v1048 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L315:
	;
	F_dlfree(m, v1034)
	mBase = m.M
	goto L314
L316:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1038 == int32(0) {
		goto L315
	} else {
		goto L317
	}
L317:
	;
	v1042 = F_malloc_usable_size(m, v1034)
	mBase = m.M
	v1045 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1042))
	goto L315
L318:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589004, 0, 4)))
	if v1062 == int32(0) {
		goto L323
	} else {
		goto L324
	}
L319:
	;
	F_dlfree(m, v1048)
	mBase = m.M
	goto L318
L320:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1052 == int32(0) {
		goto L319
	} else {
		goto L321
	}
L321:
	;
	v1056 = F_malloc_usable_size(m, v1048)
	mBase = m.M
	v1059 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1056))
	goto L319
L322:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589008, 0, 4)))
	if v1076 == int32(0) {
		goto L327
	} else {
		goto L328
	}
L323:
	;
	F_dlfree(m, v1062)
	mBase = m.M
	goto L322
L324:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1066 == int32(0) {
		goto L323
	} else {
		goto L325
	}
L325:
	;
	v1070 = F_malloc_usable_size(m, v1062)
	mBase = m.M
	v1073 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1070))
	goto L323
L326:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588888, 0, 4)))
	goto L331
L327:
	;
	F_dlfree(m, v1076)
	mBase = m.M
	goto L326
L328:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1080 == int32(0) {
		goto L327
	} else {
		goto L329
	}
L329:
	;
	v1084 = F_malloc_usable_size(m, v1076)
	mBase = m.M
	v1087 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1084))
	goto L327
L330:
	;
	goto L298
L331:
	;
	goto L333
L333:
	;
	goto L330
L334:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4)))
	if v1109 != 0 {
		goto L337
	} else {
		goto L338
	}
L335:
	;
	goto L336
L336:
	;
	v1253 = m.G0
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746588, 0, 4)))
	if v1255 != 0 {
		goto L379
	} else {
		goto L380
	}
L337:
	;
	F_my_fclose(m, v1109, int32(16))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L1
	} else {
		goto L340
	}
L338:
	;
	goto L339
L339:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4)))
	if v1117 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4))) = int32(0)
	goto L339
L341:
	;
	v1131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4))) = v1131
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587700, 0, 4)))
	if v1134 == v1131 {
		goto L346
	} else {
		goto L347
	}
L342:
	;
	F_dlfree(m, v1117)
	mBase = m.M
	goto L341
L343:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1121 == int32(0) {
		goto L342
	} else {
		goto L344
	}
L344:
	;
	v1125 = F_malloc_usable_size(m, v1117)
	mBase = m.M
	v1128 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1125))
	goto L342
L345:
	;
	v1148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587700, 0, 4))) = v1148
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587708, 0, 4)))
	if v1151 == v1148 {
		goto L350
	} else {
		goto L351
	}
L346:
	;
	F_dlfree(m, v1134)
	mBase = m.M
	goto L345
L347:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1138 == int32(0) {
		goto L346
	} else {
		goto L348
	}
L348:
	;
	v1142 = F_malloc_usable_size(m, v1134)
	mBase = m.M
	v1145 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1142))
	goto L346
L349:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587708, 0, 4))) = int32(0)
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587616, 0, 4)))
	goto L354
L350:
	;
	F_dlfree(m, v1151)
	mBase = m.M
	goto L349
L351:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1155 == int32(0) {
		goto L350
	} else {
		goto L352
	}
L352:
	;
	v1159 = F_malloc_usable_size(m, v1151)
	mBase = m.M
	v1162 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1159))
	goto L350
L353:
	;
	v1174 = int32(27587640)
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v1177 == int32(0) {
		goto L358
	} else {
		goto L359
	}
L354:
	;
	goto L356
L356:
	;
	goto L353
L357:
	;
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587712, 0, 4)))
	goto L372
L358:
	;
	goto L357
L359:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v1180 == int32(0) {
		goto L358
	} else {
		goto L360
	}
L360:
	;
	v1184 = int32(27587652)
	goto L361
L361:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587652, 0, 4)))
	v1192 = base.AtomicRmwCmpxchg32(m, v1184, int32(0), v1188, v1188|int32(-2147483648))
	if v1188 != v1192 {
		goto L361
	} else {
		goto L363
	}
L362:
	;
	v1195 = int32(27587648)
	goto L364
L363:
	;
	goto L362
L364:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v1203 = base.AtomicRmwCmpxchg32(m, v1195, int32(0), v1199, v1199+int32(1))
	if v1199 != v1203 {
		goto L364
	} else {
		goto L366
	}
L365:
	;
	v1205 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1195, v1205)
	mBase = m.M
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587652, 0, 4)))
	if v1207&v1205 == int32(0) {
		goto L358
	} else {
		goto L367
	}
L366:
	;
	goto L365
L367:
	;
	v1213 = v1207
	goto L368
L368:
	;
	F___wait(m, v1184, int32(0), v1213)
	mBase = m.M
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587652, 0, 4)))
	if v1217&int32(2147483647) != 0 {
		v1213 = v1217
		goto L368
	} else {
		goto L370
	}
L369:
	;
	goto L358
L370:
	;
	goto L369
L371:
	;
	v1231 = int32(27587776)
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 4)))
	if v1233 != 0 {
		goto L376
	} else {
		goto L377
	}
L372:
	;
	goto L374
L374:
	;
	goto L371
L375:
	;
	v1240 = int32(27587780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587776, 0, 4))) = v1240
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 8))) = int64(0)
	v1246 = int32(0)
	base.AtomicStore32_8(m, int32(27587792), v1246, v1246)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587520, 0, 1))) = uint8(v1246)
	goto L336
L376:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 4)))
	F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1231, v1234)
	mBase = m.M
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 4, 4)))
	F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1231, v1236)
	mBase = m.M
	F___wrap_free(m, v1233)
	mBase = m.M
	goto L378
L377:
	;
	goto L378
L378:
	;
	goto L375
L379:
	;
	goto L383
L380:
	;
	goto L381
L381:
	;
	v1711 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746588, 0, 4))) = v1711
	v1714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v1714 == v1711 {
		goto L531
	} else {
		goto L532
	}
L382:
	;
	if v1641 != 0 {
		goto L520
	} else {
		goto L521
	}
L383:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 4, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 4)))
	if v1256 != v1257 {
		goto L386
	} else {
		goto L387
	}
L385:
	;
	m.ExcPending = 0
	m.G0 = v1253
	F__ZSt9terminatev(m)
	mBase = m.M
	v1669 = m.ExcPending
	if v1669 != 0 {
		goto L1
	} else {
		goto L519
	}
L386:
	;
	v1259 = m.G0
	v1269 = v1256
	goto L389
L387:
	;
	v1631 = v1256
	goto L388
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 4))) = v1631
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255+int32(16))), 0, 4)))
	goto L514
L389:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 0, 4)))
	if v1275 != 0 {
		goto L391
	} else {
		goto L392
	}
L390:
	;
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 4, 4)))
	v1631 = v1615
	goto L388
L391:
	;
	goto L395
L392:
	;
	goto L393
L393:
	;
	v1613 = v1269 + int32(4)
	if v1613 != v1257 {
		v1269 = v1613
		goto L389
	} else {
		goto L512
	}
L394:
	;
	goto L393
L395:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275+int32(32))), 0, 4)))
	goto L399
L397:
	;
	m.ExcPending = 0
	m.G0 = v1259
	F__ZSt9terminatev(m)
	mBase = m.M
	v1596 = m.ExcPending
	if v1596 != 0 {
		goto L385
	} else {
		goto L511
	}
L398:
	;
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 4, 4)))
	v1291 = v1284
	goto L402
L399:
	;
	goto L401
L401:
	;
	goto L398
L402:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 12, 4)))
	if v1300 == v1291 {
		goto L404
	} else {
		goto L405
	}
L404:
	;
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 4, 4)))
	if v1302 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L405:
	;
	goto L406
L406:
	;
	v1344 = m.G0
	v1346 = v1291 - int32(-64)
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1776, 4)))
	if v1347 == int32(91118598) {
		goto L423
	} else {
		goto L424
	}
L407:
	;
	v1315, v1315__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1275, int32(0), v1315, v1315__h)
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 16, 4)))
	if v1318 != 0 {
		goto L411
	} else {
		goto L412
	}
L408:
	;
	F_dlfree(m, v1302)
	mBase = m.M
	goto L407
L409:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1306 == int32(0) {
		goto L408
	} else {
		goto L410
	}
L410:
	;
	v1310 = F_malloc_usable_size(m, v1302)
	mBase = m.M
	v1313 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1310))
	goto L408
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 20, 4))) = v1318
	if v1318 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L412:
	;
	goto L413
L413:
	;
	if v1275 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L414:
	;
	goto L413
L415:
	;
	F_dlfree(m, v1318)
	mBase = m.M
	goto L414
L416:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1323 == int32(0) {
		goto L415
	} else {
		goto L417
	}
L417:
	;
	v1327 = F_malloc_usable_size(m, v1318)
	mBase = m.M
	v1330 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1327))
	goto L415
L418:
	;
	goto L394
L419:
	;
	F_dlfree(m, v1275)
	mBase = m.M
	goto L418
L420:
	;
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1335 == int32(0) {
		goto L419
	} else {
		goto L421
	}
L421:
	;
	v1339 = F_malloc_usable_size(m, v1275)
	mBase = m.M
	v1342 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1339))
	goto L419
L422:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1564, 4)))
	if v1515 != v1346+int32(1576) {
		goto L478
	} else {
		goto L479
	}
L423:
	;
	v1351 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1346, int32(128), 4)))))
	if v1351 == int32(0) {
		goto L426
	} else {
		goto L427
	}
L424:
	;
	goto L425
L425:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749608), int32(8701507), int32(402))
	mBase = m.M
	v1514 = m.ExcPending
	if v1514 != 0 {
		goto L397
	} else {
		goto L477
	}
L426:
	;
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 196, 4)))
	if v1354 == int32(0) {
		goto L429
	} else {
		goto L430
	}
L427:
	;
	goto L428
L428:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760187), int32(8701507), int32(405))
	mBase = m.M
	v1509 = m.ExcPending
	if v1509 != 0 {
		goto L397
	} else {
		goto L476
	}
L429:
	;
	v1357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1439, 1))))
	if v1357 != int32(1) {
		goto L432
	} else {
		goto L433
	}
L430:
	;
	goto L431
L431:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760112), int32(8701507), int32(406))
	mBase = m.M
	v1504 = m.ExcPending
	if v1504 != 0 {
		goto L397
	} else {
		goto L475
	}
L432:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1280, 4)))
	if v1360 != 0 {
		goto L435
	} else {
		goto L436
	}
L433:
	;
	goto L434
L434:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8656168), int32(8701507), int32(407))
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L397
	} else {
		goto L474
	}
L435:
	;
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 4)))
	if v1361 != 0 {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	goto L437
L437:
	;
	v1413 = v1346 + int32(136)
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 4)))
	if v1416 == int32(0) {
		goto L446
	} else {
		goto L447
	}
L438:
	;
	v1363 = v1361
	goto L441
L439:
	;
	goto L440
L440:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1280, 4))) = int32(0)
	goto L437
L441:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1360, v1363)
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L397
	} else {
		goto L443
	}
L442:
	;
	goto L440
L443:
	;
	if v1377 != 0 {
		v1363 = v1377
		goto L441
	} else {
		goto L444
	}
L444:
	;
	goto L442
L445:
	;
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1284, 4)))
	if v1463 == int32(0) {
		goto L459
	} else {
		goto L460
	}
L446:
	;
	goto L445
L447:
	;
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 12, 4)))
	if v1419 == int32(0) {
		goto L446
	} else {
		goto L448
	}
L448:
	;
	v1423 = v1346 + int32(148)
	goto L449
L449:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4)))
	v1431 = base.AtomicRmwCmpxchg32(m, v1423, int32(0), v1427, v1427|int32(-2147483648))
	if v1427 != v1431 {
		goto L449
	} else {
		goto L451
	}
L450:
	;
	v1434 = v1346 + int32(144)
	goto L452
L451:
	;
	goto L450
L452:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4)))
	v1442 = base.AtomicRmwCmpxchg32(m, v1434, int32(0), v1438, v1438+int32(1))
	if v1438 != v1442 {
		goto L452
	} else {
		goto L454
	}
L453:
	;
	v1444 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1434, v1444)
	mBase = m.M
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4)))
	if v1446&v1444 == int32(0) {
		goto L446
	} else {
		goto L455
	}
L454:
	;
	goto L453
L455:
	;
	v1452 = v1446
	goto L456
L456:
	;
	F___wait(m, v1423, int32(0), v1452)
	mBase = m.M
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 4)))
	if v1456&int32(2147483647) != 0 {
		v1452 = v1456
		goto L456
	} else {
		goto L458
	}
L457:
	;
	goto L446
L458:
	;
	goto L457
L459:
	;
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1764, 4)))
	if v1466 == int32(0) {
		goto L463
	} else {
		goto L464
	}
L460:
	;
	goto L461
L461:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825390), int32(8701507), int32(416))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L397
	} else {
		goto L473
	}
L462:
	;
	goto L466
L463:
	;
	F_dlfree(m, v1466)
	mBase = m.M
	goto L462
L464:
	;
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1470 == int32(0) {
		goto L463
	} else {
		goto L465
	}
L465:
	;
	v1474 = F_malloc_usable_size(m, v1466)
	mBase = m.M
	v1477 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1474))
	goto L463
L466:
	;
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346+int32(88))), 0, 4)))
	goto L470
L469:
	;
	goto L422
L470:
	;
	goto L472
L472:
	;
	goto L469
L473:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L474:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L475:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L476:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L477:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L478:
	;
	goto L481
L479:
	;
	goto L480
L480:
	;
	v1528 = v1346 + int32(1752)
	v1529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1756, 4)))
	if v1529 != 0 {
		goto L487
	} else {
		goto L488
	}
L481:
	;
	F_my_free(m, v1515)
	mBase = m.M
	v1520 = m.ExcPending
	if v1520 != 0 {
		goto L483
	} else {
		goto L484
	}
L482:
	;
	goto L480
L483:
	;
	m.ExcPending = 0
	m.G0 = v1344
	F__ZSt9terminatev(m)
	mBase = m.M
	v1526 = m.ExcPending
	if v1526 != 0 {
		goto L397
	} else {
		goto L485
	}
L484:
	;
	goto L482
L485:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L486:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1300, 4)))
	if v1535 != 0 {
		goto L490
	} else {
		goto L491
	}
L487:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v1528, v1530)
	mBase = m.M
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v1528, v1532)
	mBase = m.M
	F___wrap_free(m, v1529)
	mBase = m.M
	goto L489
L488:
	;
	goto L489
L489:
	;
	goto L486
L490:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1304, 4))) = v1535
	if v1535 == int32(0) {
		goto L494
	} else {
		goto L495
	}
L491:
	;
	goto L492
L492:
	;
	goto L497
L493:
	;
	goto L492
L494:
	;
	F_dlfree(m, v1535)
	mBase = m.M
	goto L493
L495:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1540 == int32(0) {
		goto L494
	} else {
		goto L496
	}
L496:
	;
	v1544 = F_malloc_usable_size(m, v1535)
	mBase = m.M
	v1547 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1544))
	goto L494
L497:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346+int32(1388))), 0, 4)))
	goto L501
L498:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1360, 4)))
	if v1560 != 0 {
		goto L504
	} else {
		goto L505
	}
L500:
	;
	goto L498
L501:
	;
	goto L503
L503:
	;
	goto L500
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 1364, 4))) = v1560
	if v1560 == int32(0) {
		goto L508
	} else {
		goto L509
	}
L505:
	;
	goto L506
L506:
	;
	v1291 = v1291 + int32(1856)
	goto L402
L507:
	;
	goto L506
L508:
	;
	F_dlfree(m, v1560)
	mBase = m.M
	goto L507
L509:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1565 == int32(0) {
		goto L508
	} else {
		goto L510
	}
L510:
	;
	v1569 = F_malloc_usable_size(m, v1560)
	mBase = m.M
	v1572 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1569))
	goto L508
L511:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L512:
	;
	goto L390
L513:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 4, 4)))
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 4)))
	if v1641 == v1642 {
		goto L382
	} else {
		goto L517
	}
L514:
	;
	goto L516
L516:
	;
	goto L513
L517:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894149), int32(8595059), int32(231))
	mBase = m.M
	v1648 = m.ExcPending
	if v1648 != 0 {
		goto L385
	} else {
		goto L518
	}
L518:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L519:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L520:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 8, 4))) = v1641
	if v1641 == int32(0) {
		goto L524
	} else {
		goto L525
	}
L521:
	;
	goto L522
L522:
	;
	if v1255 == int32(0) {
		goto L528
	} else {
		goto L529
	}
L523:
	;
	goto L522
L524:
	;
	F_dlfree(m, v1641)
	mBase = m.M
	goto L523
L525:
	;
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1674 == int32(0) {
		goto L524
	} else {
		goto L526
	}
L526:
	;
	v1678 = F_malloc_usable_size(m, v1641)
	mBase = m.M
	v1681 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1678))
	goto L524
L527:
	;
	goto L381
L528:
	;
	F_dlfree(m, v1255)
	mBase = m.M
	goto L527
L529:
	;
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1686 == int32(0) {
		goto L528
	} else {
		goto L530
	}
L530:
	;
	v1690 = F_malloc_usable_size(m, v1255)
	mBase = m.M
	v1693 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1690))
	goto L528
L531:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745008, 0, 4)))
	goto L535
L532:
	;
	goto L533
L533:
	;
	v1732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741932, 0, 1))))
	if v1732 == int32(1) {
		goto L542
	} else {
		goto L543
	}
L534:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745040, 0, 4)))
	goto L539
L535:
	;
	goto L537
L537:
	;
	goto L534
L538:
	;
	goto L533
L539:
	;
	goto L541
L541:
	;
	goto L538
L542:
	;
	v1735 = m.G0
	goto L545
L543:
	;
	goto L544
L544:
	;
	v1955 = int32(0)
	goto L608
L545:
	;
	v1738 = int32(0)
	v1742 = base.AtomicRmwCmpxchg32(m, int32(18741824), v1738, v1738, int32(2147483647))
	goto L549
L546:
	;
	if v1742 != 0 {
		goto L552
	} else {
		goto L553
	}
L548:
	;
	goto L546
L549:
	;
	goto L551
L551:
	;
	goto L548
L552:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1748 = m.ExcPending
	if v1748 != 0 {
		goto L1
	} else {
		goto L555
	}
L553:
	;
	goto L554
L554:
	;
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4)))
	v1752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741856, 0, 4)))
	if v1752 != 0 {
		goto L556
	} else {
		goto L557
	}
L555:
	;
	goto L554
L556:
	;
	v1755 = v1750
	v1756 = v1752
	goto L559
L557:
	;
	v1814 = v1750
	goto L558
L558:
	;
	if v1814 == int32(0) {
		goto L570
	} else {
		goto L571
	}
L559:
	;
	v1769 = v1756 - int32(1)
	v1771 = v1769 << (uint(int32(2)) % 32)
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1755+v1771)), 0, 4)))
	if v1773 != 0 {
		goto L561
	} else {
		goto L562
	}
L560:
	;
	v1814 = v1799
	goto L558
L561:
	;
	v1774 = v1773
	goto L564
L562:
	;
	v1799 = v1755
	goto L563
L563:
	;
	if v1769 != 0 {
		v1755 = v1799
		v1756 = v1769
		goto L559
	} else {
		goto L568
	}
L564:
	;
	v1789 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v1774, v1789, v1789)
	mBase = m.M
	v1792 = m.ExcPending
	if v1792 != 0 {
		goto L1
	} else {
		goto L566
	}
L565:
	;
	v1799 = v1794
	goto L563
L566:
	;
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4)))
	v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1794+v1771)), 0, 4)))
	if v1796 != 0 {
		v1774 = v1796
		goto L564
	} else {
		goto L567
	}
L567:
	;
	goto L565
L568:
	;
	goto L560
L569:
	;
	v1840 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741860, 0, 4))) = v1840
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	if v1843 == v1840 {
		goto L574
	} else {
		goto L575
	}
L570:
	;
	F_dlfree(m, v1814)
	mBase = m.M
	goto L569
L571:
	;
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1830 == int32(0) {
		goto L570
	} else {
		goto L572
	}
L572:
	;
	v1834 = F_malloc_usable_size(m, v1814)
	mBase = m.M
	v1837 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1834))
	goto L570
L573:
	;
	v1857 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4))) = v1857
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4)))
	if v1860 == v1857 {
		goto L578
	} else {
		goto L579
	}
L574:
	;
	F_dlfree(m, v1843)
	mBase = m.M
	goto L573
L575:
	;
	v1847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1847 == int32(0) {
		goto L574
	} else {
		goto L576
	}
L576:
	;
	v1851 = F_malloc_usable_size(m, v1843)
	mBase = m.M
	v1854 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1851))
	goto L574
L577:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4))) = int32(0)
	goto L581
L578:
	;
	F_dlfree(m, v1860)
	mBase = m.M
	goto L577
L579:
	;
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1864 == int32(0) {
		goto L578
	} else {
		goto L580
	}
L580:
	;
	v1868 = F_malloc_usable_size(m, v1860)
	mBase = m.M
	v1871 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1868))
	goto L578
L581:
	;
	v1876 = int32(18741824)
	goto L585
L582:
	;
	goto L598
L584:
	;
	goto L582
L585:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v1888 = int32(1)
	v1892 = v1887 & int32(2147483647)
	if v1892 != v1888 {
		goto L587
	} else {
		goto L588
	}
L586:
	;
	if v1899 != 0 {
		goto L594
	} else {
		goto L595
	}
L587:
	;
	v1895 = v1887 - v1888
	goto L589
L588:
	;
	v1895 = int32(0)
	goto L589
L589:
	;
	if v1892 != int32(2147483647) {
		goto L590
	} else {
		goto L591
	}
L590:
	;
	v1899 = v1895
	goto L592
L591:
	;
	v1899 = int32(0)
	goto L592
L592:
	;
	v1901 = base.AtomicRmwCmpxchg32(m, v1876, int32(0), v1887, v1899)
	if v1901 != v1887 {
		goto L585
	} else {
		goto L593
	}
L593:
	;
	goto L586
L594:
	;
	goto L584
L595:
	;
	v1903 = int32(0)
	if base.B2i32(v1886 == v1903)&base.B2i32(v1903 <= v1887) != 0 {
		goto L594
	} else {
		goto L596
	}
L596:
	;
	F___wasilibc_futex_wake_wasix(m, v1876, v1892)
	mBase = m.M
	goto L594
L597:
	;
	v1936 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741932, 0, 1))) = uint8(v1936)
	goto L544
L598:
	;
	v1915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619004, 0, 4)))
	goto L602
L599:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4))) = int32(0)
	goto L597
L600:
	;
	m.ExcPending = 0
	m.G0 = v1735
	F__ZSt9terminatev(m)
	mBase = m.M
	v1931 = m.ExcPending
	if v1931 != 0 {
		goto L1
	} else {
		goto L607
	}
L601:
	;
	v1920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	if v1920 == int32(0) {
		goto L597
	} else {
		goto L605
	}
L602:
	;
	goto L604
L604:
	;
	goto L601
L605:
	;
	F_my_fclose(m, v1920, int32(16))
	mBase = m.M
	v1925 = m.ExcPending
	if v1925 != 0 {
		goto L600
	} else {
		goto L606
	}
L606:
	;
	goto L599
L607:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L608:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1955+int32(18673764))), 0, 4)))
	if v1976 != 0 {
		goto L610
	} else {
		goto L611
	}
L609:
	;
	v1995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27745096, 0, 1))))
	if v1995 != 0 {
		goto L622
	} else {
		goto L623
	}
L610:
	;
	F__ZN7btr_sea9partition5clearEv(m, v1955+int32(18673664)-int32(-64))
	mBase = m.M
	v1978 = m.ExcPending
	if v1978 != 0 {
		goto L1
	} else {
		goto L613
	}
L611:
	;
	goto L612
L612:
	;
	goto L614
L613:
	;
	goto L612
L614:
	;
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1955+int32(18673768))), 0, 4)))
	goto L618
L615:
	;
	v1991 = v1955 + int32(128)
	if v1991 != int32(65536) {
		v1955 = v1991
		goto L608
	} else {
		goto L621
	}
L617:
	;
	goto L615
L618:
	;
	goto L620
L620:
	;
	goto L617
L621:
	;
	goto L609
L622:
	;
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745100, 0, 4)))
	goto L626
L623:
	;
	goto L624
L624:
	;
	v2221 = m.G0
	goto L687
L625:
	;
	v2006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744980, 0, 4)))
	goto L630
L626:
	;
	goto L628
L628:
	;
	goto L625
L629:
	;
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743168, 0, 4)))
	goto L634
L630:
	;
	goto L632
L632:
	;
	goto L629
L633:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621124, 0, 4)))
	if v2018 == int32(0) {
		goto L638
	} else {
		goto L639
	}
L634:
	;
	goto L636
L636:
	;
	goto L633
L637:
	;
	v2032 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621124, 0, 4))) = v2032
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621128, 0, 4)))
	v2036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 8, 4)))
	if v2036 == v2032 {
		goto L642
	} else {
		goto L643
	}
L638:
	;
	F_dlfree(m, v2018)
	mBase = m.M
	goto L637
L639:
	;
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2022 == int32(0) {
		goto L638
	} else {
		goto L640
	}
L640:
	;
	v2026 = F_malloc_usable_size(m, v2018)
	mBase = m.M
	v2029 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2026))
	goto L638
L641:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 8, 4))) = int32(0)
	v2051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2035)), 0, 4)))
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 8, 4)))
	if v2052 != 0 {
		goto L645
	} else {
		goto L646
	}
L642:
	;
	F_dlfree(m, v2036)
	mBase = m.M
	goto L641
L643:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2040 == int32(0) {
		goto L642
	} else {
		goto L644
	}
L644:
	;
	v2044 = F_malloc_usable_size(m, v2036)
	mBase = m.M
	v2047 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2044))
	goto L642
L645:
	;
	v2053 = v2052
	goto L648
L646:
	;
	goto L647
L647:
	;
	v2087 = int32(60)
	goto L652
L648:
	;
	v2068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2053)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2051, v2053)
	mBase = m.M
	v2070 = m.ExcPending
	if v2070 != 0 {
		goto L1
	} else {
		goto L650
	}
L649:
	;
	goto L647
L650:
	;
	if v2068 != 0 {
		v2053 = v2068
		goto L648
	} else {
		goto L651
	}
L651:
	;
	goto L649
L652:
	;
	v2103 = v2087 + int32(27619640)
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2103)), 0, 4)))
	if v2104 != 0 {
		goto L654
	} else {
		goto L655
	}
L653:
	;
	v2124 = int32(540)
	goto L662
L654:
	;
	if v2104 == int32(0) {
		goto L658
	} else {
		goto L659
	}
L655:
	;
	goto L656
L656:
	;
	v2120 = v2087 + int32(12)
	if v2120 != int32(528) {
		v2087 = v2120
		goto L652
	} else {
		goto L661
	}
L657:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2103)), 0, 4))) = int32(0)
	goto L656
L658:
	;
	F_dlfree(m, v2104)
	mBase = m.M
	goto L657
L659:
	;
	v2108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2108 == int32(0) {
		goto L658
	} else {
		goto L660
	}
L660:
	;
	v2112 = F_malloc_usable_size(m, v2104)
	mBase = m.M
	v2115 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2112))
	goto L658
L661:
	;
	goto L653
L662:
	;
	v2140 = v2124 + int32(27619640)
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2140)), 0, 4)))
	if v2141 != 0 {
		goto L664
	} else {
		goto L665
	}
L663:
	;
	v2161 = int32(1020)
	goto L672
L664:
	;
	if v2141 == int32(0) {
		goto L668
	} else {
		goto L669
	}
L665:
	;
	goto L666
L666:
	;
	v2157 = v2124 + int32(12)
	if v2157 != int32(1008) {
		v2124 = v2157
		goto L662
	} else {
		goto L671
	}
L667:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2140)), 0, 4))) = int32(0)
	goto L666
L668:
	;
	F_dlfree(m, v2141)
	mBase = m.M
	goto L667
L669:
	;
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2145 == int32(0) {
		goto L668
	} else {
		goto L670
	}
L670:
	;
	v2149 = F_malloc_usable_size(m, v2141)
	mBase = m.M
	v2152 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2149))
	goto L668
L671:
	;
	goto L663
L672:
	;
	v2177 = v2161 + int32(27619640)
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2177)), 0, 4)))
	if v2178 != 0 {
		goto L674
	} else {
		goto L675
	}
L673:
	;
	v2198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	if v2198 != 0 {
		goto L682
	} else {
		goto L683
	}
L674:
	;
	if v2178 == int32(0) {
		goto L678
	} else {
		goto L679
	}
L675:
	;
	goto L676
L676:
	;
	v2194 = v2161 + int32(12)
	if v2194 != int32(1488) {
		v2161 = v2194
		goto L672
	} else {
		goto L681
	}
L677:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2177)), 0, 4))) = int32(0)
	goto L676
L678:
	;
	F_dlfree(m, v2178)
	mBase = m.M
	goto L677
L679:
	;
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2182 == int32(0) {
		goto L678
	} else {
		goto L680
	}
L680:
	;
	v2186 = F_malloc_usable_size(m, v2178)
	mBase = m.M
	v2189 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2186))
	goto L678
L681:
	;
	goto L673
L682:
	;
	v2199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2198)), 0, 4)))
	v2200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2199)), 28, 4)))
	m.T0[v2200].(func(*base.Module, int32))(m, v2198)
	mBase = m.M
	v2202 = m.ExcPending
	if v2202 != 0 {
		goto L1
	} else {
		goto L685
	}
L683:
	;
	goto L684
L684:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4))) = int32(0)
	goto L624
L685:
	;
	goto L684
L686:
	;
	v2330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586840, 0, 4)))
	if v2330 == int32(0) {
		goto L726
	} else {
		goto L727
	}
L687:
	;
	v2222 = int32(18741620)
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741620, 0, 4)))
	if v2223 != v2222 {
		goto L690
	} else {
		goto L691
	}
L688:
	;
	goto L686
L689:
	;
	m.ExcPending = 0
	m.G0 = v2221
	F__ZSt9terminatev(m)
	mBase = m.M
	v2328 = m.ExcPending
	if v2328 != 0 {
		goto L1
	} else {
		goto L725
	}
L690:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894271), int32(8704221), int32(1280))
	mBase = m.M
	v2230 = m.ExcPending
	if v2230 != 0 {
		goto L689
	} else {
		goto L693
	}
L691:
	;
	goto L692
L692:
	;
	v2231 = int32(18741656)
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741656, 0, 4)))
	if v2232 != v2231 {
		goto L694
	} else {
		goto L695
	}
L693:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L694:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894073), int32(8704221), int32(1281))
	mBase = m.M
	v2239 = m.ExcPending
	if v2239 != 0 {
		goto L689
	} else {
		goto L697
	}
L695:
	;
	goto L696
L696:
	;
	v2241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	if v2241 == int32(0) {
		goto L686
	} else {
		goto L698
	}
L697:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L698:
	;
	if v2241 == int32(0) {
		goto L700
	} else {
		goto L701
	}
L699:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4))) = int32(0)
	v2262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741572, 0, 4)))
	goto L704
L700:
	;
	F_dlfree(m, v2241)
	mBase = m.M
	goto L699
L701:
	;
	v2247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2247 == int32(0) {
		goto L700
	} else {
		goto L702
	}
L702:
	;
	v2251 = F_malloc_usable_size(m, v2241)
	mBase = m.M
	v2254 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2251))
	goto L700
L703:
	;
	v2266 = int32(27589124)
	v2269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589124, 0, 4)))
	if v2269 == int32(0) {
		goto L708
	} else {
		goto L709
	}
L704:
	;
	goto L706
L706:
	;
	goto L703
L707:
	;
	v2319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589172, 0, 4)))
	goto L722
L708:
	;
	goto L707
L709:
	;
	v2272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589124, 12, 4)))
	if v2272 == int32(0) {
		goto L708
	} else {
		goto L710
	}
L710:
	;
	v2276 = int32(27589136)
	goto L711
L711:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589136, 0, 4)))
	v2284 = base.AtomicRmwCmpxchg32(m, v2276, int32(0), v2280, v2280|int32(-2147483648))
	if v2280 != v2284 {
		goto L711
	} else {
		goto L713
	}
L712:
	;
	v2287 = int32(27589132)
	goto L714
L713:
	;
	goto L712
L714:
	;
	v2291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589132, 0, 4)))
	v2295 = base.AtomicRmwCmpxchg32(m, v2287, int32(0), v2291, v2291+int32(1))
	if v2291 != v2295 {
		goto L714
	} else {
		goto L716
	}
L715:
	;
	v2297 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2287, v2297)
	mBase = m.M
	v2299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589136, 0, 4)))
	if v2299&v2297 == int32(0) {
		goto L708
	} else {
		goto L717
	}
L716:
	;
	goto L715
L717:
	;
	v2305 = v2299
	goto L718
L718:
	;
	F___wait(m, v2276, int32(0), v2305)
	mBase = m.M
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589136, 0, 4)))
	if v2309&int32(2147483647) != 0 {
		v2305 = v2309
		goto L718
	} else {
		goto L720
	}
L719:
	;
	goto L708
L720:
	;
	goto L719
L721:
	;
	goto L688
L722:
	;
	goto L724
L724:
	;
	goto L721
L725:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L726:
	;
	if v2330 == int32(0) {
		goto L741
	} else {
		goto L742
	}
L727:
	;
	v2333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2330)), 0, 4)))
	if v2333 == int32(0) {
		goto L726
	} else {
		goto L728
	}
L728:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2330)), 0, 4))) = int32(0)
	v2338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 20, 4)))
	if v2338 != 0 {
		goto L729
	} else {
		goto L730
	}
L729:
	;
	v2339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 4, 4)))
	if v2339 == int32(0) {
		goto L733
	} else {
		goto L734
	}
L730:
	;
	goto L731
L731:
	;
	if v2333 == int32(0) {
		goto L737
	} else {
		goto L738
	}
L732:
	;
	goto L731
L733:
	;
	F_dlfree(m, v2339)
	mBase = m.M
	goto L732
L734:
	;
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2343 == int32(0) {
		goto L733
	} else {
		goto L735
	}
L735:
	;
	v2347 = F_malloc_usable_size(m, v2339)
	mBase = m.M
	v2350 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2347))
	goto L733
L736:
	;
	goto L726
L737:
	;
	F_dlfree(m, v2333)
	mBase = m.M
	goto L736
L738:
	;
	v2355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2355 == int32(0) {
		goto L737
	} else {
		goto L739
	}
L739:
	;
	v2359 = F_malloc_usable_size(m, v2333)
	mBase = m.M
	v2362 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2359))
	goto L737
L740:
	;
	v2378 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586884, 0, 4))) = v2378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586840, 0, 4))) = v2378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586844, 0, 4))) = v2378
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586824, 0, 1))) = uint8(v2378)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586828, 0, 4))) = v2378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586832, 0, 4))) = v2378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586836, 0, 4))) = v2378
	v2399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586872, 0, 4)))
	if v2399 == v2378 {
		goto L745
	} else {
		goto L746
	}
L741:
	;
	F_dlfree(m, v2330)
	mBase = m.M
	goto L740
L742:
	;
	v2368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2368 == int32(0) {
		goto L741
	} else {
		goto L743
	}
L743:
	;
	v2372 = F_malloc_usable_size(m, v2330)
	mBase = m.M
	v2375 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2372))
	goto L741
L744:
	;
	v2413 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586868, 0, 4))) = v2413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586872, 0, 4))) = v2413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586880, 0, 4))) = v2413
	F__ZN10recv_sys_t5closeEv(m)
	mBase = m.M
	v2422 = m.ExcPending
	if v2422 != 0 {
		goto L1
	} else {
		goto L748
	}
L745:
	;
	F_dlfree(m, v2399)
	mBase = m.M
	goto L744
L746:
	;
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2403 == int32(0) {
		goto L745
	} else {
		goto L747
	}
L747:
	;
	v2407 = F_malloc_usable_size(m, v2399)
	mBase = m.M
	v2410 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2407))
	goto L745
L748:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	if v2424 != 0 {
		goto L749
	} else {
		goto L750
	}
L749:
	;
	v2425 = m.G0
	goto L752
L750:
	;
	goto L751
L751:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27549952))
	mBase = m.M
	v3339 = m.ExcPending
	if v3339 != 0 {
		goto L1
	} else {
		goto L968
	}
L752:
	;
	v2429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742272, 0, 4)))
	goto L756
L753:
	;
	v2965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	if v2965 == int32(0) {
		goto L890
	} else {
		goto L891
	}
L754:
	;
	m.ExcPending = 0
	m.G0 = v2425
	F__ZSt9terminatev(m)
	mBase = m.M
	v2963 = m.ExcPending
	if v2963 != 0 {
		goto L1
	} else {
		goto L888
	}
L755:
	;
	v2436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742528, 0, 4)))
	goto L760
L756:
	;
	goto L758
L758:
	;
	goto L755
L759:
	;
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
	if v2441 != 0 {
		goto L763
	} else {
		goto L764
	}
L760:
	;
	goto L762
L762:
	;
	goto L759
L763:
	;
	v2442 = v2441
	goto L766
L764:
	;
	goto L765
L765:
	;
	v2494 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742040), int32(0), 4)))))
	v2496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v2498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v2500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v2505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2500<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v2506 = base.I32_div_u_s(v2498, v2505)
	v2514 = v2496 + (v2498-v2506*v2505)*int32(224) + v2506<<(uint(int32(21))%32)
	if base.Ui32(v2496) < base.Ui32(v2514) {
		goto L777
	} else {
		goto L778
	}
L766:
	;
	v2457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2442)), 192, 4)))
	v2458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2442)), 168, 4)))
	if v2458 == int32(0) {
		goto L768
	} else {
		goto L769
	}
L767:
	;
	goto L765
L768:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, v2442+int32(32))
	mBase = m.M
	v2464 = m.ExcPending
	if v2464 != 0 {
		goto L754
	} else {
		goto L771
	}
L769:
	;
	goto L770
L770:
	;
	if v2457 != 0 {
		v2442 = v2457
		goto L766
	} else {
		goto L776
	}
L771:
	;
	if v2442 == int32(0) {
		goto L773
	} else {
		goto L774
	}
L772:
	;
	goto L770
L773:
	;
	F_dlfree(m, v2442)
	mBase = m.M
	goto L772
L774:
	;
	v2468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2468 == int32(0) {
		goto L773
	} else {
		goto L775
	}
L775:
	;
	v2472 = F_malloc_usable_size(m, v2442)
	mBase = m.M
	v2475 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2472))
	goto L773
L776:
	;
	goto L767
L777:
	;
	v2520 = v2496 + int32(224)
	v2521 = v2496
	goto L780
L778:
	;
	goto L779
L779:
	;
	v2717 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v2494)
	v2719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v2721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919120, 0, 4)))
	F_my_virtual_mem_decommit(m, v2494)
	mBase = m.M
	v2723 = m.ExcPending
	if v2723 != 0 {
		goto L754
	} else {
		goto L827
	}
L780:
	;
	v2534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v2539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2534<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	if v2539 == int32(0) {
		goto L782
	} else {
		goto L783
	}
L781:
	;
	goto L779
L782:
	;
	v2695 = int32(2097152)
	v2698 = v2521 + v2695
	if base.Ui32(v2698) < base.Ui32(v2514) {
		v2520 = v2520 + v2695
		v2521 = v2698
		goto L780
	} else {
		goto L826
	}
L783:
	;
	v2545 = v2520
	goto L784
L784:
	;
	goto L786
L785:
	;
	goto L782
L786:
	;
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2545-int32(188))), 0, 4)))
	goto L790
L787:
	;
	goto L807
L789:
	;
	v2569 = v2545 - int32(164)
	v2572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2569)), 0, 4)))
	if v2572 == int32(0) {
		goto L794
	} else {
		goto L795
	}
L790:
	;
	goto L792
L792:
	;
	goto L789
L793:
	;
	goto L787
L794:
	;
	goto L793
L795:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2569)), 12, 4)))
	if v2575 == int32(0) {
		goto L794
	} else {
		goto L796
	}
L796:
	;
	v2579 = v2569 + int32(12)
	goto L797
L797:
	;
	v2583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2579)), 0, 4)))
	v2587 = base.AtomicRmwCmpxchg32(m, v2579, int32(0), v2583, v2583|int32(-2147483648))
	if v2583 != v2587 {
		goto L797
	} else {
		goto L799
	}
L798:
	;
	v2590 = v2569 + int32(8)
	goto L800
L799:
	;
	goto L798
L800:
	;
	v2594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2590)), 0, 4)))
	v2598 = base.AtomicRmwCmpxchg32(m, v2590, int32(0), v2594, v2594+int32(1))
	if v2594 != v2598 {
		goto L800
	} else {
		goto L802
	}
L801:
	;
	v2600 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2590, v2600)
	mBase = m.M
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2579)), 0, 4)))
	if v2602&v2600 == int32(0) {
		goto L794
	} else {
		goto L803
	}
L802:
	;
	goto L801
L803:
	;
	v2608 = v2602
	goto L804
L804:
	;
	F___wait(m, v2579, int32(0), v2608)
	mBase = m.M
	v2612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2579)), 0, 4)))
	if v2612&int32(2147483647) != 0 {
		v2608 = v2612
		goto L804
	} else {
		goto L806
	}
L805:
	;
	goto L794
L806:
	;
	goto L805
L807:
	;
	v2623 = v2545 - int32(116)
	v2626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2623)), 0, 4)))
	if v2626 == int32(0) {
		goto L811
	} else {
		goto L812
	}
L808:
	;
	if base.Ui32(v2521+v2539*int32(224)) <= base.Ui32(v2545) {
		goto L782
	} else {
		goto L824
	}
L810:
	;
	goto L808
L811:
	;
	goto L810
L812:
	;
	v2629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2623)), 12, 4)))
	if v2629 == int32(0) {
		goto L811
	} else {
		goto L813
	}
L813:
	;
	v2633 = v2623 + int32(12)
	goto L814
L814:
	;
	v2637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2633)), 0, 4)))
	v2641 = base.AtomicRmwCmpxchg32(m, v2633, int32(0), v2637, v2637|int32(-2147483648))
	if v2637 != v2641 {
		goto L814
	} else {
		goto L816
	}
L815:
	;
	v2644 = v2623 + int32(8)
	goto L817
L816:
	;
	goto L815
L817:
	;
	v2648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2644)), 0, 4)))
	v2652 = base.AtomicRmwCmpxchg32(m, v2644, int32(0), v2648, v2648+int32(1))
	if v2648 != v2652 {
		goto L817
	} else {
		goto L819
	}
L818:
	;
	v2654 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2644, v2654)
	mBase = m.M
	v2656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2633)), 0, 4)))
	if v2656&v2654 == int32(0) {
		goto L811
	} else {
		goto L820
	}
L819:
	;
	goto L818
L820:
	;
	v2662 = v2656
	goto L821
L821:
	;
	F___wait(m, v2633, int32(0), v2662)
	mBase = m.M
	v2666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2633)), 0, 4)))
	if v2666&int32(2147483647) != 0 {
		v2662 = v2666
		goto L821
	} else {
		goto L823
	}
L822:
	;
	goto L811
L823:
	;
	goto L822
L824:
	;
	if base.Ui32(v2545) < base.Ui32(v2514) {
		v2545 = v2545 + int32(224)
		goto L784
	} else {
		goto L825
	}
L825:
	;
	goto L785
L826:
	;
	goto L781
L827:
	;
	v2725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742024, 0, 4)))
	v2727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742020, 0, 4)))
	if v2727 == int32(0) {
		goto L829
	} else {
		goto L830
	}
L828:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 8))) = int64(0)
	v2743 = int32(18742648)
	v2746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742648, 0, 4)))
	if v2746 == int32(0) {
		goto L833
	} else {
		goto L834
	}
L829:
	;
	F_dlfree(m, v2727)
	mBase = m.M
	goto L828
L830:
	;
	v2731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2731 == int32(0) {
		goto L829
	} else {
		goto L831
	}
L831:
	;
	v2735 = F_malloc_usable_size(m, v2727)
	mBase = m.M
	v2738 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2735))
	goto L829
L832:
	;
	v2793 = int32(18742696)
	v2796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 0, 4)))
	if v2796 == int32(0) {
		goto L847
	} else {
		goto L848
	}
L833:
	;
	goto L832
L834:
	;
	v2749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742648, 12, 4)))
	if v2749 == int32(0) {
		goto L833
	} else {
		goto L835
	}
L835:
	;
	v2753 = int32(18742660)
	goto L836
L836:
	;
	v2757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742660, 0, 4)))
	v2761 = base.AtomicRmwCmpxchg32(m, v2753, int32(0), v2757, v2757|int32(-2147483648))
	if v2757 != v2761 {
		goto L836
	} else {
		goto L838
	}
L837:
	;
	v2764 = int32(18742656)
	goto L839
L838:
	;
	goto L837
L839:
	;
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742656, 0, 4)))
	v2772 = base.AtomicRmwCmpxchg32(m, v2764, int32(0), v2768, v2768+int32(1))
	if v2768 != v2772 {
		goto L839
	} else {
		goto L841
	}
L840:
	;
	v2774 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2764, v2774)
	mBase = m.M
	v2776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742660, 0, 4)))
	if v2776&v2774 == int32(0) {
		goto L833
	} else {
		goto L842
	}
L841:
	;
	goto L840
L842:
	;
	v2782 = v2776
	goto L843
L843:
	;
	F___wait(m, v2753, int32(0), v2782)
	mBase = m.M
	v2786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742660, 0, 4)))
	if v2786&int32(2147483647) != 0 {
		v2782 = v2786
		goto L843
	} else {
		goto L845
	}
L844:
	;
	goto L833
L845:
	;
	goto L844
L846:
	;
	v2843 = int32(18742600)
	v2846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
	if v2846 == int32(0) {
		goto L861
	} else {
		goto L862
	}
L847:
	;
	goto L846
L848:
	;
	v2799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 12, 4)))
	if v2799 == int32(0) {
		goto L847
	} else {
		goto L849
	}
L849:
	;
	v2803 = int32(18742708)
	goto L850
L850:
	;
	v2807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742708, 0, 4)))
	v2811 = base.AtomicRmwCmpxchg32(m, v2803, int32(0), v2807, v2807|int32(-2147483648))
	if v2807 != v2811 {
		goto L850
	} else {
		goto L852
	}
L851:
	;
	v2814 = int32(18742704)
	goto L853
L852:
	;
	goto L851
L853:
	;
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742704, 0, 4)))
	v2822 = base.AtomicRmwCmpxchg32(m, v2814, int32(0), v2818, v2818+int32(1))
	if v2818 != v2822 {
		goto L853
	} else {
		goto L855
	}
L854:
	;
	v2824 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2814, v2824)
	mBase = m.M
	v2826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742708, 0, 4)))
	if v2826&v2824 == int32(0) {
		goto L847
	} else {
		goto L856
	}
L855:
	;
	goto L854
L856:
	;
	v2832 = v2826
	goto L857
L857:
	;
	F___wait(m, v2803, int32(0), v2832)
	mBase = m.M
	v2836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742708, 0, 4)))
	if v2836&int32(2147483647) != 0 {
		v2832 = v2836
		goto L857
	} else {
		goto L859
	}
L858:
	;
	goto L847
L859:
	;
	goto L858
L860:
	;
	v2893 = int32(18742788)
	v2896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 0, 4)))
	if v2896 == int32(0) {
		goto L875
	} else {
		goto L876
	}
L861:
	;
	goto L860
L862:
	;
	v2849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
	if v2849 == int32(0) {
		goto L861
	} else {
		goto L863
	}
L863:
	;
	v2853 = int32(18742612)
	goto L864
L864:
	;
	v2857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742612, 0, 4)))
	v2861 = base.AtomicRmwCmpxchg32(m, v2853, int32(0), v2857, v2857|int32(-2147483648))
	if v2857 != v2861 {
		goto L864
	} else {
		goto L866
	}
L865:
	;
	v2864 = int32(18742608)
	goto L867
L866:
	;
	goto L865
L867:
	;
	v2868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
	v2872 = base.AtomicRmwCmpxchg32(m, v2864, int32(0), v2868, v2868+int32(1))
	if v2868 != v2872 {
		goto L867
	} else {
		goto L869
	}
L868:
	;
	v2874 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2864, v2874)
	mBase = m.M
	v2876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742612, 0, 4)))
	if v2876&v2874 == int32(0) {
		goto L861
	} else {
		goto L870
	}
L869:
	;
	goto L868
L870:
	;
	v2882 = v2876
	goto L871
L871:
	;
	F___wait(m, v2853, int32(0), v2882)
	mBase = m.M
	v2886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742612, 0, 4)))
	if v2886&int32(2147483647) != 0 {
		v2882 = v2886
		goto L871
	} else {
		goto L873
	}
L872:
	;
	goto L861
L873:
	;
	goto L872
L874:
	;
	goto L753
L875:
	;
	goto L874
L876:
	;
	v2899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742788, 12, 4)))
	if v2899 == int32(0) {
		goto L875
	} else {
		goto L877
	}
L877:
	;
	v2903 = int32(18742800)
	goto L878
L878:
	;
	v2907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742800, 0, 4)))
	v2911 = base.AtomicRmwCmpxchg32(m, v2903, int32(0), v2907, v2907|int32(-2147483648))
	if v2907 != v2911 {
		goto L878
	} else {
		goto L880
	}
L879:
	;
	v2914 = int32(18742796)
	goto L881
L880:
	;
	goto L879
L881:
	;
	v2918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742796, 0, 4)))
	v2922 = base.AtomicRmwCmpxchg32(m, v2914, int32(0), v2918, v2918+int32(1))
	if v2918 != v2922 {
		goto L881
	} else {
		goto L883
	}
L882:
	;
	v2924 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v2914, v2924)
	mBase = m.M
	v2926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742800, 0, 4)))
	if v2926&v2924 == int32(0) {
		goto L875
	} else {
		goto L884
	}
L883:
	;
	goto L882
L884:
	;
	v2932 = v2926
	goto L885
L885:
	;
	F___wait(m, v2903, int32(0), v2932)
	mBase = m.M
	v2936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742800, 0, 4)))
	if v2936&int32(2147483647) != 0 {
		v2932 = v2936
		goto L885
	} else {
		goto L887
	}
L886:
	;
	goto L875
L887:
	;
	goto L886
L888:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L889:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4))) = int32(0)
	v2982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742992, 0, 4)))
	v2984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742988, 0, 4)))
	if v2984 != 0 {
		goto L893
	} else {
		goto L894
	}
L890:
	;
	F_dlfree(m, v2965)
	mBase = m.M
	goto L889
L891:
	;
	v2969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2969 == int32(0) {
		goto L890
	} else {
		goto L892
	}
L892:
	;
	v2973 = F_malloc_usable_size(m, v2965)
	mBase = m.M
	v2976 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2973))
	goto L890
L893:
	;
	v2989 = v2982 + int32(8)
	v2990 = v2984 << (uint(int32(4)) % 32)
	goto L896
L894:
	;
	v3053 = v2982
	goto L895
L895:
	;
	if v3053 == int32(0) {
		goto L908
	} else {
		goto L909
	}
L896:
	;
	v3006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2989-int32(4))), 0, 4)))
	if v3006 == int32(0) {
		goto L899
	} else {
		goto L900
	}
L897:
	;
	v3037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742992, 0, 4)))
	v3053 = v3037
	goto L895
L898:
	;
	v3019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2989)), 0, 4)))
	if v3019 == int32(0) {
		goto L903
	} else {
		goto L904
	}
L899:
	;
	F_dlfree(m, v3006)
	mBase = m.M
	goto L898
L900:
	;
	v3010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3010 == int32(0) {
		goto L899
	} else {
		goto L901
	}
L901:
	;
	v3014 = F_malloc_usable_size(m, v3006)
	mBase = m.M
	v3017 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3014))
	goto L899
L902:
	;
	v3032 = int32(16)
	v3035 = v2990 - v3032
	if v3035 != 0 {
		v2989 = v2989 + v3032
		v2990 = v3035
		goto L896
	} else {
		goto L906
	}
L903:
	;
	F_dlfree(m, v3019)
	mBase = m.M
	goto L902
L904:
	;
	v3023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3023 == int32(0) {
		goto L903
	} else {
		goto L905
	}
L905:
	;
	v3027 = F_malloc_usable_size(m, v3019)
	mBase = m.M
	v3030 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3027))
	goto L903
L906:
	;
	goto L897
L907:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742988, 0, 8))) = int64(0)
	v3072 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18743048), int32(0), 4)))))
	if v3072 != 0 {
		goto L911
	} else {
		goto L912
	}
L908:
	;
	F_dlfree(m, v3053)
	mBase = m.M
	goto L907
L909:
	;
	v3057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3057 == int32(0) {
		goto L908
	} else {
		goto L910
	}
L910:
	;
	v3061 = F_malloc_usable_size(m, v3053)
	mBase = m.M
	v3064 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3061))
	goto L908
L911:
	;
	v3073 = v3072
	goto L914
L912:
	;
	goto L913
L913:
	;
	v3200 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18743048), int32(0), 4))), uint32(v3200))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18743052), int32(0), 4))), uint32(v3200))
	v3208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743044, 0, 4)))
	v3210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743040, 0, 4)))
	if v3210 != 0 {
		goto L939
	} else {
		goto L940
	}
L914:
	;
	v3089 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3073, int32(8), 4)))))
	v3090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3073)), 4, 4)))
	v3091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3073)), 0, 4)))
	if v3091 != 0 {
		goto L916
	} else {
		goto L917
	}
L915:
	;
	goto L913
L916:
	;
	v3098 = v3090 + int32(8)
	v3099 = v3091 << (uint(int32(4)) % 32)
	goto L919
L917:
	;
	v3159 = v3090
	goto L918
L918:
	;
	if v3159 == int32(0) {
		goto L931
	} else {
		goto L932
	}
L919:
	;
	v3113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3098-int32(4))), 0, 4)))
	if v3113 == int32(0) {
		goto L922
	} else {
		goto L923
	}
L920:
	;
	v3143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3073)), 4, 4)))
	v3159 = v3143
	goto L918
L921:
	;
	v3126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3098)), 0, 4)))
	if v3126 == int32(0) {
		goto L926
	} else {
		goto L927
	}
L922:
	;
	F_dlfree(m, v3113)
	mBase = m.M
	goto L921
L923:
	;
	v3117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3117 == int32(0) {
		goto L922
	} else {
		goto L924
	}
L924:
	;
	v3121 = F_malloc_usable_size(m, v3113)
	mBase = m.M
	v3124 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3121))
	goto L922
L925:
	;
	v3139 = int32(16)
	v3142 = v3099 - v3139
	if v3142 != 0 {
		v3098 = v3098 + v3139
		v3099 = v3142
		goto L919
	} else {
		goto L929
	}
L926:
	;
	F_dlfree(m, v3126)
	mBase = m.M
	goto L925
L927:
	;
	v3130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3130 == int32(0) {
		goto L926
	} else {
		goto L928
	}
L928:
	;
	v3134 = F_malloc_usable_size(m, v3126)
	mBase = m.M
	v3137 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3134))
	goto L926
L929:
	;
	goto L920
L930:
	;
	if v3073 == int32(0) {
		goto L935
	} else {
		goto L936
	}
L931:
	;
	F_dlfree(m, v3159)
	mBase = m.M
	goto L930
L932:
	;
	v3163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3163 == int32(0) {
		goto L931
	} else {
		goto L933
	}
L933:
	;
	v3167 = F_malloc_usable_size(m, v3159)
	mBase = m.M
	v3170 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3167))
	goto L931
L934:
	;
	if v3089 != 0 {
		v3073 = v3089
		goto L914
	} else {
		goto L938
	}
L935:
	;
	F_dlfree(m, v3073)
	mBase = m.M
	goto L934
L936:
	;
	v3175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3175 == int32(0) {
		goto L935
	} else {
		goto L937
	}
L937:
	;
	v3179 = F_malloc_usable_size(m, v3073)
	mBase = m.M
	v3182 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3179))
	goto L935
L938:
	;
	goto L915
L939:
	;
	v3217 = v3208 + int32(8)
	v3218 = v3210 << (uint(int32(4)) % 32)
	goto L942
L940:
	;
	v3279 = v3208
	goto L941
L941:
	;
	if v3279 == int32(0) {
		goto L954
	} else {
		goto L955
	}
L942:
	;
	v3232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3217-int32(4))), 0, 4)))
	if v3232 == int32(0) {
		goto L945
	} else {
		goto L946
	}
L943:
	;
	v3263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743044, 0, 4)))
	v3279 = v3263
	goto L941
L944:
	;
	v3245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3217)), 0, 4)))
	if v3245 == int32(0) {
		goto L949
	} else {
		goto L950
	}
L945:
	;
	F_dlfree(m, v3232)
	mBase = m.M
	goto L944
L946:
	;
	v3236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3236 == int32(0) {
		goto L945
	} else {
		goto L947
	}
L947:
	;
	v3240 = F_malloc_usable_size(m, v3232)
	mBase = m.M
	v3243 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3240))
	goto L945
L948:
	;
	v3258 = int32(16)
	v3261 = v3218 - v3258
	if v3261 != 0 {
		v3217 = v3217 + v3258
		v3218 = v3261
		goto L942
	} else {
		goto L952
	}
L949:
	;
	F_dlfree(m, v3245)
	mBase = m.M
	goto L948
L950:
	;
	v3249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3249 == int32(0) {
		goto L949
	} else {
		goto L951
	}
L951:
	;
	v3253 = F_malloc_usable_size(m, v3245)
	mBase = m.M
	v3256 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3253))
	goto L949
L952:
	;
	goto L943
L953:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18743040, 0, 8))) = int64(0)
	goto L957
L954:
	;
	F_dlfree(m, v3279)
	mBase = m.M
	goto L953
L955:
	;
	v3283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3283 == int32(0) {
		goto L954
	} else {
		goto L956
	}
L956:
	;
	v3287 = F_malloc_usable_size(m, v3279)
	mBase = m.M
	v3290 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3287))
	goto L954
L957:
	;
	v3298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743056, 0, 4)))
	goto L961
L958:
	;
	v3306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
	if v3306 == int32(0) {
		goto L965
	} else {
		goto L966
	}
L960:
	;
	goto L958
L961:
	;
	goto L963
L963:
	;
	goto L960
L964:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4))) = int32(0)
	goto L751
L965:
	;
	F_dlfree(m, v3306)
	mBase = m.M
	goto L964
L966:
	;
	v3310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3310 == int32(0) {
		goto L965
	} else {
		goto L967
	}
L967:
	;
	v3314 = F_malloc_usable_size(m, v3306)
	mBase = m.M
	v3317 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3314))
	goto L965
L968:
	;
	v3341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550062, 0, 1))))
	if v3341 == int32(1) {
		goto L969
	} else {
		goto L970
	}
L969:
	;
	v3345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	if v3345 != 0 {
		goto L972
	} else {
		goto L973
	}
L970:
	;
	goto L971
L971:
	;
	F__ZN13SysTablespace8shutdownEv(m, int32(27550016))
	mBase = m.M
	v3353 = m.ExcPending
	if v3353 != 0 {
		goto L1
	} else {
		goto L977
	}
L972:
	;
	F__ZN11fil_space_t5closeEv(m, v3345)
	mBase = m.M
	v3347 = m.ExcPending
	if v3347 != 0 {
		goto L1
	} else {
		goto L975
	}
L973:
	;
	goto L974
L974:
	;
	F__ZN10Tablespace12delete_filesEv(m)
	mBase = m.M
	v3349 = m.ExcPending
	if v3349 != 0 {
		goto L1
	} else {
		goto L976
	}
L975:
	;
	goto L974
L976:
	;
	goto L971
L977:
	;
	v3356 = int32(-8192)
	v3365 = int32(0)
	goto L978
L978:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v3374 = int32(0)
	v3375 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3356+int32(27662400), int32(0), 4)))))
	v3379 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3356+int32(27662464), int32(0), 4)))))
	v3383 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3356+int32(27662528), int32(0), 4)))))
	v3387 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3356+int32(27662592), int32(0), 4)))))
	v3391 = v3387 + (v3383 + (v3379 + (v3375 + v3365)))
	v3393 = v3356 + int32(256)
	if v3393 != 0 {
		v3356 = v3393
		v3365 = v3391
		goto L978
	} else {
		goto L980
	}
L979:
	;
	if v3391 != 0 {
		goto L981
	} else {
		goto L982
	}
L980:
	;
	goto L979
L981:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v3391
	F__Z17sql_print_warningPKcz(m, int32(8424687), v18+int32(16))
	mBase = m.M
	v3399 = m.ExcPending
	if v3399 != 0 {
		goto L1
	} else {
		goto L984
	}
L982:
	;
	goto L983
L983:
	;
	if v22 == int64(0) {
		goto L985
	} else {
		goto L986
	}
L984:
	;
	goto L983
L985:
	;
	v3421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	if v3421 != 0 {
		goto L990
	} else {
		goto L991
	}
L986:
	;
	v3403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v3403&int32(1) == int32(0) {
		goto L985
	} else {
		goto L987
	}
L987:
	;
	v3409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744968, 0, 4)))
	if v3409 == int32(0) {
		goto L985
	} else {
		goto L988
	}
L988:
	;
	v3414 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v3414
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v22
	F__Z21sql_print_informationPKcz(m, int32(8426500), v18)
	mBase = m.M
	v3419 = m.ExcPending
	if v3419 != 0 {
		goto L1
	} else {
		goto L989
	}
L989:
	;
	goto L985
L990:
	;
	v3422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3421)), 0, 4)))
	v3423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3422)), 28, 4)))
	m.T0[v3423].(func(*base.Module, int32))(m, v3421)
	mBase = m.M
	v3425 = m.ExcPending
	if v3425 != 0 {
		goto L1
	} else {
		goto L993
	}
L991:
	;
	goto L992
L992:
	;
	v3427 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4))) = v3427
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))) = uint8(v3427)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746576, 0, 1))) = uint8(v3427)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746577, 0, 1))) = uint8(v3427)
	m.G0 = v18 + int32(32)
	return
L993:
	;
	goto L992
}
func F__Z15key_cmp_if_sameP5TABLEPKhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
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
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l1 + l3
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+l2*int32(120))), 72, 4)))
	v17 = l1
	v19 = v15
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(16))), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(27))), 0, 1))))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v159 = v151 + v152
	if base.Ui32(v159) < base.Ui32(v10) {
		v17 = v159
		v19 = v19 + int32(28)
		goto L4
	} else {
		goto L46
	}
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(8))), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v35)), 0, 1))))
	if v31 != base.B2i32(v37&v30 != int32(0)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v48 = v17
	v49 = v27
	goto L9
L9:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(25))), 0, 1))))
	if v53&int32(8) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	if v31 != 0 {
		v151 = v17
		v152 = v27
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v44 = int32(1)
	v48 = v17 + v44
	v49 = v27 - v44
	goto L9
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(12))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 288, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v58, v48, v61)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v72 = v10 - v48
	if base.Ui32(v72) < base.Ui32(v49) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	return int32(0)
L18:
	;
	if v64 == int32(0) {
		v151 = v48
		v152 = v49
		goto L6
	} else {
		goto L19
	}
L19:
	;
	return int32(1)
L20:
	;
	v74 = v72
	goto L22
L21:
	;
	v74 = v49
	goto L22
L22:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(20))), 0, 1))))
	if v77&int32(123) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 444, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L17
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4)))
	v120 = int32(0)
	if v74 == v120 {
		v144 = v120
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(4))), 0, 4)))
	v91 = v87 + v90
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(12))), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4)))
	v96 = base.I32_div_u_s(v94, v95)
	if base.Ui32(v96) < base.Ui32(v74) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 104, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32, int32, int32, int32) int32)(m, v85, v91, v74+v91, v96)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L17
	} else {
		goto L30
	}
L28:
	;
	v106 = v96
	goto L29
L29:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 108, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v85, v48, v74, v91, v106)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L17
	} else {
		goto L34
	}
L30:
	;
	if base.Ui32(v101) < base.Ui32(v74) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v104 = v101
	goto L33
L32:
	;
	v104 = v74
	goto L33
L33:
	;
	v106 = v104
	goto L29
L34:
	;
	if v109 == int32(0) {
		v151 = v48
		v152 = v49
		goto L6
	} else {
		goto L35
	}
L35:
	;
	return int32(1)
L36:
	;
	if v144 == int32(0) {
		v151 = v48
		v152 = v49
		goto L6
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v125 = v48
	v126 = v115 + v118
	v127 = v74
	goto L39
L39:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v131 == v132 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v144 = v131 - v132
	goto L37
L41:
	;
	v134 = int32(1)
	v139 = v127 - v134
	if v139 != 0 {
		v125 = v125 + v134
		v126 = v126 + v134
		v127 = v139
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v144 = v120
	goto L37
L45:
	;
	return int32(1)
L46:
	;
	goto L5
}
func F__Z15log_decrypt_mtrPhPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	v7 = m.G0
	v9 = v7 - int32(688)
	m.G0 = v9
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 684, 4)))
	v99 = F__ZN9log_crypt6appendEPhm(m, v9+int32(16), v64, v98)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L20
	} else {
		goto L22
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752088, 0, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, int32(1), v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		v87 = v9
		goto L5
	} else {
		goto L6
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v87
	F__ZSt9terminatev(m)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L20
	} else {
		goto L21
	}
L6:
	;
	v18 = int32(15)
	v22 = v9 - (v16+v18)&int32(-16)
	m.G0 = v22
	base.MemoryFill(m, v9+int32(528), int32(0), int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 656, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v32
	v35 = v9 + int32(684)
	v38 = l0 + int32(1)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v41 = v39 & v18
	if v41 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v65 = v64 - l0
	if v65 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v41
	v64 = v38
	goto L7
L9:
	;
	goto L10
L10:
	;
	v43 = F__ZL18mlog_decode_varintPKh(m, v38)
	mBase = m.M
	v44 = int32(-1)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v45 == int32(255) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v55 = v44
	goto L13
L12:
	;
	v55 = base.I32_clz((v45^v44)<<(uint(int32(24))%32)) + int32(1)
	goto L13
L13:
	;
	v57 = v55 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v43 - v57 + int32(15)
	v64 = v57 + v38
	goto L7
L14:
	;
	base.MemoryCopy(m, v9+int32(8), l0, v65)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v70 = int32(16)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752092, 0, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v22, int32(27550104), v70, v9, v70, int32(2), int32(1), v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		v87 = v22
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v78 == int32(0) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876229), int32(8702310), int32(622))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		v87 = v22
		goto L5
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	return
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	if base.Ui32(v99) < base.Ui32(l1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v105 = v99
	goto L26
L24:
	;
	goto L25
L25:
	;
	F__ZN9log_crypt6finishEv(m, v9+int32(16))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L20
	} else {
		goto L37
	}
L26:
	;
	v111 = v9 + int32(684)
	v114 = v105 + int32(1)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v117 = v115 & int32(15)
	if v117 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 684, 4)))
	v142 = F__ZN9log_crypt6appendEPhm(m, v9+int32(16), v140, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L20
	} else {
		goto L35
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v117
	v140 = v114
	goto L28
L30:
	;
	goto L31
L31:
	;
	v119 = F__ZL18mlog_decode_varintPKh(m, v114)
	mBase = m.M
	v120 = int32(-1)
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v121 == int32(255) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v131 = v120
	goto L34
L33:
	;
	v131 = base.I32_clz((v121^v120)<<(uint(int32(24))%32)) + int32(1)
	goto L34
L34:
	;
	v133 = v131 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v119 - v133 + int32(15)
	v140 = v133 + v114
	goto L28
L35:
	;
	if base.Ui32(v142) < base.Ui32(l1) {
		v105 = v142
		goto L26
	} else {
		goto L36
	}
L36:
	;
	goto L27
L37:
	;
	m.G0 = v9 + int32(688)
	return
}
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	if l2 == v4 {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
		v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
			v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				switch v50 {
				case 0:
					v52 = m.G1
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(372))), 0, 4)))
					v57 = F_thd_alloc(m, v55, int32(64))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v57 == int32(0) {
							v173 = v4
							return v173
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = l1
							v145 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v145)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16772740)
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2152, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = int32(18521900)
							v153, v153__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v57, int32(20), v153, v153__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 2))) = uint16(v145)
							if base.Ui32(v150) < base.Ui32(v149) {
								v159 = v150
							} else {
								v159 = v149
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v159
							v163 = F__ZN13Binary_string10real_allocEm(m, v57+int32(20), v159)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = int32(18521900)
								base.Simd_p_v128_store(m, v57, int32(44), v6, v6__h)
								v169 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 2))) = uint16(v169)
								return v57
							}
						}
					}
				case 1:
					v96 = m.G1
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(372))), 0, 4)))
					v101 = F_thd_alloc(m, v99, int32(24))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v101 == int32(0) {
							v173 = v4
							return v173
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = l1
							v112 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v112)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16772816)
							return v101
						}
					}
				case 2:
					v119 = m.G1
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(372))), 0, 4)))
					v124 = F_thd_alloc(m, v122, int32(24))
					mBase = m.M
					v125 = m.ExcPending
					if v125 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v124 == int32(0) {
							v173 = v4
							return v173
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = l1
							v135 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 1))) = uint8(v135)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(16772904)
							return v124
						}
					}
				default:
					v173 = v4
					return v173
				case 4:
					v65 = m.G1
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
					v70 = F_thd_alloc(m, v68, int32(68))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v70 == int32(0) {
							v173 = v4
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = l1
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v81)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16772764)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v81)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 8))) = int64(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4))) = v70 + int32(32)
							v173 = v70
						}
						return v173
					}
				}
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v12)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 != 0 {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
						v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							switch v50 {
							case 0:
								v52 = m.G1
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(372))), 0, 4)))
								v57 = F_thd_alloc(m, v55, int32(64))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v57 == int32(0) {
										v173 = v4
										return v173
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = l1
										v145 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v145)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16772740)
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2152, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = int32(18521900)
										v153, v153__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v57, int32(20), v153, v153__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 2))) = uint16(v145)
										if base.Ui32(v150) < base.Ui32(v149) {
											v159 = v150
										} else {
											v159 = v149
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v159
										v163 = F__ZN13Binary_string10real_allocEm(m, v57+int32(20), v159)
										mBase = m.M
										v164 = m.ExcPending
										if v164 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = int32(18521900)
											base.Simd_p_v128_store(m, v57, int32(44), v6, v6__h)
											v169 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 2))) = uint16(v169)
											return v57
										}
									}
								}
							case 1:
								v96 = m.G1
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(372))), 0, 4)))
								v101 = F_thd_alloc(m, v99, int32(24))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v101 == int32(0) {
										v173 = v4
										return v173
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = l1
										v112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v112)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16772816)
										return v101
									}
								}
							case 2:
								v119 = m.G1
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(372))), 0, 4)))
								v124 = F_thd_alloc(m, v122, int32(24))
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v124 == int32(0) {
										v173 = v4
										return v173
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = l1
										v135 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 1))) = uint8(v135)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(16772904)
										return v124
									}
								}
							default:
								v173 = v4
								return v173
							case 4:
								v65 = m.G1
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
								v70 = F_thd_alloc(m, v68, int32(68))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v70 == int32(0) {
										v173 = v4
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = l1
										v81 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v81)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = v81
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4))) = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16772764)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v81)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 8))) = int64(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4))) = v70 + int32(32)
										v173 = v70
									}
									return v173
								}
							}
						}
					}
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 396, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4)))
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 1))))
						if v25&int32(16) != 0 {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
								v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									switch v50 {
									case 0:
										v52 = m.G1
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(372))), 0, 4)))
										v57 = F_thd_alloc(m, v55, int32(64))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v57 == int32(0) {
												v173 = v4
												return v173
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = l1
												v145 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v145)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(16772740)
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2152, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = int32(18521900)
												v153, v153__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v57, int32(20), v153, v153__h)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 2))) = uint16(v145)
												if base.Ui32(v150) < base.Ui32(v149) {
													v159 = v150
												} else {
													v159 = v149
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v159
												v163 = F__ZN13Binary_string10real_allocEm(m, v57+int32(20), v159)
												mBase = m.M
												v164 = m.ExcPending
												if v164 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4))) = int32(18521900)
													base.Simd_p_v128_store(m, v57, int32(44), v6, v6__h)
													v169 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 2))) = uint16(v169)
													return v57
												}
											}
										}
									case 1:
										v96 = m.G1
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(372))), 0, 4)))
										v101 = F_thd_alloc(m, v99, int32(24))
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v101 == int32(0) {
												v173 = v4
												return v173
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = l1
												v112 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v112)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16772816)
												return v101
											}
										}
									case 2:
										v119 = m.G1
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(372))), 0, 4)))
										v124 = F_thd_alloc(m, v122, int32(24))
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v124 == int32(0) {
												v173 = v4
												return v173
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = l1
												v135 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 1))) = uint8(v135)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(16772904)
												return v124
											}
										}
									default:
										v173 = v4
										return v173
									case 4:
										v65 = m.G1
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
										v70 = F_thd_alloc(m, v68, int32(68))
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v77 = m.ExcPending
											if v77 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v70 == int32(0) {
												v173 = v4
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = l1
												v81 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v81)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = v81
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4))) = int32(9)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16772764)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v81)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 8))) = int64(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4))) = v70 + int32(32)
												v173 = v70
											}
											return v173
										}
									}
								}
							}
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 396, 4)))
							v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v35 = F_alloc_root(m, v33, int32(20))
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v35 == int32(0) {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v32
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16772960)
										v182 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))) = uint8(v182)
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 152, 4)))
										v186 = m.T0[v185].(func(*base.Module, int32) int32)(m, v32)
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v186
											v189 = F_thd_calloc(m, l0, v186)
											mBase = m.M
											v190 = m.ExcPending
											if v190 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v189
												return v35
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
func F__Z15next_linear_tabP4JOINP13st_join_table20enum_with_bush_roots(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	if l2 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		if v11 == int32(0) {
			v18 = l1
			v19 = int32(0)
			v21 = v18 + int32(824)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
			if v25 != 0 {
				v26 = v23
			} else {
				v26 = v19
			}
			v27 = int32(824)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if base.Ui32(v22+v26*v27+v30*v27) <= base.Ui32(v21) {
				v43 = v19
				return v43
			} else {
				if l2 != int32(1) {
					return v21
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 896, 4)))
					if v38 == int32(0) {
						v43 = v21
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v43 = v41
					}
					return v43
				}
			}
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 1))))
			if v14 != 0 {
				v18 = v11
				v19 = int32(0)
				v21 = v18 + int32(824)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
				if v25 != 0 {
					v26 = v23
				} else {
					v26 = v19
				}
				v27 = int32(824)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if base.Ui32(v22+v26*v27+v30*v27) <= base.Ui32(v21) {
					v43 = v19
					return v43
				} else {
					if l2 != int32(1) {
						return v21
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 896, 4)))
						if v38 == int32(0) {
							v43 = v21
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v43 = v41
						}
						return v43
					}
				}
			} else {
				return l1 + int32(824)
			}
		}
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
		if v5 == int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
			if v11 == int32(0) {
				v18 = l1
				v19 = int32(0)
				v21 = v18 + int32(824)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
				if v25 != 0 {
					v26 = v23
				} else {
					v26 = v19
				}
				v27 = int32(824)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if base.Ui32(v22+v26*v27+v30*v27) <= base.Ui32(v21) {
					v43 = v19
					return v43
				} else {
					if l2 != int32(1) {
						return v21
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 896, 4)))
						if v38 == int32(0) {
							v43 = v21
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v43 = v41
						}
						return v43
					}
				}
			} else {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 1))))
				if v14 != 0 {
					v18 = v11
					v19 = int32(0)
					v21 = v18 + int32(824)
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
					if v25 != 0 {
						v26 = v23
					} else {
						v26 = v19
					}
					v27 = int32(824)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					if base.Ui32(v22+v26*v27+v30*v27) <= base.Ui32(v21) {
						v43 = v19
						return v43
					} else {
						if l2 != int32(1) {
							return v21
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 896, 4)))
							if v38 == int32(0) {
								v43 = v21
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								v43 = v41
							}
							return v43
						}
					}
				} else {
					return l1 + int32(824)
				}
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			return v8
		}
	}
}
func F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v4 = F___pthread_mutex_lock(m, int32(27478212))
	mBase = m.M
	v5 = F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
			v12 = F___pthread_mutex_unlock(m, int32(27478212))
			mBase = m.M
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
			v17 = F___pthread_mutex_unlock(m, int32(27478212))
			mBase = m.M
			return base.B2i32(v15 == int32(8))
		}
	}
}
func F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
func F__Z15sp_cache_removePP8sp_cachePP7sp_head(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = F_my_hash_delete(m, v3, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		return
	}
}
func F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v14 != 0 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16259480)
	if v109 != 0 {
		goto L44
	} else {
		goto L45
	}
L2:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16259480)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v59
	if v59 == v55 {
		v109 = v44
		goto L1
	} else {
		goto L16
	}
L3:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v51)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
	v109 = v50
	goto L1
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	if v45 == int32(0) {
		goto L2
	} else {
		goto L15
	}
L5:
	;
	if v37 == int32(0) {
		v50 = v39
		goto L3
	} else {
		goto L14
	}
L6:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16259480)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v29
	if v29 == v25 {
		v42 = v14
		v44 = int32(0)
		goto L4
	} else {
		goto L11
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v15 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v18 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v18)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16259480)
	v37 = v14
	v39 = v18
	goto L5
L10:
	;
	goto L9
L11:
	;
	F__ZN11Json_writer12start_objectEv(m, v29)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	v37 = v36
	v39 = v29
	goto L5
L14:
	;
	v42 = v37
	v44 = v39
	goto L4
L15:
	;
	v50 = v44
	goto L3
L16:
	;
	goto L17
L17:
	;
	if l2 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L39
L19:
	;
	v90 = int32(m.ExcTag)
	v91 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v96 = F__ZN18Json_writer_objectD2Ev(m, v12+int32(16))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L12
	} else {
		goto L38
	}
L20:
	;
	v64 = F__ZN11Json_writer10add_memberEPKc(m, v59, l2)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	F__ZN11Json_writer12start_objectEv(m, v59)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L19
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L25
L25:
	;
	v69 = F__ZN11Json_writer10add_memberEPKc(m, v59, int32(8549550))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L18
L27:
	;
	v83 = int32(m.ExcTag)
	v84 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v87 = F__ZN18Json_writer_objectD2Ev(m, v12)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L19
	} else {
		goto L37
	}
L28:
	;
	F__ZN11Json_writer7add_strEPKc(m, v59, l1)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if l4 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v74 = F__ZN11Json_writer10add_memberEPKc(m, v59, int32(8541833))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v79 = F__ZN11Json_writer10add_memberEPKc(m, v59, int32(8549224))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L35
	}
L33:
	;
	F__ZN11Json_writer7add_strEPKc(m, v59, l4)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	F__ZN11Json_writer7add_strEP4Item(m, v59, l3)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	goto L26
L37:
	;
	{
		m.ExcTag = uint32(v83)
		m.ExcVals[0] = uint64(v84)
		m.ExcPending = 1
	}
	goto L19
L38:
	;
	{
		m.ExcTag = uint32(v90)
		m.ExcVals[0] = uint64(v91)
		m.ExcPending = 1
	}
	goto L12
L39:
	;
	F__ZN11Json_writer10end_objectEv(m, v59)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v109 = v44
	goto L1
L41:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L12
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	goto L47
L45:
	;
	goto L46
L46:
	;
	m.G0 = v12 + int32(32)
	return
L47:
	;
	F__ZN11Json_writer10end_objectEv(m, v109)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L12
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z15trx_undo_assignP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1532, 4)))
	if v13 != 0 {
		v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 4)))
		v25 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v15|v18<<(uint(int64(32))%64), int32(2), v22, int32(10), l0, l1)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 == int32(0) {
				v156 = int32(0)
				return v156
			} else {
				v35 = base.AtomicLoad32_16u(m, v25, int32(30))
				if v35 == int32(0) {
					v40 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
					base.AtomicStore32_16(m, v25, int32(30), v40)
				} else {
				}
				v44 = base.AtomicLoad32_16u(m, v25, int32(178))
				if v44&int32(16) != 0 {
				} else {
					v49 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
					if v49 != 0 {
						v51 = base.AtomicLoad32_16u(m, v25, int32(30))
						if v51 == int32(0) {
						} else {
							v56 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
							if base.Ui32((v56-v51)&int32(65535)) <= base.Ui32(v49) {
							} else {
								v64 = base.AtomicRmwOr32_16u(m, v25, int32(178), int32(16))
							}
						}
					} else {
						v64 = base.AtomicRmwOr32_16u(m, v25, int32(178), int32(16))
					}
				}
				return v25
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1528, 4)))
		v74 = v72 + int32(4)
		v76 = int32(0)
		v80 = base.AtomicRmwCmpxchg32(m, v74, v76, v76, int32(2147483647))
		v86 = v12 + int32(1532)
		if v80 != 0 {
			F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v74)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return int32(0)
			} else {
				v89 = F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m, l0, l1, v72, v86)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return int32(0)
				} else {
					if v89 != 0 {
						v94 = v89
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
						v97 = v95 + v96
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(0)
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v100
						if v100 != 0 {
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v102)), 0, 4))) = v95
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4))) = v95
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4)))
						if v106 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4))) = v95
						} else {
						}
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4))) = v110 + int32(1)
						v116 = v94
						for {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v129 = int32(1)
							v133 = v128 & int32(2147483647)
							if v133 != v129 {
								v136 = v128 - v129
							} else {
								v136 = int32(0)
							}
							if v133 != int32(2147483647) {
								v140 = v136
							} else {
								v140 = int32(0)
							}
							v142 = base.AtomicRmwCmpxchg32(m, v74, int32(0), v128, v140)
							if v142 != v128 {
								continue
							} else {
								break
							}
							break
						}
						if v140 != 0 {
						} else {
							v144 = int32(0)
							if base.B2i32(v127 == v144)&base.B2i32(v144 <= v128) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v74, v133)
								mBase = m.M
							}
						}
						v156 = v116
						return v156
					} else {
						v91 = F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m, l0, l1, v72, v86)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							if v91 != 0 {
								v94 = v91
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
								v97 = v95 + v96
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(0)
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v100
								if v100 != 0 {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v102)), 0, 4))) = v95
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4))) = v95
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4)))
								if v106 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4))) = v95
								} else {
								}
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4))) = v110 + int32(1)
								v116 = v94
							} else {
								v116 = int32(0)
							}
							for {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v129 = int32(1)
								v133 = v128 & int32(2147483647)
								if v133 != v129 {
									v136 = v128 - v129
								} else {
									v136 = int32(0)
								}
								if v133 != int32(2147483647) {
									v140 = v136
								} else {
									v140 = int32(0)
								}
								v142 = base.AtomicRmwCmpxchg32(m, v74, int32(0), v128, v140)
								if v142 != v128 {
									continue
								} else {
									break
								}
								break
							}
							if v140 != 0 {
							} else {
								v144 = int32(0)
								if base.B2i32(v127 == v144)&base.B2i32(v144 <= v128) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v74, v133)
									mBase = m.M
								}
							}
							v156 = v116
							return v156
						}
					}
				}
			}
		} else {
			v89 = F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m, l0, l1, v72, v86)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return int32(0)
			} else {
				if v89 != 0 {
					v94 = v89
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
					v97 = v95 + v96
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(0)
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v100
					if v100 != 0 {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v102)), 0, 4))) = v95
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4))) = v95
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4)))
					if v106 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4))) = v95
					} else {
					}
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4))) = v110 + int32(1)
					v116 = v94
					for {
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						v129 = int32(1)
						v133 = v128 & int32(2147483647)
						if v133 != v129 {
							v136 = v128 - v129
						} else {
							v136 = int32(0)
						}
						if v133 != int32(2147483647) {
							v140 = v136
						} else {
							v140 = int32(0)
						}
						v142 = base.AtomicRmwCmpxchg32(m, v74, int32(0), v128, v140)
						if v142 != v128 {
							continue
						} else {
							break
						}
						break
					}
					if v140 != 0 {
					} else {
						v144 = int32(0)
						if base.B2i32(v127 == v144)&base.B2i32(v144 <= v128) != 0 {
						} else {
							F___wasilibc_futex_wake_wasix(m, v74, v133)
							mBase = m.M
						}
					}
					v156 = v116
					return v156
				} else {
					v91 = F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m, l0, l1, v72, v86)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						if v91 != 0 {
							v94 = v91
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
							v97 = v95 + v96
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(0)
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v100
							if v100 != 0 {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v102)), 0, 4))) = v95
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 68, 4))) = v95
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4)))
							if v106 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 4))) = v95
							} else {
							}
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4))) = v110 + int32(1)
							v116 = v94
						} else {
							v116 = int32(0)
						}
						for {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v129 = int32(1)
							v133 = v128 & int32(2147483647)
							if v133 != v129 {
								v136 = v128 - v129
							} else {
								v136 = int32(0)
							}
							if v133 != int32(2147483647) {
								v140 = v136
							} else {
								v140 = int32(0)
							}
							v142 = base.AtomicRmwCmpxchg32(m, v74, int32(0), v128, v140)
							if v142 != v128 {
								continue
							} else {
								break
							}
							break
						}
						if v140 != 0 {
						} else {
							v144 = int32(0)
							if base.B2i32(v127 == v144)&base.B2i32(v144 <= v128) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v74, v133)
								mBase = m.M
							}
						}
						v156 = v116
						return v156
					}
				}
			}
		}
	}
}
func F__Z15use_trans_cachePK3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v4 = int32(1)
	if l1 != 0 {
		v35 = v4
		return v35
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6<<(uint(int32(5))%32))), 7552, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
		if v11 == int32(2) {
			return int32(0)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2455, 1))))
			if v16 != 0 {
				return int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
				if v19 != 0 {
					v35 = v4
				} else {
					v21 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 4))))
					v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 272, 8)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 312, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 304, 4)))
					if v21 == v22+base.I64_extend_i32_s(v23-v24) {
						v35 = int32(0)
					} else {
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 500, 1))))
						v35 = base.B2i32(v29&int32(10) != int32(0))
					}
				}
				return v35
			}
		}
	}
}
