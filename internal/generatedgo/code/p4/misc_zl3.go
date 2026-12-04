package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	v13 = l0 + int32(4)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v19 = v14
	v21 = v16
	goto L2
L1:
	;
	return v113
L2:
	;
	v27 = v21 - int32(1)
	if v19&v27&int32(65531) == int32(112) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v113 = int32(1)
	goto L1
L4:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v101 = int32(65535)
	v103 = (v100 + v101) & v94
	switch v103&v101 - int32(99) {
	case 0, 2:
		v19 = v94
		v21 = v100
		goto L2
	default:
		goto L20
	}
L5:
	;
	v33 = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v36 == int32(-1) {
		v113 = v33
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v45
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(2))), 0, 2))))
	v50 = int32(8)
	v56 = (v49<<(uint(v50)%32) | int32(base.Ui32(v49)>>(uint(v50)%32))) & int32(65535)
	v60 = (v45 - v21) & v19
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 42, 1))))
	if v61 < v45 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v40 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l0, l1, int32(0))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v40 != 0 {
		v113 = v33
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v94 = v44
	goto L4
L12:
	;
	v92 = v69 + v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v92
	v94 = v92
	goto L4
L13:
	;
	v88 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v88
	return v88
L14:
	;
	if v49 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	v69 = v56
	v70 = int32(116)
	goto L16
L16:
	;
	if base.Ui32(v69) < base.Ui32(v70) {
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v69 = v27 & (v19 + v56)
	v70 = int32(112)
	goto L16
L18:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(40))), 0, 2))))
	v75 = int32(8)
	if base.Ui32(v69) <= base.Ui32((v74<<(uint(v75)%32)|int32(base.Ui32(v74)>>(uint(v75)%32)))&int32(65535)) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	goto L13
L20:
	;
	if v103&int32(65531) == int32(112) {
		v19 = v94
		v21 = v100
		goto L2
	} else {
		goto L21
	}
L21:
	;
	goto L3
}
func F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	v3 = int32(0)
	v13 = m.G0
	v14 = int32(16)
	v15 = v13 - v14
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v3
	v23 = v15 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v23
	v27 = m.G0
	v29 = v27 - v14
	m.G0 = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	goto L4
L4:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v43 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
	v52 = F_strlen(m, v33)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v62 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v43, v17, v29, v29+int32(8), int32(18485088), int32(6))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L13
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v55 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(16284036)
	goto L11
L13:
	;
	v74 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v74 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	goto L22
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(18586424)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v74
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v95 + int32(1)
	goto L18
L22:
	;
	v100 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v100 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(8656159)
	v110 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v120 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v100, v17, v29, v29+v110, int32(18485088), int32(6))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L31
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v113 << (uint(int32(8)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(16284036)
	goto L29
L31:
	;
	v132 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v132 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	goto L40
L37:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = int32(18586424)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v132
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v153 + int32(1)
	goto L36
L40:
	;
	v158 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v39
	v167 = F_strlen(m, v39)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v167
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v177 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v158, v17, v29, v29+int32(8), int32(18485088), int32(6))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L1
	} else {
		goto L45
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v170 << (uint(int32(10)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = int32(16284036)
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 68, 2))))
	v188 = v186 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 68, 2))) = uint16(v188)
	goto L46
L46:
	;
	v191 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v191 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	goto L55
L52:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = int32(0)
	goto L51
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(18586424)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v191
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v212 + int32(1)
	goto L51
L55:
	;
	v217 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v217 != 0 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(8448656)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v237 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v217, v17, v29, v29+int32(8), int32(18485088), int32(6))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	goto L64
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4))) = v230 << (uint(int32(5)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = int32(16284036)
	goto L62
L64:
	;
	v249 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v249 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L1
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	goto L73
L70:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(0)
	goto L69
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = int32(18586424)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v249
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v270 + int32(1)
	goto L69
L73:
	;
	v275 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v275 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L1
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(8551242)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v295 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v275, v17, v29, v29+int32(8), int32(18485088), int32(6))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L1
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L82
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4))) = v288 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4))) = int32(16284036)
	goto L80
