package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v280 int32
	_ = v280
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	if base.Ui32(l1) < base.Ui32(l2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v280
L2:
	;
	v21 = v17 + int32(12)
	v23 = l1
	v28 = l4
	goto L5
L3:
	;
	v263 = l4
	goto L4
L4:
	;
	v280 = v263 - l4
	goto L1
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v23, l2)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v263 = v247
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v40 <= int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v280 = int32(-2)
	goto L1
L10:
	;
	goto L11
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v47) <= base.Ui32(int32(95)) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v255 = v23 + v40
	if base.Ui32(v255) < base.Ui32(l2) {
		v23 = v255
		v28 = v247
		goto L5
	} else {
		goto L62
	}
L13:
	;
	v280 = int32(-1)
	goto L1
L14:
	;
	v66 = int32(-1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, int32(92), v28, l5)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L7
	} else {
		goto L24
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47<<(uint(int32(2))%32))), 15994640, 4)))
	if v52 != 0 {
		v65 = v52
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v47, v28, l5)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	if int32(0) < v56 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v247 = v28 + v56
	goto L12
L21:
	;
	goto L22
L22:
	;
	if v56 < int32(0) {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v65 = int32(117)
	goto L14
L24:
	;
	if v70 <= int32(0) {
		v280 = v66
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v65 == int32(92) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v77 = v74
	goto L28
L27:
	;
	v77 = v65
	goto L28
L28:
	;
	v78 = v28 + v70
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 24, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v77, v78, l5)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	if v81 <= int32(0) {
		v280 = v66
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v85 = v78 + v81
	if v65 != int32(117) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v247 = v85
	goto L12
L32:
	;
	goto L33
L33:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v91 = v17 + int32(8)
	if base.Ui32(v89) <= base.Ui32(int32(65535)) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
	v141 = int32(15)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140&v141)), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))) = uint8(v143)
	v145 = int32(4)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v140)>>(uint(v145)%32)))), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v147)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 9, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149&v141)), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))) = uint8(v152)
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v149)>>(uint(v145)%32)))), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))) = uint8(v156)
	if int32(3) <= v139 {
		goto L50
	} else {
		goto L51
	}
L35:
	;
	if base.Ui32(v21) < base.Ui32(v17+int32(10)) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(int32(1114111)) < base.Ui32(v89) {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v139 = int32(-102)
	goto L34
L39:
	;
	goto L40
L40:
	;
	if v89&int32(63488) == int32(55296) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v139 = int32(0)
	goto L34
L42:
	;
	goto L43
L43:
	;
	v103 = int32(8)
	v109 = v89<<(uint(v103)%32) | int32(base.Ui32(v89&int32(65280))>>(uint(v103)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))) = uint16(v109)
	v139 = int32(2)
	goto L34
L44:
	;
	v139 = int32(0)
	goto L34
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v21) < base.Ui32(v17+int32(12)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v139 = int32(-104)
	goto L34
L48:
	;
	goto L49
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 3, 1))) = uint8(v89)
	v121 = v89 - int32(65536)
	v123 = int32(base.Ui32(v121) >> (uint(int32(10)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1, 1))) = uint8(v123)
	v130 = int32(base.Ui32(v89)>>(uint(int32(8))%32))&int32(3) | int32(220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 2, 1))) = uint8(v130)
	v135 = int32(base.Ui32(v121)>>(uint(int32(18))%32)) | int32(216)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v135)
	v139 = int32(4)
	goto L34
L50:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))))
	v161 = int32(15)
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160&v161)), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5, 1))) = uint8(v163)
	v165 = int32(4)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v160)>>(uint(v165)%32)))), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v167)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169&v161)), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7, 1))) = uint8(v172)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v169)>>(uint(v165)%32)))), 15995024, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v176)
	goto L52
L51:
	;
	goto L52
L52:
	;
	if int32(0) < v139 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v190 = v85
	v193 = v17
	goto L56
L54:
	;
	v215 = v85
	goto L55
L55:
	;
	if int32(0) < v215-v85 {
		v247 = v215
		goto L12
	} else {
		goto L61
	}
L56:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v198, v190, l5)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L7
	} else {
		goto L58
	}
L57:
	;
	v215 = v205
	goto L55
L58:
	;
	if v201 <= int32(0) {
		goto L13
	} else {
		goto L59
	}
