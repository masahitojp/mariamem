package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7ha_heap10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 316, 4))) = v11
	v15 = v8 + v9*int32(464)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
	if v16 == int32(1) {
		v20 = v15 + int32(112)
		v22 = v6 + int32(52)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v28 = int32(18541976)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v28
		if v27 != v28 {
			v33 = v22
			v36 = v27
			for {
				v38 = v33 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v36
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(4)+v36)), 0, 4)))
				if v41 != int32(18541976) {
					v33 = v38
					v36 = v41
					continue
				} else {
					break
				}
				break
			}
			v45 = v38
		} else {
			v45 = v22
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(312))), 0, 4))) = v45
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
		if v50 == int32(18541976) {
			v58 = int32(0)
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
			if v54 != 0 {
				v58 = v54 + v50
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
				v58 = v56
			}
		}
		if v58 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 460, 4)))
			v60 = m.T0[v59].(func(*base.Module, int32, int32) int32)(m, v15, v58)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v58)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v65
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
				if v67 != 0 {
					base.MemoryCopy(m, l1, v65, v67)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = int32(2)
				v97 = int32(0)
				return v97
			}
		} else {
			v72 = m.G1
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(137)
			v78 = m.G1
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(368))), 0, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
			v97 = v82
			return v97
		}
	} else {
		v83 = m.G1
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(131)
		v89 = m.G1
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
		v97 = v93
		return v97
	}
}
func F__ZN7ha_heap10update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int64
	_ = v212
	var v215 int64
	_ = v215
	var v219 float32
	_ = v219
	var v220 float32
	_ = v220
	var v223 float32
	_ = v223
	var v225 float64
	_ = v225
	var v226 float64
	_ = v226
	var v229 float64
	_ = v229
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v233 int64
	_ = v233
	var v234 int64
	_ = v234
	var v235 int64
	_ = v235
	var v238 int64
	_ = v238
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	v4 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	if v19&int32(2) == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v425
L2:
	;
	if v425 != 0 {
		goto L1
	} else {
		goto L113
	}
L3:
	;
	v24 = m.G1
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v33&int32(4) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(133)
	v425 = int32(-1)
	goto L2
L7:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4)))
	v58 = int32(1)
	v59 = v57 - v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4))) = v59
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
	v64 = int32(base.Ui32(v62) >> (uint(v58) % 32))
	if base.Ui32(v59) < base.Ui32(v64) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 152, 4)))
	v41 = F_memcmp(m, v38, l1, v40)
	mBase = m.M
	if v41 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v49 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L10:
	;
	v49 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v45 = F__my_thread_var(m)
	mBase = m.M
	v46 = int32(123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v46
	v49 = v46
	goto L9
L13:
	;
	v52 = m.G1
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(368))), 0, 4)))
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v425 = v56
	goto L2
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v64
	goto L17
L16:
	;
	goto L17
L17:
	;
	v67 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 160, 4))) = v67
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 164, 4)))
	if v71 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v425 = v395
	goto L2
L19:
	;
	v265 = m.G1
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(368))), 0, 4)))
	goto L81
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	v73 = int32(464)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v81 = int32(0)
	v87 = v81
	v92 = v81
	v93 = v4
	v94 = v4
	goto L23
L21:
	;
	v152 = v67
	v153 = v58
	v155 = v67
	goto L22
L22:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 152, 4)))
	if v165 != 0 {
		goto L41
	} else {
		goto L42
	}
L23:
	;
	v100 = v87 + v72
	v101 = F_hp_rec_key_cmp(m, v100, l1, l2)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v138 = int32(255)
	v140 = int32(0)
	v152 = base.B2i32(v132 == v140)
	v153 = base.B2i32(v131&v138 == v140)
	v155 = base.B2i32(v130&v138 == v140)
	goto L22
L25:
	;
	return int32(0)
L26:
	;
	if v101 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v105 = base.B2i32(v87 == v78*v73)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(456))), 0, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v100, l1, v32, v105)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L25
	} else {
		goto L30
	}
L28:
	;
	v130 = v92
	v131 = v93
	v132 = v94
	goto L29
L29:
	;
	v135 = v87 + int32(464)
	if base.Ui32(v72+v135) < base.Ui32(v72+v71*v73) {
		v87 = v135
		v92 = v130
		v93 = v131
		v94 = v132
		goto L23
	} else {
		goto L40
	}
