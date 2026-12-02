package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18st_select_lex_node12fast_excludeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v3 == int32(0) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v6
		if v6 == int32(0) {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v10
		}
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v15 = v13
		for {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
			if v17 == int32(0) {
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v20
				if v20 == int32(0) {
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v24
				}
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			if v27 != 0 {
				v29 = v27
				for {
					F__ZN18st_select_lex_node12fast_excludeEv(m, v29)
					mBase = m.M
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v32
					if v32 != 0 {
						v29 = v32
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(0)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v39
			if v39 != 0 {
				v15 = v39
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	return
}
func F__ZN18st_select_lex_unit8optimizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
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
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int64
	_ = v130
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	var v225 int64
	_ = v225
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v280 int64
	_ = v280
	var v283 int32
	_ = v283
	var v288 int64
	_ = v288
	var v291 int64
	_ = v291
	var v292 int64
	_ = v292
	var v294 int64
	_ = v294
	var v295 int32
	_ = v295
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
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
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
	var v337 int32
	_ = v337
	var v349 int32
	_ = v349
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v417 int32
	_ = v417
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2320, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))))
	if v13&int32(2) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v417 & int32(1)
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if v24 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	if v8&int32(255) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 1))))
	if v20&int32(4) != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v417 = int32(0)
	goto L1
L6:
	;
	v38 = v13 | int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))) = uint8(v38)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1408, 4)))
	if v8&int32(255) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	if v13&int32(64) == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 1))))
	if v31&int32(1) == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v417 = int32(0)
	goto L1
L10:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1481, 1))))
	v417 = v409
	goto L1
L11:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))))
	v397 = v395 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))) = uint8(v397)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 2320, 4))) = v12
	goto L10
L12:
	;
	if v72&int32(2) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L13:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 884, 4)))
	m.T0[v65].(func(*base.Module, int32))(m, v40)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	if v40 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v60 = l0 + int32(1408)
	if v40 == int32(0) {
		v71 = v60
		v72 = v38
		goto L12
	} else {
		goto L24
	}
L17:
	;
	v71 = l0 + int32(1408)
	v72 = v38
	goto L12
L18:
	;
	goto L19
L19:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 97, 1))))
	if v49 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 1))))
	if v52&int32(4) == int32(0) {
		goto L11
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v63 = l0 + int32(1408)
	goto L13
L23:
	;
	goto L22
L24:
	;
	v63 = v60
	goto L13
L25:
	;
	return int32(0)
L26:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))))
	v71 = v63
	v72 = v70
	goto L12
L27:
	;
	if v9 == int32(0) {
		goto L11
	} else {
		goto L56
	}
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v77 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 97, 1))))
	if v80 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 97, 1))) = uint8(v83)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 864, 4)))
	m.T0[v87].(func(*base.Module, int32))(m, v85)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L25
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 528, 1))))
	if v92 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L32
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v96 = F__ZN7handler18ha_delete_all_rowsEv(m, v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L25
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 88, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L25
	} else {
		goto L39
	}
L37:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 320, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32, int32) int32)(m, v99, int32(16))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L25
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v109 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	if v113 == int32(0) {
		goto L27
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v116 = int32(64)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 644, 4)))
	if base.Ui32(v116) <= base.Ui32(v119) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v122 = v116
	goto L46
L45:
	;
	v122 = v119
	goto L46
L46:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if base.Ui32(v119) <= base.Ui32(int32(63)) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v137 = F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m, v123, v135, int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L25
	} else {
		goto L54
	}
L48:
	;
	v130 = int64(-1)
	v135 = v130<<(uint(base.I64_extend_i32_u(v122))%64) ^ v130
	goto L47
L49:
	;
	if v119 != 0 {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v122&int32(63) != 0 {
		goto L48
	} else {
		goto L53
	}
L52:
	;
	v135 = int64(0)
	goto L47
L53:
	;
	v135 = int64(-1)
	goto L47
L54:
	;
	if v137 != 0 {
		goto L27
	} else {
		goto L55
	}
L55:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 4)))
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 518, 1))) = uint8(v140)
	goto L27
L56:
	;
	v149 = v9
	goto L57
L57:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 152, 4)))
	if v154 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L11
L59:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v387 != 0 {
		v149 = v387
		goto L57
	} else {
		goto L139
	}
L60:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8)))
	if v155 != int64(-1) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	goto L62
L62:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 2320, 4))) = v149
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))))
	if v250&int32(2) != 0 {
		goto L93
	} else {
		goto L94
	}
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 8))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 152, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v173 = F__ZN18table_value_constr8optimizeEP3THD(m, v171, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L25
	} else {
		goto L69
	}
