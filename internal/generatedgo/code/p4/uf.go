package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_uf_blob_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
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
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(2))%32))), 15994240, 4)))
	v117 = v75 & int32(base.Ui32(v62)>>(uint(v70)%32))
	goto L13
L15:
	;
	goto L16
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(int32(2))%32))), 15994240, 4)))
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
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
func F_uf_intervall_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v16 = v14
	v21 = v12
	for {
		if v21 != 0 {
			v27 = int32(1)
			v28 = v21 - v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if int32(base.Ui32(v30)>>(uint(v28)%32))&v27 != 0 {
				v65 = v28
				v72 = v16 + int32(2)
				v74 = v65
			} else {
				v72 = v16
				v74 = v28
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v35) <= base.Ui32(v34) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
				v72 = v16
				v74 = int32(31)
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 3, 1))))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))))
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))))
				v46 = int32(31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v34 + int32(4)
				v53 = v42 << (uint(int32(24)) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v53 | (v43 | v44<<(uint(int32(8))%32) | v45<<(uint(int32(16))%32))
				if int32(0) <= v53 {
					v72 = v16
					v74 = v46
				} else {
					v65 = v46
					v72 = v16 + int32(2)
					v74 = v65
				}
			}
		}
		v79 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
		v81 = v79 & int32(65535)
		if int32(0) <= v79 {
			v16 = v72 + v81<<(uint(int32(1))%32)
			v21 = v74
			continue
		} else {
			break
		}
		break
	}
	v87 = l3 - l2
	if v87 != 0 {
		base.MemoryCopy(m, l2, v15+v81&int32(32767)*v87, v87)
	} else {
	}
	return
}
func F_uf_prespace_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v13) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v63 = v62 + l2
	if base.Ui32(l3) < base.Ui32(v63) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v15 = v12 - v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32))), 15994240, 4)))
	v62 = v20 & int32(base.Ui32(v11)>>(uint(v15)%32))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32))), 15994240, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v27) <= base.Ui32(v26) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v47
	v50 = v13 - v12
	v51 = int32(32) - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51
	v62 = v11&v25<<(uint(v50)%32) | int32(base.Ui32(v47)>>(uint(v51)%32))
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v47 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v26 + int32(4)
	v41 = int32(8)
	v47 = int32(base.Ui32((v32^base.I32_rotr(v32, int32(16)))&int32(-16711936))>>(uint(v41)%32)) ^ base.I32_rotr(v32, v41)
	goto L5
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L10:
	;
	goto L11
L11:
	;
	if v62 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	base.MemoryFill(m, l2, int32(32), v62)
	goto L14
L13:
	;
	goto L14
L14:
	;
	if l3 != v63 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v79 = int32(-1)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v88 = v63
	v90 = v85
	goto L19
L16:
	;
	goto L17
L17:
	;
	return
L18:
	;
	goto L17
L19:
	;
	if base.Ui32(v81) <= base.Ui32(v90) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v304
	goto L18
L21:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v133 = v128 - v81
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+int32(base.Ui32(v130)>>(uint(v133)%32))&(v79<<(uint(v81)%32)^v79)<<(uint(int32(1))%32))), 0, 2))))
	v140 = base.I32_extend16_s(v139)
	if v140 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v128 = v90
	v130 = v100
	goto L21
L23:
	;
	goto L24
L24:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v102+int32(1)) < base.Ui32(v101) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L18
L26:
	;
	goto L27
L27:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v101 + int32(3)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v115 = int32(24)
	v123 = v109 | v114<<(uint(v115)%32) | v110<<(uint(int32(8))%32) | v108<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v123
	v128 = v90 + v115
	v130 = v123
	goto L21
L28:
	;
	v314 = v88 + int32(1)
	if v314 != l3 {
		v88 = v314
		v90 = v304
		goto L19
	} else {
		goto L48
	}
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v140)
	v304 = v128 - int32(base.Ui32(v139)>>(uint(int32(8))%32))&int32(31)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v152 = v132 + v139<<(uint(int32(1))%32)
	v159 = v130
	v160 = v133
	goto L33
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v295)
	v304 = v298
	goto L28
