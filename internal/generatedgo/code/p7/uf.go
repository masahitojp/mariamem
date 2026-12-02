package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_uf_blob_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v372 int32
	_ = v372
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return
L2:
	;
	v67 = l3 - l2
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v68) <= base.Ui32(v61) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v56 = l3 - l2
	if v56 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v12 = int32(1)
	v13 = v11 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v15)>>(uint(v13)%32))&v12 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v20) <= base.Ui32(v19) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v61 = v13
	v62 = v15
	goto L2
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v61 = int32(31)
	v62 = int32(0)
	goto L2
L9:
	;
	goto L10
L10:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v32 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19 + int32(4)
	v39 = v28 << (uint(int32(24)) % 32)
	v46 = v39 | (v29 | v30<<(uint(int32(8))%32) | v31<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46
	if int32(0) <= v39 {
		v61 = v32
		v62 = v46
		goto L2
	} else {
		goto L11
	}
L11:
	;
	goto L3
L12:
	;
	base.MemoryFill(m, l2, int32(0), v56)
	return
L13:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v119 = v117 + v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if base.Ui32(v120) < base.Ui32(v119) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v70 = v61 - v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(2))%32))), 16001760, 4)))
	v117 = v75 & int32(base.Ui32(v62)>>(uint(v70)%32))
	goto L13
L15:
	;
	goto L16
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(int32(2))%32))), 16001760, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v82) <= base.Ui32(v81) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v102
	v105 = v68 - v61
	v106 = int32(32) - v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v106
	v117 = v62&v80<<(uint(v105)%32) | int32(base.Ui32(v102)>>(uint(v106)%32))
	goto L13
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v102 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v81 + int32(4)
	v96 = int32(8)
	v102 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v87, v96)
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	if v67 == int32(0) {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v137 = int32(-1)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v146 = v118
	v148 = v143
	goto L26
L24:
	;
	base.MemoryFill(m, l2, int32(0), v67)
	return
L25:
	;
	v389 = v67 - int32(8)
	switch v389 - int32(1) {
	case 0:
		goto L61
	case 1:
		goto L60
	case 2:
		goto L59
	case 3:
		goto L58
	default:
		goto L57
	}
L26:
	;
	if base.Ui32(v139) <= base.Ui32(v148) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v362
	goto L25
L28:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v191 = v186 - v139
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(base.Ui32(v188)>>(uint(v191)%32))&(v137<<(uint(v139)%32)^v137)<<(uint(int32(1))%32))), 0, 2))))
	v198 = base.I32_extend16_s(v197)
	if v198 < int32(0) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v186 = v148
	v188 = v158
	goto L28
L30:
	;
	goto L31
L31:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v160+int32(1)) < base.Ui32(v159) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L25
L33:
	;
	goto L34
L34:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 2, 1))))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v159 + int32(3)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v173 = int32(24)
	v181 = v167 | v172<<(uint(v173)%32) | v168<<(uint(int32(8))%32) | v166<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v181
	v186 = v148 + v173
	v188 = v181
	goto L28
L35:
	;
	v372 = v146 + int32(1)
	if v372 != v119 {
		v146 = v372
		v148 = v362
		goto L26
	} else {
		goto L55
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v198)
	v362 = v186 - int32(base.Ui32(v197)>>(uint(int32(8))%32))&int32(31)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v210 = v190 + v197<<(uint(int32(1))%32)
	v217 = v188
	v218 = v191
	goto L40
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v353)
	v362 = v356
	goto L35
L40:
	;
	if base.Ui32(int32(7)) < base.Ui32(v218) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v353 = v347
	v356 = v253
	goto L39
L42:
	;
	v247 = v217
	v249 = v218
	goto L44
L43:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 2, 1))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v225 + int32(3)
	v232 = int32(24)
	v240 = v227 | v217<<(uint(v232)%32) | v228<<(uint(int32(8))%32) | v226<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v240
	v247 = v240
	v249 = v218 | v232
	goto L44