L59:
	;
	v205 = v190 + v201
	v207 = v193 + int32(1)
	if base.Ui32(v207) < base.Ui32(v17+v139<<(uint(int32(1))%32)) {
		v190 = v205
		v193 = v207
		goto L56
	} else {
		goto L60
	}
L60:
	;
	goto L57
L61:
	;
	goto L13
L62:
	;
	goto L6
}
func F_json_get_path_next(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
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
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v9 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(1)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v14 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v98) {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	goto L8
L6:
	;
	goto L7
L7:
	;
	v39 = l0 + int32(8)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = v40
	goto L14
L8:
	;
	v24 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v30 != 0 {
		goto L1
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v24 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L7
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, v39, v46, v49)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v78 - v51
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(2))%32)+int32(15992684))), 0, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L10
	} else {
		goto L28
	}
L16:
	;
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v51
	if v51 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v58) < base.Ui32(v59) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v62) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v61 = int32(14)
	goto L23
L22:
	;
	v61 = int32(0)
	goto L23
L23:
	;
	v77 = v61
	v78 = v58
	goto L16
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = v65 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
	v77 = int32(12)
	v78 = v66
	goto L16
L25:
	;
	goto L26
L26:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = v69 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v70
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62<<(uint(int32(2))%32))), 15991632, 4)))
	if v74 == int32(16) {
		v46 = v70
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v77 = v74
	v78 = v70
	goto L16
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v88
	if v86 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v90 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(6)
	return v90
L30:
	;
	v142 = l0 + int32(8)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v146 = v143
	goto L43
L31:
	;
	v103 = v8 + v9*int32(20)
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v104&int32(2) == int32(0) {
		v139 = v103
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v114 = v9 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v114 < v116 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4))) = v109 + int32(1)
	v139 = v103
	goto L30
L35:
	;
	v132 = v8 + v114*int32(20)
	goto L37
L36:
	;
	v122 = l1 + int32(28)
	if base.Ui32(v116) <= base.Ui32(v114) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
	v139 = v132
	goto L30
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v125 = F_mem_root_allocate_dynamic(m, v124, v122, v114)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L10
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 4)))
	goto L42
L41:
	;
	goto L40
L42:
	;
	v132 = v127 + v128*v114
	goto L37
L43:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32, int32, int32, int32) int32)(m, v151, v142, v146, v152)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L10
	} else {
		goto L46
	}
L44:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v183 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L45:
	;
	goto L44
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v154
	if v154 <= int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v162) < base.Ui32(v163) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v166) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v165 = int32(14)
	goto L52
L51:
	;
	v165 = int32(0)
	goto L52
L52:
	;
	v182 = v165
	goto L45
L53:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v169 + v154
	v182 = int32(12)
	goto L45
L54:
	;
	goto L55
L55:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v174 = v173 + v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v174
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166<<(uint(int32(2))%32))), 15991632, 4)))
	if v178 == int32(16) {
		v146 = v174
		goto L43
	} else {
		goto L56
	}
L56:
	;
	v182 = v178
	goto L45
L57:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193*int32(60)+v182<<(uint(int32(2))%32)+int32(15992144))), 0, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L10
	} else {
		goto L60
	}
L58:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v186 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(1)
L60:
	;
	if v202 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v208 = v139
	goto L62
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v211 {
	case 0:
		goto L67
	case 1:
		goto L68
	default:
		v327 = v208
		goto L64
	case 3, 5:
		goto L65
	}
L63:
	;
	goto L1
L64:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v331 = v328
	goto L96
L65:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v311 = v309 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v311
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v316 = v313 + v311*int32(20)
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	if v317&int32(2) == int32(0) {
		v327 = v316
		goto L64
	} else {
		goto L95
	}
L66:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v260 = v256
	goto L80
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	goto L66
L68:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4))) = v212
	goto L69
L69:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4))) = v221
	v223 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L10
	} else {
		goto L71
	}
L70:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v227 != 0 {
		goto L1
	} else {
		goto L73
	}
L71:
	;
	if v223 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v230 != int32(1) {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	goto L75
L75:
	;
	v240 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L10
	} else {
		goto L77
	}
L76:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v244 == int32(0) {
		goto L66
	} else {
		goto L79
	}
L77:
	;
	if v240 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	goto L1
