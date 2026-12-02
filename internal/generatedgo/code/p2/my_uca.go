package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v93 int32
	_ = v93
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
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
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v351 int32
	_ = v351
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(20))), 0, 4)))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l2&int32(4095))), 0, 1))))
	if int32(0) <= v25 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 - int32(-64)
	return v380
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v380 = v62
	goto L1
L3:
	;
	v93 = int32(0)
	if v25&int32(1) == v93 {
		v380 = v93
		goto L1
	} else {
		goto L15
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v28 == int32(13651984) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v35 = v31 + v32<<(uint(int32(8))%32)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v35&int32(4095))), 0, 1))))
	if v39&int32(64) == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v44 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16))), 0, 4)))
	v62 = v49
	goto L8
L8:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(58))), 0, 1))))
	if v68 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L3
L10:
	;
	v78 = v62 + int32(60)
	if base.Ui32(v78) < base.Ui32(v49+v44*int32(60)) {
		v62 = v78
		goto L8
	} else {
		goto L14
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v35 != v71 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(4))), 0, 4)))
	if l2 == v75 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	goto L9
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(0)
	v100, v100__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(40), v100, v100__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l2
	if base.Ui32(l3) < base.Ui32(int32(2)) {
		v380 = v93
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v107 = int32(4)
	v112 = v107
	v114 = int32(1)
	v115 = v106
	v117 = v107
	goto L20
L17:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v184 = (v176 + v177*int32(465)) << (uint(int32(2)) % 32) & int32(4092)
	v189 = v171
	goto L28
L18:
	;
	v171 = v114 + int32(1)
	v174 = v139
	v175 = v142
	goto L17
L19:
	;
	if base.Ui32(v159) < base.Ui32(int32(2)) {
		v380 = v93
		goto L1
	} else {
		goto L27
	}
L20:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v124 = v112 + v16
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 104, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32) int32)(m, v123, v124, v115, v125)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v159 = l3
	goto L19
L22:
	;
	return int32(0)
L23:
	;
	if v128 <= int32(0) {
		v159 = v114
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v137 = v115 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-32)+v112)), 0, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(20))), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v143&int32(4095))), 0, 1))))
	if v117&v147 == int32(0) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v153 = int32(1)
	v156 = v114 + v153
	if l3 != v156 {
		v112 = v112 + int32(4)
		v114 = v156
		v115 = v137
		v117 = v117 << (uint(v153) % 32)
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 20, 4)))
	v171 = v159
	v174 = v166
	v175 = v167
	goto L17
L28:
	;
	v199 = v189 - int32(1)
	v200 = int32(2)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v199<<(uint(v200)%32))), 0, 4)))
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v203&int32(4095))), 0, 1))))
	if v207&v200 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-32)+v199<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v367
	v380 = v351
	goto L1
L30:
	;
	goto L29
L31:
	;
	if base.Ui32(int32(1)) < base.Ui32(v199) {
		v189 = v199
		goto L28
	} else {
		goto L70
	}
L32:
	;
	v213 = v189 << (uint(int32(2)) % 32)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 32, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4)))
	if base.Ui32(v189) <= base.Ui32(int32(5)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v224 = int32(0)
	goto L36
L34:
	;
	goto L35
L35:
	;
	v282 = int32(0)
	goto L53
L36:
	;
	v233 = base.I32_rem_u_s(v224+v184, v215)
	v236 = v214 + v233*int32(60)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v237 == int32(0) {
		goto L31
	} else {
		goto L38
	}
L37:
	;
	goto L31
L38:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v213)), 0, 4)))
	if v241 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v273 = v224 + int32(1)
	if v273 != int32(4095) {
		v224 = v273
		goto L36
	} else {
		goto L52
	}
L40:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 58, 1))))
	if v242 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v243 = int32(0)
	if v213 == v243 {
		v267 = v243
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v267 == int32(0) {
		v351 = v236
		goto L30
	} else {
		goto L51
	}
L43:
	;
	goto L42
L44:
	;
	v248 = v236
	v249 = v16
	v250 = v213
	goto L45
L45:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	if v254 == v255 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v267 = v254 - v255
	goto L43
L47:
	;
	v257 = int32(1)
	v262 = v250 - v257
	if v262 != 0 {
		v248 = v248 + v257
		v249 = v249 + v257
		v250 = v262
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	v267 = v243
	goto L43
L51:
	;
	goto L39
L52:
	;
	goto L37
L53:
	;
	v291 = base.I32_rem_u_s(v282+v184, v215)
	v294 = v214 + v291*int32(60)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	if v295 == int32(0) {
		goto L31
	} else {
		goto L55
	}
L54:
	;
	goto L31
L55:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 58, 1))))
	if v298 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v301 = int32(0)
	if v213 == v301 {
		v325 = v301
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	v331 = v282 + int32(1)
	if v331 != int32(4095) {
		v282 = v331
		goto L53
	} else {
		goto L69
	}
L59:
	;
	if v325 == int32(0) {
		v351 = v294
		goto L30
	} else {
		goto L68
	}
L60:
	;
	goto L59
L61:
	;
	v306 = v294
	v307 = v16
	v308 = v213
	goto L62
L62:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	if v312 == v313 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v325 = v312 - v313
	goto L60
L64:
	;
	v315 = int32(1)
	v320 = v308 - v315
	if v320 != 0 {
		v306 = v306 + v315
		v307 = v307 + v315
		v308 = v320
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v325 = v301
	goto L60
L68:
	;
	goto L58
L69:
	;
	goto L54
L70:
	;
	v380 = v93
	goto L1
}
func F_my_uca_hash_sort_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v187 int32
	_ = v187
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v15
	v17 = int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v24<<(uint(int32(6))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v12+v17, v12)
	mBase = m.M
	if v36 <= int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return
L2:
	;
	v40 = v28 & int32(255)
	v42 = int32(base.Ui32(v28) >> (uint(int32(8)) % 32))
	v44 = v36
	goto L3
L3:
	;
	if v44 == v28 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v56 = int32(0)
	goto L8
L6:
	;
	v127 = v44
	goto L7
L7:
	;
	v136 = int32(base.Ui32(v127) >> (uint(int32(8)) % 32))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v137 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L8:
	;
	v65 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v12+int32(8), v12)
	mBase = m.M
	if v65 <= int32(0) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v75 = v56 ^ int32(-1)
	goto L12
