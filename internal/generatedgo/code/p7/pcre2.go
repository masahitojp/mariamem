package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_ckd_smul_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	v7 = int32(1)
	v10 = base.I64_extend_i32_s(l1) * base.I64_extend_i32_s(l2)
	v11 = int64(31)
	v14 = v10 << (uint(v11) % 64) >> (uint(v11) % 64)
	if v14 != v10 {
		v20 = v7
	} else {
		if v14 < int64(0) {
			v20 = v7
		} else {
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v14)
			v20 = int32(0)
		}
	}
	return v20
}
func F__pcre2_extuni_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v78 int32
	_ = v78
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v140 int32
	_ = v140
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v209 int32
	_ = v209
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v289 int32
	_ = v289
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v381 int32
	_ = v381
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	if base.Ui32(l3) <= base.Ui32(l1) {
		v506 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v506
L2:
	;
	v17 = base.I32_div_s(l0, int32(128))
	v18 = int32(1)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(v18)%32)+int32(16104128))), 0, 2))))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(8))%32)+int32(16121536)+(l0-v17<<(uint(int32(7))%32))<<(uint(v18)%32))), 0, 2))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33*int32(12)+int32(16085360))), 2, 1))))
	v41 = l1
	v45 = int32(0)
	v49 = v38
	goto L3
L3:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if l4 == int32(0) {
		v161 = v54
		v166 = int32(1)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v506 = v503
	goto L1
L5:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(2))%32))), 16073744, 4)))
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v161)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v181 = int32(1)
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(int32(8))%32)+int32(16121536)+v161&int32(127)<<(uint(v181)%32))), 0, 2))))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184*int32(12)+int32(16085360))), 2, 1))))
	if int32(base.Ui32(v169)>>(uint(v189)%32))&v181 == int32(0) {
		v506 = v41
		goto L1
	} else {
		goto L20
	}
L6:
	;
	if base.Ui32(v54) < base.Ui32(int32(192)) {
		v161 = v54
		v166 = int32(1)
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v63 = v61 & int32(63)
	if v54&int32(32) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v161 = v54<<(uint(int32(6))%32)&int32(1984) | v63
	v166 = int32(2)
	goto L5
L9:
	;
	goto L10
L10:
	;
	if v54&int32(16) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v161 = v78&int32(63) | (v54<<(uint(int32(12))%32)&int32(61440) | v63<<(uint(int32(6))%32))
	v166 = int32(3)
	goto L5
L12:
	;
	goto L13
L13:
	;
	if v54&int32(8) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3, 1))))
	v95 = int32(63)
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v161 = v94&v95 | (v54<<(uint(int32(18))%32)&int32(1835008) | v63<<(uint(int32(12))%32) | v104&v95<<(uint(int32(6))%32))
	v166 = int32(4)
	goto L5
L15:
	;
	goto L16
L16:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 1))))
	v113 = int32(63)
	v114 = v112 & v113
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3, 1))))
	v117 = v115 & v113
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v120 = v118 & v113
	if v54&int32(4) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v161 = v54<<(uint(int32(24))%32)&int32(50331648) | v63<<(uint(int32(18))%32) | v120<<(uint(int32(12))%32) | v117<<(uint(int32(6))%32) | v114
	v166 = int32(5)
	goto L5
L18:
	;
	goto L19
L19:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5, 1))))
	v156 = int32(6)
	v161 = v140&int32(63) | (v54<<(uint(int32(30))%32)&int32(1073741824) | v63<<(uint(int32(24))%32) | v120<<(uint(int32(18))%32) | v117<<(uint(int32(12))%32) | v114<<(uint(v156)%32))
	v166 = v156
	goto L5