L82:
	;
	v307 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v307 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L1
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	goto L91
L88:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = int32(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(18586424)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v307
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v328 + int32(1)
	goto L87
L91:
	;
	v333 = F_alloc_root(m, v41, int32(84))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v333 != 0 {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L1
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(8556892)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = int64(0)
	v353 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v333, v17, v29, v29+int32(8), int32(18485088), int32(6))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L1
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	goto L100
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4))) = v346 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = int32(16284036)
	goto L98
L100:
	;
	v365 = F_alloc_root(m, v41, int32(8))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v365 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L1
	} else {
		goto L104
	}
L103:
	;
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	m.G0 = v29 + int32(16)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v393&int32(2) != 0 {
		v417 = v3
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4))) = int32(0)
	goto L105
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4))) = v333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = int32(18586424)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v365
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v384
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v386 + int32(1)
	goto L105
L109:
	;
	m.G0 = v15 + int32(16)
	return v417
L110:
	;
	v396 = int32(1)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v398 = F__ZL14send_prep_stmtP18Prepared_statementj(m, l0, v397)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L1
	} else {
		goto L111
	}
L111:
	;
	if v398 != 0 {
		v417 = v396
		goto L109
	} else {
		goto L112
	}
L112:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1212, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 36, 4)))
	v406 = m.T0[v405].(func(*base.Module, int32, int32, int32) int32)(m, v400, v15+int32(4), int32(2))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L1
	} else {
		goto L113
	}
L113:
	;
	if v406 != 0 {
		v417 = v396
		goto L109
	} else {
		goto L114
	}
L114:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1212, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 48, 4)))
	v413 = m.T0[v412].(func(*base.Module, int32) int32)(m, v410)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	if v413 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v415 = int32(1)
	goto L118
L117:
	;
	v415 = int32(2)
	goto L118
L118:
	;
	v417 = v415
	goto L109
}
func F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v155 int32
	_ = v155
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v488 int32
	_ = v488
	v7 = int32(0)
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(-1)
	goto L3
L2:
	;
	v19 = int32(-6)
	goto L3
L3:
	;
	v20 = l0 + v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v25 = int32(base.Ui32(v21)>>(uint(int32(20))%32)) & int32(1023)
	switch l4 {
	case 0:
		v44 = v20
		goto L7
	case 1:
		goto L5
	case 2, 3:
		goto L6
	case 4:
		goto L8
	default:
		v266 = l5
		v268 = v7
		v270 = v20
		v271 = v7
		goto L4
	}
L4:
	;
	v277 = v270 - v268
	if v277 != 0 {
		goto L41
	} else {
		goto L42
	}
L5:
	;
	v246 = l0 - int32(4)
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))))
	v251 = v247&int32(1792) | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v251)
	v255 = int32(17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))) = uint8(v255)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
	v266 = l5
	v268 = v20 - v259
	v270 = v20
	v271 = l3 - int32(1)
	goto L4
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706121), int32(1553))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L39
	} else {
		goto L40
	}
L7:
	;
	if l5 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v28 = l3 + (v25 ^ int32(-1))
	if base.Ui32(int32(128)) <= base.Ui32(v28) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v32 = v28 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v32)
	v38 = int32(base.Ui32(v28) >> (uint(int32(7)) % 32))
	v39 = v20 - int32(1)
	goto L11
L10:
	;
	v38 = v28
	v39 = v20
	goto L11
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v38)
	v44 = v39 - int32(1)
	goto L7
L12:
	;
	v48 = l0 - int32(4)
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 2))))
	v53 = v49&int32(1792) | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 2))) = uint16(v53)
	if l3 == v25 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 36, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if (int32(base.Ui32(v67)>>(uint(int32(20))%32))^v67)&int32(1023) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v60 = int32(16)
	goto L17
L16:
	;
	v60 = int32(20)
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))) = uint8(v60)
	goto L14
L18:
	;
	v266 = l5 & (v64 ^ int32(1))
	v268 = v44 - int32(base.Ui32(v223+int32(7))>>(uint(int32(3))%32))
	v270 = v44
	v271 = int32(-1)
	goto L4
L19:
	;
	v223 = int32(base.Ui32(v67)>>(uint(int32(10))%32)) & int32(1023)
	goto L18