L30:
	;
	if v109 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(452))), 0, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18, v100, l2, v32)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	if v114 != 0 {
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v116 = int32(1)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 332, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	v123 = base.I32_div_s(v87+v72-v120, int32(464))
	if v118 == v123+v116 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v127 = v116
	goto L36
L35:
	;
	v127 = v93
	goto L36
L36:
	;
	if v87 == v78*v73 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v129 = int32(1)
	goto L39
L38:
	;
	v129 = v92
	goto L39
L39:
	;
	v130 = v129
	v131 = v127
	v132 = v116
	goto L29
L40:
	;
	goto L24
L41:
	;
	base.MemoryCopy(m, v32, l2, v165)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4)))
	v169 = v167 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
	if v171 == v169 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v169 << (uint(int32(1)) % 32)
	goto L46
L45:
	;
	goto L46
L46:
	;
	if v153 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 84, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 332, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v183*int32(464)-int32(448))), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4)))
	v191 = l2 + v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 336, 4)))
	switch v192 - int32(2) {
	case 0:
		goto L65
	case 1:
		goto L64
	case 2:
		goto L62
	case 3:
		goto L58
	case 4:
		goto L57
	default:
		goto L51
	case 6:
		goto L63
	case 7:
		goto L61
	case 8:
		goto L56
	case 9:
		goto L55
	case 10:
		goto L60
	case 11:
		goto L59
	case 12:
		goto L54
	}
L48:
	;
	goto L49
L49:
	;
	if v152 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L50:
	;
	goto L49
L51:
	;
	goto L50
L52:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 112, 8)))
	if base.Ui64(v242) <= base.Ui64(v243) {
		goto L51
	} else {
		goto L75
	}
L53:
	;
	v235 = int64(0)
	if v235 < v234 {
		goto L72
	} else {
		goto L73
	}
L54:
	;
	v233 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v234 = v233
	goto L53
L55:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	v242 = v232
	goto L52
L56:
	;
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	v234 = v231
	goto L53
L57:
	;
	v225 = float64(0)
	v226 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	if base.F64_le(v226, v225) != 0 {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	v219 = float32(0)
	v220 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if base.F32_le(v220, v219) != 0 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v212 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
	v215 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(2))), 0, 1))))
	v242 = v212 | v215<<(uint(int64(16))%64)
	goto L52
L60:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(2))), 0, 1))))
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
	v206 = int32(8)
	v234 = base.I64_extend_i32_s((v202<<(uint(int32(24))%32) | v205<<(uint(v206)%32)) >> (uint(v206) % 32))
	goto L53
L61:
	;
	v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))))
	v242 = v199
	goto L52
L62:
	;
	v198 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))))
	v234 = v198
	goto L53
L63:
	;
	v197 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
	v242 = v197
	goto L52
L64:
	;
	v196 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
	v234 = v196
	goto L53
L65:
	;
	v195 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v242 = v195
	goto L52
L66:
	;
	v223 = v219
	goto L68
L67:
	;
	v223 = v220
	goto L68
L68:
	;
	v242 = base.I64_trunc_sat_f32_u(v223)
	goto L52
L69:
	;
	v229 = v225
	goto L71
L70:
	;
	v229 = v226
	goto L71
L71:
	;
	v242 = base.I64_trunc_sat_f64_u(v229)
	goto L52
L72:
	;
	v238 = v234
	goto L74
L73:
	;
	v238 = v235
	goto L74
L74:
	;
	v242 = v238
	goto L52
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 112, 8))) = v242
	goto L51
L76:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 4))) = v251 + int32(1)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v255 = int32(0)
	if v155 != 0 {
		v395 = v255
		goto L18
	} else {
		goto L79
	}
L79:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v256&int32(16) == int32(0) {
		v395 = v255
		goto L18
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v256 & int32(-17)
	v425 = int32(0)
	goto L2
L81:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	if v269 == int32(121) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v272 = v87 + v72
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	v276 = base.I32_div_s(v272-v273, int32(464))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v276
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(12))), 0, 1))))
	if v280 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4)))
	v379 = v377 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
	if v381 == v379 {
		goto L109
	} else {
		goto L110
	}
L85:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(452))), 0, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18, v100, l1, v32)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L25
	} else {
		goto L88
	}
L86:
	;
	v304 = v100
	goto L87
L87:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	if base.Ui32(v304) < base.Ui32(v305) {
		goto L96
	} else {
		goto L97
	}
L88:
	;
	if v286 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4)))
	v290 = v288 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4))) = v290
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
	if v292 == v290 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	v304 = v272 - int32(464)
	goto L87
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v290 << (uint(int32(1)) % 32)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v297 = m.G1
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(368))), 0, 4)))
	goto L95
L95:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v425 = v301
	goto L2
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v77
	goto L84
