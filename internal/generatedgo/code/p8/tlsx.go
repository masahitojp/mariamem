package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_AddEmptyRenegotiationInfo(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F_wolfSSL_Free(m, v20)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L11
	} else {
		goto L27
	}
L2:
	;
	return v81
L3:
	;
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 1))) = uint8(v77)
	v81 = v77
	goto L2
L4:
	;
	v8 = v5
	goto L7
L5:
	;
	goto L6
L6:
	;
	v20 = F_wolfSSL_Malloc(m, int32(340))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v10 == int32(65281) {
		v75 = v8
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v13 != 0 {
		v8 = v13
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	if v20 == int32(0) {
		v81 = int32(-125)
		goto L2
	} else {
		goto L13
	}
L13:
	;
	base.MemoryFill(m, v20, int32(0), int32(340))
	v30 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	if v30 == int32(0) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v34
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(65281)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v30
	v45 = v30
	goto L17
L16:
	;
	v62 = int32(1)
	if v61 == int32(0) {
		v81 = v62
		goto L2
	} else {
		goto L22
	}
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v48 == int32(0) {
		v61 = v30
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v48, v30)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L11
	} else {
		goto L21
	}
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v51 != int32(65281) {
		v45 = v48
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = v60
	goto L16
L22:
	;
	v67 = v61
	goto L23
L23:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v69 == int32(65281) {
		v75 = v67
		goto L3
	} else {
		goto L25
	}
L24:
	;
	v81 = v62
	goto L2
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v72 != 0 {
		v67 = v72
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	return int32(-125)
}
func F_TLSX_Append(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v6 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v6 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(-125)
L4:
	;
	goto L5
L5:
	;
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = l0
	v23 = v20
	goto L9
L7:
	;
	v37 = l0
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v6
	return int32(0)
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if l1 != v25 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v37 = v35
	goto L8
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v36 != 0 {
		v21 = v35
		v23 = v36
		goto L9
	} else {
		goto L16
	}
L12:
	;
	v35 = v23 + int32(16)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v23, v23)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v35 = v21
	goto L11
L16:
	;
	goto L10
}
func F_TLSX_KeyShare_DeriveSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v4 = int32(-503)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v5 == int32(0) {
		v24 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v24
L2:
	;
	v9 = v5
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v11 != int32(51) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v15 == int32(0) {
		v24 = v4
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v14 != 0 {
		v9 = v14
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v24 = v4
	goto L1
L9:
	;
	v18 = F_TLSX_KeyShare_Process(m, l0, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v24 = v18
	goto L1
}
func F_TLSX_KeyShare_SetSupported(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v309 int32
	_ = v309
	v3 = int32(0)
	v12, v12__h = 0x0, 0x0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v13 == v3 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v309
L2:
	;
	v222 = int32(-125)
	v224 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L65
	} else {
		goto L66
	}
L3:
	;
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
	v217 = v209
	goto L2
L4:
	;
	v152 = int32(-421)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v153 == int32(0) {
		v309 = v152
		goto L1
	} else {
		goto L47
	}
L5:
	;
	v18 = v13
	goto L6
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v28 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v32 == int32(0) {
		goto L4
	} else {
		goto L12
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v31 != 0 {
		v18 = v31
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L4
L12:
	;
	v44 = v32
	v46 = int32(10)
	v47 = v3
	goto L13
L13:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))))
	if int32(1)<<(uint(v50)%32)&int32(60817408) != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v136 != 0 {
		goto L3
	} else {
		goto L46
	}
L15:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v139 != 0 {
		v44 = v139
		v46 = v135
		v47 = v136
		goto L13
	} else {
		goto L45
	}
L16:
	;
	v58 = base.B2i32(base.Ui32(v50) <= base.Ui32(int32(25)))
	goto L18
L17:
	;
	v58 = int32(0)
	goto L18
L18:
	;
	if base.B2i32(v58 == int32(0))&base.B2i32(v50 != int32(256)) != 0 {
		v135 = v46
		v136 = v47
		goto L15
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(int32(255)) < base.Ui32(v50) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v82 != 0 {
		v135 = v46
		v136 = v47
		goto L15
	} else {
		goto L30
	}
L21:
	;
	v82 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(46)) < base.Ui32(v50) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v82 = int32(1)
	goto L20
L25:
	;
	goto L26
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
	if base.Ui32(int32(32)) <= base.Ui32(v50) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v82 = int32(base.Ui32(v70)>>(uint(v50-int32(32))%32)) & int32(1)
	goto L20
L28:
	;
	goto L29
L29:
	;
	v82 = int32(base.Ui32(v70)>>(uint(v50)%32)) & int32(1)
	goto L20
L30:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v83 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v124 = base.B2i32(v112 != int32(-1)) & base.B2i32(v112 < v46)
	if v124 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v112 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))))
	v91 = l0 + int32(928)
	v92 = int32(0)
	goto L35
L35:
	;
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))))
	if v88 == v101 {
		v112 = v92
		goto L31
	} else {
		goto L37
	}
L36:
	;
	v112 = int32(-1)
	goto L31