L10:
	;
	if v65 == v28 {
		v56 = v56 + int32(1)
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v82 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v127 = v65
	goto L7
L14:
	;
	v125 = v75 + int32(1)
	if v125 != 0 {
		v75 = v125
		goto L12
	} else {
		goto L23
	}
L15:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108 + int32(3)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v108+v112&int32(63))*v40 + v112<<(uint(int32(8))%32) ^ v112
	goto L14
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v85 + int32(3)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v85+v89&int32(63))*v42 + v89<<(uint(int32(8))%32) ^ v89
	goto L15
L17:
	;
	goto L18
L18:
	;
	m.T0[v82].(func(*base.Module, int32, int32))(m, l0, v42)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v101 == int32(0) {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	m.T0[v101].(func(*base.Module, int32, int32))(m, l0, v40)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	goto L13
L24:
	;
	v187 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v12+int32(8), v12)
	mBase = m.M
	if int32(0) < v187 {
		v44 = v187
		goto L3
	} else {
		goto L32
	}
L25:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + int32(3)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v166+v170&int32(63))*(v127&int32(255)) + v170<<(uint(int32(8))%32) ^ v170
	goto L24
L26:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v140 + int32(3)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v140+v144&int32(63))*v136 + v144<<(uint(int32(8))%32) ^ v144
	goto L25
L27:
	;
	goto L28
L28:
	;
	m.T0[v137].(func(*base.Module, int32, int32))(m, l0, v136)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v156 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	m.T0[v156].(func(*base.Module, int32, int32))(m, l0, v127&int32(255))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	goto L4
}
func F_my_uca_hash_sort_nopad_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_utf8mb4(m, v9+int32(8), v9)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if int32(0) < v21 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v9 + int32(32)
	return
L6:
	;
	v32 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v83 = F_my_uca_scanner_next_utf8mb4(m, v9+int32(8), v9)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L16
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62 + int32(3)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v62+v66&int32(63))*(v27&int32(255)) + v66<<(uint(int32(8))%32) ^ v66
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36 + int32(3)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v36+v40&int32(63))*v32 + v40<<(uint(int32(8))%32) ^ v40
	goto L9
L11:
	;
	goto L12
L12:
	;
	m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v32)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v52 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	m.T0[v52].(func(*base.Module, int32, int32))(m, l0, v27&int32(255))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	if int32(0) < v83 {
		v27 = v83
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
}
func F_my_uca_hash_sort_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v15
	v17 = int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v24<<(uint(int32(6))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_ucs2(m, v12+v17, v12)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return
L2:
	;
	return
L3:
	;
	if v36 <= int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v41 = v28 & int32(255)
	v43 = int32(base.Ui32(v28) >> (uint(int32(8)) % 32))
	v45 = v36
	goto L5
L5:
	;
	if v45 == v28 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v57 = int32(0)
	goto L10
L8:
	;
	v129 = v45
	goto L9
L9:
	;
	v138 = int32(base.Ui32(v129) >> (uint(int32(8)) % 32))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v139 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	v66 = F_my_uca_scanner_next_ucs2(m, v12+int32(8), v12)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v77 = v57 ^ int32(-1)
	goto L15
L12:
	;
	if v66 <= int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v66 == v28 {
		v57 = v57 + int32(1)
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v84 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v129 = v66
	goto L9
L17:
	;
	v127 = v77 + int32(1)
	if v127 != 0 {
		v77 = v127
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + int32(3)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v110+v114&int32(63))*v41 + v114<<(uint(int32(8))%32) ^ v114
	goto L17
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v87 + int32(3)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v87+v91&int32(63))*v43 + v91<<(uint(int32(8))%32) ^ v91
	goto L18
L20:
	;
	goto L21
L21:
	;
	m.T0[v84].(func(*base.Module, int32, int32))(m, l0, v43)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v103 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	m.T0[v103].(func(*base.Module, int32, int32))(m, l0, v41)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	goto L16
L26:
	;
	v189 = F_my_uca_scanner_next_ucs2(m, v12+int32(8), v12)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L2
	} else {
		goto L34
	}
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v168 + int32(3)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v168+v172&int32(63))*(v129&int32(255)) + v172<<(uint(int32(8))%32) ^ v172
	goto L26
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v142 + int32(3)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v142+v146&int32(63))*v138 + v146<<(uint(int32(8))%32) ^ v146
	goto L27
L29:
	;
	goto L30
L30:
	;
	m.T0[v139].(func(*base.Module, int32, int32))(m, l0, v138)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v158 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	m.T0[v158].(func(*base.Module, int32, int32))(m, l0, v129&int32(255))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	if int32(0) < v189 {
		v45 = v189
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L6
}
func F_my_uca_scanner_next_pad_trim_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if l3 == v7 {
		goto L9
	} else {
		goto L10
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v390) | base.I64_extend_i32_u(v385)<<(uint(int64(32))%64)
	if base.Ui32(v385) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L95
	}