L20:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v75&int32(64) == int32(0) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v85 = int32(1023)
	v86 = int32(base.Ui32(v67)>>(uint(int32(10))%32)) & v85
	v88 = v67 & v85
	if base.Ui32(v88) <= base.Ui32(l3) {
		v223 = v86
		goto L18
	} else {
		goto L25
	}
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 64, 4)))
	if v80 == int32(0) {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v91 = v88 - l3
	if base.Ui32(v91) < base.Ui32(int32(5)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v188 = v90 + v172*int32(12)
	v190 = v170
	v194 = v88 - v172
	goto L36
L27:
	;
	v170 = v86
	v172 = l3
	goto L26
L28:
	;
	goto L29
L29:
	;
	v101 = v91 & int32(3)
	if v101 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v103 = v101
	goto L32
L31:
	;
	v103 = int32(4)
	goto L32
L32:
	;
	v112 = v90 + l3*int32(12)
	v114 = v103 + l3 - v88
	v120, v120__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v86)
	goto L33
L33:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(36))), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(24))), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(12))), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v134 = int32(0)
	v151, v151__h = base.Simd_p_fx181(m, v133, v132, v129, v126, v120, v120__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v155 = v114 + int32(4)
	if v155 != 0 {
		v112 = v112 + int32(48)
		v114 = v155
		v120, v120__h = v151, v151__h
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v158, v158__h = base.Simd_p_fx96(m, v151, v151__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v158, v158__h)
	v170 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	v172 = l3 + (v91 - v103)
	goto L26
L35:
	;
	goto L34
L36:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v204 = int32(1)
	v208 = v190 + int32(base.Ui32(v201)>>(uint(int32(8))%32))&v204 - v204
	v212 = v194 - v204
	if v212 != 0 {
		v188 = v188 + int32(12)
		v190 = v208
		v194 = v212
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v223 = v208
	goto L18
L38:
	;
	goto L37
L39:
	;
	return
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	base.MemoryFill(m, v268+int32(1), int32(0), v277)
	goto L43
L42:
	;
	goto L43
L43:
	;
	if l3 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return
L45:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v271 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v474 == int32(0) {
		goto L44
	} else {
		goto L96
	}
L47:
	;
	v470 = l0
	v473 = l2
	v474 = v284
	goto L46
L48:
	;
	goto L49
L49:
	;
	v292 = l0
	v294 = l2
	v296 = v284
	v298 = int32(8)
	v299 = v268
	v300 = int32(1)
	v301 = v270
	v302 = v271
	goto L50
L50:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(13))), 0, 1))))
	if v310&int32(1) == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v470 = v452
	v473 = v461
	v474 = v467
	goto L46
L52:
	;
	v461 = v294 + int32(20)
	if base.Ui32(l2+l3*int32(20)) <= base.Ui32(v461) {
		goto L44
	} else {
		goto L94
	}
L53:
	;
	if v300&int32(255) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v333 = v300
	v334 = v301
	goto L55
L55:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v336 = v335 + v298
	v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+int32(2))), 0, 1))))
	v347 = int32(base.Ui32(v337|v340<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if base.B2i32(v347 != int32(0))&v266 != 0 {
		goto L66
	} else {
		goto L67
	}
L56:
	;
	v319 = int32(1)
	v322 = v319
	v323 = v301 - v319
	goto L58
L57:
	;
	v322 = v300
	v323 = v301
	goto L58
L58:
	;
	if v296 == int32(-1) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))))
	v327 = v326 | v322
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v327)
	v452 = v292
	v454 = v299
	v455 = v322 << (uint(int32(1)) % 32)
	v456 = v323
	goto L52
L60:
	;
	goto L61
L61:
	;
	v333 = v322 << (uint(int32(1)) % 32)
	v334 = v323
	goto L55
L62:
	;
	if v296 != 0 {
		goto L91
	} else {
		goto L92
	}
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299-int32(1))), 0, 1))) = uint8(v296)
	v440 = int32(base.Ui32(v296)>>(uint(int32(8))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v440)
	v445 = v299 - int32(2)
	goto L62
L64:
	;
	if v296 != 0 {
		v445 = v430
		goto L62
	} else {
		goto L90
	}
L65:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(4))), 0, 1))))
	if v401&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(8))), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(4))), 0, 4)))
	v358 = v356 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v358) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	goto L68
