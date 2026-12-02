package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_init_partitioned_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v288 int32
	_ = v288
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v44 = base.I32_div_u_s(l2, v21)
	v46 = base.I32_div_u_s(v44, int32(5))
	if v21 <= int32(0) {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v41 = v23
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893372, 0, 4)))
	v27 = v21 << (uint(int32(2)) % 32)
	v29 = F_my_malloc(m, v27, int32(16))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v29 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(-1)
L8:
	;
	goto L9
L9:
	;
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	base.MemoryFill(m, v29, int32(0), v27)
	goto L12
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
	v41 = v29
	goto L1
L13:
	;
	v216 = (v203 - v213) >> (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v216 * v206
	if v216 <= int32(0) {
		goto L64
	} else {
		goto L65
	}
L14:
	;
	v203 = v41
	v205 = v7
	v206 = v44
	v213 = v41
	goto L13
L15:
	;
	goto L16
L16:
	;
	v51 = l2
	v56 = v7
	v57 = v21
	v58 = v41
	v60 = v7
	v61 = v44
	goto L17
L17:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v68 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v203 = v187
	v205 = v189
	v206 = v190
	v213 = v193
	goto L13
L19:
	;
	goto L18
L20:
	;
	v181 = v172 + int32(1)
	if v181 < v173 {
		v51 = v170
		v56 = v181
		v57 = v173
		v58 = v174
		v60 = v176
		v61 = v177
		goto L17
	} else {
		goto L63
	}
L21:
	;
	v82 = F_init_simple_key_cache(m, v80, l1, v61, l3, l4, l5)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L29
	}
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v80 = v69
	goto L21
L23:
	;
	goto L24
L24:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893372, 0, 4)))
	v74 = F_my_malloc(m, int32(216), int32(16))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v74 == int32(0) {
		v170 = v51
		v172 = v56
		v173 = v57
		v174 = v58
		v176 = v60
		v177 = v61
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v78)
	v80 = v74
	goto L21
L27:
	;
	v167 = base.I32_div_u_s(v164, v166)
	v170 = v164
	v172 = v56 - int32(1)
	v173 = v166
	v174 = v58
	v176 = v60
	v177 = v167
	goto L20
L28:
	;
	if base.Ui32(v51) <= base.Ui32(v46) {
		v187 = v58
		v189 = v60
		v190 = v61
		goto L19
	} else {
		goto L62
	}
L29:
	;
	if v82 <= int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v86 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v80
	v170 = v51
	v172 = v56
	v173 = v57
	v174 = v58 + int32(4)
	v176 = v82 + v60
	v177 = v61
	goto L20
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4)))
	if int32(0) < v87 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	if v68 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L36:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 96, 4)))
	if v90 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 8))) = int64(0)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(108))), 0, 4)))
	goto L45
L39:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	F_my_large_free(m, v90, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4))) = int32(-1)
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 96, 4))) = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 92, 4)))
	F_my_free(m, v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 92, 4))) = int32(0)
	goto L41
L44:
	;
	v116 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v116)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 3, 1))) = uint8(v116)
	goto L35
L45:
	;
	goto L47
L47:
	;
	goto L44
L48:
	;
	v155 = v57 - int32(1)
	if v155 == int32(0) {
		v187 = v58
		v189 = v60
		v190 = v61
		goto L19
	} else {
		goto L61
	}
L49:
	;
	F_my_free(m, v80)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v56 <= int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	if int32(0) < v56 {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v127 = int32(0)
	if base.B2i32(v56 == v127)&base.B2i32(v82 != v127) != 0 {
		goto L48
	} else {
		goto L54
	}
L54:
	;
	goto L28
L55:
	;
	v134 = int32(0)
	if base.B2i32(v56 == v134)&base.B2i32(v82 != v134) == v134 {
		goto L28
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	F_my_free(m, v80)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	v147 = (v57 + (v56 ^ int32(-1))) << (uint(int32(2)) % 32)
	if v147 == int32(0) {
		goto L48
	} else {
		goto L60
	}
L60:
	;
	base.MemoryCopy(m, v58, v58+int32(4), v147)
	goto L48
L61:
	;
	v164 = v51
	v166 = v155
	goto L27
L62:
	;
	v164 = v51 - v46
	v166 = v57
	goto L27
L63:
	;
	v187 = v174
	v189 = v176
	v190 = v177
	goto L19
L64:
	;
	v345 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v345)
	if v213 == v203 {
		goto L76
	} else {
		goto L77
	}
L65:
	;
	v223 = v216 & int32(3)
	v224 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v216) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v237 = int32(12)
	v240 = v224
	goto L69
L67:
	;
	v288 = v224
	goto L68
L68:
	;
	v306 = v288 << (uint(int32(2)) % 32)
	v307 = v223
	goto L73
L69:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v237-int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 204, 4))) = v216
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v237-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 204, 4))) = v216
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v263 = int32(4)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v237-v263)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 204, 4))) = v216
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 204, 4))) = v216
	v274 = v240 + v263
	if v216&int32(2147483644) != v274 {
		v237 = v237 + int32(16)
		v240 = v274
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v223 == int32(0) {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v288 = v274
	goto L68
L73:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+v306)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 204, 4))) = v216
	v325 = v307 - int32(1)
	if v325 != 0 {
		v306 = v306 + int32(4)
		v307 = v325
		goto L73
	} else {
		goto L75
	}
L74:
	;
	goto L64
L75:
	;
	goto L74
L76:
	;
	v349 = int32(-1)
	goto L78
L77:
	;
	v349 = v205
	goto L78
L78:
	;
	return v349
}