L33:
	;
	if base.Ui32(int32(7)) < base.Ui32(v160) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v295 = v289
	v298 = v195
	goto L32
L35:
	;
	v189 = v159
	v191 = v160
	goto L37
L36:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 2, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v167 + int32(3)
	v174 = int32(24)
	v182 = v169 | v159<<(uint(v174)%32) | v170<<(uint(int32(8))%32) | v168<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v182
	v189 = v182
	v191 = v160 | v174
	goto L37
L37:
	;
	v195 = v191 - int32(8)
	v196 = int32(base.Ui32(v189) >> (uint(v195) % 32))
	v201 = v152 + int32(base.Ui32(v196)>>(uint(int32(6))%32))&int32(2)
	v202 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))))
	if v202 < int32(0) {
		v295 = v202
		v298 = v191 - int32(1)
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v205 = int32(2)
	v214 = v201 + v202<<(uint(int32(1))%32) + int32(base.Ui32(v196)>>(uint(int32(5))%32))&v205
	v215 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	if v215 < int32(0) {
		v295 = v215
		v298 = v191 - v205
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v227 = v214 + v215<<(uint(int32(1))%32) + int32(base.Ui32(v196)>>(uint(int32(4))%32))&int32(2)
	v228 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))))
	if v228 < int32(0) {
		v295 = v228
		v298 = v191 - int32(3)
		goto L32
	} else {
		goto L40
	}
L40:
	;
	v240 = v227 + v228<<(uint(int32(1))%32) + int32(base.Ui32(v196)>>(uint(int32(3))%32))&int32(2)
	v241 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 2))))
	if v241 < int32(0) {
		v295 = v241
		v298 = v191 - int32(4)
		goto L32
	} else {
		goto L41
	}
L41:
	;
	v249 = int32(2)
	v253 = v240 + v241<<(uint(int32(1))%32) + int32(base.Ui32(v196)>>(uint(v249)%32))&v249
	v254 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 2))))
	if v254 < int32(0) {
		v295 = v254
		v298 = v191 - int32(5)
		goto L32
	} else {
		goto L42
	}
L42:
	;
	v259 = int32(1)
	v266 = v253 + v254<<(uint(v259)%32) + int32(base.Ui32(v196)>>(uint(v259)%32))&int32(2)
	v267 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 2))))
	if v267 < int32(0) {
		v295 = v267
		v298 = v191 - int32(6)
		goto L32
	} else {
		goto L43
	}
L43:
	;
	v277 = v266 + v267<<(uint(int32(1))%32) + v196&int32(2)
	v278 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 2))))
	if v278 < int32(0) {
		v295 = v278
		v298 = v191 - int32(7)
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v281 = int32(1)
	v288 = v277 + v278<<(uint(v281)%32) + v196<<(uint(v281)%32)&int32(2)
	v289 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 2))))
	if int32(0) <= v289 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v152 = v288 + v289<<(uint(int32(1))%32)
	v159 = v189
	v160 = v195
	goto L33
L46:
	;
	goto L47
L47:
	;
	goto L34
L48:
	;
	goto L20
}
func F_uf_varchar1_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v63) <= base.Ui32(v57) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v55)
	return
L3:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v57 = v12
	v58 = v14
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v57 = int32(31)
	v58 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v31 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v38 = v27 << (uint(int32(24)) % 32)
	v45 = v38 | (v28 | v29<<(uint(int32(8))%32) | v30<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
	if int32(0) <= v38 {
		v57 = v31
		v58 = v45
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v112)
	v115 = l2 + int32(1)
	v126 = int32(-1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v135 = v115
	v137 = v132
	goto L20
L12:
	;
	v65 = v57 - v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 15994240, 4)))
	v112 = v70 & int32(base.Ui32(v58)>>(uint(v65)%32))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 15994240, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97
	v100 = v63 - v57
	v101 = int32(32) - v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v101
	v112 = v58&v75<<(uint(v100)%32) | int32(base.Ui32(v97)>>(uint(v101)%32))
	goto L11
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v97 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v76 + int32(4)
	v91 = int32(8)
	v97 = int32(base.Ui32((v82^base.I32_rotr(v82, int32(16)))&int32(-16711936))>>(uint(v91)%32)) ^ base.I32_rotr(v82, v91)
	goto L15