L68:
	;
	if v347 != 0 {
		v430 = v299
		goto L64
	} else {
		goto L82
	}
L69:
	;
	if v356&int32(16776960) == int32(0) {
		goto L65
	} else {
		goto L81
	}
L70:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L39
	} else {
		goto L80
	}
L71:
	;
	v362 = int32(1) << (uint(v358) % 32)
	if v362&int32(1868) != 0 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	if v362&int32(22578) != 0 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	if v358 != int32(13) {
		goto L70
	} else {
		goto L74
	}
L74:
	;
	if v356&int32(16776960) == int32(0) {
		goto L65
	} else {
		goto L75
	}
L75:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 1, 1))))
	if v373&int32(4) != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v384 = int32(0)
	goto L78
L77:
	;
	v384 = (int32(base.Ui32(v356)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v356)>>(uint(int32(27))%32))) & int32(7)
	goto L78
L78:
	;
	if v384 != 0 {
		goto L65
	} else {
		goto L79
	}
L79:
	;
	v430 = v299
	goto L64
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v430 = v299
	goto L64
L82:
	;
	goto L65
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299-int32(1))), 0, 1))) = uint8(v296)
	v410 = int32(base.Ui32(v296)>>(uint(int32(8))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v410)
	v413 = v299 - int32(2)
	if v296 != 0 {
		v445 = v413
		goto L62
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(v296) < base.Ui32(int32(128)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v452 = v292
	v454 = v413
	v455 = v333
	v456 = v334
	goto L52
L87:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v296)
	v430 = v299 - int32(1)
	goto L64
L88:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(16))), 0, 4)))
	if v418&int32(16711680) != 0 {
		goto L63
	} else {
		goto L89
	}
L89:
	;
	switch v418&int32(255) - int32(5) {
	case 0, 9:
		goto L63
	default:
		goto L87
	}
L90:
	;
	v452 = v292
	v454 = v430
	v455 = v333
	v456 = v334
	goto L52
L91:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	base.MemoryCopy(m, v292, v449, v296)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v452 = v292 + v296
	v454 = v445
	v455 = v333
	v456 = v334
	goto L52
L94:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(28))), 0, 4)))
	v469 = v302 - int32(1)
	if v469 != 0 {
		v292 = v452
		v294 = v461
		v296 = v467
		v298 = v298 + int32(12)
		v299 = v454
		v300 = v455
		v301 = v456
		v302 = v469
		goto L50
	} else {
		goto L95
	}
L95:
	;
	goto L51
L96:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	base.MemoryCopy(m, v470, v488, v474)
	goto L44
}
func F__ZL30show_max_used_connections_timeP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(5)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397480, 0, 8)))
	F_get_date(m, l2, int32(1024), int32(17), v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZL31create_json_schema_max_containsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749928)
		} else {
		}
		return v7
	}
}
func F__ZL32get_part_id_charset_func_subpartP14partition_infoPj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m, v5, v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			if v16 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v20 = v19
				v21 = v16
				v22 = v15 + int32(4)
				for {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v24
					v26 = int32(4)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					if v28 != 0 {
						v20 = v20 + v26
						v21 = v28
						v22 = v22 + v26
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			return v13
		}
	}
}
func F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	v14 = m.G0
	v16 = v14 - int32(3200)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = v18
	v32 = int32(17)
	v33 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v16 + int32(3200)
	return
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v38 = v37 + v32
	v39 = int32(1)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-v39)), 0, 1))))
	if v41 == v39 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	if v31 != int32(1) {
		goto L48
	} else {
		goto L49
	}
L7:
	;
	v46 = F__ZN6String6appendEPKcm(m, l2, int32(8773136), int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v48 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return
L11:
	;
	goto L6
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v55 = F__ZN6String6appendEPKcm(m, l2, v52, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(13))), 0, 4)))
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v16 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 2))) = uint16(v60)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(13606456393728)
	goto L18
