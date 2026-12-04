package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_internal_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	v7 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		v144 = l4
		v145 = l1
		v148 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v144 - l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v145 - l1
	if l5 != v144 {
		goto L37
	} else {
		goto L38
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v22 = v15
	v23 = l4
	v24 = l1
	v27 = v7
	goto L3
L3:
	;
	if v22 == int32(0) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v144 = v126
	v145 = v130
	v148 = v135
	goto L1
L5:
	;
	if base.Ui32(l5) <= base.Ui32(v23) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if int32(0) <= v32 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v133 = v131 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v133
	v135 = v128 | v27
	if base.Ui32(v130) < base.Ui32(l2) {
		v22 = v133
		v23 = v126
		v24 = v130
		v27 = v135
		goto L3
	} else {
		goto L36
	}
L8:
	;
	v126 = v119
	v128 = v121
	v130 = v24 + int32(2)
	goto L7
L9:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v35)
	v37 = int32(2)
	if l2-v24 < v37 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v32) < base.Ui32(int32(-62)) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L18
	}
L12:
	;
	v42 = v37
	goto L14
L13:
	;
	v42 = v35
	goto L14
L14:
	;
	v43 = int32(1)
	v44 = v23 + v43
	v46 = v24 + v43
	if base.Ui32(l2) <= base.Ui32(v46) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v126 = v44
	v128 = v42
	v130 = v46
	goto L7
L16:
	;
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v32)
	v119 = v44
	v121 = v42
	goto L8
L18:
	;
	v52 = v32 & int32(255)
	if base.Ui32(v32) <= base.Ui32(int32(-33)) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v105 = int32(base.Ui32(v100) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v105)
	v107 = int32(2)
	if l2-v24 < v107 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	if base.Ui32(l5) < base.Ui32(v23+int32(2)) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v32) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L25
	}
L23:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v62 = (v58 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v62) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v100 = v52<<(uint(int32(6))%32)&int32(1984) | v62
	v103 = int32(2)
	goto L19
L25:
	;
	if base.Ui32(l5) < base.Ui32(v23+int32(3)) {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v76 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	if int32(-65) < v76 {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	if int32(-65) < v79 {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if base.B2i32(v32 == int32(-32))&base.B2i32(base.Ui32(v76) < base.Ui32(int32(-96))) != 0 {
		v144 = v23
		v145 = v24
		v148 = v27
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(63)
	v100 = v79&v87 | (v52<<(uint(int32(12))%32)&int32(61440) | v76&v87<<(uint(int32(6))%32))
	v103 = int32(3)
	goto L19
L30:
	;
	v112 = v107
	goto L32
L31:
	;
	v112 = int32(0)
	goto L32
L32:
	;
	v113 = v23 + v103
	v115 = v24 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v115) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v126 = v113
	v128 = v112
	v130 = v115
	goto L7
L34:
	;
	goto L35
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v100)
	v119 = v113
	v121 = v112
	goto L8
L36:
	;
	goto L4
L37:
	;
	v157 = int32(2)
	goto L39
L38:
	;
	v157 = int32(0)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157 | v148
	return
}
func F_my_strnxfrm_mb_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	v8 = int32(0)
	v16 = l5 + l6
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if base.Ui32(l2+l6) <= base.Ui32(l3) {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v345
	return
L2:
	;
	v344 = v326 - l5
	v345 = v327 - l2
	v352 = int32(0)
	goto L1
L3:
	;
	if l6 == int32(0) {
		v326 = l5
		v327 = l2
		goto L2
	} else {
		goto L76
	}
L4:
	;
	v344 = v238 - l5
	v345 = v239 - l2
	v352 = v240 | v244
	goto L1
L5:
	;
	v238 = v222
	v239 = v223
	v240 = v224
	v244 = int32(0)
	goto L4
L6:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v17 != 0 {
		goto L31
	} else {
		goto L32
	}
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v20) < base.Ui32(l6) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if l6 != 0 {
		goto L6
	} else {
		goto L30
	}
L10:
	;
	if v17 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	if l6 == int32(0) {
		v326 = l5
		v327 = l2
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v33 = l5
	v34 = l2
	goto L13
L13:
	;
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if int32(0) <= v41 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v326 = v89
	v327 = v90
	goto L2
L15:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v91 - int32(1)
	if base.Ui32(v89) < base.Ui32(v16) {
		v33 = v89
		v34 = v90
		goto L13
	} else {
		goto L29
	}
L16:
	;
	v84 = int32(1)
	v89 = v82 + v84
	v90 = v83 + v84
	goto L15
L17:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v17)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v45)
	v82 = v33
	v83 = v34
	goto L16
L18:
	;
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32) int32)(m, l1, v33, v16)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v79)
	v82 = v77
	v83 = v78
	goto L16
L21:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v71)
	v73 = int32(1)
	v77 = v69 + v73
	v78 = v70 + v73
	goto L20
L22:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v63)
	v65 = int32(1)
	v69 = v61 + v65
	v70 = v62 + v65
	goto L21
L23:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v55)
	v57 = int32(1)
	v61 = v33 + v57
	v62 = v34 + v57
	goto L22
L24:
	;
	return
L25:
	;
	if int32(1) < v49 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v54 = v49
	goto L28
L27:
	;
	v54 = int32(0)
	goto L28
L28:
	;
	switch v54 {
	case 0:
		v77 = v33
		v78 = v34
		goto L20
	default:
		v89 = v33
		v90 = v34
		goto L15
	case 2:
		v69 = v33
		v70 = v34
		goto L21
	case 3:
		v61 = v33
		v62 = v34
		goto L22
	case 4:
		goto L23
	}
L29:
	;
	goto L14
L30:
	;
	v222 = l5
	v223 = l2
	v224 = v8
	goto L5
L31:
	;
	v97 = int32(2)
	v104 = v96
	v105 = l5
	v106 = l2
	v107 = v8
	goto L34
L32:
	;
	goto L33
L33:
	;
	v158 = int32(2)
	v165 = v96
	v166 = l5
	v167 = l2
	v168 = v8
	goto L55
