package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_CTX_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_BN_bn2hex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int64
	_ = v193
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v2
	if l0 == v2 {
		v349 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v349
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == int32(0) {
		v349 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = v7 + int32(12)
	v19 = int32(0)
	v27 = m.G0
	v28 = int32(-98)
	if v13 == v19 {
		v302 = v28
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v321 != 0 {
		v349 = v2
		goto L1
	} else {
		goto L62
	}
L5:
	;
	v321 = v302
	goto L4
L6:
	;
	if v18 == int32(0) {
		v302 = v28
		goto L5
	} else {
		goto L7
	}
L7:
	;
	switch int32(6) {
	case 0:
		goto L8
	default:
		v302 = v28
		goto L5
	case 6:
		goto L9
	}
L8:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	switch v123 {
	case 0:
		goto L28
	case 1:
		v129 = int32(3)
		goto L26
	default:
		goto L27
	}
L9:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v35 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(3)
	v321 = int32(0)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v51 = v35 << (uint(int32(5)) % 32)
	v53 = v35<<(uint(int32(2))%32) + v13 + int32(4)
	v54 = v35 + int32(1)
	goto L15
L13:
	;
	v106 = v95 + int32(3)
	v107 = int32(2)
	v111 = int32(1)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v106>>(uint(v107)%32) + int32(base.Ui32(v106)>>(uint(v107)%32))&v111 + base.B2i32(v114 == v111) + v111
	v321 = int32(0)
	goto L4
L14:
	;
	if base.Ui32(v61) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v61 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v95 = int32(0)
	goto L13
L17:
	;
	v67 = v54 - int32(1)
	if int32(2) <= v67 {
		v51 = v51 - int32(32)
		v53 = v53 - int32(4)
		v54 = v67
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v95 = v51 - base.I32_clz(v61)
	goto L13
L20:
	;
	goto L21
L21:
	;
	if v61 < int32(0) {
		v95 = v51
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v78 = v51
	v82 = v61
	goto L23
L23:
	;
	v88 = int32(1)
	v89 = v78 - v88
	v91 = v82 << (uint(v88) % 32)
	if int32(0) <= v91 {
		v78 = v89
		v82 = v91
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v95 = v89
	goto L13
L25:
	;
	goto L24
L26:
	;
	v136 = v27 - (v129<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(v137) <= base.Ui32(int32(513)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v129 = v123 + int32(2)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(2)
	v321 = int32(0)
	goto L4
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))) = uint16(v137)
	if v137 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v137) < base.Ui32(int32(514)) {
		goto L59
	} else {
		goto L60
	}
L32:
	;
	v279 = int32(1)
	if v275 == v279 {
		goto L56
	} else {
		goto L57
	}
L33:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	v274 = v19
	v275 = v145
	goto L32
L34:
	;
	goto L35
L35:
	;
	v149 = v137 << (uint(int32(2)) % 32) & int32(65532)
	if v149 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v150 = int32(8)
	base.MemoryCopy(m, v136+v150, v13+v150, v149)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v137)
	v157 = v136 + int32(4)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v158)
	v163 = v137
	v167 = v19
	goto L39
L39:
	;
	v172 = v163 & int32(65535)
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
	if base.Ui32(v172) <= base.Ui32(v173) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v274 = v264
	v275 = v158
	goto L32
L41:
	;
	v182 = v172 + int32(1)
	v184 = v157 + v172<<(uint(int32(2))%32)
	v185 = int32(0)
	goto L44
L42:
	;
	v255 = v163
	goto L43
L43:
	;
	v264 = v167 + int32(1)
	if v255&int32(65535) != 0 {
		v163 = v255
		v167 = v264
		goto L39
	} else {
		goto L55
	}
L44:
	;
	v193 = int64(32)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v202 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v185)<<(uint(v193)%64)|base.I64_extend_i32_u(v195))*int64(429496729)) >> (uint(v193) % 64)))
	v205 = v202*int32(-10) + v195
	v206 = int32(10)
	v207 = base.I32_div_u_s(v205, v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v207 + v202
	v215 = int32(1)
	v216 = v182 - v215
	if base.Ui32(v215) < base.Ui32(v216) {
		v182 = v216
		v184 = v184 - int32(4)
		v185 = v205 - v207*v206
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
	if v219 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L45
L47:
	;
	v274 = v167 + int32(1)
	v275 = v158
	goto L32
L48:
	;
	goto L49
L49:
	;
	v228 = v157 + v219<<(uint(int32(2))%32)
	v230 = v219
	goto L51
L50:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v249)
	v255 = v249
	goto L43
L51:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	if v238 != 0 {
		v249 = v230
		goto L50
	} else {
		goto L53
	}
L52:
	;
	v249 = int32(0)
	goto L50
L53:
	;
	if base.B2i32(v230 < int32(2)) == int32(0) {
		v228 = v228 - int32(4)
		v230 = v230 - int32(1)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	goto L40
L56:
	;
	v282 = int32(2)
	goto L58
L57:
	;
	v282 = v279
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v282 + v274
	goto L31
L59:
	;
	v298 = int32(0)
	goto L61
L60:
	;
	v298 = int32(-98)
	goto L61
L61:
	;
	v302 = v298
	goto L5
L62:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v323 = F_wolfSSL_Malloc(m, v322)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(0)
L64:
	;
	if v323 == int32(0) {
		v349 = v2
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v332 = int32(-98)
	if v329 == int32(0) {
		v341 = v332
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v343 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v343 = v341
	goto L66
L68:
	;
	if v323 == int32(0) {
		v341 = v332
		goto L67
	} else {
		goto L69
	}
L69:
	;
	switch int32(6) {
	case 0:
		goto L70
	default:
		v341 = v332
		goto L67
	case 6:
		goto L71
	}
L70:
	;
	v340 = F_sp_todecimal(m, v329, v323)
	mBase = m.M
	v341 = v340
	goto L67
L71:
	;
	v339 = F_sp_tohex(m, v329, v323)
	mBase = m.M
	v343 = v339
	goto L66
L72:
	;
	v349 = v323
	goto L1
L73:
	;
	goto L74
L74:
	;
	F_wolfSSL_Free(m, v323)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L63
	} else {
		goto L75
	}
L75:
	;
	v349 = v2
	goto L1
}
func F_wolfSSL_BN_rand_range(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v229 int32
	_ = v229
	v3 = int32(0)
	if l0 == v3 {
		v229 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v229
L2:
	;
	if l1 == int32(0) {
		v229 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 == int32(0) {
		v229 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v14 == int32(0) {
		v229 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v14 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if int32(2) <= v74 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	v74 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if v23 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v74 = int32(0)
	goto L6
L11:
	;
	goto L12
L12:
	;
	v36 = v23<<(uint(int32(2))%32) + v14 + int32(4)
	v38 = v23 << (uint(int32(5)) % 32)
	v39 = v23 + int32(1)
	goto L14
L13:
	;
	if base.Ui32(v40) <= base.Ui32(int32(65535)) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v40 != 0 {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v74 = int32(0)
	goto L6
L16:
	;
	v46 = v39 - int32(1)
	if int32(2) <= v46 {
		v36 = v36 - int32(4)
		v38 = v38 - int32(32)
		v39 = v46
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v74 = v38 - base.I32_clz(v40)
	goto L6
L19:
	;
	goto L20
L20:
	;
	if int32(0) <= v40 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v57 = v40
	v58 = v38
	goto L24
L22:
	;
	v68 = v38
	goto L23
L23:
	;
	v74 = v68
	goto L6
L24:
	;
	v60 = int32(1)
	v61 = v58 - v60
	v63 = v57 << (uint(v60) % 32)
	if int32(0) <= v63 {
		v57 = v63
		v58 = v61
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v68 = v61
	goto L23
L26:
	;
	goto L25
L27:
	;
	v80 = int32(0)
	goto L30
L28:
	;
	goto L29
L29:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v215 == int32(0) {
		v229 = int32(1)
		goto L1
	} else {
		goto L81
	}
L30:
	;
	v86 = F_wolfSSL_BN_rand(m, l0, v74, int32(-1), int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	if base.Ui32(v208) <= base.Ui32(int32(99)) {
		goto L78
	} else {
		goto L79
	}
L32:
	;
	goto L31
L33:
	;
	return int32(0)
L34:
	;
	if v86 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v208 = v80 + int32(1)
	v209 = int32(0)
	goto L32
L36:
	;
	goto L37
L37:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v96 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v203 = int32(1)
	v205 = v80 + v203
	if base.Ui32(v80) < base.Ui32(int32(99)) {
		v80 = v205
		goto L30
	} else {
		goto L77
	}
L39:
	;
	if v95 == int32(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	if v95 != 0 {
		goto L73
	} else {
		goto L74
	}
L41:
	;
	if int32(0) <= v198 {
		goto L38
	} else {
		goto L76
	}
L42:
	;
	if v96 == v95 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v186 == int32(0) {
		goto L38
	} else {
		goto L69
	}
L44:
	;
	v186 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v106 = int32(-1)
	if v96 == int32(0) {
		v175 = v106
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v186 = v175
	goto L43
L48:
	;
	if v95 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v186 = int32(1)
	goto L43
L50:
	;
	goto L51
L51:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 1))))
	if base.Ui32(v113) < base.Ui32(v112) {
		v175 = v106
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v115 = int32(1)
	if base.Ui32(v112) < base.Ui32(v113) {
		v175 = v115
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))))
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
	if base.Ui32(v118) < base.Ui32(v117) {
		v163 = v115
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if v112 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L55:
	;
	if base.Ui32(v117) < base.Ui32(v118) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v163 = int32(-1)
	goto L54
L57:
	;
	v121 = int32(0)
	if v117 == v121 {
		v163 = v121
		goto L54
	} else {
		goto L58
	}
L58:
	;
	v129 = v117<<(uint(int32(2))%32) + int32(4)
	v132 = v96 + v129
	v133 = v95 + v129
	v138 = v117 + int32(1)
	goto L59
L59:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if base.Ui32(v140) < base.Ui32(v139) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v163 = v121
	goto L54
L61:
	;
	v163 = int32(1)
	goto L54
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v139) < base.Ui32(v140) {
		goto L56
	} else {
		goto L64
	}
L64:
	;
	v144 = int32(4)
	v149 = v138 - int32(1)
	if int32(2) <= v149 {
		v132 = v132 - v144
		v133 = v133 - v144
		v138 = v149
		goto L59
	} else {
		goto L65
	}
L65:
	;
	goto L60
L66:
	;
	v171 = int32(0) - v163
	goto L68
L67:
	;
	v171 = v163
	goto L68
L68:
	;
	v175 = v171
	goto L47
L69:
	;
	v189 = int32(1)
	if v186 == v189 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v193 = v189
	goto L72
L71:
	;
	v193 = int32(-1)
	goto L72
L72:
	;
	v198 = v193
	goto L41
L73:
	;
	v196 = int32(-1)
	goto L75
L74:
	;
	v196 = int32(0)
	goto L75
L75:
	;
	v198 = v196
	goto L41
L76:
	;
	v208 = v80
	v209 = int32(1)
	goto L32
L77:
	;
	v208 = v205
	v209 = v203
	goto L32
L78:
	;
	v213 = v209
	goto L80
L79:
	;
	v213 = int32(0)
	goto L80
L80:
	;
	v229 = v213
	goto L1
L81:
	;
	if v215 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	return int32(1)
L83:
	;
	v218 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))) = uint16(v218)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4))) = v218
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 1))) = uint8(v218)
	goto L85
L84:
	;
	goto L85
L85:
	;
	goto L82
}
func F_wolfSSL_BN_value_one(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4)))
	if v4 != 0 {
		v64 = v4
		return v64
	} else {
		v6 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 == int32(0) {
				return int32(0)
			} else {
				v14 = int32(0)
				base.MemoryFill(m, v6, v14, int32(2068))
				v18 = v6 + int32(8)
				if v18 == v14 {
				} else {
					v22 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v22)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v22
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v22)
					v28 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))) = uint16(v28)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v18
				if v18 == int32(0) {
					v44 = int32(-98)
				} else {
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v37)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(int32(1))
					v44 = v37
				}
				if v44 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
					F_wolfSSL_Free(m, v6)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4)))
						return v49
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4)))
					if v52 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4))) = v6
						return v6
					} else {
						if v6 == v52 {
							v64 = v6
							return v64
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
							F_wolfSSL_Free(m, v6)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4)))
								v64 = v63
								return v64
							}
						}
					}
				}
			}
		}
	}
}