L15:
	;
	goto L6
L16:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v145 != int32(1) {
		goto L6
	} else {
		goto L42
	}
L17:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v92)), 0, 1))) = uint8(v133)
	if v87 != 0 {
		goto L39
	} else {
		goto L40
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v33)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 236, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v105 != 0 {
		goto L16
	} else {
		goto L38
	}
L20:
	;
	v111 = int32(m.ExcTag)
	v112 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v115 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 444, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32) int32)(m, v71)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 160, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v74, v16+int32(8), v59, v80, int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v87 == int32(0) {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v92 = v91 + v87
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v92) < base.Ui32(v93) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v95) <= base.Ui32(int32(4095)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v101 = v95<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v101
	v103 = v101
	goto L28
L27:
	;
	v103 = v95
	goto L28
L28:
	;
	v105 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v103+v92)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	goto L19
L30:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v118)
	goto L33
L31:
	;
	goto L32
L32:
	;
	{
		m.ExcTag = uint32(v111)
		m.ExcVals[0] = uint64(v112)
		m.ExcPending = 1
	}
	goto L10
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L10
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	goto L17
L39:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v135+v136, v90, v87)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v139 + v87
	goto L16
L42:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v148)
	goto L43
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v150)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L6
L45:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L10
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v165 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v165)
	v170 = F__ZN6String6appendEPKcm(m, l2, v16+int32(8), int32(1))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L10
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v177 = v31 - int32(1)
	if v177 != 0 {
		v31 = v177
		v32 = v32 + int32(20)
		v33 = v33 + int32(4)
		goto L4
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	goto L5
}
func F__ZL32not_null_fields_have_null_valuesP5TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	v2 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v155
L2:
	;
	if v12 == v18 {
		v155 = v2
		goto L1
	} else {
		goto L8
	}
L3:
	;
	goto L2
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v15 != 0 {
		v18 = v15
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v18 = v17
	goto L3
L7:
	;
	goto L6
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 588, 4)))
	if v21 == int32(0) {
		v155 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v31 = v12
	v32 = v18
	v35 = v2
	goto L10
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v36 == v37 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v155 = int32(0)
	goto L1
L12:
	;
	v143 = int32(4)
	v148 = v35 + int32(1)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 588, 4)))
	if base.Ui32(v148) < base.Ui32(v150) {
		v31 = v31 + v143
		v32 = v32 + v143
		v35 = v148
		goto L10
	} else {
		goto L40
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v39
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v43 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v46&v47 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v51 = int32(1048)
	if v39&int32(4096) == int32(0) {
		v78 = v43
		v79 = v51
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v89 = int32(1)
	v90 = int32(0)
	v91 = m.G0
	v93 = v91 - int32(16)
	m.G0 = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 240, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v37)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 102, 1))))
	v84 = v80 & (v81 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v84)
	v88 = v79
	goto L16
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 352, 4)))
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 2))))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(base.Ui32(v58)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v64)>>(uint(base.I64_extend_i32_u(v58))%64)))&int32(1) != 0 {
		v78 = v43
		v79 = v51
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10364, 4))) = int32(2)
	v73 = int32(1364)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v74 == int32(0) {
		v88 = v73
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v78 = v74
	v79 = v73
	goto L17
L21:
	;
	m.G0 = v93 + int32(16)
	if v129 != 0 {
		v155 = v89
		goto L1
	} else {
		goto L38
	}
L22:
	;
	return int32(0)
L23:
	;
	if v97 == int32(7) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 468, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v37)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 44, 4)))
	m.T0[v108].(func(*base.Module, int32))(m, v37)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v129 = v90
	goto L21
L28:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 128, 4)))
	if v112 == v37 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 524, 1))) = uint8(v114)
	v129 = v90
	goto L21
L30:
	;
	goto L31
L31:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10364, 4)))
	switch v117 {
	case 0, 1:
		v129 = v90
		goto L21
	case 2:
		goto L34
	case 3:
		goto L33
	default:
		goto L32
	}
L32:
	;
	v129 = int32(-1)
	goto L21
L33:
	;
	v121 = int32(-1)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10447, 1))))
	if v122 != 0 {
		v129 = v121
		goto L21
	} else {
		goto L36
	}