L34:
	;
	if v104 == int32(0) {
		v238 = v105
		v239 = v106
		v240 = v107
		v244 = v97
		goto L4
	} else {
		goto L36
	}
L35:
	;
	v222 = v152
	v223 = v148
	v224 = v149
	goto L5
L36:
	;
	if base.Ui32(l3) <= base.Ui32(v106) {
		v238 = v105
		v239 = v106
		v240 = v107
		v244 = v97
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v116 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v155 = v153 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v155
	if base.Ui32(v152) < base.Ui32(v16) {
		v104 = v155
		v105 = v152
		v106 = v148
		v107 = v149
		goto L34
	} else {
		goto L54
	}
L39:
	;
	v139 = base.B2i32(base.Ui32(l3) < base.Ui32(v121+v106))
	if base.Ui32(l3) < base.Ui32(v121+v106) {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 88, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32) int32)(m, l1, v105, v16)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L24
	} else {
		goto L43
	}
L41:
	;
	v127 = v116
	goto L42
L42:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v127&int32(255))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v131)
	v133 = int32(1)
	v148 = v106 + v133
	v149 = v107
	v152 = v105 + v133
	goto L38
L43:
	;
	if int32(1) < v121 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v127 = v125
	goto L42
L45:
	;
	v140 = l3 - v106
	goto L47
L46:
	;
	v140 = v121
	goto L47
L47:
	;
	if v140 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	base.MemoryCopy(m, v106, v105, v140)
	goto L50
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(l3) < base.Ui32(v121+v106) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v144 = v107 | int32(2)
	goto L53
L52:
	;
	v144 = v107
	goto L53
L53:
	;
	v148 = v106 + v140
	v149 = v144
	v152 = v121 + v105
	goto L38
L54:
	;
	goto L35
L55:
	;
	if v165 == int32(0) {
		v238 = v166
		v239 = v167
		v240 = v168
		v244 = v158
		goto L4
	} else {
		goto L57
	}
L56:
	;
	v222 = v209
	v223 = v205
	v224 = v206
	goto L5
L57:
	;
	if base.Ui32(l3) <= base.Ui32(v167) {
		v238 = v166
		v239 = v167
		v240 = v168
		v244 = v158
		goto L4
	} else {
		goto L58
	}
L58:
	;
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v177 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v212 = v210 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v212
	if base.Ui32(v209) < base.Ui32(v16) {
		v165 = v212
		v166 = v209
		v167 = v205
		v168 = v206
		goto L55
	} else {
		goto L75
	}
L60:
	;
	v196 = base.B2i32(base.Ui32(l3) < base.Ui32(v182+v167))
	if base.Ui32(l3) < base.Ui32(v182+v167) {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 88, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, l1, v166, v16)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L24
	} else {
		goto L64
	}
L62:
	;
	v188 = v177
	goto L63
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v188)
	v190 = int32(1)
	v205 = v167 + v190
	v206 = v168
	v209 = v166 + v190
	goto L59
L64:
	;
	if int32(1) < v182 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	v188 = v186
	goto L63
L66:
	;
	v197 = l3 - v167
	goto L68
L67:
	;
	v197 = v182
	goto L68
L68:
	;
	if v197 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	base.MemoryCopy(m, v167, v166, v197)
	goto L71
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(l3) < base.Ui32(v182+v167) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v201 = v168 | int32(2)
	goto L74
L73:
	;
	v201 = v168
	goto L74
L74:
	;
	v205 = v167 + v197
	v206 = v201
	v209 = v182 + v166
	goto L59
L75:
	;
	goto L56
L76:
	;
	v258 = l5
	v259 = l2
	goto L77
L77:
	;
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if int32(0) <= v266 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v326 = v312
	v327 = v313
	goto L2
L79:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v314 - int32(1)
	if base.Ui32(v312) < base.Ui32(v16) {
		v258 = v312
		v259 = v313
		goto L77
	} else {
		goto L92
	}
L80:
	;
	v307 = int32(1)
	v312 = v305 + v307
	v313 = v306 + v307
	goto L79
L81:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v266)
	v305 = v258
	v306 = v259
	goto L80
L82:
	;
	goto L83
L83:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 88, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32, int32, int32) int32)(m, l1, v258, v16)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L24
	} else {
		goto L88
	}
L84:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v302)
	v305 = v300
	v306 = v301
	goto L80
L85:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))) = uint8(v294)
	v296 = int32(1)
	v300 = v292 + v296
	v301 = v293 + v296
	goto L84
L86:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))) = uint8(v286)
	v288 = int32(1)
	v292 = v284 + v288
	v293 = v285 + v288
	goto L85
L87:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v278)
	v280 = int32(1)
	v284 = v258 + v280
	v285 = v259 + v280
	goto L86
L88:
	;
	if int32(1) < v272 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v277 = v272
	goto L91
L90:
	;
	v277 = int32(0)
	goto L91
L91:
	;
	switch v277 {
	case 0:
		v300 = v258
		v301 = v259
		goto L84
	default:
		v312 = v258
		v313 = v259
		goto L79
	case 2:
		v292 = v258
		v293 = v259
		goto L85
	case 3:
		v284 = v258
		v285 = v259
		goto L86
	case 4:
		goto L87
	}