L44:
	;
	v253 = v249 - int32(8)
	v254 = int32(base.Ui32(v247) >> (uint(v253) % 32))
	v259 = v210 + int32(base.Ui32(v254)>>(uint(int32(6))%32))&int32(2)
	v260 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 2))))
	if v260 < int32(0) {
		v353 = v260
		v356 = v249 - int32(1)
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v263 = int32(2)
	v272 = v259 + v260<<(uint(int32(1))%32) + int32(base.Ui32(v254)>>(uint(int32(5))%32))&v263
	v273 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 2))))
	if v273 < int32(0) {
		v353 = v273
		v356 = v249 - v263
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v285 = v272 + v273<<(uint(int32(1))%32) + int32(base.Ui32(v254)>>(uint(int32(4))%32))&int32(2)
	v286 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))))
	if v286 < int32(0) {
		v353 = v286
		v356 = v249 - int32(3)
		goto L39
	} else {
		goto L47
	}
L47:
	;
	v298 = v285 + v286<<(uint(int32(1))%32) + int32(base.Ui32(v254)>>(uint(int32(3))%32))&int32(2)
	v299 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 2))))
	if v299 < int32(0) {
		v353 = v299
		v356 = v249 - int32(4)
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v307 = int32(2)
	v311 = v298 + v299<<(uint(int32(1))%32) + int32(base.Ui32(v254)>>(uint(v307)%32))&v307
	v312 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
	if v312 < int32(0) {
		v353 = v312
		v356 = v249 - int32(5)
		goto L39
	} else {
		goto L49
	}
L49:
	;
	v317 = int32(1)
	v324 = v311 + v312<<(uint(v317)%32) + int32(base.Ui32(v254)>>(uint(v317)%32))&int32(2)
	v325 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 2))))
	if v325 < int32(0) {
		v353 = v325
		v356 = v249 - int32(6)
		goto L39
	} else {
		goto L50
	}
L50:
	;
	v335 = v324 + v325<<(uint(int32(1))%32) + v254&int32(2)
	v336 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if v336 < int32(0) {
		v353 = v336
		v356 = v249 - int32(7)
		goto L39
	} else {
		goto L51
	}
L51:
	;
	v339 = int32(1)
	v346 = v335 + v336<<(uint(v339)%32) + v254<<(uint(v339)%32)&int32(2)
	v347 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 2))))
	if int32(0) <= v347 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v210 = v346 + v347<<(uint(int32(1))%32)
	v217 = v247
	v218 = v253
	goto L40
L53:
	;
	goto L54
L54:
	;
	goto L41
L55:
	;
	goto L27
L56:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+l2)), 0, 4))) = v400
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v402 + v117
	goto L1
L57:
	;
	goto L56
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v117
	goto L57
L59:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v117)
	v396 = int32(base.Ui32(v117) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v396)
	goto L56
L60:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v117)
	goto L56
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v117)
	goto L56
}
func F_uf_zerofill_skip_zero_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v307 int32
	_ = v307
	var v323 int32
	_ = v323
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return
L2:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v62 = l3 - v61
	v72 = int32(-1)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v81 = l2
	v83 = v78
	goto L14
L3:
	;
	v51 = l3 - l2
	if v51 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L2
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L2
L9:
	;
	goto L10
L10:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v35 = v25 << (uint(int32(24)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35 | (v26 | v27<<(uint(int32(8))%32) | v28<<(uint(int32(16))%32))
	if int32(0) <= v35 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	goto L3
L12:
	;
	base.MemoryFill(m, l2, int32(0), v51)
	goto L1
L13:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v323 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L14:
	;
	if base.Ui32(v74) <= base.Ui32(v83) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v297
	goto L13
L16:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v126 = v121 - v74
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(base.Ui32(v123)>>(uint(v126)%32))&(v72<<(uint(v74)%32)^v72)<<(uint(int32(1))%32))), 0, 2))))
	v133 = base.I32_extend16_s(v132)
	if v133 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v121 = v83
	v123 = v93
	goto L16