L20:
	;
	if (base.B2i32(v49 != int32(13))|base.B2i32(v189 != int32(14))|v45)&int32(1) == int32(0) {
		v506 = v41
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v49 != int32(11) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v493 = int32(14)
	v494 = base.B2i32(v49 == v493)
	if v49 == v493 {
		goto L60
	} else {
		goto L61
	}
L23:
	;
	if v189 != int32(11) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if l4 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v468&int32(1) != 0 {
		v506 = v41
		goto L1
	} else {
		goto L59
	}
L26:
	;
	v209 = v41
	goto L29
L27:
	;
	goto L28
L28:
	;
	v413 = v41 - int32(1)
	if base.Ui32(v413) <= base.Ui32(l2) {
		goto L22
	} else {
		goto L54
	}
L29:
	;
	v224 = v209 - int32(1)
	v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v225 < int32(-64) {
		v209 = v224
		goto L29
	} else {
		goto L31
	}
L30:
	;
	if base.Ui32(v224) <= base.Ui32(l2) {
		goto L22
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v230 = v224
	v237 = int32(0)
	goto L33
L33:
	;
	v246 = v230 - int32(1)
	goto L35
L34:
	;
	v468 = v408
	goto L25
L35:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	v262 = v246 - int32(1)
	if v260&int32(192) == int32(128) {
		v246 = v262
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(v260) < base.Ui32(int32(192)) {
		v381 = v260
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v381)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389<<(uint(int32(8))%32)+int32(16121536)+v381&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399*int32(12)+int32(16085360))), 2, 1))))
	if v404 != int32(11) {
		v468 = v237
		goto L25
	} else {
		goto L52
	}
L39:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(2))), 0, 1))))
	v273 = v271 & int32(63)
	if v260&int32(32) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v381 = v260<<(uint(int32(6))%32)&int32(1984) | v273
	goto L38
L41:
	;
	goto L42
L42:
	;
	if v260&int32(16) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(3))), 0, 1))))
	v381 = v289&int32(63) | (v260<<(uint(int32(12))%32)&int32(61440) | v273<<(uint(int32(6))%32))
	goto L38
L44:
	;
	goto L45
L45:
	;
	if v260&int32(8) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(4))), 0, 1))))
	v307 = int32(63)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(3))), 0, 1))))
	v381 = v306&v307 | (v260<<(uint(int32(18))%32)&int32(1835008) | v273<<(uint(int32(12))%32) | v318&v307<<(uint(int32(6))%32))
	goto L38
L47:
	;
	goto L48
L48:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(5))), 0, 1))))
	v328 = int32(63)
	v329 = v327 & v328
	v330 = int32(4)
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v330)), 0, 1))))
	v334 = v332 & v328
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(3))), 0, 1))))
	v339 = v337 & v328
	if v260&v330 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v381 = v260<<(uint(int32(24))%32)&int32(50331648) | v273<<(uint(int32(18))%32) | v339<<(uint(int32(12))%32) | v334<<(uint(int32(6))%32) | v329
	goto L38
L50:
	;
	goto L51
L51:
	;
	v358 = int32(6)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v358)), 0, 1))))
	v381 = v360&int32(63) | (v260<<(uint(int32(30))%32)&int32(1073741824) | v273<<(uint(int32(24))%32) | v339<<(uint(int32(18))%32) | v334<<(uint(int32(12))%32) | v329<<(uint(v358)%32))
	goto L38
L52:
	;
	v407 = int32(1)
	v408 = v237 + v407
	v410 = v262 + v407
	if base.Ui32(l2) < base.Ui32(v410) {
		v230 = v410
		v237 = v408
		goto L33
	} else {
		goto L53
	}
L53:
	;
	goto L34
L54:
	;
	v417 = v413 - l2
	v419 = v41 - int32(2)
	v426 = int32(0)
	goto L55
L55:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
	v438 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v433)>>(uint(int32(6))%32))&int32(2))), 16104128, 2))))
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438<<(uint(int32(8))%32)+int32(16121536)+v433&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448*int32(12)+int32(16085360))), 2, 1))))
	if v453 != int32(11) {
		v468 = v426
		goto L25
	} else {
		goto L57
	}
L56:
	;
	v468 = v417
	goto L25