L92:
	;
	goto L78
}
func F_my_strnxfrm_nopad_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l4
	v15 = l2 + l3
	v17 = v12 + int32(12)
	v18 = l5 + l6
	if base.Ui32(v15) <= base.Ui32(l2) {
		v156 = l5
		v157 = l2
		v160 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v173 = l2 + v172
	if l7&int32(64) == int32(0) {
		v195 = v173
		goto L41
	} else {
		goto L42
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v156 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v157 - l2
	if v18 != v156 {
		goto L38
	} else {
		goto L39
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v34 = v27
	v35 = l5
	v36 = l2
	v39 = v9
	goto L4
L4:
	;
	if v34 == int32(0) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v156 = v138
	v157 = v142
	v160 = v147
	goto L2
L6:
	;
	if base.Ui32(v18) <= base.Ui32(v35) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if int32(0) <= v44 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v145 = v143 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v145
	v147 = v140 | v39
	if base.Ui32(v142) < base.Ui32(v15) {
		v34 = v145
		v35 = v138
		v36 = v142
		v39 = v147
		goto L4
	} else {
		goto L37
	}
L9:
	;
	v138 = v131
	v140 = v133
	v142 = v36 + int32(2)
	goto L8
L10:
	;
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v47)
	v49 = int32(2)
	if v15-v36 < v49 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v44) < base.Ui32(int32(-62)) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v54 = v49
	goto L15
L14:
	;
	v54 = v47
	goto L15
L15:
	;
	v55 = int32(1)
	v56 = v35 + v55
	v58 = v36 + v55
	if base.Ui32(v15) <= base.Ui32(v58) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v138 = v56
	v140 = v54
	v142 = v58
	goto L8
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v44)
	v131 = v56
	v133 = v54
	goto L9
L19:
	;
	v64 = v44 & int32(255)
	if base.Ui32(v44) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v117 = int32(base.Ui32(v112) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v117)
	v119 = int32(2)
	if v15-v36 < v119 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	if base.Ui32(v18) < base.Ui32(v35+int32(2)) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v44) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L26
	}
L24:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	v74 = (v70 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v74) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v112 = v64<<(uint(int32(6))%32)&int32(1984) | v74
	v115 = int32(2)
	goto L20
L26:
	;
	if base.Ui32(v18) < base.Ui32(v35+int32(3)) {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	if int32(-65) < v88 {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 1))))
	if int32(-65) < v91 {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(v44 == int32(-32))&base.B2i32(base.Ui32(v88) < base.Ui32(int32(-96))) != 0 {
		v156 = v35
		v157 = v36
		v160 = v39
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v99 = int32(63)
	v112 = v91&v99 | (v64<<(uint(int32(12))%32)&int32(61440) | v88&v99<<(uint(int32(6))%32))
	v115 = int32(3)
	goto L20
L31:
	;
	v124 = v119
	goto L33
L32:
	;
	v124 = int32(0)
	goto L33
L33:
	;
	v125 = v35 + v115
	v127 = v36 + int32(1)
	if base.Ui32(v15) <= base.Ui32(v127) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v138 = v125
	v140 = v124
	v142 = v127
	goto L8
L35:
	;
	goto L36
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v112)
	v131 = v125
	v133 = v124
	goto L9
L37:
	;
	goto L5
L38:
	;
	v169 = int32(2)
	goto L40
L39:
	;
	v169 = int32(0)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v169 | v160
	goto L1
L41:
	;
	v204 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L55
	} else {
		goto L56
	}
L42:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v178 == int32(0) {
		v195 = v173
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v181 = l3 - v172
	v183 = v178 << (uint(int32(1)) % 32)
	if base.Ui32(v181) < base.Ui32(v183) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v185 | int32(1)
	goto L46
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v181) < base.Ui32(v183) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v190 = v181
	goto L49
L48:
	;
	v190 = v183
	goto L49
L49:
	;
	if v190 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	base.MemoryFill(m, v173, int32(0), v190)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v195 = v190 + v173
	goto L41
L53:
	;
	if l7&int32(128) == int32(0) {
		v383 = v195
		goto L96
	} else {
		goto L97
	}
L54:
	;
	goto L53
L55:
	;
	if v204 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	if v204 == int32(0) {
		goto L54
	} else {
		goto L77
	}
L58:
	;
	v208 = v195 - int32(1)
	if base.Ui32(v208) < base.Ui32(l2) {
		goto L54
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v195) <= base.Ui32(l2) {
		goto L54
	} else {
		goto L65
	}
L61:
	;
	v210 = l2
	v214 = v208
	goto L62
L62:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v220 = int32(-1)
	v221 = v219 ^ v220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v221)
	v224 = v218 ^ v220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v224)
	v226 = int32(1)
	v227 = v210 + v226
	v229 = v214 - v226
	if base.Ui32(v227) <= base.Ui32(v229) {
		v210 = v227
		v214 = v229
		goto L62
	} else {
		goto L64
	}
L63:
	;
	goto L54
L64:
	;
	goto L63
L65:
	;
	v232 = v195 - l2
	if base.Ui32(v232) < base.Ui32(int32(16)) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v268 = v260
	goto L74
L67:
	;
	v260 = l2
	goto L66
L68:
	;
	goto L69
L69:
	;
	v236 = v232 & int32(-16)
	v238 = l2
	v240 = v236
	goto L70