L18:
	;
	goto L19
L19:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v95+int32(1)) < base.Ui32(v94) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L13
L21:
	;
	goto L22
L22:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 2, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v94 + int32(3)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v108 = int32(24)
	v116 = v102 | v107<<(uint(v108)%32) | v103<<(uint(int32(8))%32) | v101<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116
	v121 = v83 + v108
	v123 = v116
	goto L16
L23:
	;
	v307 = v81 + int32(1)
	if v307 != v62 {
		v81 = v307
		v83 = v297
		goto L14
	} else {
		goto L43
	}
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v133)
	v297 = v121 - int32(base.Ui32(v132)>>(uint(int32(8))%32))&int32(31)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v145 = v125 + v132<<(uint(int32(1))%32)
	v152 = v123
	v153 = v126
	goto L28
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v288)
	v297 = v291
	goto L23
L28:
	;
	if base.Ui32(int32(7)) < base.Ui32(v153) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v288 = v282
	v291 = v188
	goto L27
L30:
	;
	v182 = v152
	v184 = v153
	goto L32
L31:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 2, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v160 + int32(3)
	v167 = int32(24)
	v175 = v162 | v152<<(uint(v167)%32) | v163<<(uint(int32(8))%32) | v161<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v175
	v182 = v175
	v184 = v153 | v167
	goto L32
L32:
	;
	v188 = v184 - int32(8)
	v189 = int32(base.Ui32(v182) >> (uint(v188) % 32))
	v194 = v145 + int32(base.Ui32(v189)>>(uint(int32(6))%32))&int32(2)
	v195 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 2))))
	if v195 < int32(0) {
		v288 = v195
		v291 = v184 - int32(1)
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v198 = int32(2)
	v207 = v194 + v195<<(uint(int32(1))%32) + int32(base.Ui32(v189)>>(uint(int32(5))%32))&v198
	v208 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 2))))
	if v208 < int32(0) {
		v288 = v208
		v291 = v184 - v198
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v220 = v207 + v208<<(uint(int32(1))%32) + int32(base.Ui32(v189)>>(uint(int32(4))%32))&int32(2)
	v221 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 2))))
	if v221 < int32(0) {
		v288 = v221
		v291 = v184 - int32(3)
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v233 = v220 + v221<<(uint(int32(1))%32) + int32(base.Ui32(v189)>>(uint(int32(3))%32))&int32(2)
	v234 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 2))))
	if v234 < int32(0) {
		v288 = v234
		v291 = v184 - int32(4)
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v242 = int32(2)
	v246 = v233 + v234<<(uint(int32(1))%32) + int32(base.Ui32(v189)>>(uint(v242)%32))&v242
	v247 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))))
	if v247 < int32(0) {
		v288 = v247
		v291 = v184 - int32(5)
		goto L27
	} else {
		goto L37
	}
L37:
	;
	v252 = int32(1)
	v259 = v246 + v247<<(uint(v252)%32) + int32(base.Ui32(v189)>>(uint(v252)%32))&int32(2)
	v260 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 2))))
	if v260 < int32(0) {
		v288 = v260
		v291 = v184 - int32(6)
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v270 = v259 + v260<<(uint(int32(1))%32) + v189&int32(2)
	v271 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))))
	if v271 < int32(0) {
		v288 = v271
		v291 = v184 - int32(7)
		goto L27
	} else {
		goto L39
	}
L39:
	;
	v274 = int32(1)
	v281 = v270 + v271<<(uint(v274)%32) + v189<<(uint(v274)%32)&int32(2)
	v282 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))))
	if int32(0) <= v282 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v145 = v281 + v282<<(uint(int32(1))%32)
	v152 = v182
	v153 = v188
	goto L28
L41:
	;
	goto L42
L42:
	;
	goto L29
L43:
	;
	goto L15
L44:
	;
	base.MemoryFill(m, v62, int32(0), v323)
	goto L1
}
