package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_internal_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if base.Ui32(l2) <= base.Ui32(l1) {
		v242 = l1
		v243 = l4
		v246 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v243 - l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242 - l1
	if base.Ui32(v243) < base.Ui32(l5) {
		goto L62
	} else {
		goto L63
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v25 = v18
	v26 = l1
	v27 = l4
	v30 = v7
	goto L3
L3:
	;
	if v25 == int32(0) {
		v242 = v26
		v243 = v27
		v246 = v30
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v242 = v228
	v243 = v226
	v246 = v233
	goto L1
L5:
	;
	if base.Ui32(l5) <= base.Ui32(v27) {
		v242 = v26
		v243 = v27
		v246 = v30
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if int32(0) <= v34 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v231 = v229 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v231
	v233 = v227 | v30
	if base.Ui32(v228) < base.Ui32(l2) {
		v25 = v231
		v26 = v228
		v27 = v226
		v30 = v233
		goto L3
	} else {
		goto L61
	}
L8:
	;
	v226 = v221
	v227 = v222
	v228 = v26 + int32(2)
	goto L7
L9:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(int32(1))%32))), 8966560, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v39
	v42 = int32(base.Ui32(v39) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v42)
	v44 = int32(2)
	if l2-v26 < v44 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v59 = int32(0)
	if base.Ui32(l5) <= base.Ui32(v27) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v49 = v44
	goto L14
L13:
	;
	v49 = int32(0)
	goto L14
L14:
	;
	v50 = int32(1)
	v51 = v27 + v50
	v53 = v26 + v50
	if base.Ui32(l2) <= base.Ui32(v53) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v226 = v51
	v227 = v49
	v228 = v53
	goto L7
L16:
	;
	goto L17
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v55)
	v221 = v51
	v222 = v49
	goto L8
L18:
	;
	if v182 <= int32(0) {
		v242 = v26
		v243 = v27
		v246 = v30
		goto L1
	} else {
		goto L51
	}
L19:
	;
	v182 = int32(-101)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v67 = v65 & int32(255)
	if int32(0) <= v65 {
		v167 = v67
		v169 = int32(1)
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v182 = v174
	goto L18
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 4))) = v167
	v174 = v169
	goto L22
L24:
	;
	if base.Ui32(v65) < base.Ui32(int32(-62)) {
		v174 = v59
		goto L22
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v65) <= base.Ui32(int32(-33)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if base.Ui32(l5) < base.Ui32(v27+int32(2)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v65) <= base.Ui32(int32(-17)) {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v182 = int32(-102)
	goto L18
L30:
	;
	goto L31
L31:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	v83 = (v79 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v83) {
		v174 = v59
		goto L22
	} else {
		goto L32
	}
L32:
	;
	v167 = v67<<(uint(int32(6))%32)&int32(1984) | v83
	v169 = int32(2)
	goto L23
L33:
	;
	if base.Ui32(l5) < base.Ui32(v27+int32(3)) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v65) {
		v174 = v59
		goto L22
	} else {
		goto L42
	}
L36:
	;
	v182 = int32(-103)
	goto L18
L37:
	;
	goto L38
L38:
	;
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	if int32(-65) < v98 {
		v174 = v59
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 1))))
	if int32(-65) < v101 {
		v174 = v59
		goto L22
	} else {
		goto L40
	}
L40:
	;
	if base.B2i32(v65 == int32(-32))&base.B2i32(base.Ui32(v98) < base.Ui32(int32(-96))) != 0 {
		v174 = v59
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v109 = int32(63)
	v167 = v101&v109 | (v67<<(uint(int32(12))%32)&int32(61440) | v98&v109<<(uint(int32(6))%32))
	v169 = int32(3)
	goto L23
L42:
	;
	if base.Ui32(l5) < base.Ui32(v27+int32(4)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v182 = int32(-104)
	goto L18
L44:
	;
	goto L45
L45:
	;
	v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	if int32(-65) < v128 {
		v174 = v59
		goto L22
	} else {
		goto L46
	}
L46:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 1))))
	if int32(-65) < v131 {
		v174 = v59
		goto L22
	} else {
		goto L47
	}
L47:
	;
	v134 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 3, 1))))
	if int32(-65) < v134 {
		v174 = v59
		goto L22
	} else {
		goto L48
	}
