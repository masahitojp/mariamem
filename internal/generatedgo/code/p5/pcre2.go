package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_compile_process_capture_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v221 int32
	_ = v221
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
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
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v330 int32
	_ = v330
	var v331, v331__h uint64
	_, _ = v331, v331__h
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v346 int32
	_ = v346
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 120, 2))))
	v24 = v20 + v21*int32(12)
	v25 = l0
	v26 = l1
	v30 = int32(0)
	goto L1
L1:
	;
	v46 = v25 + int32(8)
	v47 = v26
	goto L6
L3:
	;
	v236 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 10, 2))))
	if int32(0) <= v236 {
		goto L39
	} else {
		goto L40
	}
L4:
	;
	return v221
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(115)
	v221 = int32(0)
	goto L4
L6:
	;
	v66 = v46 - int32(4)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v69 = v67 & int32(-65536)
	if v69 != int32(-2146041856) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v94 = v67&int32(65535) + v47
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 120, 2))))
	if v95 == int32(0) {
		v194 = v94
		goto L5
	} else {
		goto L18
	}
L8:
	;
	if v69 == int32(-2145910784) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v46 = v46 + int32(8)
	v47 = v89
	goto L6
L10:
	;
	goto L7
L11:
	;
	goto L10
L12:
	;
	if v69 != int32(-2145845248) {
		v221 = v30
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v78 = v67&int32(65535) + v47
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
	if base.Ui32(v80) < base.Ui32(v79) {
		v194 = v78
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 164, 4)))
	if base.Ui32(v82) < base.Ui32(v79) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 164, 4))) = v79 & int32(65535)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v25 = v46
	v26 = v78
	v30 = v30 + int32(1)
	goto L1
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v99 = v98 + v94
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v100-int32(1))), 0, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	v126 = v111
	v128 = int32(0)
	v129 = v111 + int32(48)
	v136 = v111 + int32(24)
	v138 = int32(-24) - v111
	goto L19
L19:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 2))))
	if v100 != v141 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v194 = v94
	goto L5
L21:
	;
	v182 = int32(12)
	v191 = v126 + v182
	if base.Ui32(v191) < base.Ui32(v111+v95*int32(12)) {
		v126 = v191
		v128 = v128 + int32(1)
		v129 = v129 + v182
		v136 = v136 + v182
		v138 = v138 - v182
		goto L19
	} else {
		goto L38
	}
L22:
	;
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 10, 2))))
	if v104<<(uint(int32(7))%32)|v107&int32(127) != v143&int32(32767) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v100 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v179 == int32(0) {
		goto L3
	} else {
		goto L37
	}
L25:
	;
	v150 = v99
	v151 = v147
	v152 = v100
	goto L28
L26:
	;
	goto L27
L27:
	;
	v179 = int32(0)
	goto L24
L28:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v155 != v156 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	if base.Ui32(v156) < base.Ui32(v155) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v162 = int32(1)
	v167 = v152 - v162
	if v167 != 0 {
		v150 = v150 + v162
		v151 = v151 + v162
		v152 = v167
		goto L28
	} else {
		goto L36
	}
L33:
	;
	v161 = int32(1)
	goto L35
L34:
	;
	v161 = int32(-1)
	goto L35
L35:
	;
	v179 = v161
	goto L24
L36:
	;
	goto L29
L37:
	;
	goto L21