L70:
	;
	v246 = int32(0)
	base.Simd_p_fx3(m, v238)
	v251 = int32(16)
	v254 = v240 - v251
	if v254 != 0 {
		v238 = v238 + v251
		v240 = v254
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v232 == v236 {
		goto L54
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v260 = l2 + v236
	goto L66
L74:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	v274 = v272 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
	v277 = v268 + int32(1)
	if v277 != v195 {
		v268 = v277
		goto L74
	} else {
		goto L76
	}
L75:
	;
	goto L54
L76:
	;
	goto L75
L77:
	;
	v282 = v195 - int32(1)
	if base.Ui32(v282) <= base.Ui32(l2) {
		goto L54
	} else {
		goto L78
	}
L78:
	;
	v287 = v195 - int32(2)
	v289 = l2 + int32(1)
	if base.Ui32(v289) < base.Ui32(v287) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v351 = v343
	v354 = v346
	goto L93
L80:
	;
	v291 = v287
	goto L82
L81:
	;
	v291 = v289
	goto L82
L82:
	;
	v292 = l2 ^ int32(-1) + v291
	v294 = base.B2i32(v292 != int32(0))
	v296 = int32(1)
	v298 = int32(base.Ui32(v292-v294)>>(uint(v296)%32)) + v294
	v300 = v298 + v296
	if base.Ui32(v300) < base.Ui32(int32(32)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v343 = l2
	v346 = v282
	goto L79
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(v195) <= base.Ui32(l2) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v312 = v300 & int32(-16)
	v315 = l2
	v317 = v195 - int32(16)
	v318 = v312
	goto L89
L87:
	;
	if base.Ui32(v289+v298) <= base.Ui32(v195+(v298^int32(-1))) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v343 = l2
	v346 = v282
	goto L79
L89:
	;
	v323 = int32(0)
	v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v317, v315, v327, v327__h)
	v335 = int32(16)
	v340 = v318 - v335
	if v340 != 0 {
		v315 = v315 + v335
		v317 = v317 - v335
		v318 = v340
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v300 == v312 {
		goto L54
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	v343 = l2 + v312
	v346 = v282 - v312
	goto L79
L93:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
	v362 = int32(1)
	v363 = v351 + v362
	v365 = v354 - v362
	if base.Ui32(v363) < base.Ui32(v365) {
		v351 = v363
		v354 = v365
		goto L93
	} else {
		goto L95
	}
L94:
	;
	goto L54
L95:
	;
	goto L94
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v383 - l2
	m.G0 = v12 + int32(16)
	return
L97:
	;
	if base.Ui32(v15) <= base.Ui32(v195) {
		v383 = v195
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v380 = v15 - v195
	if v380 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	base.MemoryFill(m, v195, int32(0), v380)
	goto L101
L100:
	;
	goto L101
L101:
	;
	v383 = v15
	goto L96
}
func F_my_strnxfrm_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	if base.Ui32(l3) < base.Ui32(l6) {
		v21 = l3
	} else {
		v21 = l6
	}
	if v21 != 0 {
		base.MemoryCopy(m, l2, l5, v21)
	} else {
	}
	if v21 != 0 {
		v32 = l2
		v35 = v21
		v36 = int32(248)
		for {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
			v43 = base.I32_extend8_s(v42)
			if v43 < int32(0) {
				if base.Ui32((v43+int32(49))&int32(255)) < base.Ui32(int32(210)) {
					v54 = v36
				} else {
					v54 = v36 - int32(8)
				}
				if v35 == int32(1) {
					if base.Ui32(int32(5)) < base.Ui32((v43+int32(25))&int32(255)) {
						v102 = v54
						v104 = v35
						v105 = v102
						v108 = v32
					} else {
						v87 = v35 - int32(1)
						if v87 != 0 {
							base.MemoryCopy(m, v32, v32+int32(1), v87)
						} else {
						}
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42*int32(20)+int32(15846592))), 4, 1))))
						v94 = v54 + v91 - int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v21-int32(1))), 0, 1))) = uint8(v94)
						v104 = v35
						v105 = v54
						v108 = v32 - int32(1)
					}
				} else {
					if base.Ui32(int32(4)) < base.Ui32((v43+int32(32))&int32(255)) {
						if base.Ui32(int32(5)) < base.Ui32((v43+int32(25))&int32(255)) {
							v102 = v54
							v104 = v35
							v105 = v102
							v108 = v32
						} else {
							v87 = v35 - int32(1)
							if v87 != 0 {
								base.MemoryCopy(m, v32, v32+int32(1), v87)
							} else {
							}
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42*int32(20)+int32(15846592))), 4, 1))))
							v94 = v54 + v91 - int32(8)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v21-int32(1))), 0, 1))) = uint8(v94)
							v104 = v35
							v105 = v54
							v108 = v32 - int32(1)
						}
					} else {
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
						if base.Ui32((v63+int32(49))&int32(255)) < base.Ui32(int32(210)) {
							v102 = v54
							v104 = v35
							v105 = v102
							v108 = v32
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v43)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v63)
							v72 = int32(1)
							v104 = v35 - v72
							v105 = v54
							v108 = v32 + v72
						}
					}
				}
			} else {
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 18508528, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v98)
				v102 = v36 - int32(8)
				v104 = v35
				v105 = v102
				v108 = v32
			}
			v109 = int32(1)
			v112 = v104 - v109
			if v112 != 0 {
				v32 = v108 + v109
				v35 = v112
				v36 = v105
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	if base.Ui32(v21) < base.Ui32(l4) {
		v129 = v21
	} else {
		v129 = l4
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129
	F_my_strxfrm_pad_desc_and_reverse(m, v18+int32(4), l1, l2, l2+v129, l2+l3, l4-v129, l7)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		return
	} else {
		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
		if l7&int32(128) == int32(0) {
			v152 = v139
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v152
			if base.Ui32(v129) < base.Ui32(l6) {
				v157 = int32(2)
			} else {
				v157 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v138 | v157
			m.G0 = v18 + int32(16)
			return
		} else {
			if base.Ui32(l3) <= base.Ui32(v139) {
				v152 = v139
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v152
				if base.Ui32(v129) < base.Ui32(l6) {
					v157 = int32(2)
				} else {
					v157 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v138 | v157
				m.G0 = v18 + int32(16)
				return
			} else {
				v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 52, 4)))
				m.T0[v149].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2+v139, l3-v139, v147)
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					return
				} else {
					v152 = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v152
					if base.Ui32(v129) < base.Ui32(l6) {
						v157 = int32(2)
					} else {
						v157 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v138 | v157
					m.G0 = v18 + int32(16)
					return
				}
			}
		}
	}
}
func F_my_strnxfrm_ucs2_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289, v289__h uint64
	_, _ = v289, v289__h
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v292, v292__h uint64
	_, _ = v292, v292__h
	var v293, v293__h uint64
	_, _ = v293, v293__h
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v89 - l5
	if base.Ui32(v89) < base.Ui32(v19) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v84 = l4
	v86 = l2
	v89 = l5
	v91 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l5
	v26 = l2
	v27 = l4
	v34 = v9
	goto L5
L5:
	;
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v84 = v27
	v86 = v26
	v89 = v24
	v91 = v34
	goto L1
L7:
	;
	goto L6
L8:
	;
	v40 = v24 + int32(2)
	if base.Ui32(v19) < base.Ui32(v40) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1))), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(2))%32))), 18129440, 4)))
	if v48 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v60 = int32(base.Ui32(v58) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v60)
	v62 = int32(2)
	if v20-v26 < v62 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v58 = v45<<(uint(int32(8))%32) | v44
	goto L10