L48:
	;
	if base.B2i32(v65 == int32(-16))&base.B2i32(base.Ui32(v128) < base.Ui32(int32(-112))) != 0 {
		v174 = v59
		goto L22
	} else {
		goto L49
	}
L49:
	;
	if base.B2i32(v65 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v128)) != 0 {
		v174 = v59
		goto L22
	} else {
		goto L50
	}
L50:
	;
	v147 = int32(63)
	v167 = v134&v147 | (v67<<(uint(int32(18))%32)&int32(1835008) | v128&v147<<(uint(int32(12))%32) | v131&v147<<(uint(int32(6))%32))
	v169 = int32(4)
	goto L23
L51:
	;
	v185 = v27 + v182
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v187) {
		v204 = int32(65533)
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v204
	v207 = int32(base.Ui32(v204) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v207)
	v209 = int32(2)
	if l2-v26 < v209 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v187)>>(uint(int32(6))%32))&int32(67108860))), 18129440, 4)))
	if v194 == int32(0) {
		v204 = v187
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v187&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v204 = v202
	goto L52
L55:
	;
	v214 = v209
	goto L57
L56:
	;
	v214 = int32(0)
	goto L57
L57:
	;
	v216 = v26 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v216) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v226 = v185
	v227 = v214
	v228 = v216
	goto L7
L59:
	;
	goto L60
L60:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v218)
	v221 = v185
	v222 = v214
	goto L8
L61:
	;
	goto L4
L62:
	;
	v254 = int32(2)
	goto L64
L63:
	;
	v254 = int32(0)
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v254 | v246
	m.G0 = v15 + int32(16)
	return
}
func F_my_strnxfrm_nopad_ucs2_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	v9 = int32(0)
	v15 = l5 + l6
	v16 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v85 - l5
	if base.Ui32(v85) < base.Ui32(v15) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v77 = l2
	v80 = l4
	v85 = l5
	v87 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = l4
	v25 = l2
	v27 = l5
	v30 = v9
	goto L5
L5:
	;
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v77 = v25
	v80 = v23
	v85 = v27
	v87 = v30
	goto L1
L7:
	;
	goto L6
L8:
	;
	v36 = v27 + int32(2)
	if base.Ui32(v15) < base.Ui32(v36) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1))), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41<<(uint(int32(2))%32))), 18129440, 4)))
	if v44 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v56 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v56)
	v58 = int32(2)
	if v16-v25 < v58 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v54 = v41<<(uint(int32(8))%32) | v40
	goto L10
L12:
	;
	goto L13
L13:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v40<<(uint(int32(1))%32))), 0, 2))))
	v54 = v53
	goto L10
L14:
	;
	v63 = v58
	goto L16
L15:
	;
	v63 = int32(0)
	goto L16
L16:
	;
	v65 = v25 + int32(1)
	if base.Ui32(v65) < base.Ui32(v16) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))) = uint8(v54)
	v70 = v25 + int32(2)
	goto L19
L18:
	;
	v70 = v65
	goto L19