L38:
	;
	goto L20
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(-2145845248)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v241
	v25 = v46
	v26 = v94
	v30 = v30 + int32(1)
	goto L1
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(-2145910784)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	v249 = int32(12)
	v250 = base.I32_div_s(v126-v247, v249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v250
	v253 = v30 + int32(1)
	v255 = v126 + v249
	if base.Ui32(v24) <= base.Ui32(v255) {
		v25 = v46
		v26 = v94
		v30 = v253
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v267 = v111 + v128*int32(12) + int32(24)
	if base.Ui32(v24) < base.Ui32(v267) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v269 = v267
	goto L45
L44:
	;
	v269 = v24
	goto L45
L45:
	;
	v272 = v128*int32(-12) - v111 + v269 - int32(24)
	if v272 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v273 = int32(2)
	goto L48
L47:
	;
	v273 = int32(1)
	goto L48
L48:
	;
	v278 = base.I32_div_u_s(v272-base.B2i32(v272 != int32(0)), int32(12))
	v279 = v273 + v278
	if base.Ui32(int32(5)) <= base.Ui32(v279) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v283 = v279 & int32(3)
	if v283 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v360 = v253
	v363 = v255
	goto L51
L51:
	;
	v379 = v360
	v382 = v363
	goto L64
L52:
	;
	v285 = v283
	goto L54
L53:
	;
	v285 = int32(4)
	goto L54
L54:
	;
	if v272 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v289 = int32(-1)
	goto L57
L56:
	;
	v289 = int32(0)
	goto L57
L57:
	;
	if base.Ui32(v24) < base.Ui32(v136) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v291 = v136
	goto L60
L59:
	;
	v291 = v24
	goto L60
L60:
	;
	v294 = int32(12)
	v295 = base.I32_div_u_s(v289+v291+v138, v294)
	v311 = v285 - v273 - v295
	v312 = v129
	v314, v314__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v253)
	goto L61
L61:
	;
	v330 = int32(0)
	v342, v342__h = base.Simd_p_fx655(m, v312-int32(36), v312-int32(24), v312-int32(12), v312, v257, v314, v314__h)
	v346 = v311 + int32(4)
	if v346 != 0 {
		v311 = v346
		v312 = v312 + int32(48)
		v314, v314__h = v342, v342__h
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v349, v349__h = base.Simd_p_fx96(m, v342, v342__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v349, v349__h)
	v360 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	v363 = v255 + (v279-v285)*v294
	goto L51
L63:
	;
	goto L62
L64:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	v395 = v379 + base.B2i32(v393 == v257)
	v397 = v382 + int32(12)
	if base.Ui32(v397) < base.Ui32(v24) {
		v379 = v395
		v382 = v397
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v25 = v46
	v26 = v94
	v30 = v395
	goto L1
L66:
	;
	goto L65
}
func F__pcre2_ord2utf_8(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16075640, 0, 4)))
	if v8 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(int32(2))%32))), 16075648, 4)))
	v118 = v117 | v109
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v118)
	return v112 + int32(1)
L2:
	;
	v109 = l0
	v111 = l1
	v112 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v15 = int32(16075616)
	v17 = v3
	goto L9
L5:
	;
	v65 = v56
	v67 = v58
	v69 = v60
	goto L22
L6:
	;
	v109 = l0
	v111 = v27
	v112 = int32(0)
	goto L1
L7:
	;
	v34 = v31 & int32(3)
	if v34 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v27 = l1 + v17
	if v17 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if l0 <= v19 {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v30 = l1 + v8
	v31 = v8
	goto L7
L11:
	;
	v24 = v17 + int32(1)
	if v8 != v24 {
		v15 = v15 + int32(4)
		v17 = v24
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v30 = v27
	v31 = v17
	goto L7
L14:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v31) {
		goto L5
	} else {
		goto L21
	}
L15:
	;
	v56 = l0
	v58 = v30
	v60 = v31
	goto L14
L16:
	;
	goto L17
L17:
	;
	v37 = l0
	v39 = v30
	v41 = v31
	v42 = v34
	goto L18
L18:
	;
	v46 = v37&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v46)
	v48 = int32(1)
	v49 = v41 - v48
	v51 = int32(base.Ui32(v37) >> (uint(int32(6)) % 32))
	v53 = v39 - v48
	v55 = v42 - v48
	if v55 != 0 {
		v37 = v51
		v39 = v53
		v41 = v49
		v42 = v55
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v56 = v51
	v58 = v53
	v60 = v49
	goto L14
L20:
	;
	goto L19
L21:
	;
	v109 = v56
	v111 = l1
	v112 = v31
	goto L1
L22:
	;
	v71 = int32(63)
	v73 = int32(128)
	v74 = v65&v71 | v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
	v83 = int32(base.Ui32(v65)>>(uint(int32(6))%32))&v71 | v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(1))), 0, 1))) = uint8(v83)
	v92 = int32(base.Ui32(v65)>>(uint(int32(12))%32))&v71 | v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(2))), 0, 1))) = uint8(v92)
	v101 = int32(base.Ui32(v65)>>(uint(int32(18))%32))&v71 | v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(3))), 0, 1))) = uint8(v101)
	v103 = int32(4)
	v106 = int32(base.Ui32(v65) >> (uint(int32(24)) % 32))
	v108 = v69 - v103
	if v108 != 0 {
		v65 = v106
		v67 = v67 - v103
		v69 = v108
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v109 = v106
	v111 = l1
	v112 = v31
	goto L1
L24:
	;
	goto L23
}