L34:
	;
	F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v37, v88, int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v129 = v90
	goto L21
L36:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v123
	F_my_error(m, v88, int32(0), v93)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v129 = v121
	goto L21
L38:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16248, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 556, 4)))
	if v135 == int32(5) {
		v155 = v89
		goto L1
	} else {
		goto L39
	}
L39:
	;
	goto L12
L40:
	;
	goto L11
}
func F__ZL32page_rec_get_next_non_del_markedILb0EEPKhS1_S1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v73 int32
	_ = v73
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	v9 = int32(8)
	v13 = v8<<(uint(v9)%32) | int32(base.Ui32(v8)>>(uint(v9)%32))
	v15 = v13 & int32(65535)
	if base.Ui32(v15) < base.Ui32(int32(116)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v73
L2:
	;
	v73 = l0 + int32(116)
	goto L1
L3:
	;
	v19 = l0 + int32(40)
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	v21 = int32(8)
	if base.Ui32((v20<<(uint(v21)%32)|int32(base.Ui32(v20)>>(uint(v21)%32)))&int32(65535)) < base.Ui32(v15) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v30 = v13
	goto L5
L5:
	;
	v36 = l0 + v30&int32(65535)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(6))), 0, 1))))
	if v39&int32(32) == int32(0) {
		v73 = v36
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L2
L7:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(2))), 0, 2))))
	v47 = int32(8)
	v51 = v46<<(uint(v47)%32) | int32(base.Ui32(v46)>>(uint(v47)%32))
	v53 = v51 & int32(65535)
	if base.Ui32(v53) < base.Ui32(int32(116)) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	v57 = int32(8)
	if base.Ui32(v53) <= base.Ui32((v56<<(uint(v57)%32)|int32(base.Ui32(v56)>>(uint(v57)%32)))&int32(65535)) {
		v30 = v51
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
}
func F__ZL32page_rec_get_next_non_del_markedILb1EEPKhS1_S1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v87 int32
	_ = v87
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	if v8 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v87
L2:
	;
	v87 = l0 + int32(112)
	goto L1
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v15 = int32(8)
	v23 = (v12 - int32(1)) & (l1 + (v8<<(uint(v15)%32)|int32(base.Ui32(v8)>>(uint(v15)%32)))&int32(65535))
	if base.Ui32(v23) < base.Ui32(int32(112)) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v27 = l0 + int32(40)
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
	v29 = int32(8)
	if base.Ui32((v28<<(uint(v29)%32)|int32(base.Ui32(v28)>>(uint(v29)%32)))&int32(65535)) < base.Ui32(v23) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v42 = v23
	goto L6
L6:
	;
	v46 = l0 + v42
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(5))), 0, 1))))
	if v49&int32(32) == int32(0) {
		v87 = v46
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L2
L8:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(2))), 0, 2))))
	if v56 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v59 = int32(8)
	v67 = (v38 - int32(1)) & (v46 + (v56<<(uint(v59)%32)|int32(base.Ui32(v56)>>(uint(v59)%32)))&int32(65535))
	if base.Ui32(v67) < base.Ui32(int32(112)) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
	v71 = int32(8)
	if base.Ui32(v67) <= base.Ui32((v70<<(uint(v71)%32)|int32(base.Ui32(v70)>>(uint(v71)%32)))&int32(65535)) {
		v42 = v67
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
}
func F__ZL33cleanup_table_after_inplace_alterP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 368, 4)))
	v14 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v8, v10, v2, int32(1), v2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(27401568)
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v20
	v22 = int32(16)
	v23 = v6 + v22
	v26 = m.G0
	v28 = v26 - v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v6
	if v17 == v20 {
		v58 = v23
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v68 = F_my_delete(m, v6+int32(16), int32(0))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L17
	}
L4:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v63)
	goto L3
L5:
	;
	v32 = v6 + int32(527)
	v33 = v23
	v35 = v17
	goto L6
L6:
	;
	if v33 == v32 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v58 = v39
	goto L4
L8:
	;
	v58 = v32
	goto L4
L9:
	;
	goto L10