L12:
	;
	goto L13
L13:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v44<<(uint(int32(1))%32))), 0, 2))))
	v58 = v57
	goto L10
L14:
	;
	v67 = v62
	goto L16
L15:
	;
	v67 = int32(0)
	goto L16
L16:
	;
	v68 = v67 | v34
	v69 = int32(1)
	v70 = v27 - v69
	v72 = v26 + v69
	if base.Ui32(v72) < base.Ui32(v20) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v58)
	v77 = v26 + int32(2)
	goto L19
L18:
	;
	v77 = v72
	goto L19
L19:
	;
	if base.Ui32(v77) < base.Ui32(v20) {
		v24 = v40
		v26 = v77
		v27 = v70
		v34 = v68
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v84 = v70
	v86 = v77
	v89 = v40
	v91 = v68
	goto L1
L21:
	;
	v99 = int32(2)
	goto L23
L22:
	;
	v99 = int32(0)
	goto L23
L23:
	;
	v100 = v99 | v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v100
	if l7&int32(64) == int32(0) {
		v162 = v86
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v169 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L40
	} else {
		goto L41
	}
L25:
	;
	if v84 == int32(0) {
		v162 = v86
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v109 = v17 + int32(8)
	if base.Ui32(v20) <= base.Ui32(v86) {
		v146 = v86
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157 | v100
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v162 = v86 + v160
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v146 - v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = base.B2i32(base.Ui32(v20-v86) < base.Ui32(v84<<(uint(int32(1))%32)))
	goto L27
L29:
	;
	if v84 == int32(0) {
		v146 = v86
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v124 = v86
	v125 = v84 - int32(1)
	goto L31
L31:
	;
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
	v130 = v124 + int32(1)
	if base.Ui32(v130) < base.Ui32(v20) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v146 = v136
	goto L28
L33:
	;
	v132 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))) = uint8(v132)
	v136 = v124 + int32(2)
	goto L35
L34:
	;
	v136 = v130
	goto L35
L35:
	;
	if base.Ui32(v20) <= base.Ui32(v136) {
		v146 = v136
		goto L28
	} else {
		goto L36
	}
L36:
	;
	if v125 != int32(0) {
		v124 = v136
		v125 = v125 - int32(1)
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	if l7&int32(128) == int32(0) {
		v369 = v162
		goto L81
	} else {
		goto L82
	}
L39:
	;
	goto L38
L40:
	;
	if v169 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v169 == int32(0) {
		goto L39
	} else {
		goto L62
	}
L43:
	;
	v173 = v162 - int32(1)
	if base.Ui32(v173) < base.Ui32(l2) {
		goto L39
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v162) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L50
	}
L46:
	;
	v175 = l2
	v179 = v173
	goto L47
L47:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v185 = int32(-1)
	v186 = v184 ^ v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v186)
	v189 = v183 ^ v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v189)
	v191 = int32(1)
	v192 = v175 + v191
	v194 = v179 - v191
	if base.Ui32(v192) <= base.Ui32(v194) {
		v175 = v192
		v179 = v194
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L39
L49:
	;
	goto L48
L50:
	;
	v197 = v162 - l2
	if base.Ui32(v197) < base.Ui32(int32(16)) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v233 = v225
	goto L59
L52:
	;
	v225 = l2
	goto L51
L53:
	;
	goto L54
L54:
	;
	v201 = v197 & int32(-16)
	v203 = l2
	v205 = v201
	goto L55
L55:
	;
	v211 = int32(0)
	base.Simd_p_fx3(m, v203)
	v216 = int32(16)
	v219 = v205 - v216
	if v219 != 0 {
		v203 = v203 + v216
		v205 = v219
		goto L55
	} else {
		goto L57
	}
L56:
	;
	if v197 == v201 {
		goto L39
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v225 = l2 + v201
	goto L51
L59:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v239 = v237 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v239)
	v242 = v233 + int32(1)
	if v242 != v162 {
		v233 = v242
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L39
L61:
	;
	goto L60
L62:
	;
	v247 = v162 - int32(1)
	if base.Ui32(v247) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L63
	}
L63:
	;
	v252 = v162 - int32(2)
	v254 = l2 + int32(1)
	if base.Ui32(v254) < base.Ui32(v252) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v316 = v308
	v319 = v311
	goto L78
L65:
	;
	v256 = v252
	goto L67
L66:
	;
	v256 = v254
	goto L67
L67:
	;
	v257 = l2 ^ int32(-1) + v256
	v259 = base.B2i32(v257 != int32(0))
	v261 = int32(1)
	v263 = int32(base.Ui32(v257-v259)>>(uint(v261)%32)) + v259
	v265 = v263 + v261
	if base.Ui32(v265) < base.Ui32(int32(32)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v308 = l2
	v311 = v247
	goto L64
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v162) <= base.Ui32(l2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v277 = v265 & int32(-16)
	v280 = l2
	v282 = v162 - int32(16)
	v283 = v277
	goto L74
L72:
	;
	if base.Ui32(v254+v263) <= base.Ui32(v162+(v263^int32(-1))) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v308 = l2
	v311 = v247
	goto L64
L74:
	;
	v288 = int32(0)
	v292, v292__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v282, v280, v292, v292__h)
	v300 = int32(16)
	v305 = v283 - v300
	if v305 != 0 {
		v280 = v280 + v300
		v282 = v282 - v300
		v283 = v305
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v265 == v277 {
		goto L39
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v308 = l2 + v277
	v311 = v247 - v277
	goto L64
L78:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v324)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v323)
	v327 = int32(1)
	v328 = v316 + v327
	v330 = v319 - v327
	if base.Ui32(v328) < base.Ui32(v330) {
		v316 = v328
		v319 = v330
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L39
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369 - l2
	m.G0 = v17 + int32(16)
	return
L82:
	;
	if base.Ui32(v20) <= base.Ui32(v162) {
		v369 = v162
		goto L81
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v162) < base.Ui32(v20) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v369 = v366 - v162 + v162
	goto L81
L85:
	;
	v350 = v162
	goto L88
L86:
	;
	v366 = v162
	goto L87
L87:
	;
	goto L84
L88:
	;
	v352 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v352)
	v355 = v350 + int32(1)
	if base.Ui32(v355) < base.Ui32(v20) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v366 = v361
	goto L87
L90:
	;
	v357 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))) = uint8(v357)
	v361 = v350 + int32(2)
	goto L92