L57:
	;
	v456 = int32(1)
	v459 = v426 + v456
	if v417 != v459 {
		v419 = v419 - v456
		v426 = v459
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	goto L22
L60:
	;
	v499 = v493
	goto L62
L61:
	;
	v499 = v189
	goto L62
L62:
	;
	if v189 != int32(3) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v502 = v189
	goto L65
L64:
	;
	v502 = v499
	goto L65
L65:
	;
	v503 = v41 + v166
	if base.Ui32(v503) < base.Ui32(l3) {
		v41 = v503
		v45 = base.B2i32(v189 == int32(13)) & v494
		v49 = v502
		goto L3
	} else {
		goto L66
	}
L66:
	;
	goto L4
}
func F__pcre2_valid_utf_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v259 int32
	_ = v259
	v4 = int32(0)
	if l1 == v4 {
		v259 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v259
L2:
	;
	v14 = l1
	v16 = l0
	goto L3
L3:
	;
	v24 = v14 - int32(1)
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if int32(0) <= v25 {
		v243 = v24
		v244 = v16
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v259 = v4
	goto L1
L5:
	;
	if v243 != 0 {
		v14 = v243
		v16 = v244 + int32(1)
		goto L3
	} else {
		goto L86
	}
L6:
	;
	if base.Ui32(v25) <= base.Ui32(int32(-65)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-22)
L8:
	;
	goto L9
L9:
	;
	if base.Ui32(int32(-2)) <= base.Ui32(v25) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-23)
L11:
	;
	goto L12
L12:
	;
	v41 = v25 & int32(255)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41&int32(63))), 16073552, 1))))
	if base.Ui32(v24) < base.Ui32(v44) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v243 = v69
	v244 = v119
	goto L5
L14:
	;
	v259 = int32(-3) - v50&int32(255)
	goto L1
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	v50 = v44 + (v24 ^ int32(-1))
	if base.Ui32(v50&int32(255)) < base.Ui32(int32(5)) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v57 = v16 + int32(1)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if v58&int32(192) != int32(128) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v57 + (l0 ^ int32(-1))
	return int32(-8)
L20:
	;
	goto L21
L21:
	;
	v69 = v24 - v44
	switch v44 - int32(1) {
	case 0:
		goto L28
	case 1:
		goto L27
	case 2:
		goto L26
	case 3:
		goto L25
	case 4:
		goto L24
	default:
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v234 - (l0 + v44)
	return v233
L23:
	;
	if base.Ui32(v44) < base.Ui32(int32(4)) {
		goto L83
	} else {
		goto L84
	}
L24:
	;
	v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
	if int32(-64) <= v187 {
		goto L69
	} else {
		goto L70
	}
L25:
	;
	v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
	if int32(-64) <= v151 {
		goto L58
	} else {
		goto L59
	}
L26:
	;
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
	if int32(-64) <= v111 {
		goto L44
	} else {
		goto L45
	}
L27:
	;
	v81 = v16 + int32(2)
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
	if int32(-64) <= v82 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if v41&int32(62) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v243 = v69
	v244 = v57
	goto L5
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v57 + (l0 ^ int32(-1))
	return int32(-17)
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v81 - l0 - int32(2)
	return int32(-9)
L33:
	;
	goto L34
L34:
	;
	if v25 != int32(-32) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if v25 != int32(-19) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	if v58&int32(32) != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v81 - l0 - int32(2)
	return int32(-18)
L38:
	;
	v243 = v69
	v244 = v81
	goto L5
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(v58) < base.Ui32(int32(160)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v243 = v69
	v244 = v81
	goto L5
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v81 - l0 - int32(2)
	return int32(-16)
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-9)
L45:
	;
	goto L46
L46:
	;
	v119 = v16 + int32(3)
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
	if int32(-64) <= v120 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v119 - l0 - int32(3)
	return int32(-10)
L48:
	;
	goto L49
L49:
	;
	if v25 != int32(-16) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if base.Ui32(v25) <= base.Ui32(int32(-12)) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v58&int32(48) != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v119 - l0 - int32(3)
	return int32(-19)
L53:
	;
	if v25 != int32(-12) {
		goto L13
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v119 - l0 - int32(3)
	return int32(-15)
L56:
	;
	if base.Ui32(v58) < base.Ui32(int32(144)) {
		goto L13
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-9)
L59:
	;
	goto L60
L60:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
	if int32(-64) <= v158 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-10)
L62:
	;
	goto L63
L63:
	;
	v166 = v16 + int32(4)
	v167 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))))
	if int32(-64) <= v167 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v166 - l0 - int32(4)
	return int32(-11)