L10:
	;
	v39 = v33
	v41 = v35
	goto L12
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v53 + int32(4)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v57 != 0 {
		v33 = v39
		v35 = v57
		goto L6
	} else {
		goto L16
	}
L12:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v44)
	if v44 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v58 = v32
	goto L4
L14:
	;
	v48 = int32(1)
	v51 = v39 + v48
	if v51 != v32 {
		v39 = v51
		v41 = v41 + v48
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	goto L7
L17:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z8closefrmP5TABLE(m, l0)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	m.G0 = v6 + int32(528)
	return
}
func F__ZL33partition_notify_tabledef_changedP10handlertonP25st_mysql_const_lex_stringS2_P34st_mysql_const_unsigned_lex_stringS4_P7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(1056)
	m.G0 = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4))) = v7
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1296, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 368, 4)))
	v24 = F__ZN12ha_partition13read_par_fileEPKc(m, l5, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v24 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 368, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v33
	F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m, v13+int32(528), v30, v13, v13+int32(8))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v104 = int32(1)
	goto L5
L5:
	;
	m.G0 = v13 + int32(1056)
	return v104
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 528, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1252, 4)))
	v46 = int32(0)
	v49 = v42
	v50 = v19
	goto L7
L7:
	;
	v57 = int32(0)
	v59 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(528), int32(513), v41, v49, v57, v57)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v104 = v94
	goto L5
L9:
	;
	v62 = v13 + int32(528)
	v69 = v62
	v70 = v62 - int32(1)
	goto L11
L10:
	;
	v83 = v70 - v62 + int32(1) + (v13 + int32(528))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v83
	v85 = F_strlen(m, v83)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v85
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 112, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 160, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v89, l1, v13, l3, l4, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L18
	}
L11:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v72 != int32(47) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v69 = v69 + int32(1)
	v70 = v78
	goto L11
L14:
	;
	if v72 != 0 {
		v78 = v70
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v78 = v69
	goto L13
L17:
	;
	goto L10
L18:
	;
	if v91|v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v94 = int32(1)
	goto L21
L20:
	;
	v94 = v46
	goto L21
L21:
	;
	v95 = F_strlen(m, v49)
	mBase = m.M
	goto L22
L22:
	;
	v100 = v50 + int32(4)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v101 != 0 {
		v46 = v94
		v49 = v95 + v49 + int32(1)
		v50 = v100
		goto L7
	} else {
		goto L23
	}
L23:
	;
	goto L8
}
func F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v120 int64
	_ = v120
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int64
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int64
	_ = v204
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v227 int64
	_ = v227
	var v232 int64
	_ = v232
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v262 int64
	_ = v262
	var v266 int32
	_ = v266
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int64
	_ = v304
	var v308 int64
	_ = v308
	var v313 int32
	_ = v313
	var v315 int64
	_ = v315
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = v23
	v28 = v22
	v33 = v23
	goto L4
L2:
	;
	goto L3
L3:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 656, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int64) int32)(m, l1, l2)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L14
	} else {
		goto L15
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 440, 8)))
	if v41&l2 == int64(0) {
		v61 = v28
		v62 = v33
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v63 = int32(824)
	v64 = v27 + v63
	if base.Ui32(v64) < base.Ui32(v62+v61*v63) {
		v27 = v64
		v28 = v61
		v33 = v62
		goto L4
	} else {
		goto L12
	}
L7:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v45&v41 != int64(0) {
		v61 = v28
		v62 = v33
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 256, 4)))
	v55 = int32(base.Ui32(v49+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v55 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
	base.MemoryFill(m, v56, int32(0), v55)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = v59
	v62 = v60
	goto L6
L12:
	;
	goto L5
L13:
	;
	m.G0 = v19 + int32(16)
	return v87
L14:
	;
	return int32(0)
L15:
	;
	if v87 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v91 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = int32(16363304)
	v109 = v94
	goto L18
L18:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = int32(0)
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 440, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v19 + int32(4)
	if l2&v120 == int64(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L13
L20:
	;
	v373 = int32(824)
	v374 = v109 + v373
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v374) < base.Ui32(v375+v376*v373) {
		v109 = v374
		goto L18
	} else {
		goto L75
	}
L21:
	;
	if v120 != int64(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v129 != int64(0) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 116, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v133 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v141 = v133
	v142 = v132 + int32(4)
	goto L27
L27:
	;
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 56, 8)))
	if v154 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	switch v276 {
	case 0:
		goto L20
	case 1:
		goto L58
	default:
		goto L59
	}
