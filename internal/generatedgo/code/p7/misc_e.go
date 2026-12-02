package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Ed25519CheckPubKey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v316 int32
	_ = v316
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v9 == v2 {
		v345 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v345
L2:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))))
	if v12&int32(2) != 0 {
		v345 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v19 = v7 + int32(12)
	v21 = v7 + int32(8)
	v22 = int32(0)
	v32 = int32(-173)
	if v16 == v22 {
		v278 = v32
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v278 != 0 {
		v345 = v278
		goto L1
	} else {
		goto L55
	}
L5:
	;
	goto L4
L6:
	;
	if v19 == int32(0) {
		v278 = v32
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v21 == int32(0) {
		v278 = v32
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v44 = v22
	v46 = v22
	v47 = v22
	goto L9
L9:
	;
	v53 = v16 + v47
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(1))%32)+int32(15938704))), 0, 1))))
	if v54 != v59 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v251 != 0 {
		v278 = v251
		goto L5
	} else {
		goto L54
	}
L11:
	;
	if v46 != int32(2) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v66 = int32(-140)
	v68 = v47 + int32(2)
	if base.Ui32(v17) < base.Ui32(v68) {
		v278 = v66
		goto L5
	} else {
		goto L17
	}
L13:
	;
	if v251 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L14:
	;
	v65 = int32(-140)
	goto L16
L15:
	;
	v65 = int32(0)
	goto L16
L16:
	;
	v242 = v44
	v245 = v47
	v251 = v65
	goto L13
L17:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(1))), 0, 1))))
	v73 = base.I32_extend8_s(v72)
	if int32(0) <= v73 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if base.Ui32(v17) < base.Ui32(v218+v219) {
		v278 = v66
		goto L5
	} else {
		goto L46
	}
L19:
	;
	v218 = v72
	v219 = v68
	goto L18
L20:
	;
	goto L21
L21:
	;
	v77 = v72 & int32(127)
	if v73 != int32(-128) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if v201 < int32(0) {
		v278 = v66
		goto L5
	} else {
		goto L44
	}
L23:
	;
	v101 = int32(3)
	v102 = v72 & v101
	if base.Ui32(v101) <= base.Ui32(v77-int32(1)) {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v97 = v47 + int32(3)
	if base.Ui32(v17) < base.Ui32(v97) {
		v278 = v66
		goto L5
	} else {
		goto L32
	}
L25:
	;
	if v77 == int32(1) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	v91 = int32(0)
	goto L27
L27:
	;
	v92 = v68 + v77
	if base.Ui32(v17) < base.Ui32(v92) {
		v278 = v66
		goto L5
	} else {
		goto L30
	}
L28:
	;
	if base.Ui32(int32(4)) < base.Ui32(v77) {
		v278 = v66
		goto L5
	} else {
		goto L29
	}
L29:
	;
	v91 = int32(1) << (uint(v77<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L27
L30:
	;
	if v77 != 0 {
		v99 = v91
		v100 = v92
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v201 = int32(0)
	v202 = v68
	v208 = v91
	goto L22
L32:
	;
	v99 = int32(128)
	v100 = v97
	goto L23
L33:
	;
	v201 = v187
	v202 = v100
	v208 = v99
	goto L22
L34:
	;
	v109 = v72 & int32(124)
	v112 = v47 + v109 + int32(2)
	v117 = v109
	goto L37
L35:
	;
	v150 = int32(0)
	v151 = v68
	goto L36
L36:
	;
	v164 = v16 + v151
	v165 = v150
	v170 = v102
	goto L41
L37:
	;
	v128 = v117 - int32(4)
	if v128 != 0 {
		v117 = v128
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v112-int32(4))), 0, 4)))
	v138 = int32(8)
	v142 = int32(base.Ui32((v132^base.I32_rotr(v132, int32(16)))&int32(-16711936))>>(uint(v138)%32)) ^ base.I32_rotr(v132, v138)
	if v102 == int32(0) {
		v187 = v142
		goto L33
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v150 = v142
	v151 = v112
	goto L36
L41:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	v177 = v174 | v165<<(uint(int32(8))%32)
	v178 = int32(1)
	v181 = v170 - v178
	if v181 != 0 {
		v164 = v164 + v178
		v165 = v177
		v170 = v181
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v187 = v177
	goto L33
L43:
	;
	goto L42
L44:
	;
	if base.Ui32(v201) < base.Ui32(v208) {
		v278 = v66
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v218 = v201
	v219 = v202
	goto L18
L46:
	;
	if int32(1)<<(uint(v46)%32)&int32(1283) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v234 = int32(0)
	goto L49
L48:
	;
	v234 = v218
	goto L49
L49:
	;
	v242 = v218
	v245 = v219 + v234
	v251 = int32(0)
	goto L13
L50:
	;
	if base.Ui32(v46) < base.Ui32(int32(10)) {
		v44 = v242
		v46 = v46 + int32(1)
		v47 = v245
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L10
L53:
	;
	goto L52
L54:
	;
	v261 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v16 + v245 + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v242 - v261
	v278 = v251
	goto L5
L55:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v284 = int32(-173)
	if base.Ui32(v282) < base.Ui32(int32(32)) {
		v341 = v284
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v345 = v344
	goto L1
L57:
	;
	v344 = v341
	goto L56
L58:
	;
	if v281 == int32(0) {
		v341 = v284
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if v9 == int32(0) {
		v341 = v284
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v282 != int32(33) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))))
	v338 = v336 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))) = uint8(v338)
	v341 = v335
	goto L57