L19:
	;
	v71 = v30 | v63
	v73 = v23 - int32(1)
	if base.Ui32(v70) < base.Ui32(v16) {
		v23 = v73
		v25 = v70
		v27 = v36
		v30 = v71
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v77 = v70
	v80 = v73
	v85 = v36
	v87 = v71
	goto L1
L21:
	;
	v95 = int32(2)
	goto L23
L22:
	;
	v95 = int32(0)
	goto L23
L23:
	;
	v96 = v95 | v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v96
	if l7&int32(64) == int32(0) {
		v117 = v77
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v126 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L38
	} else {
		goto L39
	}
L25:
	;
	if v80 == int32(0) {
		v117 = v77
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v105 = l3 - (v77 - l2)
	v107 = v80 << (uint(int32(1)) % 32)
	if base.Ui32(v105) < base.Ui32(v107) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v96 | int32(1)
	goto L29
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(v105) < base.Ui32(v107) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v113 = v105
	goto L32
L31:
	;
	v113 = v107
	goto L32
L32:
	;
	if v113 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	base.MemoryFill(m, v77, int32(0), v113)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v117 = v77 + v113
	goto L24
L36:
	;
	if l7&int32(128) == int32(0) {
		v305 = v117
		goto L79
	} else {
		goto L80
	}
L37:
	;
	goto L36
L38:
	;
	if v126 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	if v126 == int32(0) {
		goto L37
	} else {
		goto L60
	}
L41:
	;
	v130 = v117 - int32(1)
	if base.Ui32(v130) < base.Ui32(l2) {
		goto L37
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(v117) <= base.Ui32(l2) {
		goto L37
	} else {
		goto L48
	}
L44:
	;
	v132 = l2
	v136 = v130
	goto L45
L45:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v142 = int32(-1)
	v143 = v141 ^ v142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v143)
	v146 = v140 ^ v142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v146)
	v148 = int32(1)
	v149 = v132 + v148
	v151 = v136 - v148
	if base.Ui32(v149) <= base.Ui32(v151) {
		v132 = v149
		v136 = v151
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L37
L47:
	;
	goto L46
L48:
	;
	v154 = v117 - l2
	if base.Ui32(v154) < base.Ui32(int32(16)) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v190 = v182
	goto L57
L50:
	;
	v182 = l2
	goto L49
L51:
	;
	goto L52
L52:
	;
	v158 = v154 & int32(-16)
	v160 = l2
	v162 = v158
	goto L53
L53:
	;
	v168 = int32(0)
	base.Simd_p_fx3(m, v160)
	v173 = int32(16)
	v176 = v162 - v173
	if v176 != 0 {
		v160 = v160 + v173
		v162 = v176
		goto L53
	} else {
		goto L55
	}
L54:
	;
	if v154 == v158 {
		goto L37
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v182 = l2 + v158
	goto L49
L57:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v196 = v194 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v196)
	v199 = v190 + int32(1)
	if v199 != v117 {
		v190 = v199
		goto L57
	} else {
		goto L59
	}
L58:
	;
	goto L37
L59:
	;
	goto L58
L60:
	;
	v204 = v117 - int32(1)
	if base.Ui32(v204) <= base.Ui32(l2) {
		goto L37
	} else {
		goto L61
	}
L61:
	;
	v209 = v117 - int32(2)
	v211 = l2 + int32(1)
	if base.Ui32(v211) < base.Ui32(v209) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v273 = v265
	v276 = v268
	goto L76
L63:
	;
	v213 = v209
	goto L65
L64:
	;
	v213 = v211
	goto L65
L65:
	;
	v214 = l2 ^ int32(-1) + v213
	v216 = base.B2i32(v214 != int32(0))
	v218 = int32(1)
	v220 = int32(base.Ui32(v214-v216)>>(uint(v218)%32)) + v216
	v222 = v220 + v218
	if base.Ui32(v222) < base.Ui32(int32(32)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v265 = l2
	v268 = v204
	goto L62
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v117) <= base.Ui32(l2) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v234 = v222 & int32(-16)
	v237 = l2
	v239 = v117 - int32(16)
	v240 = v234
	goto L72
L70:
	;
	if base.Ui32(v211+v220) <= base.Ui32(v117+(v220^int32(-1))) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v265 = l2
	v268 = v204
	goto L62
L72:
	;
	v245 = int32(0)
	v249, v249__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v239, v237, v249, v249__h)
	v257 = int32(16)
	v262 = v240 - v257
	if v262 != 0 {
		v237 = v237 + v257
		v239 = v239 - v257
		v240 = v262
		goto L72
	} else {
		goto L74
	}
L73:
	;
	if v222 == v234 {
		goto L37
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	v265 = l2 + v234
	v268 = v204 - v234
	goto L62
L76:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))) = uint8(v281)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v280)
	v284 = int32(1)
	v285 = v273 + v284
	v287 = v276 - v284
	if base.Ui32(v285) < base.Ui32(v287) {
		v273 = v285
		v276 = v287
		goto L76
	} else {
		goto L78
	}
L77:
	;
	goto L37
L78:
	;
	goto L77
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v305 - l2
	return
L80:
	;
	if base.Ui32(v16) <= base.Ui32(v117) {
		v305 = v117
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v302 = v16 - v117
	if v302 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	base.MemoryFill(m, v117, int32(0), v302)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v305 = v16
	goto L79
}