L3:
	;
	if l4&int32(1) != 0 {
		goto L88
	} else {
		goto L89
	}
L4:
	;
	v385 = v344 + int32(1)
	v390 = v342
	goto L2
L5:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v327) <= base.Ui32(v326) {
		goto L3
	} else {
		goto L84
	}
L6:
	;
	v385 = int32(0)
	v390 = v58
	goto L2
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 104, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v62, v15+int32(12), v65, v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v17 + int32(2)
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v58 != 0 {
		goto L6
	} else {
		goto L17
	}
L9:
	;
	if v18&int32(65535) != 0 {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v18&int32(65535) == int32(0) {
		goto L7
	} else {
		goto L16
	}
L12:
	;
	v23 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 14, 1))))
	if v25&int32(2) == v23 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(8))), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(4))), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v38<<(uint(int32(6))%32))), 0, 2))))
	v43 = v42
	goto L15
L14:
	;
	v43 = v23
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v43
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v47 + int32(1)
	goto L1
L16:
	;
	goto L8
L17:
	;
	goto L7
L18:
	;
	return
L19:
	;
	if v69 <= int32(0) {
		v322 = v7
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v79 = v69
	v81 = v7
	goto L21
L21:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v85 + v79
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if base.Ui32(v90) < base.Ui32(v88) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4)))
	if v310 != 0 {
		goto L81
	} else {
		goto L82
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v342 = int32(65533)
	v344 = v81
	goto L4
L24:
	;
	goto L25
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
	if v95 == int32(0) {
		v110 = v88
		goto L30
	} else {
		goto L31
	}
L26:
	;
	goto L22
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	v296 = v81 + int32(1)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 104, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 20, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32, int32, int32) int32)(m, v297, v15+int32(12), v300, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L18
	} else {
		goto L79
	}
L28:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v116)), 0, 1))))
	v284 = v123 + v113*v280<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v284 + int32(2)
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 2))))
	if v288 != 0 {
		v342 = v288
		v344 = v81
		goto L4
	} else {
		goto L78
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107 + int32(26)
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 2))))
	if v262 == int32(0) {
		goto L27
	} else {
		goto L70
	}
L30:
	;
	v113 = v110 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v113
	v116 = int32(base.Ui32(v110) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v116<<(uint(int32(2))%32))), 0, 4)))
	if v123 != 0 {
		goto L28
	} else {
		goto L35
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v88&int32(4095))), 0, 1))))
	if v102&int32(129) == int32(0) {
		v110 = v88
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v107 = F_my_uca_context_weight_find(m, l1, l2, v88, l3)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L18
	} else {
		goto L33
	}
L33:
	;
	if v107 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v110 = v109
	goto L30
L35:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	switch v126 {
	case 0:
		goto L42
	case 1:
		goto L41
	case 2:
		goto L40
	default:
		goto L39
	}
L36:
	;
	v342 = v258
	v344 = v81
	goto L4
L37:
	;
	v246 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v246)
	v249 = v244 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v258 = v245 & int32(65535)
	goto L36
L38:
	;
	v244 = v131
	v245 = int32(base.Ui32(v131)>>(uint(int32(15))%32)) | int32(64320)
	goto L37
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v258 = int32(0)
	goto L36
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v258 = int32(2)
	goto L36
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v258 = int32(32)
	goto L36
L42:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v131 = v127 + v128<<(uint(int32(8))%32)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(56))), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v140) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148<<(uint(int32(1))%32))), 13652008, 2))))
	v244 = v228
	v245 = int32(64321)
	goto L37
L44:
	;
	if base.Ui32(v131-int32(19968)) < base.Ui32(int32(20992)) {
		goto L38
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v131-int32(19968)) < base.Ui32(int32(20902)) {
		goto L64
	} else {
		goto L65
	}
L47:
	;
	v148 = v131 - int32(64014)
	if base.B2i32(base.Ui32(v148) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v148)%32))&int32(1)) != 0 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v131, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.B2i32(v131&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v131-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v244 = v131
	v245 = int32(base.Ui32(v131)>>(uint(int32(15))%32)) + int32(64384)
	goto L37
L51:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v131-int32(183970)) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v131-int32(191457)) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	if base.Ui32(v131-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L50
L55:
	;
	v244 = v131 + int32(4096)
	v245 = int32(64256)
	goto L37
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v131-int32(111360)) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v244 = v131 + int32(20112)
	v245 = int32(64257)
	goto L37
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v131-int32(101632)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v244 = v131 + int32(29952)
	v245 = int32(64258)
	goto L37
L62:
	;
	goto L63
L63:
	;
	v244 = v131
	v245 = int32(base.Ui32(v131)>>(uint(int32(15))%32)) + int32(64448)
	goto L37
L64:
	;
	v219 = int32(64320)
	goto L66
L65:
	;
	v219 = int32(64448)
	goto L66
L66:
	;
	if base.Ui32(v131-int32(13312)) < base.Ui32(int32(6582)) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v224 = int32(64384)
	goto L69
L68:
	;
	v224 = v219
	goto L69
L69:
	;
	v244 = v131
	v245 = int32(base.Ui32(v131)>>(uint(int32(15))%32)) + v224
	goto L37
L70:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	if v265 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v385 = v81 + int32(2)
	v390 = v262
	goto L2
L72:
	;
	goto L73
L73:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	if v270 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v385 = v81 + int32(3)
	v390 = v262
	goto L2
L75:
	;
	goto L76
L76:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4)))
	if v275 != 0 {
		goto L26
	} else {
		goto L77
	}
L77:
	;
	v385 = v81 + int32(4)
	v390 = v262
	goto L2
L78:
	;
	goto L27