L19:
	;
	return
L20:
	;
	if base.Ui32(v128) <= base.Ui32(v137) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v351
	goto L19
L22:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v180 = v175 - v128
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(base.Ui32(v177)>>(uint(v180)%32))&(v126<<(uint(v128)%32)^v126)<<(uint(int32(1))%32))), 0, 2))))
	v187 = base.I32_extend16_s(v186)
	if v187 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = v137
	v177 = v147
	goto L22
L24:
	;
	goto L25
L25:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v149+int32(1)) < base.Ui32(v148) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L19
L27:
	;
	goto L28
L28:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v148 + int32(3)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v162 = int32(24)
	v170 = v156 | v161<<(uint(v162)%32) | v157<<(uint(int32(8))%32) | v155<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
	v175 = v137 + v162
	v177 = v170
	goto L22
L29:
	;
	v361 = v135 + int32(1)
	if v361 != v115+v112 {
		v135 = v361
		v137 = v351
		goto L20
	} else {
		goto L49
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v187)
	v351 = v175 - int32(base.Ui32(v186)>>(uint(int32(8))%32))&int32(31)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v199 = v179 + v186<<(uint(int32(1))%32)
	v206 = v177
	v207 = v180
	goto L34
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v342)
	v351 = v345
	goto L29
L34:
	;
	if base.Ui32(int32(7)) < base.Ui32(v207) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v342 = v336
	v345 = v242
	goto L33
L36:
	;
	v236 = v206
	v238 = v207
	goto L38
L37:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 1))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v214 + int32(3)
	v221 = int32(24)
	v229 = v216 | v206<<(uint(v221)%32) | v217<<(uint(int32(8))%32) | v215<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v229
	v236 = v229
	v238 = v207 | v221
	goto L38
L38:
	;
	v242 = v238 - int32(8)
	v243 = int32(base.Ui32(v236) >> (uint(v242) % 32))
	v248 = v199 + int32(base.Ui32(v243)>>(uint(int32(6))%32))&int32(2)
	v249 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
	if v249 < int32(0) {
		v342 = v249
		v345 = v238 - int32(1)
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v252 = int32(2)
	v261 = v248 + v249<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(5))%32))&v252
	v262 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 2))))
	if v262 < int32(0) {
		v342 = v262
		v345 = v238 - v252
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v274 = v261 + v262<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(4))%32))&int32(2)
	v275 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	if v275 < int32(0) {
		v342 = v275
		v345 = v238 - int32(3)
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v287 = v274 + v275<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(3))%32))&int32(2)
	v288 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))))
	if v288 < int32(0) {
		v342 = v288
		v345 = v238 - int32(4)
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v296 = int32(2)
	v300 = v287 + v288<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(v296)%32))&v296
	v301 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	if v301 < int32(0) {
		v342 = v301
		v345 = v238 - int32(5)
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v306 = int32(1)
	v313 = v300 + v301<<(uint(v306)%32) + int32(base.Ui32(v243)>>(uint(v306)%32))&int32(2)
	v314 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 2))))
	if v314 < int32(0) {
		v342 = v314
		v345 = v238 - int32(6)
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v324 = v313 + v314<<(uint(int32(1))%32) + v243&int32(2)
	v325 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 2))))
	if v325 < int32(0) {
		v342 = v325
		v345 = v238 - int32(7)
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v328 = int32(1)
	v335 = v324 + v325<<(uint(v328)%32) + v243<<(uint(v328)%32)&int32(2)
	v336 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if int32(0) <= v336 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v199 = v335 + v336<<(uint(int32(1))%32)
	v206 = v236
	v207 = v242
	goto L34
L47:
	;
	goto L48
L48:
	;
	goto L35
L49:
	;
	goto L21
}
func F_uf_zero(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v5 int32
	_ = v5
	v5 = l3 - l2
	if v5 != 0 {
		base.MemoryFill(m, l2, int32(0), v5)
	} else {
	}
	return
}
func F_uf_zerofill_skip_zero_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v62 = l3 - v61
	v72 = int32(-1)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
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
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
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