L65:
	;
	goto L66
L66:
	;
	v176 = int32(-13)
	if v25 != int32(-8) {
		v233 = v176
		v234 = v166
		goto L22
	} else {
		goto L67
	}
L67:
	;
	if v58&int32(56) != 0 {
		v233 = v176
		v234 = v166
		goto L22
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v166 - l0 - int32(4)
	return int32(-20)
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-9)
L70:
	;
	goto L71
L71:
	;
	v194 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
	if int32(-64) <= v194 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-10)
L73:
	;
	goto L74
L74:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))))
	if int32(-64) <= v201 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16 - l0
	return int32(-11)
L76:
	;
	goto L77
L77:
	;
	v209 = v16 + int32(5)
	v210 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 5, 1))))
	if int32(-64) <= v210 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v209 - l0 - int32(5)
	return int32(-12)
L79:
	;
	goto L80
L80:
	;
	v219 = int32(-14)
	if v25 != int32(-4) {
		v233 = v219
		v234 = v209
		goto L22
	} else {
		goto L81
	}
L81:
	;
	if v58&int32(60) != 0 {
		v233 = v219
		v234 = v209
		goto L22
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v209 - l0 - int32(5)
	return int32(-21)
L83:
	;
	v243 = v69
	v244 = v57
	goto L5
L84:
	;
	goto L85
L85:
	;
	v233 = int32(-14)
	v234 = v57
	goto L22
L86:
	;
	goto L4
}
func F_pcre2_get_error_message_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	v4 = int32(0)
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-48)
L2:
	;
	goto L3
L3:
	;
	if int32(100) <= l0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v87)), 0, 1))) = uint8(v90)
	return v88
L5:
	;
	v58 = int32(-48)
	v60 = l2 - int32(1)
	if v60 == int32(0) {
		v87 = v60
		v88 = v58
		goto L4
	} else {
		goto L23
	}
L6:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v50 != 0 {
		v51 = v25
		v55 = v50
		goto L5
	} else {
		goto L22
	}
L7:
	;
	v32 = v28
	v35 = v29 + int32(1)
	goto L16
L8:
	;
	if v24 <= int32(0) {
		goto L6
	} else {
		goto L15
	}
L9:
	;
	v24 = l0 - int32(100)
	v25 = int32(16204672)
	goto L8
L10:
	;
	goto L11
L11:
	;
	if int32(0) <= l0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v28 = int32(16213314)
	v29 = int32(1)
	goto L7
L13:
	;
	goto L14
L14:
	;
	v24 = int32(0) - l0
	v25 = int32(16210368)
	goto L8
L15:
	;
	v28 = v25
	v29 = v24
	goto L7
L16:
	;
	v39 = F_strlen(m, v32)
	mBase = m.M
	v42 = v39 + v32 + int32(1)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v43 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	return int32(-29)
L18:
	;
	v45 = v35 - int32(1)
	if int32(2) <= v45 {
		v32 = v42
		v35 = v45
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v51 = v42
	v55 = v43
	goto L5
L22:
	;
	v87 = v4
	v88 = v4
	goto L4
L23:
	;
	v67 = int32(1)
	v68 = v55
	goto L24
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v67-int32(1))), 0, 1))) = uint8(v68)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v67)), 0, 1))))
	if v76 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v87 = v67
	v88 = v67
	goto L4
L26:
	;
	goto L25
L27:
	;
	v80 = v67 + int32(1)
	if v80 != l2 {
		v67 = v80
		v68 = v76
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v87 = v60
	v88 = v58
	goto L4
}