L91:
	;
	v361 = v355
	goto L92
L92:
	;
	if base.Ui32(v361) < base.Ui32(v20) {
		v350 = v361
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
}
func F_my_strnxfrm_utf16_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == v9 {
		v99 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v106 - l5
	if base.Ui32(v106) < base.Ui32(v19) {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	v103 = l2
	v104 = v99
	v106 = l5
	v112 = v9
	goto L1
L3:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v99 = int32(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v29 = l2
	v30 = l4
	v32 = l5
	v38 = v9
	goto L9
L7:
	;
	v103 = v88
	v104 = v98
	v106 = v71
	v112 = v81
	goto L1
L8:
	;
	v98 = v30 - int32(1)
	goto L7
L9:
	;
	v41 = v32 + int32(2)
	if base.Ui32(v19) < base.Ui32(v41) {
		v103 = v29
		v104 = v30
		v106 = v32
		v112 = v38
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v98 = int32(0)
	goto L7
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	switch v43&int32(252) - int32(216) {
	case 0:
		goto L14
	default:
		goto L13
	case 4:
		v103 = v29
		v104 = v30
		v106 = v32
		v112 = v38
		goto L1
	}
L12:
	;
	v73 = int32(base.Ui32(v70) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v73)
	v75 = int32(2)
	if v20-v29 < v75 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43<<(uint(int32(2))%32))), 18129440, 4)))
	if v60 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v49 = v32 + int32(4)
	if base.Ui32(v19) < base.Ui32(v49) {
		v103 = v29
		v104 = v30
		v106 = v32
		v112 = v38
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v52&int32(252) == int32(220) {
		v70 = int32(65533)
		v71 = v49
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v103 = v29
	v104 = v30
	v106 = v32
	v112 = v38
	goto L1
L17:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v57<<(uint(int32(1))%32))), 0, 2))))
	v68 = v64
	goto L19
L18:
	;
	v68 = v43<<(uint(int32(8))%32) | v57
	goto L19
L19:
	;
	v70 = v68
	v71 = v41
	goto L12
L20:
	;
	v80 = v75
	goto L22
L21:
	;
	v80 = int32(0)
	goto L22
L22:
	;
	v81 = v38 | v80
	v83 = v29 + int32(1)
	if base.Ui32(v83) < base.Ui32(v20) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))) = uint8(v70)
	v88 = v29 + int32(2)
	goto L25
L24:
	;
	v88 = v83
	goto L25
L25:
	;
	if base.Ui32(v20) <= base.Ui32(v88) {
		goto L8
	} else {
		goto L26
	}
L26:
	;
	v91 = v30 - int32(1)
	if v91 != 0 {
		v29 = v88
		v30 = v91
		v32 = v71
		v38 = v81
		goto L9
	} else {
		goto L27
	}
L27:
	;
	goto L10
L28:
	;
	v119 = int32(2)
	goto L30
L29:
	;
	v119 = int32(0)
	goto L30
L30:
	;
	v120 = v119 | v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v120
	if l7&int32(64) == int32(0) {
		v182 = v103
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v189 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L47
	} else {
		goto L48
	}
L32:
	;
	if v104 == int32(0) {
		v182 = v103
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v129 = v17 + int32(8)
	if base.Ui32(v20) <= base.Ui32(v103) {
		v166 = v103
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v177 | v120
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v182 = v103 + v180
	goto L31
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v166 - v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = base.B2i32(base.Ui32(v20-v103) < base.Ui32(v104<<(uint(int32(1))%32)))
	goto L34
L36:
	;
	if v104 == int32(0) {
		v166 = v103
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v144 = v103
	v145 = v104 - int32(1)
	goto L38
L38:
	;
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v147)
	v150 = v144 + int32(1)
	if base.Ui32(v150) < base.Ui32(v20) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v166 = v156
	goto L35
L40:
	;
	v152 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1, 1))) = uint8(v152)
	v156 = v144 + int32(2)
	goto L42
L41:
	;
	v156 = v150
	goto L42
L42:
	;
	if base.Ui32(v20) <= base.Ui32(v156) {
		v166 = v156
		goto L35
	} else {
		goto L43
	}
L43:
	;
	if v145 != int32(0) {
		v144 = v156
		v145 = v145 - int32(1)
		goto L38
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	if l7&int32(128) == int32(0) {
		v389 = v182
		goto L88
	} else {
		goto L89
	}
L46:
	;
	goto L45
L47:
	;
	if v189 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	if v189 == int32(0) {
		goto L46
	} else {
		goto L69
	}
L50:
	;
	v193 = v182 - int32(1)
	if base.Ui32(v193) < base.Ui32(l2) {
		goto L46
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v182) <= base.Ui32(l2) {
		goto L46
	} else {
		goto L57
	}
L53:
	;
	v195 = l2
	v199 = v193
	goto L54
L54:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v205 = int32(-1)
	v206 = v204 ^ v205
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v206)
	v209 = v203 ^ v205
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v209)
	v211 = int32(1)
	v212 = v195 + v211
	v214 = v199 - v211
	if base.Ui32(v212) <= base.Ui32(v214) {
		v195 = v212
		v199 = v214
		goto L54
	} else {
		goto L56
	}
L55:
	;
	goto L46
L56:
	;
	goto L55
L57:
	;
	v217 = v182 - l2
	if base.Ui32(v217) < base.Ui32(int32(16)) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v253 = v245
	goto L66
L59:
	;
	v245 = l2
	goto L58