L80:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v267 = m.T0[v266].(func(*base.Module, int32, int32, int32, int32) int32)(m, v264, v142, v260, v265)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L10
	} else {
		goto L83
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v294 - v267
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293<<(uint(int32(2))%32)+int32(15992684))), 0, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L10
	} else {
		goto L94
	}
L82:
	;
	goto L81
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v267
	if v267 <= int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v274) < base.Ui32(v275) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v278) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	v277 = int32(14)
	goto L89
L88:
	;
	v277 = int32(0)
	goto L89
L89:
	;
	v293 = v277
	v294 = v274
	goto L82
L90:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v282 = v281 + v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v282
	v293 = int32(12)
	v294 = v282
	goto L82
L91:
	;
	goto L92
L92:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v286 = v285 + v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v286
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278<<(uint(int32(2))%32))), 15991632, 4)))
	if v290 == int32(16) {
		v260 = v286
		goto L80
	} else {
		goto L93
	}
L93:
	;
	v293 = v290
	v294 = v286
	goto L82
L94:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v304
	return base.B2i32(v302 != int32(0))
L95:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 12, 4))) = v322 + int32(1)
	v327 = v316
	goto L64
L96:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v339 = m.T0[v338].(func(*base.Module, int32, int32, int32, int32) int32)(m, v336, v142, v331, v337)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L10
	} else {
		goto L99
	}
L97:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v368 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L98:
	;
	goto L97
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v339
	if v339 <= int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v347) < base.Ui32(v348) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v351) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v350 = int32(14)
	goto L105
L104:
	;
	v350 = int32(0)
	goto L105
L105:
	;
	v367 = v350
	goto L98
L106:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v354 + v339
	v367 = int32(12)
	goto L98
L107:
	;
	goto L108
L108:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v359 = v358 + v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v359
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351<<(uint(int32(2))%32))), 15991632, 4)))
	if v363 == int32(16) {
		v331 = v359
		goto L96
	} else {
		goto L109
	}
L109:
	;
	v367 = v363
	goto L98
L110:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378*int32(60)+v367<<(uint(int32(2))%32)+int32(15992144))), 0, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L10
	} else {
		goto L113
	}
L111:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v371 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(1)
L113:
	;
	if v387 == int32(0) {
		v208 = v327
		goto L62
	} else {
		goto L114
	}
L114:
	;
	goto L63
}
func F_json_key_matches(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	v8 = l1 + int32(8)
	goto L3
L1:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v26) < base.Ui32(v66) {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	if int32(0) < v23 {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	v15 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return int32(0)
L5:
	;
	return int32(0)
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, v19, v8, v20, v21)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v23
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v23 <= int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23 + v26
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v31 == int32(92) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = F_json_handle_esc(m, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	v39 = v31
	goto L12
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v39 == v40 {
		goto L3
	} else {
		goto L17
	}
L13:
	;
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L16
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v39 = v38
	goto L12
L17:
	;
	goto L4
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23 + v26
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v48 != int32(92) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v26) < base.Ui32(v58) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	return int32(0)
L22:
	;
	goto L23
L23:
	;
	v53 = F_json_handle_esc(m, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	return v53
L25:
	;
	v60 = int32(-1)
	goto L27
L26:
	;
	v60 = int32(-3)
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v60
	return int32(1)
L28:
	;
	v68 = int32(-1)
	goto L30
L29:
	;
	v68 = int32(-3)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v68
	return int32(0)
}
func F_json_read_value(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v8 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v80
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	v30 = l0 + int32(8)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = v31
	goto L11
L5:
	;
	v16 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v23 != 0 {
		v80 = int32(1)
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	if v16 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	goto L4
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, v37, v30, v34, v38)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v66 - v40
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32)+int32(15992684))), 0, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L7
	} else {
		goto L25
	}
L13:
	;
	goto L12
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v40
	if v40 <= int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v47) < base.Ui32(v48) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v51) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v50 = int32(14)
	goto L20
L19:
	;
	v50 = int32(0)
	goto L20
L20:
	;
	v66 = v47
	v67 = v50
	goto L13
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = v54 + v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v55
	v66 = v55
	v67 = int32(12)
	goto L13
L22:
	;
	goto L23
L23:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = v58 + v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v59
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(int32(2))%32))), 15991632, 4)))
	if v63 == int32(16) {
		v34 = v59
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v66 = v59
	v67 = v63
	goto L13
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v77
	v80 = v75
	goto L1
}