L29:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if v275 != 0 {
		v141 = v275
		v142 = v142 + int32(4)
		goto L27
	} else {
		goto L56
	}
L30:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 240, 4)))
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 100, 2))))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(base.Ui32(v158)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v164)>>(uint(base.I64_extend_i32_u(v158))%64))&int64(1) == int64(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v173 = F_alloc_root(m, v171, int32(176))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v173 == int32(0) {
		goto L29
	} else {
		goto L37
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L14
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	v183 = F__ZN10Item_fieldC2EP3THDP5Field(m, v173, v21, v141)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L14
	} else {
		goto L38
	}
L38:
	;
	goto L39
L39:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v187 = F_alloc_root(m, v185, int32(136))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v187 == int32(0) {
		goto L29
	} else {
		goto L44
	}
L41:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L14
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v197 = F__ZN4ItemC2EP3THD(m, v187, v21)
	mBase = m.M
	v198 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 96, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 112, 1))) = uint8(v198)
	v204 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 104, 8))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 88, 4))) = v183
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 120, 8))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 84, 4))) = v197 + int32(88)
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 68, 2))))
	v215 = v213 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 68, 2))) = uint16(v215)
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v95
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 70, 2))) = uint16(v217)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 128, 4))) = int32(16249648)
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(16248748)
	v232 = v227 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v232)>>(uint(int64(32))%64))) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v237 = int32(-1)
	goto L47
L46:
	;
	v237 = base.I32_wrap_i64(v232)
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4))) = v237
	goto L48
L48:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v241 = F_alloc_root(m, v239, int32(8))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v241 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L14
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(0)
	goto L29
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = int32(18586424)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v241
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 208, 8)))
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 208, 8))) = v261 | v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v260
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v266 + int32(1)
	goto L29
L56:
	;
	goto L28
L57:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 44, 4)))
	v354 = m.T0[v353].(func(*base.Module, int32, int32, int32) int32)(m, v349, v21, int32(0))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L14
	} else {
		goto L73
	}
L58:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v345 == int32(0) {
		goto L20
	} else {
		goto L72
	}
L59:
	;
	goto L60
L60:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v279 = F_alloc_root(m, v277, int32(176))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v279 == int32(0) {
		goto L20
	} else {
		goto L65
	}
L62:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L14
	} else {
		goto L64
	}
L63:
	;
	goto L61
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v289 = F__ZN4ItemC2EP3THD(m, v279, v21)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 80, 8))) = int64(0)
	v292 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 70, 2))) = uint16(v292)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = v95
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 68, 2))))
	v301 = v299 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 68, 2))) = uint16(v301)
	v304 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = int32(16216200)
	v308 = v304 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v308)>>(uint(int64(32))%64))) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v313 = int32(-1)
	goto L68
L67:
	;
	v313 = base.I32_wrap_i64(v308)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4))) = v313
	v315 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 120, 8))) = v315
	v317 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 112, 1))) = uint8(v317)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 104, 8))) = v315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 96, 4))) = int32(0)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 140, 4))) = v323
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 132, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v323 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v330 = v327
	goto L71
L70:
	;
	v330 = v289 + int32(132)
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 136, 4))) = v330
	v332 = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = v332
	v334 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 168, 4))) = v334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 164, 4))) = v289 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 156, 4))) = v334
	v349 = v289
	v350 = v332
	goto L57
L72:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v349 = v345
	v350 = v348
	goto L57
L73:
	;
	if v354 != 0 {
		goto L20
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 680, 4))) = v349
	goto L20
L75:
	;
	goto L19
}
func F__ZL36create_json_schema_dependent_schemasP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(104))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748488)
		} else {
		}
		return v6
	}
}
func F__ZL37create_json_schema_pattern_propertiesP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748776)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = v6 + int32(36)
		} else {
		}
		return v6
	}
}