L60:
	;
	goto L61
L61:
	;
	v221 = v217 & int32(-16)
	v223 = l2
	v225 = v221
	goto L62
L62:
	;
	v231 = int32(0)
	base.Simd_p_fx3(m, v223)
	v236 = int32(16)
	v239 = v225 - v236
	if v239 != 0 {
		v223 = v223 + v236
		v225 = v239
		goto L62
	} else {
		goto L64
	}
L63:
	;
	if v217 == v221 {
		goto L46
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v245 = l2 + v221
	goto L58
L66:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	v259 = v257 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))) = uint8(v259)
	v262 = v253 + int32(1)
	if v262 != v182 {
		v253 = v262
		goto L66
	} else {
		goto L68
	}
L67:
	;
	goto L46
L68:
	;
	goto L67
L69:
	;
	v267 = v182 - int32(1)
	if base.Ui32(v267) <= base.Ui32(l2) {
		goto L46
	} else {
		goto L70
	}
L70:
	;
	v272 = v182 - int32(2)
	v274 = l2 + int32(1)
	if base.Ui32(v274) < base.Ui32(v272) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v336 = v328
	v339 = v331
	goto L85
L72:
	;
	v276 = v272
	goto L74
L73:
	;
	v276 = v274
	goto L74
L74:
	;
	v277 = l2 ^ int32(-1) + v276
	v279 = base.B2i32(v277 != int32(0))
	v281 = int32(1)
	v283 = int32(base.Ui32(v277-v279)>>(uint(v281)%32)) + v279
	v285 = v283 + v281
	if base.Ui32(v285) < base.Ui32(int32(32)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v328 = l2
	v331 = v267
	goto L71
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v182) <= base.Ui32(l2) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v297 = v285 & int32(-16)
	v300 = l2
	v302 = v182 - int32(16)
	v303 = v297
	goto L81
L79:
	;
	if base.Ui32(v274+v283) <= base.Ui32(v182+(v283^int32(-1))) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v328 = l2
	v331 = v267
	goto L71
L81:
	;
	v308 = int32(0)
	v312, v312__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v302, v300, v312, v312__h)
	v320 = int32(16)
	v325 = v303 - v320
	if v325 != 0 {
		v300 = v300 + v320
		v302 = v302 - v320
		v303 = v325
		goto L81
	} else {
		goto L83
	}
L82:
	;
	if v285 == v297 {
		goto L46
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	v328 = l2 + v297
	v331 = v267 - v297
	goto L71
L85:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))) = uint8(v344)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v343)
	v347 = int32(1)
	v348 = v336 + v347
	v350 = v339 - v347
	if base.Ui32(v348) < base.Ui32(v350) {
		v336 = v348
		v339 = v350
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L46
L87:
	;
	goto L86
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v389 - l2
	m.G0 = v17 + int32(16)
	return
L89:
	;
	if base.Ui32(v20) <= base.Ui32(v182) {
		v389 = v182
		goto L88
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v182) < base.Ui32(v20) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v389 = v386 - v182 + v182
	goto L88
L92:
	;
	v370 = v182
	goto L95
L93:
	;
	v386 = v182
	goto L94
L94:
	;
	goto L91
L95:
	;
	v372 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))) = uint8(v372)
	v375 = v370 + int32(1)
	if base.Ui32(v375) < base.Ui32(v20) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v386 = v381
	goto L94
L97:
	;
	v377 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 1, 1))) = uint8(v377)
	v381 = v370 + int32(2)
	goto L99
L98:
	;
	v381 = v375
	goto L99
L99:
	;
	if base.Ui32(v381) < base.Ui32(v20) {
		v370 = v381
		goto L95
	} else {
		goto L100
	}
L100:
	;
	goto L96
}
func F_my_strnxfrm_utf32_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v315, v315__h uint64
	_, _ = v315, v315__h
	var v319, v319__h uint64
	_, _ = v319, v319__h
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l5 + l6
	v21 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 - l5
	if base.Ui32(v110) < base.Ui32(v20) {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v102 = l2
	v105 = l4
	v110 = l5
	v112 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = l2
	v28 = l4
	v30 = l5
	v35 = v9
	goto L5
L5:
	;
	if v28 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v102 = v27
	v105 = v28
	v110 = v30
	v112 = v35
	goto L1
L7:
	;
	goto L6
L8:
	;
	v42 = v30 + int32(4)
	if base.Ui32(v20) < base.Ui32(v42) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(1))), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v52 = v46<<(uint(int32(16))%32) | v49<<(uint(int32(24))%32)
	if base.Ui32(int32(1114111)) < base.Ui32(v52) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v52 != 0 {
		v78 = int32(65533)
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v80 = int32(base.Ui32(v78) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v80)
	v82 = int32(2)
	if v21-v27 < v82 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(3))), 0, 1))))
	v59 = int32(2)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v59)), 0, 1))))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(v59)%32))), 18129440, 4)))
	if v64 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v78 = v61<<(uint(int32(8))%32) | v58 | v52
	goto L11
L14:
	;
	goto L15
L15:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v58<<(uint(int32(1))%32))), 0, 2))))
	v78 = v74
	goto L11
L16:
	;
	v87 = v82
	goto L18
L17:
	;
	v87 = int32(0)
	goto L18
L18:
	;
	v88 = v35 | v87
	v89 = int32(1)
	v90 = v28 - v89
	v92 = v27 + v89
	if base.Ui32(v92) < base.Ui32(v21) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))) = uint8(v78)
	v97 = v27 + int32(2)
	goto L21
L20:
	;
	v97 = v92
	goto L21