L79:
	;
	if int32(0) < v304 {
		v79 = v304
		v81 = v296
		goto L21
	} else {
		goto L80
	}
L80:
	;
	v322 = v296
	goto L5
L81:
	;
	v311 = int32(6)
	goto L83
L82:
	;
	v311 = int32(5)
	goto L83
L83:
	;
	v385 = v311 + v81
	v390 = v262
	goto L2
L84:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 84, 4)))
	v331 = v326 + v330
	if base.Ui32(v327) < base.Ui32(v331) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v333 = v327
	goto L87
L86:
	;
	v333 = v331
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v333
	v342 = int32(65535)
	v344 = v322
	goto L4
L88:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(8))), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(4))), 0, 4)))
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v361<<(uint(int32(6))%32))), 0, 2))))
	v367 = v365
	goto L90
L89:
	;
	v367 = int32(0)
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v367
	v369 = int32(1)
	v370 = v322 + v369
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v370
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v372 + v369
	if base.Ui32(v370) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L91
	}
L91:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 1))))
	if v378&int32(2) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L94
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L1
L95:
	;
	v403 = int32(0)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 14, 1))))
	if v405&int32(2) == v403 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(8))), 0, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(4))), 0, 4)))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v418<<(uint(int32(6))%32))), 0, 2))))
	v423 = v422
	goto L98
L97:
	;
	v423 = v403
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v423
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v426 + int32(1)
	goto L1
}
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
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
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 84, 4)))
	v375 = v25 + v374
	if base.Ui32(v24) < base.Ui32(v375) {
		goto L86
	} else {
		goto L87
	}
L2:
	;
	return v363
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9 + int32(2)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v14 != 0 {
		v363 = v14
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L7
L6:
	;
	goto L5
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v24-v25 < int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v363 = v358
	goto L2
L9:
	;
	if base.Ui32(v24) <= base.Ui32(v25) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
	v38 = v30 + v31*int32(2560) + v35*int32(10)
	v40 = v38 + int32(2)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if v41 == int32(65535) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v44
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v52 == v44 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v363 = v52
	goto L2
L13:
	;
	return int32(-1)
L14:
	;
	goto L15
L15:
	;
	v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v62 = v60 & int32(255)
	if int32(0) <= v60 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v62
	v344 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v344
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v354 = v348 + v350*v62<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v354 + int32(2)
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))))
	if v358 == v344 {
		goto L7
	} else {
		goto L85
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	if v69 == int32(0) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v60) < base.Ui32(int32(-62)) {
		goto L1
	} else {
		goto L26
	}
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v62)), 0, 1))))
	if v74&int32(129) == int32(0) {
		goto L16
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
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v80 + int32(26)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 2))))
	if v89 == int32(0) {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	v363 = v89
	goto L2
L26:
	;
	if base.Ui32(v60) <= base.Ui32(int32(-33)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + v142
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if base.Ui32(v149) < base.Ui32(v145) {
		goto L38
	} else {
		goto L39
	}
L28:
	;
	if base.Ui32(v24) < base.Ui32(v25+int32(2)) {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v60) {
		goto L1
	} else {
		goto L33
	}
L31:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
	v103 = (v99 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v103) {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v142 = int32(2)
	v145 = v62<<(uint(int32(6))%32)&int32(1984) | v103
	goto L27
L33:
	;
	if base.Ui32(v24) < base.Ui32(v25+int32(3)) {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v117 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
	if int32(-65) < v117 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 1))))
	if int32(-65) < v120 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(v60 == int32(-32))&base.B2i32(base.Ui32(v117) < base.Ui32(int32(-96))) != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v129 = int32(63)
	v142 = int32(3)
	v145 = v120&v129 | (v62<<(uint(int32(12))%32)&int32(61440) | v117&v129<<(uint(int32(6))%32))
	goto L27
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	return int32(65533)
L39:
	;
	goto L40
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4)))
	if v155 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v180 = v145 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v180
	v183 = int32(base.Ui32(v145) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v183
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v183<<(uint(int32(2))%32))), 0, 4)))
	if v190 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 20, 4)))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v145&int32(4095))), 0, 1))))
	if v162&int32(129) == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v168 = F_my_uca_context_weight_find(m, l0, l1, v145, int32(6))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L22
	} else {
		goto L44
	}
L44:
	;
	if v168 == int32(0) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v168 + int32(26)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 2))))
	if v175 == int32(0) {
		goto L7
	} else {
		goto L46
	}
L46:
	;
	v363 = v175
	goto L2
L47:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 24, 4)))
	switch v195 {
	case 0:
		goto L56
	case 1:
		goto L55
	case 2:
		goto L54
	default:
		goto L53
	}
L48:
	;
	goto L49
L49:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v183)), 0, 1))))
	v335 = v190 + v180*v331<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v335 + int32(2)
	v339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if v339 == int32(0) {
		goto L7
	} else {
		goto L84
	}
L50:
	;
	return v327
L51:
	;
	v315 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v315)
	v318 = v313 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v318)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v327 = v314 & int32(65535)
	goto L50
L52:
	;
	v313 = v200
	v314 = int32(base.Ui32(v200)>>(uint(int32(15))%32)) | int32(64320)
	goto L51
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v327 = int32(0)
	goto L50
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v327 = int32(2)
	goto L50
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v327 = int32(32)
	goto L50
L56:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v200 = v196 + v197<<(uint(int32(8))%32)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(56))), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v209) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217<<(uint(int32(1))%32))), 13652008, 2))))
	v313 = v297
	v314 = int32(64321)
	goto L51