L62:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))))
	v330 = v328 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))) = uint8(v330)
	v332 = F_wc_ed25519_check_key(m, v9)
	mBase = m.M
	if v332 != 0 {
		v335 = v332
		goto L61
	} else {
		goto L71
	}
L63:
	;
	v325 = F_ge_compress_key(m, v9, v281+int32(1), v281+int32(33), int32(32))
	mBase = m.M
	if v325 != 0 {
		v335 = v325
		goto L61
	} else {
		goto L70
	}
L64:
	;
	v312 = int32(16)
	v316 = int32(0)
	base.Simd_p_fx42(m, v310, v9)
	goto L62
L65:
	;
	if base.B2i32(v291&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v282)) != 0 {
		goto L63
	} else {
		goto L68
	}
L66:
	;
	if v291&int32(255) != int32(64) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v310 = v281 + int32(1)
	goto L64
L68:
	;
	if v282 != int32(32) {
		v335 = int32(-173)
		goto L61
	} else {
		goto L69
	}
L69:
	;
	v310 = v281
	goto L64
L70:
	;
	goto L62
L71:
	;
	v344 = int32(0)
	goto L56
}
func F_emb_read_rows_from_cursor(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 948, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = v13
	goto L6
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v9
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 756, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 748, 4))) = v75
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 95, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = v77
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
	v85 = F_strcpy(m, v7+int32(607), v84)
	mBase = m.M
	goto L19
L4:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 611, 2))) = uint16(v45)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 607, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 748, 4))) = v49
	F_my_free(m, v9)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	goto L4
L6:
	;
	v21 = v7 + int32(95)
	v22 = v12 + int32(32)
	v23 = int32(511)
	goto L9
L8:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v39)
	goto L5
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v25)
	if v25 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v29 = int32(1)
	v30 = v21 + v29
	v34 = v23 - v29
	if v34 != 0 {
		v21 = v30
		v22 = v22 + v29
		v23 = v34
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v55
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 95, 1))))
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	return int32(1)
L16:
	;
	v62 = F_strcpy(m, l0+int32(184), v7+int32(95))
	mBase = m.M
	goto L18
L17:
	;
	goto L18
L18:
	;
	v67 = F_strcpy(m, l0+int32(696), v7+int32(607))
	mBase = m.M
	goto L15
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 948, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 552, 4))) = int32(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 548, 4)))
	if v92 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	F_my_free(m, v88)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L34
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 88, 4))) = v92
	goto L26
L22:
	;
	goto L23
L23:
	;
	v131 = int32(0)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v131
	F_free_root(m, l0+int32(72), v131)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L13
	} else {
		goto L33
	}
L24:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 611, 2))) = uint16(v124)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 607, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 748, 4))) = v128
	v156 = int32(1)
	goto L20
L25:
	;
	goto L24
L26:
	;
	v100 = v86 + int32(95)
	v101 = v91 + int32(32)
	v102 = int32(511)
	goto L29
L28:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v118)
	goto L25
L29:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v104)
	if v104 == int32(0) {
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	v108 = int32(1)
	v109 = v100 + v108
	v113 = v102 - v108
	if v113 != 0 {
		v100 = v109
		v101 = v101 + v108
		v102 = v113
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	base.Simd_p_fx541(m, v88, l0)
	v156 = v131
	goto L20
L34:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v160
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 95, 1))))
	if v162 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	return v156
L36:
	;
	v167 = F_strcpy(m, l0+int32(184), v159+int32(95))
	mBase = m.M
	goto L38
L37:
	;
	goto L38
L38:
	;
	v172 = F_strcpy(m, l0+int32(696), v159+int32(607))
	mBase = m.M
	goto L35
}
func F_encryption_scheme_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32 {
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v11 = F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, int32(2))
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F_eval_num_suffix(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v22 int64
	_ = v22
	switch l0 & int32(255) {
	case 0:
		v22 = int64(1)
		return v22
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(9)
		v22 = int64(0)
		return v22
	case 69, 101:
		return int64(1152921504606846976)
	case 71, 103:
		return int64(1073741824)
	case 75, 107:
		return int64(1024)
	case 77, 109:
		return int64(1048576)
	case 80, 112:
		return int64(1125899906842624)
	case 84, 116:
		return int64(1099511627776)
	}
}