L64:
	;
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 8)))
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
	v169 = v166 | v167
	goto L63
L65:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 496, 1))))
	if v158&int32(32) == int32(0) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
	v169 = v163 & int64(-33)
	goto L63
L68:
	;
	goto L67
L69:
	;
	if v173 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 2320, 4))) = v12
	v417 = int32(1)
	goto L1
L71:
	;
	goto L72
L72:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	if v179 == int32(0) {
		goto L59
	} else {
		goto L73
	}
L73:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 152, 4)))
	v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4))))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1420, 4)))
	if v190 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L59
L75:
	;
	goto L74
L76:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1372, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 24, 4)))
	switch v219 - int32(2) {
	case 0:
		goto L87
	case 1:
		goto L75
	default:
		goto L86
	}
L77:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 128, 1))))
	if v193 != int32(1) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 140, 4)))
	v201 = v189 + int32(12)
	goto L79
L79:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v207 = base.B2i32(v206 == v198)
	if v207 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v206 == v198 {
		goto L75
	} else {
		goto L85
	}
L81:
	;
	if v149 != v206 {
		v201 = v206
		goto L79
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	goto L80
L84:
	;
	goto L83
L85:
	;
	goto L76
L86:
	;
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 8)))
	if base.Ui64(v225) < base.Ui64(v183^int64(-1)) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 8)))
	if base.Ui64(v222) <= base.Ui64(v183) {
		goto L75
	} else {
		goto L88
	}
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 8))) = v183
	goto L74
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 8))) = v183 + v225
	goto L74
L90:
	;
	goto L91
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 8))) = int64(-1)
	goto L75
L92:
	;
	v372 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1481, 1))) = uint8(base.B2i32(v371 != v372))
	if v371 == v372 {
		goto L59
	} else {
		goto L138
	}
L93:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 144, 4)))
	v254 = F__ZN4JOIN6reinitEv(m, v253)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L25
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, l0, v149)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L25
	} else {
		goto L97
	}
L96:
	;
	v371 = v254
	goto L92
L97:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	if v258 != 0 {
		v261 = v258
		goto L98
	} else {
		goto L99
	}
L98:
	;
	if v261 != v149 {
		goto L105
	} else {
		goto L106
	}
L99:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4)))
	if v259 != 0 {
		v261 = v259
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v261 = v260
	goto L98
L101:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 144, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 416, 8))) = v294
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	if v297 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L102:
	;
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 8)))
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
	v294 = v291 | v292
	goto L101
L103:
	;
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
	v294 = v288 & int64(-33)
	goto L101
L104:
	;
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8)))
	if v280 == int64(-1) {
		goto L103
	} else {
		goto L113
	}
L105:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 1))))
	if v263&int32(4) == int32(0) {
		goto L104
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = int64(0)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 400, 4)))
	if v270 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 1))))
	if v273&int32(4) == int32(0) {
		goto L104
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = int64(-1)
	goto L103
L112:
	;
	goto L111
L113:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 496, 1))))
	if v283&int32(32) == int32(0) {
		goto L102
	} else {
		goto L114
	}
L114:
	;
	goto L103
L115:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4)))
	if v302 != 0 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 144, 4)))
	v362 = F__ZN4JOIN8optimizeEv(m, v361)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L25
	} else {
		goto L137
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 156, 4))) = v349
	goto L117
L119:
	;
	v349 = int32(0)
	goto L118
L120:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	if v304 == int32(6) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v317 = v315
	goto L128
L122:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4)))
	if v307 == int32(0) {
		goto L119
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 144, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 784, 4)))
	if v312 == int32(0) {
		goto L119
	} else {
		goto L127
	}
L125:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	if v310 != 0 {
		v315 = v310
		goto L121
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	v315 = v312
	goto L121
L128:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 148, 4)))
	if v323 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L119
L130:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	if v337 != 0 {
		v317 = v337
		goto L128
	} else {
		goto L136
	}
L131:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 812, 4)))
	v329 = m.T0[v328].(func(*base.Module, int32) int32)(m, v326)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L25
	} else {
		goto L132
	}
L132:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 268, 4)))
	if v331 == int32(0) {
		goto L130
	} else {
		goto L133
	}
L133:
	;
	v334 = m.T0[v331].(func(*base.Module, int32, int32, int32) int32)(m, v300, v149, l0)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L25
	} else {
		goto L134
	}
L134:
	;
	if v334 != 0 {
		v349 = v334
		goto L118
	} else {
		goto L135
	}
L135:
	;
	goto L130
L136:
	;
	goto L129
L137:
	;
	v371 = v362
	goto L92
L138:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 2320, 4))) = v12
	goto L10
L139:
	;
	goto L58
}