L58:
	;
	if base.Ui32(v200-int32(19968)) < base.Ui32(int32(20992)) {
		goto L52
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v200-int32(19968)) < base.Ui32(int32(20902)) {
		goto L78
	} else {
		goto L79
	}
L61:
	;
	v217 = v200 - int32(64014)
	if base.B2i32(base.Ui32(v217) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v217)%32))&int32(1)) != 0 {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v200, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if base.B2i32(v200&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v200-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	v313 = v200
	v314 = int32(base.Ui32(v200)>>(uint(int32(15))%32)) + int32(64384)
	goto L51
L65:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v200-int32(183970)) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v200-int32(191457)) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v200-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L63
	} else {
		goto L68
	}
L68:
	;
	goto L64
L69:
	;
	v313 = v200 + int32(4096)
	v314 = int32(64256)
	goto L51
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v200-int32(111360)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v313 = v200 + int32(20112)
	v314 = int32(64257)
	goto L51
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v200-int32(101632)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v313 = v200 + int32(29952)
	v314 = int32(64258)
	goto L51
L76:
	;
	goto L77
L77:
	;
	v313 = v200
	v314 = int32(base.Ui32(v200)>>(uint(int32(15))%32)) + int32(64448)
	goto L51
L78:
	;
	v288 = int32(64320)
	goto L80
L79:
	;
	v288 = int32(64448)
	goto L80
L80:
	;
	if base.Ui32(v200-int32(13312)) < base.Ui32(int32(6582)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v293 = int32(64384)
	goto L83
L82:
	;
	v293 = v288
	goto L83
L83:
	;
	v313 = v200
	v314 = int32(base.Ui32(v200)>>(uint(int32(15))%32)) + v293
	goto L51
L84:
	;
	v363 = v339
	goto L2
L85:
	;
	goto L8
L86:
	;
	v377 = v24
	goto L88
L87:
	;
	v377 = v375
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v377
	return int32(65535)
}
func F_my_uca_strnncollsp_multilevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v47 int32
	_ = v47
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v47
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
	v47 = int32(0)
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
	v22 = F_my_uca_strnncollsp_onelevel_utf32(m, l0, v20+v16, l1, l2, l3, l4)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v30 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	if v30 != 0 {
		v15 = v30
		v16 = v16 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v22 != 0 {
		v47 = v22
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_nopad_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v217 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-24), v8+int32(-56))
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
	v225 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-48), v8+int32(-56))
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
func F_my_uca_strnncollsp_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l4 + l5
	v23 = v8 + int32(-24)
	v25 = v8 + int32(-48)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v39 = v37 - v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v42 = v40 - v41
	if base.Ui32(v39) < base.Ui32(v42) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v301
L2:
	;
	if v194 != 0 {
		v301 = v194
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v194 = v176
	goto L2
L4:
	;
	v44 = v39
	goto L6
L5:
	;
	v44 = v42
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v44) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v48 = v26 + int32(655360)
	v52 = v41
	v54 = v44
	goto L10
L8:
	;
	v123 = v41
	v125 = v44
	goto L9
L9:
	;
	if v125 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v68 = int32(2)
	v70 = v48 + v63<<(uint(int32(10))%32) + v67<<(uint(v68)%32)
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	v73 = v71 << (uint(int32(16)) % 32)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v68)), 0, 2))))
	v77 = v73 | v76
	if v77 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v123 = v114
	v125 = v117
	goto L9
L12:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
	v85 = int32(2)
	v87 = v48 + v80<<(uint(int32(10))%32) + v84<<(uint(v85)%32)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))))
	v90 = v88 << (uint(int32(16)) % 32)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v85)), 0, 2))))
	v94 = v90 | v93
	if v94 != v77 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v94 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v62 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v114 = v112 + v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v114
	v117 = v54 - v109
	if base.Ui32(int32(1)) < base.Ui32(v117) {
		v52 = v114
		v54 = v117
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v99 = int32(0)
	if base.B2i32(v73 == v90)&base.B2i32(base.B2i32(v76 == v99) != base.B2i32(v93 == v99)) != 0 {
		v176 = v7
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v77) < base.Ui32(v94) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v108 = int32(-1)
	goto L20
L19:
	;
	v108 = int32(1)
	goto L20
L20:
	;
	v194 = v108
	goto L2
L21:
	;
	goto L11
L22:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v135-v136 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	if v140-v123 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v145 = v26 + int32(917504)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v146<<(uint(int32(1))%32))), 0, 2))))
	if v150 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v153<<(uint(int32(1))%32))), 0, 2))))
	if v157 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v160 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v136 + v160
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v163 + v160
	v176 = v150 - v157
	goto L3
L27:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v196) <= base.Ui32(v195) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v200) <= base.Ui32(v199) {
		v301 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v216 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v216 <= int32(0) {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	goto L33
L35:
	;
	return int32(0)
L36:
	;
	v224 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v216 <= int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	if v216 == v224 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	if int32(0) <= v216 {
		goto L50
	} else {
		goto L51
	}
L41:
	;
	if int32(0) <= v224 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v240<<(uint(int32(6))%32))), 0, 2))))
	v247 = v216
	goto L43
L43:
	;
	if v247 != v244 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v301 = int32(0)
	goto L1
L45:
	;
	v301 = v247 - v244
	goto L1
L46:
	;
	goto L47
L47:
	;
	v259 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L35
	} else {
		goto L48
	}
L48:
	;
	if int32(0) < v259 {
		v247 = v259
		goto L43
	} else {
		goto L49
	}
L49:
	;
	goto L44
L50:
	;
	v301 = v216 - v224
	goto L1
L51:
	;
	if v224 <= int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))))
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v274<<(uint(int32(6))%32))), 0, 2))))
	v283 = v224
	goto L53