L97:
	;
	v312 = v304
	goto L98
L98:
	;
	v324 = F_hp_rec_key_cmp(m, v312, l1, l2)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L25
	} else {
		goto L100
	}
L99:
	;
	goto L96
L100:
	;
	if v324 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(456))), 0, 4)))
	v330 = m.T0[v329].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v312, l2, v32, int32(0))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L25
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v338 = v312 - int32(464)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	if base.Ui32(v339) <= base.Ui32(v338) {
		v312 = v338
		goto L98
	} else {
		goto L108
	}
L104:
	;
	if v330 != 0 {
		goto L96
	} else {
		goto L105
	}
L105:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(452))), 0, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18, v312, l1, v32)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L25
	} else {
		goto L106
	}
L106:
	;
	if v335 != 0 {
		goto L96
	} else {
		goto L107
	}
L107:
	;
	goto L103
L108:
	;
	goto L99
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v379 << (uint(int32(1)) % 32)
	goto L111
L110:
	;
	goto L111
L111:
	;
	v386 = m.G1
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(368))), 0, 4)))
	goto L112
L112:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	v395 = v390
	goto L18
L113:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4)))
	v428 = v426 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = v428
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 128, 4)))
	if base.Ui32(v428*int32(10)) <= base.Ui32(v434) {
		goto L1
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = int32(0)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 140, 4))) = v439 + int32(1)
	goto L1
}
func F__ZN7ha_heap12rnd_pos_timeEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var v4, v4__h uint64
	_, _ = v4, v4__h
	v4, v4__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v4, v4__h)
	return
}
func F__ZN7ha_heap18get_auto_incrementEyyyPyS0_(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v190 int64
	_ = v190
	v16 = m.G0
	v18 = v16 + int32(-64)
	m.G0 = v18
	v21 = v16 + int32(-56)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v44
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 112, 8)))
	v52 = v50 + int64(1)
	if v52 == int64(0) {
		v55 = int64(-1)
	} else {
		v55 = v52
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8))) = v55
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v58
	v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v62
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v64
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v66
	v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = base.I64_extend_i32_u(v70)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = base.I64_extend_i32_u(v62 * v70)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = base.I64_extend_i32_u(v62 * v76)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4)))
	if v84 != v87 {
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 644, 4)))
		if v91 != 0 {
			v95 = int32(0)
			v97 = int32(104)
			v100 = v89
			v101 = v90
			v103 = int32(0)
			for {
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 112, 4)))
				v105 = v104 + v95
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(80))), 0, 4)))
				if v108 == int32(0) {
					v150 = v100
					v151 = v101
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105-int32(-64))), 0, 4)))
					if v113 == int32(1) {
						v150 = v100
						v151 = v101
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(16))), 0, 4)))
						v124 = int32(1)
						v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
						if v125&v124 != 0 {
							v145 = v124
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 84, 4)))
							v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v97)), 0, 8)))
							if v133 == int64(0) {
								v145 = int32(2)
							} else {
								v137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 128, 4))))
								v138 = base.I64_div_u_s(v137, v133)
								if base.Ui64(v138) <= base.Ui64(int64(2)) {
									v142 = int32(2)
								} else {
									v142 = base.I32_wrap_i64(v138)
								}
								v145 = v142
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v118<<(uint(int32(2))%32)-int32(4))), 0, 4))) = v145
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
						v150 = v147
						v151 = v148
					}
				}
				v157 = v103 + int32(1)
				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 644, 4)))
				if base.Ui32(v157) < base.Ui32(v158) {
					v95 = v95 + int32(120)
					v97 = v97 + int32(464)
					v100 = v150
					v101 = v151
					v103 = v157
					continue
				} else {
					break
				}
				break
			}
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v162 = v160
		} else {
			v162 = v85
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = int32(0)
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
		v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 140, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = v174
	} else {
	}
	m.G0 = v18 - int32(-64)
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v190
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(-1)
	return
}
func F__ZN7ha_heap25can_continue_handler_scanEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 316, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4)))
	if base.B2i32(v5 == int32(1))&base.B2i32(v9 != v11) == v2 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 320, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
		if v16 == v17 {
			v22 = v2
		} else {
			if v5 != int32(2) {
				v22 = v2
			} else {
				v22 = int32(123)
			}
		}
	} else {
		v22 = int32(123)
	}
	return v22
}
func F__ZN7ha_heap5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = int64(-4294967296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 16, 8))) = v3
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 36, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 8))) = v3
	return v5
}
func F__ZN7ha_tina26check_if_incompatible_dataEP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	return base.B2i32(v5 != v7)
}