L21:
	;
	if base.Ui32(v97) < base.Ui32(v21) {
		v27 = v97
		v28 = v90
		v30 = v42
		v35 = v88
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v102 = v97
	v105 = v90
	v110 = v42
	v112 = v88
	goto L1
L23:
	;
	v121 = int32(2)
	goto L25
L24:
	;
	v121 = int32(0)
	goto L25
L25:
	;
	v122 = v121 | v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v122
	if l7&int32(64) == int32(0) {
		v184 = v102
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v191 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L42
	} else {
		goto L43
	}
L27:
	;
	if v105 == int32(0) {
		v184 = v102
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v131 = v18 + int32(8)
	if base.Ui32(v21) <= base.Ui32(v102) {
		v168 = v102
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v179 | v122
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v184 = v102 + v182
	goto L26
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v168 - v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = base.B2i32(base.Ui32(v21-v102) < base.Ui32(v105<<(uint(int32(1))%32)))
	goto L29
L31:
	;
	if v105 == int32(0) {
		v168 = v102
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v146 = v102
	v147 = v105 - int32(1)
	goto L33
L33:
	;
	v149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v149)
	v152 = v146 + int32(1)
	if base.Ui32(v152) < base.Ui32(v21) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v168 = v158
	goto L30
L35:
	;
	v154 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1, 1))) = uint8(v154)
	v158 = v146 + int32(2)
	goto L37
L36:
	;
	v158 = v152
	goto L37
L37:
	;
	if base.Ui32(v21) <= base.Ui32(v158) {
		v168 = v158
		goto L30
	} else {
		goto L38
	}
L38:
	;
	if v147 != int32(0) {
		v146 = v158
		v147 = v147 - int32(1)
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	if l7&int32(128) == int32(0) {
		v391 = v184
		goto L83
	} else {
		goto L84
	}
L41:
	;
	goto L40
L42:
	;
	if v191 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	if v191 == int32(0) {
		goto L41
	} else {
		goto L64
	}
L45:
	;
	v195 = v184 - int32(1)
	if base.Ui32(v195) < base.Ui32(l2) {
		goto L41
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v184) <= base.Ui32(l2) {
		goto L41
	} else {
		goto L52
	}
L48:
	;
	v197 = l2
	v201 = v195
	goto L49
L49:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v207 = int32(-1)
	v208 = v206 ^ v207
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v208)
	v211 = v205 ^ v207
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))) = uint8(v211)
	v213 = int32(1)
	v214 = v197 + v213
	v216 = v201 - v213
	if base.Ui32(v214) <= base.Ui32(v216) {
		v197 = v214
		v201 = v216
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L41
L51:
	;
	goto L50
L52:
	;
	v219 = v184 - l2
	if base.Ui32(v219) < base.Ui32(int32(16)) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v255 = v247
	goto L61
L54:
	;
	v247 = l2
	goto L53
L55:
	;
	goto L56
L56:
	;
	v223 = v219 & int32(-16)
	v225 = l2
	v227 = v223
	goto L57
L57:
	;
	v233 = int32(0)
	base.Simd_p_fx3(m, v225)
	v238 = int32(16)
	v241 = v227 - v238
	if v241 != 0 {
		v225 = v225 + v238
		v227 = v241
		goto L57
	} else {
		goto L59
	}
L58:
	;
	if v219 == v223 {
		goto L41
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v247 = l2 + v223
	goto L53
L61:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v261 = v259 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v261)
	v264 = v255 + int32(1)
	if v264 != v184 {
		v255 = v264
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L41
L63:
	;
	goto L62
L64:
	;
	v269 = v184 - int32(1)
	if base.Ui32(v269) <= base.Ui32(l2) {
		goto L41
	} else {
		goto L65
	}
L65:
	;
	v274 = v184 - int32(2)
	v276 = l2 + int32(1)
	if base.Ui32(v276) < base.Ui32(v274) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v338 = v330
	v341 = v333
	goto L80
L67:
	;
	v278 = v274
	goto L69
L68:
	;
	v278 = v276
	goto L69
L69:
	;
	v279 = l2 ^ int32(-1) + v278
	v281 = base.B2i32(v279 != int32(0))
	v283 = int32(1)
	v285 = int32(base.Ui32(v279-v281)>>(uint(v283)%32)) + v281
	v287 = v285 + v283
	if base.Ui32(v287) < base.Ui32(int32(32)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v330 = l2
	v333 = v269
	goto L66
L71:
	;
	goto L72
L72:
	;
	if base.Ui32(v184) <= base.Ui32(l2) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v299 = v287 & int32(-16)
	v302 = l2
	v304 = v184 - int32(16)
	v305 = v299
	goto L76
L74:
	;
	if base.Ui32(v276+v285) <= base.Ui32(v184+(v285^int32(-1))) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v330 = l2
	v333 = v269
	goto L66
L76:
	;
	v310 = int32(0)
	v314, v314__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v304, v302, v314, v314__h)
	v322 = int32(16)
	v327 = v305 - v322
	if v327 != 0 {
		v302 = v302 + v322
		v304 = v304 - v322
		v305 = v327
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v287 == v299 {
		goto L41
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v330 = l2 + v299
	v333 = v269 - v299
	goto L66
L80:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))) = uint8(v346)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))) = uint8(v345)
	v349 = int32(1)
	v350 = v338 + v349
	v352 = v341 - v349
	if base.Ui32(v350) < base.Ui32(v352) {
		v338 = v350
		v341 = v352
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L41
L82:
	;
	goto L81
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v391 - l2
	m.G0 = v18 + int32(16)
	return
L84:
	;
	if base.Ui32(v21) <= base.Ui32(v184) {
		v391 = v184
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if base.Ui32(v184) < base.Ui32(v21) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v391 = v388 - v184 + v184
	goto L83
L87:
	;
	v372 = v184
	goto L90
L88:
	;
	v388 = v184
	goto L89
L89:
	;
	goto L86
L90:
	;
	v374 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))) = uint8(v374)
	v377 = v372 + int32(1)
	if base.Ui32(v377) < base.Ui32(v21) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v388 = v383
	goto L89
L92:
	;
	v379 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 1))) = uint8(v379)
	v383 = v372 + int32(2)
	goto L94
L93:
	;
	v383 = v377
	goto L94
L94:
	;
	if base.Ui32(v383) < base.Ui32(v21) {
		v372 = v383
		goto L90
	} else {
		goto L95
	}
L95:
	;
	goto L91
}