L53:
	;
	if v278 != v283 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v301 = int32(0)
	goto L1
L55:
	;
	v301 = v278 - v283
	goto L1
L56:
	;
	goto L57
L57:
	;
	v293 = F_my_uca_scanner_next_utf8mb3(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L35
	} else {
		goto L58
	}
L58:
	;
	if int32(0) < v293 {
		v283 = v293
		goto L53
	} else {
		goto L59
	}
L59:
	;
	goto L54
}
func F_my_uca_strnncollsp_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = F_my_uca_strnncollsp_onelevel_utf8mb3(m, l0, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_uca_strnxfrm_multilevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	F_my_uca_strnxfrm_nopad_onelevel_utf16(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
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
	F_my_uca_strnxfrm_onelevel_utf16(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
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
func F_my_uca_strnxfrm_nopad_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310, v310__h uint64
	_, _ = v310, v310__h
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = l4
	v25 = l2 + l3
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m, l0, l1, v23, l2, v25, v21+int32(12), l5, l6)
	mBase = m.M
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l7&int32(64) == int32(0) {
		v174 = v29
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
		if v34 == int32(0) {
			v174 = v29
		} else {
			v39 = int32(base.Ui32(l3-v29) >> (uint(int32(1)) % 32))
			v40 = base.B2i32(base.Ui32(v39) < base.Ui32(v34))
			if base.Ui32(v39) < base.Ui32(v34) {
				v41 = v39
			} else {
				v41 = v34
			}
			if v39 == int32(0) {
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(24))), 0, 4)))
				if v50 == int32(1) {
					v53 = int32(32)
				} else {
					v53 = int32(2)
				}
				if v50 != 0 {
					v55 = v53
				} else {
					v55 = int32(512)
				}
				v57 = int32(base.Ui32(v55) >> (uint(int32(8)) % 32))
				v58 = l2 + v29
				if base.Ui32(v41) < base.Ui32(int32(16)) {
					v100 = v58
					v103 = v41
					v118 = v100
					v121 = v103
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v57)
						v136 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v136)), 0, 1))) = uint8(v55)
						v142 = v121 - v136
						if v142 != 0 {
							v118 = v118 + int32(2)
							v121 = v142
							continue
						} else {
							break
						}
						break
					}
				} else {
					v66, v66__h = base.Simd_p_fx208(m, v57, v55)
					v68 = v41 & int32(2147483632)
					v78 = v68
					v80 = v58
					for {
						base.Simd_p_v128_store(m, v80, int32(0), v66, v66__h)
						v92 = int32(16)
						base.Simd_p_v128_store(m, v80, v92, v66, v66__h)
						v97 = v78 - v92
						if v97 != 0 {
							v78 = v97
							v80 = v80 + int32(32)
							continue
						} else {
							break
						}
						break
					}
					if v41 == v68 {
					} else {
						v100 = v58 + v68<<(uint(int32(1))%32)
						v103 = v41 & int32(15)
						v118 = v100
						v121 = v103
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v57)
							v136 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v136)), 0, 1))) = uint8(v55)
							v142 = v121 - v136
							if v142 != 0 {
								v118 = v118 + int32(2)
								v121 = v142
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v161 | v40
			v174 = v29 + v41<<(uint(int32(1))%32)
		}
	}
	v183 = l2 + v174
	v190 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		if v190 != 0 {
			v194 = v183 - int32(1)
			if base.Ui32(v194) < base.Ui32(l2) {
			} else {
				v196 = l2
				v200 = v194
				for {
					v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
					v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
					v206 = int32(-1)
					v207 = v205 ^ v206
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v207)
					v210 = v204 ^ v206
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v210)
					v212 = int32(1)
					v213 = v196 + v212
					v215 = v200 - v212
					if base.Ui32(v213) <= base.Ui32(v215) {
						v196 = v213
						v200 = v215
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v183) <= base.Ui32(l2) {
			} else {
				v218 = v183 - l2
				if base.Ui32(v218) < base.Ui32(int32(16)) {
					v246 = l2
					v254 = v246
					for {
						v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
						v260 = v258 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v260)
						v263 = v254 + int32(1)
						if v263 != v183 {
							v254 = v263
							continue
						} else {
							break
						}
						break
					}
				} else {
					v222 = v218 & int32(-16)
					v224 = l2
					v226 = v222
					for {
						v232 = int32(0)
						base.Simd_p_fx3(m, v224)
						v237 = int32(16)
						v240 = v226 - v237
						if v240 != 0 {
							v224 = v224 + v237
							v226 = v240
							continue
						} else {
							break
						}
						break
					}
					if v218 == v222 {
					} else {
						v246 = l2 + v222
						v254 = v246
						for {
							v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
							v260 = v258 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v260)
							v263 = v254 + int32(1)
							if v263 != v183 {
								v254 = v263
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
	} else {
		if v190 == int32(0) {
		} else {
			v268 = v183 - int32(1)
			if base.Ui32(v268) <= base.Ui32(l2) {
			} else {
				v273 = v183 - int32(2)
				v275 = l2 + int32(1)
				if base.Ui32(v275) < base.Ui32(v273) {
					v277 = v273
				} else {
					v277 = v275
				}
				v278 = l2 ^ int32(-1) + v277
				v280 = base.B2i32(v278 != int32(0))
				v282 = int32(1)
				v284 = int32(base.Ui32(v278-v280)>>(uint(v282)%32)) + v280
				v286 = v284 + v282
				if base.Ui32(v286) < base.Ui32(int32(32)) {
					v329 = l2
					v332 = v268
					v337 = v329
					v340 = v332
					for {
						v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
						v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
						v348 = int32(1)
						v349 = v337 + v348
						v351 = v340 - v348
						if base.Ui32(v349) < base.Ui32(v351) {
							v337 = v349
							v340 = v351
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(v183) <= base.Ui32(l2) {
						v298 = v286 & int32(-16)
						v301 = l2
						v303 = v183 - int32(16)
						v304 = v298
						for {
							v309 = int32(0)
							v313, v313__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v310, v310__h, v312, v312__h, v314, v314__h, v318, v318__h = base.Simd_p_fx6(m, v303, v309, v301, v313, v313__h)
							v321 = int32(16)
							v326 = v304 - v321
							if v326 != 0 {
								v301 = v301 + v321
								v303 = v303 - v321
								v304 = v326
								continue
							} else {
								break
							}
							break
						}
						if v286 == v298 {
						} else {
							v329 = l2 + v298
							v332 = v268 - v298
							v337 = v329
							v340 = v332
							for {
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
								v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
								v348 = int32(1)
								v349 = v337 + v348
								v351 = v340 - v348
								if base.Ui32(v349) < base.Ui32(v351) {
									v337 = v349
									v340 = v351
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v275+v284) <= base.Ui32(v183+(v284^int32(-1))) {
							v298 = v286 & int32(-16)
							v301 = l2
							v303 = v183 - int32(16)
							v304 = v298
							for {
								v309 = int32(0)
								v313, v313__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v310, v310__h, v312, v312__h, v314, v314__h, v318, v318__h = base.Simd_p_fx6(m, v303, v309, v301, v313, v313__h)
								v321 = int32(16)
								v326 = v304 - v321
								if v326 != 0 {
									v301 = v301 + v321
									v303 = v303 - v321
									v304 = v326
									continue
								} else {
									break
								}
								break
							}
							if v286 == v298 {
							} else {
								v329 = l2 + v298
								v332 = v268 - v298
								v337 = v329
								v340 = v332
								for {
									v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
									v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
									v348 = int32(1)
									v349 = v337 + v348
									v351 = v340 - v348
									if base.Ui32(v349) < base.Ui32(v351) {
										v337 = v349
										v340 = v351
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v329 = l2
							v332 = v268
							v337 = v329
							v340 = v332
							for {
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
								v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
								v348 = int32(1)
								v349 = v337 + v348
								v351 = v340 - v348
								if base.Ui32(v349) < base.Ui32(v351) {
									v337 = v349
									v340 = v351
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
		}
	}
	if l7&int32(128) == int32(0) {
		v372 = v183
	} else {
		if base.Ui32(l3) <= base.Ui32(v174) {
			v372 = v183
		} else {
			v366 = l3 - v174
			if v366 == int32(0) {
				v372 = v25
			} else {
				base.MemoryFill(m, v183, int32(0), v366)
				v372 = v25
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v372 - l2
	m.G0 = v21 + int32(16)
	return
}
func F_my_uca_strnxfrm_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v290 int32
	_ = v290
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf8mb4(m, v20+int32(8), v20)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	if l8&int32(64) == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L26
	}
L2:
	;
	if base.Ui32(v38) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	return
L4:
	;
	if v31 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v104 = l5
	v116 = l3
	goto L7
L6:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v118 = v117 - l6
	v119 = v116 - l3
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v121 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v104 = v42 - int32(1)
	v116 = v38 + int32(2)
	goto L7
L9:
	;
	v38 = l3
	v42 = l5
	v44 = v31
	goto L12
L10:
	;
	v74 = l3
	goto L11
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = int32(0)
	v146 = v90 - l6
	v149 = v74 - l3
	v156 = int32(2)
	goto L1
L12:
	;
	if base.Ui32(l4-int32(1)) <= base.Ui32(v38) {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v74 = v70
	goto L11
L14:
	;
	v55 = int32(8)
	v61 = v44<<(uint(v55)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v61)
	v65 = F_my_uca_scanner_next_utf8mb4(m, v20+v55, v20)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v65 <= int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v70 = v38 + int32(2)
	v72 = v42 - int32(1)
	if v72 != 0 {
		v38 = v70
		v42 = v72
		v44 = v65
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v122 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v120 + v122
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v126 != 0 {
		v144 = v104
		v146 = v118
		v149 = v119
		v156 = v122
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v144 = v104
	v146 = v118
	v149 = v119
	v156 = int32(0)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v130 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v130)
	v134 = v38 + int32(1)
	goto L24
L23:
	;
	v134 = v38
	goto L24
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = v42
	v146 = v135 - l6
	v149 = v134 - l3
	v156 = int32(2)
	goto L1
L25:
	;
	v309 = l3 + v302
	v316 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	if v144 == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v166 = l3 + v149
	v169 = int32(base.Ui32(l4-v166) >> (uint(int32(1)) % 32))
	v170 = base.B2i32(base.Ui32(v169) < base.Ui32(v144))
	if base.Ui32(v169) < base.Ui32(v144) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v171 = v169
	goto L30
L29:
	;
	v171 = v144
	goto L30
L30:
	;
	if v169 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 | v170
	v290 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290
	v302 = v290
	goto L25
L32:
	;
	v176 = int32(8)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v176)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v183<<(uint(int32(6))%32))), 0, 2))))
	v189 = int32(base.Ui32(v187) >> (uint(v176) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v247 = v230
	v251 = v234
	goto L41
L34:
	;
	v230 = v166
	v234 = v171
	goto L33
L35:
	;
	goto L36
L36:
	;
	v197, v197__h = base.Simd_p_fx208(m, v189, v187)
	v199 = v171 & int32(2147483632)
	v210 = v166
	v214 = v199
	goto L37
L37:
	;
	base.Simd_p_v128_store(m, v210, int32(0), v197, v197__h)
	v222 = int32(16)
	base.Simd_p_v128_store(m, v210, v222, v197, v197__h)
	v227 = v214 - v222
	if v227 != 0 {
		v210 = v210 + int32(32)
		v214 = v227
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v171 == v199 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v230 = v166 + v199<<(uint(int32(1))%32)
	v234 = v171 & int32(15)
	goto L33
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v189)
	v264 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v264)), 0, 1))) = uint8(v187)
	v270 = v251 - v264
	if v270 != 0 {
		v247 = v247 + int32(2)
		v251 = v270
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L31
L43:
	;
	goto L42
L44:
	;
	m.G0 = v20 + int32(32)
	return
L45:
	;
	goto L44
L46:
	;
	if v316 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	if v316 == int32(0) {
		goto L45
	} else {
		goto L68
	}
L49:
	;
	v320 = v309 - int32(1)
	if base.Ui32(v320) < base.Ui32(l3) {
		goto L45
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L56
	}
L52:
	;
	v322 = l3
	v326 = v320
	goto L53
L53:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v332 = int32(-1)
	v333 = v331 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v333)
	v336 = v330 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))) = uint8(v336)
	v338 = int32(1)
	v339 = v322 + v338
	v341 = v326 - v338
	if base.Ui32(v339) <= base.Ui32(v341) {
		v322 = v339
		v326 = v341
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L45
L55:
	;
	goto L54
L56:
	;
	v344 = v309 - l3
	if base.Ui32(v344) < base.Ui32(int32(16)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v380 = v372
	goto L65
L58:
	;
	v372 = l3
	goto L57
L59:
	;
	goto L60
L60:
	;
	v348 = v344 & int32(-16)
	v350 = l3
	v352 = v348
	goto L61
L61:
	;
	v358 = int32(0)
	base.Simd_p_fx3(m, v350)
	v363 = int32(16)
	v366 = v352 - v363
	if v366 != 0 {
		v350 = v350 + v363
		v352 = v366
		goto L61
	} else {
		goto L63
	}
L62:
	;
	if v344 == v348 {
		goto L45
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v372 = l3 + v348
	goto L57
L65:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v386 = v384 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))) = uint8(v386)
	v389 = v380 + int32(1)
	if v389 != v309 {
		v380 = v389
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L45
L67:
	;
	goto L66
L68:
	;
	v394 = v309 - int32(1)
	if base.Ui32(v394) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L69
	}
L69:
	;
	v399 = v309 - int32(2)
	v401 = l3 + int32(1)
	if base.Ui32(v401) < base.Ui32(v399) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v463 = v455
	v466 = v458
	goto L84
L71:
	;
	v403 = v399
	goto L73
L72:
	;
	v403 = v401
	goto L73
L73:
	;
	v404 = l3 ^ int32(-1) + v403
	v406 = base.B2i32(v404 != int32(0))
	v408 = int32(1)
	v410 = int32(base.Ui32(v404-v406)>>(uint(v408)%32)) + v406
	v412 = v410 + v408
	if base.Ui32(v412) < base.Ui32(int32(32)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v455 = l3
	v458 = v394
	goto L70
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v424 = v412 & int32(-16)
	v427 = l3
	v429 = v309 - int32(16)
	v430 = v424
	goto L80
L78:
	;
	if base.Ui32(v401+v410) <= base.Ui32(v309+(v410^int32(-1))) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v455 = l3
	v458 = v394
	goto L70
L80:
	;
	v435 = int32(0)
	v439, v439__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v429, v427, v439, v439__h)
	v447 = int32(16)
	v452 = v430 - v447
	if v452 != 0 {
		v427 = v427 + v447
		v429 = v429 - v447
		v430 = v452
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v412 == v424 {
		goto L45
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v455 = l3 + v424
	v458 = v394 - v424
	goto L70
L84:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v471)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v470)
	v474 = int32(1)
	v475 = v463 + v474
	v477 = v466 - v474
	if base.Ui32(v475) < base.Ui32(v477) {
		v463 = v475
		v466 = v477
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L45
L86:
	;
	goto L85
}
func F_my_uca_strnxfrm_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	if l7&int32(64) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v16 = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v18 = l2 + l3
			F_my_uca_strnxfrm_onelevel_utf32(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v22 = l2 + v21
				if l7&int32(128) == int32(0) {
					v62 = v22
				} else {
					if base.Ui32(l3) <= base.Ui32(v21) {
						v62 = v22
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v29 = int32(8)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
						v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
						v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
						v49 = v22
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
							v54 = v49 + int32(1)
							if base.Ui32(v54) < base.Ui32(v18) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
								v59 = v49 + int32(2)
							} else {
								v59 = v54
							}
							if base.Ui32(v59) < base.Ui32(v18) {
								v49 = v59
								continue
							} else {
								break
							}
							break
						}
						v62 = v59
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
				return
			}
		}
	} else {
		v16 = l6
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v18 = l2 + l3
		F_my_uca_strnxfrm_onelevel_utf32(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = l2 + v21
			if l7&int32(128) == int32(0) {
				v62 = v22
			} else {
				if base.Ui32(l3) <= base.Ui32(v21) {
					v62 = v22
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v29 = int32(8)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
					v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
					v49 = v22
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
						v54 = v49 + int32(1)
						if base.Ui32(v54) < base.Ui32(v18) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
							v59 = v49 + int32(2)
						} else {
							v59 = v54
						}
						if base.Ui32(v59) < base.Ui32(v18) {
							v49 = v59
							continue
						} else {
							break
						}
						break
					}
					v62 = v59
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
			return
		}
	}
}