L37:
	;
	v106 = v92 + int32(1)
	if v83 != v106 {
		v91 = v91 + int32(2)
		v92 = v106
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v125 = v112
	goto L41
L40:
	;
	v125 = v46
	goto L41
L41:
	;
	if v124 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v126 = v44
	goto L44
L43:
	;
	v126 = v47
	goto L44
L44:
	;
	v135 = v125
	v136 = v126
	goto L15
L45:
	;
	goto L14
L46:
	;
	goto L4
L47:
	;
	v157 = l0 + int32(928)
	v158 = int32(0)
	v166 = v158
	v168 = v158
	v169 = int32(10)
	goto L48
L48:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v166<<(uint(int32(1))%32))), 0, 2))))
	v180 = v157
	v181 = int32(0)
	goto L51
L49:
	;
	if v202&int32(65535) != 0 {
		v217 = v202
		goto L2
	} else {
		goto L64
	}
L50:
	;
	v205 = v166 + int32(1)
	if v205 != v153 {
		v166 = v205
		v168 = v202
		v169 = v203
		goto L48
	} else {
		goto L63
	}
L51:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 2))))
	if v190 != v176 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v197 = base.B2i32(v181 < v169)
	if v181 < v169 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v195 = v181 + int32(1)
	if v195 != v153 {
		v180 = v180 + int32(2)
		v181 = v195
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v202 = v168
	v203 = v169
	goto L50
L57:
	;
	v198 = v181
	goto L59
L58:
	;
	v198 = v169
	goto L59
L59:
	;
	if v181 < v169 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v199 = v176
	goto L62
L61:
	;
	v199 = v168
	goto L62
L62:
	;
	v202 = v199
	v203 = v198
	goto L50
L63:
	;
	goto L49
L64:
	;
	v309 = v152
	goto L1
L65:
	;
	return int32(0)
L66:
	;
	if v224 == int32(0) {
		v309 = v222
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v230 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = v230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 12, 1))) = uint8(v230)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8))) = int64(51)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v224
	v241 = v224
	goto L69
L68:
	;
	v266 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L65
	} else {
		goto L74
	}
L69:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	if v251 == int32(0) {
		v264 = v224
		goto L68
	} else {
		goto L71
	}
L70:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v251, v251)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L65
	} else {
		goto L73
	}
L71:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v254 != int32(51) {
		v241 = v251
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v264 = v263
	goto L68
L74:
	;
	if v266 == int32(0) {
		v309 = v222
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v270, v270__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v266, int32(0), v270, v270__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v266, int32(16), v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))) = uint16(v217)
	v282 = v264 + int32(4)
	goto L76
L76:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v292 != 0 {
		v282 = v292 + int32(36)
		goto L76
	} else {
		goto L78
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v266
	v296 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 1))) = uint8(v296)
	v309 = int32(0)
	goto L1
L78:
	;
	goto L77
}
func F_TLSX_PopulateSupportedGroups(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	v3 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v64
L2:
	;
	v11 = l0 + int32(928)
	v13 = v3
	goto L5
L3:
	;
	goto L4
L4:
	;
	v29 = F_TLSX_UseSupportedCurve(m, l1, int32(25), v3)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L11
	}
L5:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v15 = F_TLSX_UseSupportedCurve(m, l1, v14, v11)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v64 = v23
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if v15 != int32(1) {
		v64 = v15
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v23 = int32(1)
	v25 = v13 + v23
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if base.Ui32(v25) < base.Ui32(v26) {
		v11 = v11 + int32(2)
		v13 = v25
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	if v29 != int32(1) {
		v64 = v29
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v34 = F_TLSX_UseSupportedCurve(m, l1, int32(24), v3)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v34 != int32(1) {
		v64 = v34
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v39 = F_TLSX_UseSupportedCurve(m, l1, int32(23), v3)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	if v39 != int32(1) {
		v64 = v39
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v44 = F_TLSX_UseSupportedCurve(m, l1, int32(21), v3)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v44 != int32(1) {
		v64 = v44
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 2))))
	if base.Ui32(int32(256)) < base.Ui32(v48) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = int32(1)
	goto L1
L20:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 838, 2))))
	if base.Ui32(v51) < base.Ui32(int32(256)) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v55 = F_TLSX_UseSupportedCurve(m, l1, int32(256), v3)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v55 != int32(1) {
		v64 = v55
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L19
}
func F_TLSX_Push(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v7 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v7 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(-125)
L4:
	;
	goto L5
L5:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
	v27 = v7
	goto L7
L6:
	;
	return int32(0)
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v29 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v29, v29)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v32 != l1 {
		v27 = v29
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	goto L6
}
func F_TLSX_SignatureAlgorithms_FreeAll(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	if l0 != 0 {
		F_wolfSSL_Free(m, l0)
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
func F_TLSX_SupportedCurve_IsSupported(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v4 == v3 {
		v25 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v25
L2:
	;
	v7 = v4
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v10 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v14 = v7
	goto L9
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v13 != 0 {
		v7 = v13
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v25 = v3
	goto L1
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v17 == int32(0) {
		v25 = v3
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v25 = int32(1)
	goto L1
L11:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v20 != l1 {
		v14 = v17
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
}
