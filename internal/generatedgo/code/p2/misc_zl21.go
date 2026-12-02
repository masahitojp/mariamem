package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int64
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v446 int32
	_ = v446
	v5 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(224)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 == v5 {
		v446 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(224)
	return v446
L2:
	;
	v28 = v21
	v29 = v20
	goto L3
L3:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))))
	if v39 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 == int32(0) {
		v446 = v5
		goto L1
	} else {
		goto L9
	}
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 8))) = int64(0)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 != 0 {
		v28 = v45
		v29 = v44
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v59 = v47
	v63 = int32(1)
	v65 = v46
	goto L10
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	if v66 != 0 {
		v433 = v63
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v446 = int32(0)
	goto L1
L12:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4)))
	if v437 != 0 {
		v59 = v437
		v63 = v433
		v65 = v436
		goto L10
	} else {
		goto L102
	}
L13:
	;
	v67 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10, 1))) = uint8(v67)
	v69 = int32(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 304, 4)))
	if v59 == v71 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 276, 4)))
	v74 = v73
	goto L16
L15:
	;
	v74 = v69
	goto L16
L16:
	;
	v76 = v18 + int32(16)
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v78 = v74
	goto L19
L18:
	;
	v78 = int32(8714204)
	goto L19
L19:
	;
	if (v76^v78)&int32(3) != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v202 = v69
	v203 = v191
	v204 = v63
	goto L53
L21:
	;
	v191 = v186
	goto L20
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v164)
	if v164&int32(255) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L23:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v162 = v76
	v163 = v78
	v164 = v84
	goto L22
L24:
	;
	goto L25
L25:
	;
	if v78&int32(3) == int32(0) {
		v133 = v76
		v134 = v78
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v141 = int32(-2139062144)
	if (int32(16843008)-v138|v138)&v141 != v141 {
		v162 = v133
		v163 = v134
		v164 = v138
		goto L22
	} else {
		goto L43
	}
L27:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v89)
	if v89 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v191 = v76
	goto L20
L29:
	;
	goto L30
L30:
	;
	v94 = v18 + int32(17)
	v96 = v78 + int32(1)
	if v96&int32(3) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v133 = v94
	v134 = v96
	goto L26
L32:
	;
	goto L33
L33:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v101)
	if v101 == int32(0) {
		v186 = v94
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v106 = v18 + int32(18)
	v108 = v78 + int32(2)
	if v108&int32(3) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v133 = v106
	v134 = v108
	goto L26
L36:
	;
	goto L37
L37:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v113)
	if v113 == int32(0) {
		v186 = v106
		goto L21
	} else {
		goto L38
	}
L38:
	;
	v117 = int32(3)
	v118 = v18 + int32(19)
	v120 = v78 + v117
	if v120&v117 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v133 = v118
	v134 = v120
	goto L26
L40:
	;
	goto L41
L41:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
	if v125 == int32(0) {
		v186 = v118
		goto L21
	} else {
		goto L42
	}
L42:
	;
	v133 = v18 + int32(20)
	v134 = v78 + int32(4)
	goto L26
L43:
	;
	v145 = v133
	v146 = v134
	v147 = v138
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v147
	v150 = int32(4)
	v151 = v145 + v150
	v154 = v146 + v150
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v158 = int32(-2139062144)
	if (int32(16843008)-v155|v155)&v158 == v158 {
		v145 = v151
		v146 = v154
		v147 = v155
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v162 = v151
	v163 = v154
	v164 = v155
	goto L22
L46:
	;
	goto L45
L47:
	;
	v191 = v162
	goto L20
L48:
	;
	goto L49
L49:
	;
	v175 = v163 + int32(1)
	v176 = v162
	goto L50
L50:
	;
	v177 = int32(1)
	v178 = v176 + v177
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v179)
	if v179 != 0 {
		v175 = v175 + v177
		v176 = v178
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v186 = v178
	goto L21
L52:
	;
	goto L51
L53:
	;
	if v74 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4))) = v319
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v417 = F_strmake_root(m, v414, v18+int32(16), v319)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L63
	} else {
		goto L100
	}
L55:
	;
	v319 = v316 - (v18 + int32(16))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v325 = v320
	goto L81
L56:
	;
	v249 = m.G0
	v251 = v249 - int32(80)
	if v204&int32(10) < int32(0) {
		goto L68
	} else {
		goto L69
	}
L57:
	;
	if v74 == int32(0) {
		v243 = v203
		goto L56
	} else {
		goto L65
	}
L58:
	;
	if v202 != int32(1) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v214 = v18 + int32(16)
	v217 = int32(180)
	v220 = v203 - v214
	if base.Ui32(v217) <= base.Ui32(v220) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v223 = v217
	goto L62
L61:
	;
	v223 = v220
	goto L62
L62:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 104, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 92, 4)))
	v230 = m.T0[v229].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v212, v214, v214+v223, int32(52), v18+int32(4))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(0)
L64:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v235 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))) = uint8(v235)
	v243 = v234 + int32(1)
	goto L56
L65:
	;
	if v202 != 0 {
		v243 = v203
		goto L56
	} else {
		goto L66
	}
L66:
	;
	v314 = v203
	v315 = v204
	v316 = v203
	goto L55
L67:
	;
	v314 = v243
	v315 = v204 + int32(1)
	v316 = v307
	goto L55
L68:
	;
	v255 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v255)
	v261 = int32(0) - v204
	v262 = v243 + int32(1)
	goto L70
L69:
	;
	v261 = v204
	v262 = v243
	goto L70
L70:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 64, 1))) = uint8(v263)
	v265 = int32(10)
	v266 = base.I32_div_u_s(v261, v265)
	v271 = v266*int32(246) + v261 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 63, 1))) = uint8(v271)
	v274 = v251 + int32(63)
	if base.Ui32(v265) <= base.Ui32(v261) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v279 = v266
	v280 = v274
	goto L74
L72:
	;
	v297 = v274
	goto L73
L73:
	;
	v303 = v262 - int32(1)
	v304 = v297
	goto L77
L74:
	;
	v283 = v280 - int32(1)
	v285 = base.I32_div_u_s(v279, int32(10))
	v290 = v285*int32(246) + v279 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))) = uint8(v290)
	if base.Ui32(int32(9)) < base.Ui32(v279) {
		v279 = v285
		v280 = v283
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v297 = v283
	goto L73
L76:
	;
	goto L75
L77:
	;
	v306 = int32(1)
	v307 = v303 + v306
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v308)
	if v308 != 0 {
		v303 = v307
		v304 = v304 + v306
		goto L77
	} else {
		goto L79
	}
L78:
	;
	goto L67
L79:
	;
	goto L78
L80:
	;
	goto L54
L81:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v336 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v202 = v202 + int32(1)
	v203 = v314
	v204 = v315
	goto L53
L83:
	;
	goto L82
L84:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v344 = v339
	goto L87
L85:
	;
	goto L86
L86:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 4)))
	if v377 != 0 {
		goto L95
	} else {
		goto L96
	}
L87:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v355 == int32(0) {
		goto L80
	} else {
		goto L89
	}
L89:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 104, 4)))
	if v358 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 40, 8)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v360), base.I32_wrap_i64(int64(base.Ui64(v360)>>(uint(int64(32))%64))), v18+int32(16), v319, int32(0))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L63
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v344 = v376
	goto L87
L93:
	;
	if v371 == int32(0) {
		goto L83
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 8)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	v390 = m.T0[v389].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v379), base.I32_wrap_i64(int64(base.Ui64(v379)>>(uint(int64(32))%64))), v18+int32(16), v319, int32(0))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L63
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v325 = v395
	goto L81
L98:
	;
	if v390 == int32(0) {
		goto L83
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4))) = v417
	if v417 != 0 {
		v433 = v315
		goto L12
	} else {
		goto L101
	}
L101:
	;
	v446 = int32(1)
	goto L1
L102:
	;
	goto L11
}
func F__ZL21fix_query_cache_limitP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395960, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405232, 0, 4))) = v6
	return int32(0)
}
func F__ZL21get_partition_id_listP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v150
	m.G0 = v13 - int32(-64)
	return v157
L2:
	;
	v150 = v145
	v157 = int32(0)
	goto L1
L3:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	v145 = v134
	goto L2
L4:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v128 != int32(1) {
		goto L35
	} else {
		goto L36
	}
L5:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))))
	if v58 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int64)(m, v17)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L15
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v11 + int32(-36)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v17, v11+int32(-56))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	switch v26 - int32(2) {
	case 0:
		goto L6
	default:
		goto L5
	case 2:
		goto L7
	}
L11:
	;
	if v39 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))))
	v46 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(30), v39, v44, v13, int32(4))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if v46&int32(30) == int32(0) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L4
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v54
	goto L5
L16:
	;
	v61 = m.G1
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
	goto L19
L17:
	;
	goto L18
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 74, 1))))
	if v72 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16248, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 556, 4)))
	if v66 == int32(5) {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = int64(-9223372036854775807 - 1)
	goto L18
L21:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 383, 1))))
	if v75 != int32(1) {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 10, 1))))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v80
	v82 = int32(0)
	v84 = v16 - int32(1)
	if v84 < v82 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v145 = v78
	goto L2
L25:
	;
	v89 = v80 ^ v79<<(uint(int64(63))%64)
	v93 = v82
	v95 = v84
	goto L26
L26:
	;
	v102 = int32(base.Ui32(v93+v95) >> (uint(int32(1)) % 32))
	v105 = v15 + v102<<(uint(int32(4))%32)
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	if v106 < v89 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L4
L28:
	;
	if v115 <= v116 {
		v93 = v115
		v95 = v116
		goto L26
	} else {
		goto L34
	}
L29:
	;
	v115 = v102 + int32(1)
	v116 = v95
	goto L28
L30:
	;
	goto L31
L31:
	;
	if v106 <= v89 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	if v102 == int32(0) {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v115 = v93
	v116 = v102 - int32(1)
	goto L28
L34:
	;
	goto L27
L35:
	;
	v150 = int32(0)
	v157 = int32(160)
	goto L1
L36:
	;
	goto L37
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v145 = v133
	goto L2
}
func F__ZL21i_s_cmpmem_reset_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18743904)
	return int32(0)
}
func F__ZL21i_s_innodb_stats_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int64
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
	var v76 int64
	_ = v76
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
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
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
	var v111 int64
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 float64
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 float64
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 float64
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 float64
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 float64
	_ = v170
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
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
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
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 float64
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 float64
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(192)
	m.G0 = v11
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v14 == v4 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v17
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v11)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v305 = v4
			m.G0 = v11 + int32(192)
			return v305
		}
	} else {
		F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t(m, v11+int32(8))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int64, int32) int32)(m, v33, int64(0), v30)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					v305 = v30
					m.G0 = v11 + int32(192)
					return v305
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
					v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32, int64, int32) int32)(m, v40, v41, int32(1))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v305 = v30
							m.G0 = v11 + int32(192)
							return v305
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
							v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
							v52 = m.T0[v51].(func(*base.Module, int32, int64, int32) int32)(m, v47, v48, int32(1))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 != 0 {
									v305 = v30
									m.G0 = v11 + int32(192)
									return v305
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
									v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 72, 4)))
									v59 = m.T0[v58].(func(*base.Module, int32, int64, int32) int32)(m, v54, v55, int32(1))
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										if v59 != 0 {
											v305 = v30
											m.G0 = v11 + int32(192)
											return v305
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
											v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
											v66 = m.T0[v65].(func(*base.Module, int32, int64, int32) int32)(m, v61, v62, int32(1))
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												if v66 != 0 {
													v305 = v30
													m.G0 = v11 + int32(192)
													return v305
												} else {
													v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
													v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 72, 4)))
													v73 = m.T0[v72].(func(*base.Module, int32, int64, int32) int32)(m, v68, v69, int32(1))
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														return int32(0)
													} else {
														if v73 != 0 {
															v305 = v30
															m.G0 = v11 + int32(192)
															return v305
														} else {
															v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
															v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))))
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 72, 4)))
															v80 = m.T0[v79].(func(*base.Module, int32, int64, int32) int32)(m, v75, v76, int32(1))
															mBase = m.M
															v81 = m.ExcPending
															if v81 != 0 {
																return int32(0)
															} else {
																if v80 != 0 {
																	v305 = v30
																	m.G0 = v11 + int32(192)
																	return v305
																} else {
																	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))))
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 72, 4)))
																	v87 = m.T0[v86].(func(*base.Module, int32, int64, int32) int32)(m, v82, v83, int32(1))
																	mBase = m.M
																	v88 = m.ExcPending
																	if v88 != 0 {
																		return int32(0)
																	} else {
																		if v87 != 0 {
																			v305 = v30
																			m.G0 = v11 + int32(192)
																			return v305
																		} else {
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
																			v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))))
																			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 72, 4)))
																			v94 = m.T0[v93].(func(*base.Module, int32, int64, int32) int32)(m, v89, v90, int32(1))
																			mBase = m.M
																			v95 = m.ExcPending
																			if v95 != 0 {
																				return int32(0)
																			} else {
																				if v94 != 0 {
																					v305 = v30
																					m.G0 = v11 + int32(192)
																					return v305
																				} else {
																					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4)))
																					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))))
																					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
																					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 72, 4)))
																					v101 = m.T0[v100].(func(*base.Module, int32, int64, int32) int32)(m, v96, v97, int32(1))
																					mBase = m.M
																					v102 = m.ExcPending
																					if v102 != 0 {
																						return int32(0)
																					} else {
																						if v101 != 0 {
																							v305 = v30
																							m.G0 = v11 + int32(192)
																							return v305
																						} else {
																							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
																							v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))))
																							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 72, 4)))
																							v108 = m.T0[v107].(func(*base.Module, int32, int64, int32) int32)(m, v103, v104, int32(1))
																							mBase = m.M
																							v109 = m.ExcPending
																							if v109 != 0 {
																								return int32(0)
																							} else {
																								if v108 != 0 {
																									v305 = v30
																									m.G0 = v11 + int32(192)
																									return v305
																								} else {
																									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
																									v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))))
																									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
																									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 4)))
																									v115 = m.T0[v114].(func(*base.Module, int32, int64, int32) int32)(m, v110, v111, int32(1))
																									mBase = m.M
																									v116 = m.ExcPending
																									if v116 != 0 {
																										return int32(0)
																									} else {
																										if v115 != 0 {
																											v305 = v30
																											m.G0 = v11 + int32(192)
																											return v305
																										} else {
																											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
																											v118 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8)))
																											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 68, 4)))
																											v121 = m.T0[v120].(func(*base.Module, int32, float64) int32)(m, v117, v118)
																											mBase = m.M
																											v122 = m.ExcPending
																											if v122 != 0 {
																												return int32(0)
																											} else {
																												if v121 != 0 {
																													v305 = v30
																													m.G0 = v11 + int32(192)
																													return v305
																												} else {
																													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
																													v124 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 8)))
																													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
																													v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 68, 4)))
																													v127 = m.T0[v126].(func(*base.Module, int32, float64) int32)(m, v123, v124)
																													mBase = m.M
																													v128 = m.ExcPending
																													if v128 != 0 {
																														return int32(0)
																													} else {
																														if v127 != 0 {
																															v305 = v30
																															m.G0 = v11 + int32(192)
																															return v305
																														} else {
																															v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
																															v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))))
																															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
																															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 72, 4)))
																															v134 = m.T0[v133].(func(*base.Module, int32, int64, int32) int32)(m, v129, v130, int32(1))
																															mBase = m.M
																															v135 = m.ExcPending
																															if v135 != 0 {
																																return int32(0)
																															} else {
																																if v134 != 0 {
																																	v305 = v30
																																	m.G0 = v11 + int32(192)
																																	return v305
																																} else {
																																	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 4)))
																																	v137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))))
																																	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 72, 4)))
																																	v141 = m.T0[v140].(func(*base.Module, int32, int64, int32) int32)(m, v136, v137, int32(1))
																																	mBase = m.M
																																	v142 = m.ExcPending
																																	if v142 != 0 {
																																		return int32(0)
																																	} else {
																																		if v141 != 0 {
																																			v305 = v30
																																			m.G0 = v11 + int32(192)
																																			return v305
																																		} else {
																																			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
																																			v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))))
																																			v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																																			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 72, 4)))
																																			v148 = m.T0[v147].(func(*base.Module, int32, int64, int32) int32)(m, v143, v144, int32(1))
																																			mBase = m.M
																																			v149 = m.ExcPending
																																			if v149 != 0 {
																																				return int32(0)
																																			} else {
																																				if v148 != 0 {
																																					v305 = v30
																																					m.G0 = v11 + int32(192)
																																					return v305
																																				} else {
																																					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4)))
																																					v151 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))))
																																					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
																																					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 72, 4)))
																																					v155 = m.T0[v154].(func(*base.Module, int32, int64, int32) int32)(m, v150, v151, int32(1))
																																					mBase = m.M
																																					v156 = m.ExcPending
																																					if v156 != 0 {
																																						return int32(0)
																																					} else {
																																						if v155 != 0 {
																																							v305 = v30
																																							m.G0 = v11 + int32(192)
																																							return v305
																																						} else {
																																							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 4)))
																																							v158 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8)))
																																							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
																																							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 4)))
																																							v161 = m.T0[v160].(func(*base.Module, int32, float64) int32)(m, v157, v158)
																																							mBase = m.M
																																							v162 = m.ExcPending
																																							if v162 != 0 {
																																								return int32(0)
																																							} else {
																																								if v161 != 0 {
																																									v305 = v30
																																									m.G0 = v11 + int32(192)
																																									return v305
																																								} else {
																																									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
																																									v164 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 8)))
																																									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
																																									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 68, 4)))
																																									v167 = m.T0[v166].(func(*base.Module, int32, float64) int32)(m, v163, v164)
																																									mBase = m.M
																																									v168 = m.ExcPending
																																									if v168 != 0 {
																																										return int32(0)
																																									} else {
																																										if v167 != 0 {
																																											v305 = v30
																																											m.G0 = v11 + int32(192)
																																											return v305
																																										} else {
																																											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4)))
																																											v170 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 8)))
																																											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
																																											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 68, 4)))
																																											v173 = m.T0[v172].(func(*base.Module, int32, float64) int32)(m, v169, v170)
																																											mBase = m.M
																																											v174 = m.ExcPending
																																											if v174 != 0 {
																																												return int32(0)
																																											} else {
																																												if v173 != 0 {
																																													v305 = v30
																																													m.G0 = v11 + int32(192)
																																													return v305
																																												} else {
																																													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
																																													if v175 != 0 {
																																														v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4)))
																																														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4)))
																																														if base.Ui32(v177) <= base.Ui32(v175) {
																																															v179 = int32(1000)
																																															v182 = base.I32_div_u_s(v177*v179, v175)
																																															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
																																															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 68, 4)))
																																															v187 = m.T0[v186].(func(*base.Module, int32, float64) int32)(m, v176, base.F64_convert_i32_u(v179-v182))
																																															mBase = m.M
																																															v188 = m.ExcPending
																																															if v188 != 0 {
																																																return int32(0)
																																															} else {
																																																if v187 == int32(0) {
																																																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4)))
																																																	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
																																																	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
																																																	v201 = base.I32_div_u_s(v197*int32(1000), v200)
																																																	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
																																																	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 72, 4)))
																																																	v206 = m.T0[v205].(func(*base.Module, int32, int64, int32) int32)(m, v196, base.I64_extend_i32_u(v201), int32(1))
																																																	mBase = m.M
																																																	v207 = m.ExcPending
																																																	if v207 != 0 {
																																																		return int32(0)
																																																	} else {
																																																		if v206 != 0 {
																																																			v305 = v30
																																																			m.G0 = v11 + int32(192)
																																																			return v305
																																																		} else {
																																																			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
																																																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4)))
																																																			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
																																																			v213 = base.I32_div_u_s(v209*int32(1000), v212)
																																																			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
																																																			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 72, 4)))
																																																			v218 = m.T0[v217].(func(*base.Module, int32, int64, int32) int32)(m, v208, base.I64_extend_i32_u(v213), int32(1))
																																																			mBase = m.M
																																																			v219 = m.ExcPending
																																																			if v219 != 0 {
																																																				return int32(0)
																																																			} else {
																																																				if v218 == int32(0) {
																																																					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4)))
																																																					v247 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))))
																																																					v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
																																																					v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 72, 4)))
																																																					v251 = m.T0[v250].(func(*base.Module, int32, int64, int32) int32)(m, v246, v247, int32(1))
																																																					mBase = m.M
																																																					v252 = m.ExcPending
																																																					if v252 != 0 {
																																																						return int32(0)
																																																					} else {
																																																						if v251 != 0 {
																																																							v305 = v30
																																																							m.G0 = v11 + int32(192)
																																																							return v305
																																																						} else {
																																																							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 4)))
																																																							v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))))
																																																							v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
																																																							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 72, 4)))
																																																							v258 = m.T0[v257].(func(*base.Module, int32, int64, int32) int32)(m, v253, v254, int32(1))
																																																							mBase = m.M
																																																							v259 = m.ExcPending
																																																							if v259 != 0 {
																																																								return int32(0)
																																																							} else {
																																																								if v258 != 0 {
																																																									v305 = v30
																																																									m.G0 = v11 + int32(192)
																																																									return v305
																																																								} else {
																																																									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																																																									v261 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 8)))
																																																									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																																																									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 68, 4)))
																																																									v264 = m.T0[v263].(func(*base.Module, int32, float64) int32)(m, v260, v261)
																																																									mBase = m.M
																																																									v265 = m.ExcPending
																																																									if v265 != 0 {
																																																										return int32(0)
																																																									} else {
																																																										if v264 != 0 {
																																																											v305 = v30
																																																											m.G0 = v11 + int32(192)
																																																											return v305
																																																										} else {
																																																											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
																																																											v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8)))
																																																											v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
																																																											v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 68, 4)))
																																																											v270 = m.T0[v269].(func(*base.Module, int32, float64) int32)(m, v266, v267)
																																																											mBase = m.M
																																																											v271 = m.ExcPending
																																																											if v271 != 0 {
																																																												return int32(0)
																																																											} else {
																																																												if v270 != 0 {
																																																													v305 = v30
																																																													m.G0 = v11 + int32(192)
																																																													return v305
																																																												} else {
																																																													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
																																																													v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))))
																																																													v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
																																																													v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 72, 4)))
																																																													v277 = m.T0[v276].(func(*base.Module, int32, int64, int32) int32)(m, v272, v273, int32(1))
																																																													mBase = m.M
																																																													v278 = m.ExcPending
																																																													if v278 != 0 {
																																																														return int32(0)
																																																													} else {
																																																														if v277 != 0 {
																																																															v305 = v30
																																																															m.G0 = v11 + int32(192)
																																																															return v305
																																																														} else {
																																																															v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 4)))
																																																															v280 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))))
																																																															v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
																																																															v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 72, 4)))
																																																															v284 = m.T0[v283].(func(*base.Module, int32, int64, int32) int32)(m, v279, v280, int32(1))
																																																															mBase = m.M
																																																															v285 = m.ExcPending
																																																															if v285 != 0 {
																																																																return int32(0)
																																																															} else {
																																																																if v284 != 0 {
																																																																	v305 = v30
																																																																	m.G0 = v11 + int32(192)
																																																																	return v305
																																																																} else {
																																																																	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4)))
																																																																	v287 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4))))
																																																																	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
																																																																	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 72, 4)))
																																																																	v291 = m.T0[v290].(func(*base.Module, int32, int64, int32) int32)(m, v286, v287, int32(1))
																																																																	mBase = m.M
																																																																	v292 = m.ExcPending
																																																																	if v292 != 0 {
																																																																		return int32(0)
																																																																	} else {
																																																																		if v291 != 0 {
																																																																			v305 = v30
																																																																			m.G0 = v11 + int32(192)
																																																																			return v305
																																																																		} else {
																																																																			v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																																																																			v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))))
																																																																			v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
																																																																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 4)))
																																																																			v298 = m.T0[v297].(func(*base.Module, int32, int64, int32) int32)(m, v293, v294, int32(1))
																																																																			mBase = m.M
																																																																			v299 = m.ExcPending
																																																																			if v299 != 0 {
																																																																				return int32(0)
																																																																			} else {
																																																																				if v298 != 0 {
																																																																					v305 = v30
																																																																					m.G0 = v11 + int32(192)
																																																																					return v305
																																																																				} else {
																																																																					v300 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v31)
																																																																					mBase = m.M
																																																																					v301 = m.ExcPending
																																																																					if v301 != 0 {
																																																																						return int32(0)
																																																																					} else {
																																																																						v305 = v300
																																																																						m.G0 = v11 + int32(192)
																																																																						return v305
																																																																					}
																																																																				}
																																																																			}
																																																																		}
																																																																	}
																																																																}
																																																															}
																																																														}
																																																													}
																																																												}
																																																											}
																																																										}
																																																									}
																																																								}
																																																							}
																																																						}
																																																					}
																																																				} else {
																																																					v305 = v30
																																																					m.G0 = v11 + int32(192)
																																																					return v305
																																																				}
																																																			}
																																																		}
																																																	}
																																																} else {
																																																	v305 = v30
																																																	m.G0 = v11 + int32(192)
																																																	return v305
																																																}
																																															}
																																														} else {
																																															v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
																																															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 68, 4)))
																																															v194 = m.T0[v193].(func(*base.Module, int32, float64) int32)(m, v176, float64(0))
																																															mBase = m.M
																																															v195 = m.ExcPending
																																															if v195 != 0 {
																																																return int32(0)
																																															} else {
																																																if v194 != 0 {
																																																	v305 = v30
																																																	m.G0 = v11 + int32(192)
																																																	return v305
																																																} else {
																																																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4)))
																																																	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
																																																	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
																																																	v201 = base.I32_div_u_s(v197*int32(1000), v200)
																																																	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
																																																	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 72, 4)))
																																																	v206 = m.T0[v205].(func(*base.Module, int32, int64, int32) int32)(m, v196, base.I64_extend_i32_u(v201), int32(1))
																																																	mBase = m.M
																																																	v207 = m.ExcPending
																																																	if v207 != 0 {
																																																		return int32(0)
																																																	} else {
																																																		if v206 != 0 {
																																																			v305 = v30
																																																			m.G0 = v11 + int32(192)
																																																			return v305
																																																		} else {
																																																			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
																																																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4)))
																																																			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
																																																			v213 = base.I32_div_u_s(v209*int32(1000), v212)
																																																			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
																																																			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 72, 4)))
																																																			v218 = m.T0[v217].(func(*base.Module, int32, int64, int32) int32)(m, v208, base.I64_extend_i32_u(v213), int32(1))
																																																			mBase = m.M
																																																			v219 = m.ExcPending
																																																			if v219 != 0 {
																																																				return int32(0)
																																																			} else {
																																																				if v218 == int32(0) {
																																																					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4)))
																																																					v247 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))))
																																																					v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
																																																					v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 72, 4)))
																																																					v251 = m.T0[v250].(func(*base.Module, int32, int64, int32) int32)(m, v246, v247, int32(1))
																																																					mBase = m.M
																																																					v252 = m.ExcPending
																																																					if v252 != 0 {
																																																						return int32(0)
																																																					} else {
																																																						if v251 != 0 {
																																																							v305 = v30
																																																							m.G0 = v11 + int32(192)
																																																							return v305
																																																						} else {
																																																							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 4)))
																																																							v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))))
																																																							v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
																																																							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 72, 4)))
																																																							v258 = m.T0[v257].(func(*base.Module, int32, int64, int32) int32)(m, v253, v254, int32(1))
																																																							mBase = m.M
																																																							v259 = m.ExcPending
																																																							if v259 != 0 {
																																																								return int32(0)
																																																							} else {
																																																								if v258 != 0 {
																																																									v305 = v30
																																																									m.G0 = v11 + int32(192)
																																																									return v305
																																																								} else {
																																																									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																																																									v261 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 8)))
																																																									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																																																									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 68, 4)))
																																																									v264 = m.T0[v263].(func(*base.Module, int32, float64) int32)(m, v260, v261)
																																																									mBase = m.M
																																																									v265 = m.ExcPending
																																																									if v265 != 0 {
																																																										return int32(0)
																																																									} else {
																																																										if v264 != 0 {
																																																											v305 = v30
																																																											m.G0 = v11 + int32(192)
																																																											return v305
																																																										} else {
																																																											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
																																																											v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8)))
																																																											v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
																																																											v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 68, 4)))
																																																											v270 = m.T0[v269].(func(*base.Module, int32, float64) int32)(m, v266, v267)
																																																											mBase = m.M
																																																											v271 = m.ExcPending
																																																											if v271 != 0 {
																																																												return int32(0)
																																																											} else {
																																																												if v270 != 0 {
																																																													v305 = v30
																																																													m.G0 = v11 + int32(192)
																																																													return v305
																																																												} else {
																																																													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
																																																													v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))))
																																																													v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
																																																													v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 72, 4)))
																																																													v277 = m.T0[v276].(func(*base.Module, int32, int64, int32) int32)(m, v272, v273, int32(1))
																																																													mBase = m.M
																																																													v278 = m.ExcPending
																																																													if v278 != 0 {
																																																														return int32(0)
																																																													} else {
																																																														if v277 != 0 {
																																																															v305 = v30
																																																															m.G0 = v11 + int32(192)
																																																															return v305
																																																														} else {
																																																															v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 4)))
																																																															v280 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))))
																																																															v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
																																																															v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 72, 4)))
																																																															v284 = m.T0[v283].(func(*base.Module, int32, int64, int32) int32)(m, v279, v280, int32(1))
																																																															mBase = m.M
																																																															v285 = m.ExcPending
																																																															if v285 != 0 {
																																																																return int32(0)
																																																															} else {
																																																																if v284 != 0 {
																																																																	v305 = v30
																																																																	m.G0 = v11 + int32(192)
																																																																	return v305
																																																																} else {
																																																																	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4)))
																																																																	v287 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4))))
																																																																	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
																																																																	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 72, 4)))
																																																																	v291 = m.T0[v290].(func(*base.Module, int32, int64, int32) int32)(m, v286, v287, int32(1))
																																																																	mBase = m.M
																																																																	v292 = m.ExcPending
																																																																	if v292 != 0 {
																																																																		return int32(0)
																																																																	} else {
																																																																		if v291 != 0 {
																																																																			v305 = v30
																																																																			m.G0 = v11 + int32(192)
																																																																			return v305
																																																																		} else {
																																																																			v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																																																																			v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))))
																																																																			v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
																																																																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 4)))
																																																																			v298 = m.T0[v297].(func(*base.Module, int32, int64, int32) int32)(m, v293, v294, int32(1))
																																																																			mBase = m.M
																																																																			v299 = m.ExcPending
																																																																			if v299 != 0 {
																																																																				return int32(0)
																																																																			} else {
																																																																				if v298 != 0 {
																																																																					v305 = v30
																																																																					m.G0 = v11 + int32(192)
																																																																					return v305
																																																																				} else {
																																																																					v300 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v31)
																																																																					mBase = m.M
																																																																					v301 = m.ExcPending
																																																																					if v301 != 0 {
																																																																						return int32(0)
																																																																					} else {
																																																																						v305 = v300
																																																																						m.G0 = v11 + int32(192)
																																																																						return v305
																																																																					}
																																																																				}
																																																																			}
																																																																		}
																																																																	}
																																																																}
																																																															}
																																																														}
																																																													}
																																																												}
																																																											}
																																																										}
																																																									}
																																																								}
																																																							}
																																																						}
																																																					}
																																																				} else {
																																																					v305 = v30
																																																					m.G0 = v11 + int32(192)
																																																					return v305
																																																				}
																																																			}
																																																		}
																																																	}
																																																}
																																															}
																																														}
																																													} else {
																																														v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4)))
																																														v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
																																														v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 72, 4)))
																																														v227 = m.T0[v226].(func(*base.Module, int32, int64, int32) int32)(m, v222, int64(0), int32(1))
																																														mBase = m.M
																																														v228 = m.ExcPending
																																														if v228 != 0 {
																																															return int32(0)
																																														} else {
																																															if v227 != 0 {
																																																v305 = v30
																																																m.G0 = v11 + int32(192)
																																																return v305
																																															} else {
																																																v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4)))
																																																v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
																																																v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 72, 4)))
																																																v234 = m.T0[v233].(func(*base.Module, int32, int64, int32) int32)(m, v229, int64(0), int32(1))
																																																mBase = m.M
																																																v235 = m.ExcPending
																																																if v235 != 0 {
																																																	return int32(0)
																																																} else {
																																																	if v234 != 0 {
																																																		v305 = v30
																																																		m.G0 = v11 + int32(192)
																																																		return v305
																																																	} else {
																																																		v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
																																																		v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
																																																		v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 72, 4)))
																																																		v241 = m.T0[v240].(func(*base.Module, int32, int64, int32) int32)(m, v236, int64(0), int32(1))
																																																		mBase = m.M
																																																		v242 = m.ExcPending
																																																		if v242 != 0 {
																																																			return int32(0)
																																																		} else {
																																																			if v241 != 0 {
																																																				v305 = v30
																																																				m.G0 = v11 + int32(192)
																																																				return v305
																																																			} else {
																																																				v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4)))
																																																				v247 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))))
																																																				v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
																																																				v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 72, 4)))
																																																				v251 = m.T0[v250].(func(*base.Module, int32, int64, int32) int32)(m, v246, v247, int32(1))
																																																				mBase = m.M
																																																				v252 = m.ExcPending
																																																				if v252 != 0 {
																																																					return int32(0)
																																																				} else {
																																																					if v251 != 0 {
																																																						v305 = v30
																																																						m.G0 = v11 + int32(192)
																																																						return v305
																																																					} else {
																																																						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 4)))
																																																						v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))))
																																																						v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
																																																						v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 72, 4)))
																																																						v258 = m.T0[v257].(func(*base.Module, int32, int64, int32) int32)(m, v253, v254, int32(1))
																																																						mBase = m.M
																																																						v259 = m.ExcPending
																																																						if v259 != 0 {
																																																							return int32(0)
																																																						} else {
																																																							if v258 != 0 {
																																																								v305 = v30
																																																								m.G0 = v11 + int32(192)
																																																								return v305
																																																							} else {
																																																								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																																																								v261 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 8)))
																																																								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																																																								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 68, 4)))
																																																								v264 = m.T0[v263].(func(*base.Module, int32, float64) int32)(m, v260, v261)
																																																								mBase = m.M
																																																								v265 = m.ExcPending
																																																								if v265 != 0 {
																																																									return int32(0)
																																																								} else {
																																																									if v264 != 0 {
																																																										v305 = v30
																																																										m.G0 = v11 + int32(192)
																																																										return v305
																																																									} else {
																																																										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
																																																										v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8)))
																																																										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
																																																										v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 68, 4)))
																																																										v270 = m.T0[v269].(func(*base.Module, int32, float64) int32)(m, v266, v267)
																																																										mBase = m.M
																																																										v271 = m.ExcPending
																																																										if v271 != 0 {
																																																											return int32(0)
																																																										} else {
																																																											if v270 != 0 {
																																																												v305 = v30
																																																												m.G0 = v11 + int32(192)
																																																												return v305
																																																											} else {
																																																												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
																																																												v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))))
																																																												v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
																																																												v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 72, 4)))
																																																												v277 = m.T0[v276].(func(*base.Module, int32, int64, int32) int32)(m, v272, v273, int32(1))
																																																												mBase = m.M
																																																												v278 = m.ExcPending
																																																												if v278 != 0 {
																																																													return int32(0)
																																																												} else {
																																																													if v277 != 0 {
																																																														v305 = v30
																																																														m.G0 = v11 + int32(192)
																																																														return v305
																																																													} else {
																																																														v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 4)))
																																																														v280 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))))
																																																														v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
																																																														v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 72, 4)))
																																																														v284 = m.T0[v283].(func(*base.Module, int32, int64, int32) int32)(m, v279, v280, int32(1))
																																																														mBase = m.M
																																																														v285 = m.ExcPending
																																																														if v285 != 0 {
																																																															return int32(0)
																																																														} else {
																																																															if v284 != 0 {
																																																																v305 = v30
																																																																m.G0 = v11 + int32(192)
																																																																return v305
																																																															} else {
																																																																v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4)))
																																																																v287 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4))))
																																																																v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
																																																																v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 72, 4)))
																																																																v291 = m.T0[v290].(func(*base.Module, int32, int64, int32) int32)(m, v286, v287, int32(1))
																																																																mBase = m.M
																																																																v292 = m.ExcPending
																																																																if v292 != 0 {
																																																																	return int32(0)
																																																																} else {
																																																																	if v291 != 0 {
																																																																		v305 = v30
																																																																		m.G0 = v11 + int32(192)
																																																																		return v305
																																																																	} else {
																																																																		v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																																																																		v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))))
																																																																		v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
																																																																		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 4)))
																																																																		v298 = m.T0[v297].(func(*base.Module, int32, int64, int32) int32)(m, v293, v294, int32(1))
																																																																		mBase = m.M
																																																																		v299 = m.ExcPending
																																																																		if v299 != 0 {
																																																																			return int32(0)
																																																																		} else {
																																																																			if v298 != 0 {
																																																																				v305 = v30
																																																																				m.G0 = v11 + int32(192)
																																																																				return v305
																																																																			} else {
																																																																				v300 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v31)
																																																																				mBase = m.M
																																																																				v301 = m.ExcPending
																																																																				if v301 != 0 {
																																																																					return int32(0)
																																																																				} else {
																																																																					v305 = v300
																																																																					m.G0 = v11 + int32(192)
																																																																					return v305
																																																																				}
																																																																			}
																																																																		}
																																																																	}
																																																																}
																																																															}
																																																														}
																																																													}
																																																												}
																																																											}
																																																										}
																																																									}
																																																								}
																																																							}
																																																						}
																																																					}
																																																				}
																																																			}
																																																		}
																																																	}
																																																}
																																															}
																																														}
																																													}
																																												}
																																											}
																																										}
																																									}
																																								}
																																							}
																																						}
																																					}
																																				}
																																			}
																																		}
																																	}
																																}
																															}
																														}
																													}
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL21join_tab_cmp_straightPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(144))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
	if v15 == int32(0) {
		v18 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 604, 4)))
		if v19 == int32(0) {
			v30 = v18
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
			if v22 == int32(0) {
				v30 = v18
			} else {
				v26 = v22
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 588, 4)))
				v30 = v29
			}
		}
	} else {
		v26 = v15
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 588, 4)))
		v30 = v29
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4)))
	if v34 == int32(0) {
		v37 = int32(1)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 604, 4)))
		if v38 == int32(0) {
			v50 = v37
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4)))
			if v41 == int32(0) {
				v50 = v37
			} else {
				v44 = v41
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 136, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4)))
				v50 = v48
			}
		}
	} else {
		v44 = v34
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 136, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4)))
		v50 = v48
	}
	if v30 != v50 {
		return base.B2i32(base.Ui32(v50) < base.Ui32(v30)) - base.B2i32(base.Ui32(v30) < base.Ui32(v50))
	} else {
		v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 440, 8)))
		v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 448, 8)))
		if v56&v57 != int64(0) {
			return int32(1)
		} else {
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 440, 8)))
			v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 448, 8)))
			if v63&v64 != int64(0) {
				return int32(-1)
			} else {
				if base.Ui32(v10) < base.Ui32(v9) {
					v74 = int32(-1)
				} else {
					v74 = int32(0)
				}
				if base.Ui32(v9) < base.Ui32(v10) {
					v76 = int32(1)
				} else {
					v76 = v74
				}
				return v76
			}
		}
	}
}
func F__ZL21mysql_derived_prepareP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v40 int32
	_ = v40
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int64
	_ = v225
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v239 int64
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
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
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int64
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int64
	_ = v380
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v640 int64
	_ = v640
	var v663 int32
	_ = v663
	var v668, v668__h uint64
	_, _ = v668, v668__h
	var v685, v685__h uint64
	_, _ = v685, v685__h
	var v688 int32
	_ = v688
	var v692, v692__h uint64
	_, _ = v692, v692__h
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int64
	_ = v716
	var v717 int64
	_ = v717
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int64
	_ = v740
	var v744 int32
	_ = v744
	var v745 int64
	_ = v745
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v782 int64
	_ = v782
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v830 int64
	_ = v830
	var v834 int32
	_ = v834
	var v835 int64
	_ = v835
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v863 int64
	_ = v863
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v891 int32
	_ = v891
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 - int32(-64)
	return v891
L2:
	;
	if v20 == int32(0) {
		v891 = v4
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v20 = v16 + int32(120)
	goto L5
L4:
	;
	v20 = v19
	goto L5
L5:
	;
	goto L2
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v24 = int32(0)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4060, 1))))
	if v26&int32(32) == v24 {
		v36 = v24
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 332, 4)))
	if v32 != 0 {
		v36 = int32(1)
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4)))
	v36 = base.B2i32(v33 != int32(0))
	goto L7
L10:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1472, 1))))
	if v70&int32(1) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L11:
	;
	if v40&int32(1) == int32(0) {
		goto L10
	} else {
		goto L15
	}
L12:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 128, 1))))
	v40 = v38
	goto L14
L13:
	;
	v40 = int32(0)
	goto L14
L14:
	;
	goto L11
L15:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v46 == int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v55 != 0 {
		goto L10
	} else {
		goto L20
	}
L17:
	;
	v55 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 8)))
	v55 = base.B2i32(v51&v46 != int64(0))
	goto L16
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	if v57 != 0 {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 72, 4)))
	if v58 == int32(0) {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v62 = F__ZL21mysql_derived_prepareP3THDP3LEXP10TABLE_LIST(m, v61, l1, v58)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	if v62 == int32(0) {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v891 = int32(1)
	goto L1
L26:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	if v768 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L27:
	;
	if v86 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L28:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1472, 1))))
	if v94&int32(1) != 0 {
		v891 = v4
		goto L1
	} else {
		goto L41
	}
L29:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	if v75 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v78&int32(1) == int32(0) {
		goto L28
	} else {
		goto L34
	}
L31:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 128, 1))))
	v78 = v76
	goto L33
L32:
	;
	v78 = int32(0)
	goto L33
L33:
	;
	goto L30
L34:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	if v83 != 0 {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L36
L36:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v86 = F_alloc_root(m, v84, int32(184))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L23
	} else {
		goto L40
	}
L39:
	;
	goto L27
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 1))))
	if v97 != int32(1) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 4))) = v170
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 24, 4)))
	if v618 != 0 {
		goto L235
	} else {
		goto L236
	}
L43:
	;
	if v23 != 0 {
		goto L73
	} else {
		goto L74
	}
L44:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	if v100&int32(16) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if base.Ui32(v104-int32(71)) < base.Ui32(int32(2)) {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 776, 4)))
	if v111 == int32(0) {
		v891 = v4
		goto L1
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	if v114 == int32(0) {
		v891 = v4
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 260, 4)))
	if v117 != 0 {
		v891 = v4
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	switch v119 - int32(4) {
	case 0, 3:
		goto L52
	case 1, 2:
		v891 = v4
		goto L1
	default:
		goto L53
	}
L52:
	;
	v126 = F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m, v23, l0, v114)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L23
	} else {
		goto L55
	}
L53:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v119-int32(71)) {
		v891 = v4
		goto L1
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	if v126 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v761 = int32(1)
	goto L26
L57:
	;
	goto L58
L58:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 348, 4)))
	if v130 == int32(0) {
		v891 = v4
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v134 = v11 + int32(-28)
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = l0
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v141 == int32(5) {
		v164 = v135
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L65
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 24, 4))) = v164
	goto L60
L62:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	if v145 == int32(3) {
		v164 = v135
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	if v148 == v149 {
		v164 = v135
		goto L61
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4))) = v148
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v164 = v162
	goto L61
L65:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 348, 4)))
	v170 = F__Z9and_itemsP3THDP4ItemS2_(m, l0, v167, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v172 = int32(m.ExcTag)
	v173 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 24, 4)))
	if v178 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L42
L69:
	;
	{
		m.ExcTag = uint32(v172)
		m.ExcVals[0] = uint64(v173)
		m.ExcPending = 1
	}
	goto L23
L70:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4))) = v180
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4))) = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4))) = v186
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4))) = v190
	goto L72
L71:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	v198 = v23
	goto L76
L74:
	;
	goto L75
L75:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1432, 4)))
	if v299 != 0 {
		goto L111
	} else {
		goto L112
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 44, 4))) = int32(0)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 160, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	if v210 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L75
L78:
	;
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v225 == int64(0) {
		goto L93
	} else {
		goto L94
	}
L79:
	;
	v211 = v210
	v212 = v209
	goto L82
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 60, 4)))
	if v214 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L81
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(0)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 600, 4)))
	if v217 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE(m, v217)
	mBase = m.M
	goto L89
L88:
	;
	goto L89
L89:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	if v220 != 0 {
		v211 = v220
		v212 = v219
		goto L82
	} else {
		goto L90
	}
L90:
	;
	goto L83
L91:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 568, 4)))
	if v252 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L92:
	;
	if v234 != 0 {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	v234 = int32(0)
	goto L92
L94:
	;
	goto L95
L95:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 8)))
	v234 = base.B2i32(v230&v225 != int64(0))
	goto L92
L96:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 136, 1))))
	if v236 != 0 {
		goto L91
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v246 = F__ZN13st_select_lex14handle_derivedEP3LEXj(m, v198, l1, int32(2))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L23
	} else {
		goto L101
	}
L99:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 40, 8)))
	v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4))))
	if base.I32_wrap_i64(int64(base.Ui64(v238)>>(uint(v239)%64)))&int32(1) != 0 {
		goto L91
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	if v246 == int32(0) {
		goto L91
	} else {
		goto L102
	}
L102:
	;
	v761 = int32(1)
	goto L26
L103:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v288 != 0 {
		v198 = v288
		goto L76
	} else {
		goto L110
	}
L104:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 497, 1))))
	if v255&int32(64) == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 324, 4)))
	if v260 == int32(0) {
		goto L103
	} else {
		goto L106
	}
L106:
	;
	v266 = v260
	goto L107
L107:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 568, 4))) = v273 | int32(4)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	if v277 != 0 {
		v266 = v277
		goto L107
	} else {
		goto L109
	}
L108:
	;
	goto L103
L109:
	;
	goto L108
L110:
	;
	goto L77
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 44, 4))) = int32(0)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v302 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 663, 1))))
	if v376 != 0 {
		v891 = v4
		goto L1
	} else {
		goto L148
	}
L115:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 36, 4)))
	if v305 != 0 {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v306 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 1))) = uint8(v306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(16257352)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v310
	if v310 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	F__ZN11Json_writer12start_objectEv(m, v310)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L23
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	goto L121
L120:
	;
	goto L119
L121:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	if v319&int32(2) != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v368 = F__ZN18Json_writer_objectD2Ev(m, v323)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L23
	} else {
		goto L146
	}
L123:
	;
	v359 = int32(m.ExcTag)
	v360 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v365 = F__ZN18Json_writer_objectD2Ev(m, v11+int32(-28))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L23
	} else {
		goto L145
	}
L124:
	;
	v322 = int32(8669562)
	goto L126
L125:
	;
	v322 = int32(8423184)
	goto L126
L126:
	;
	v323 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v11+int32(-44), l0, v322)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L123
	} else {
		goto L127
	}
L127:
	;
	goto L128
L128:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	if v326 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L122
L130:
	;
	v350 = int32(m.ExcTag)
	v351 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v354 = F__ZN18Json_writer_objectD2Ev(m, v323)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L123
	} else {
		goto L144
	}
L131:
	;
	v328 = v326
	goto L133
L132:
	;
	v328 = int32(8800850)
	goto L133
L133:
	;
	v329 = F__ZN18Json_writer_object3addEPKcS1_(m, v323, int32(8647193), v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L130
	} else {
		goto L134
	}
L134:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v332 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 588, 4)))
	v339 = F__ZN18Json_writer_object17add_select_numberEj(m, v329, v338)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L130
	} else {
		goto L139
	}
L136:
	;
	v336 = v332 + int32(120)
	goto L138
L137:
	;
	v336 = v335
	goto L138
L138:
	;
	goto L135
L139:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	if v344&int32(4) != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v347 = int32(8690450)
	goto L142
L141:
	;
	v347 = int32(8668145)
	goto L142
L142:
	;
	v348 = F__ZN18Json_writer_object3addEPKcS1_(m, v339, int32(8571689), v347)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L130
	} else {
		goto L143
	}
L143:
	;
	goto L129
L144:
	;
	{
		m.ExcTag = uint32(v350)
		m.ExcVals[0] = uint64(v351)
		m.ExcPending = 1
	}
	goto L123
L145:
	;
	{
		m.ExcTag = uint32(v359)
		m.ExcVals[0] = uint64(v360)
		m.ExcPending = 1
	}
	goto L23
L146:
	;
	v372 = F__ZN18Json_writer_objectD2Ev(m, v11+int32(-28))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L23
	} else {
		goto L147
	}
L147:
	;
	goto L114
L148:
	;
	v377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 662, 1))) = uint8(v377)
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v380 == int64(0) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v412 = int32(1)
	v414 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, v20, l2, v411, int64(0))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L23
	} else {
		goto L167
	}
L150:
	;
	if v389 != 0 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	v389 = int32(0)
	goto L150
L152:
	;
	goto L153
L153:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 56, 8)))
	v389 = base.B2i32(v385&v380 != int64(0))
	goto L150
L154:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	if v390 != 0 {
		v411 = v390
		goto L149
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	goto L158
L157:
	;
	goto L156
L158:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v394 = F_alloc_root(m, v392, int32(184))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if v394 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L23
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = int32(0)
	v891 = int32(1)
	goto L1
L164:
	;
	goto L165
L165:
	;
	v407 = F__ZN11select_unitC2EP3THD(m, v394, l0)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L23
	} else {
		goto L166
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v407
	v411 = v407
	goto L149
L167:
	;
	if v414 != 0 {
		v761 = v412
		goto L26
	} else {
		goto L168
	}
L168:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	if v416 != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v417 = F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit(m, v416, l0, v20)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L23
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v420 = v20 + int32(1460)
	v422 = F__Z21check_duplicate_namesP3THDR4ListI4ItemEb(m, l0, v420, int32(0))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L23
	} else {
		goto L174
	}
L172:
	;
	if v417 != 0 {
		v761 = v412
		goto L26
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	if v422 != 0 {
		v761 = v412
		goto L26
	} else {
		goto L175
	}
L175:
	;
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v425 == int64(0) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v434 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	v434 = int32(0)
	goto L176
L178:
	;
	goto L179
L179:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 56, 8)))
	v434 = base.B2i32(v430&v425 != int64(0))
	goto L176
L180:
	;
	v437 = int32(0)
	v439 = F__ZN10TABLE_LIST12init_derivedEP3THDb(m, l2, l0, v437)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L23
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v442 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7545, 1))) = uint8(v442)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v445 != 0 {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	if v439 != 0 {
		v761 = v437
		goto L26
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	if v458 != 0 {
		goto L195
	} else {
		goto L196
	}
L186:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1440, 4)))
	if v446 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L187:
	;
	goto L188
L188:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 41, 1))))
	v457 = v456
	goto L185
L189:
	;
	v457 = v455
	goto L185
L190:
	;
	goto L189
L191:
	;
	v455 = int32(0)
	goto L190
L192:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v449 != 0 {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v450 = int32(1)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 41, 1))))
	if v451&v450 != 0 {
		v455 = v450
		goto L190
	} else {
		goto L194
	}
L194:
	;
	goto L191
L195:
	;
	v485 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7545, 1))) = uint8(v485)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	if v487 == v485 {
		goto L199
	} else {
		goto L200
	}
L196:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8)))
	v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v469 = int32(0)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 80, 4)))
	v474 = m.T0[v473].(func(*base.Module, int32, int32, int32, int32, int64, int32, int32, int32, int32, int32) int32)(m, v459, l0, v420, v457&int32(1), v462|v463|int64(4096), l2+int32(44), v469, v469, v36, v469)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L23
	} else {
		goto L197
	}
L197:
	;
	if v474 == int32(0) {
		goto L195
	} else {
		goto L198
	}
L198:
	;
	v478 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7545, 1))) = uint8(v478)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 556, 4)))
	v761 = base.B2i32(v481 == int32(5))
	goto L26
L199:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4))) = v491
	goto L201
L200:
	;
	goto L201
L201:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	v494 = int32(6)
	if v493&v494 == v494 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 280, 4)))
	v500 = v498
	goto L205
L203:
	;
	goto L204
L204:
	;
	v522 = int32(0)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v523 == v522 {
		v612 = v522
		goto L210
	} else {
		goto L211
	}
L205:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 4)))
	if v509 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	goto L204
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 272, 4))) = l2
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	v500 = v511
	goto L205
L208:
	;
	goto L209
L209:
	;
	goto L206
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4))) = v612
	v761 = int32(0)
	goto L26
L211:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	if v527 != 0 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if v530&int32(1) != 0 {
		v612 = int32(0)
		goto L210
	} else {
		goto L216
	}
L213:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 128, 1))))
	v530 = v528
	goto L215
L214:
	;
	v530 = int32(0)
	goto L215
L215:
	;
	goto L212
L216:
	;
	v533 = int32(0)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 12, 4)))
	if v535 == v533 {
		v612 = v533
		goto L210
	} else {
		goto L217
	}
L217:
	;
	v541 = v535
	goto L219
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 12, 4))) = l2
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 16, 4))) = v592
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 24, 4))) = v594
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 28, 4))) = v596
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 20, 4))) = v598 + int32(48)
	v612 = v575
	goto L210
L219:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 144, 4)))
	if v548 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v612 = int32(0)
	goto L210
L221:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4)))
	if v589 != 0 {
		v541 = v589
		goto L219
	} else {
		goto L233
	}
L222:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 784, 4)))
	if v551 == int32(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	v558 = v551
	goto L224
L224:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 148, 4)))
	if v564 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	goto L221
L226:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	if v578 != 0 {
		v558 = v578
		goto L224
	} else {
		goto L232
	}
L227:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 812, 4)))
	v570 = m.T0[v569].(func(*base.Module, int32) int32)(m, v567)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L23
	} else {
		goto L228
	}
L228:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 264, 4)))
	if v572 == int32(0) {
		goto L226
	} else {
		goto L229
	}
L229:
	;
	v575 = m.T0[v572].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L23
	} else {
		goto L230
	}
L230:
	;
	if v575 != 0 {
		goto L218
	} else {
		goto L231
	}
L231:
	;
	goto L226
L232:
	;
	goto L225
L233:
	;
	goto L220
L234:
	;
	v891 = v4
	goto L1
L235:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 8, 4))) = v620
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4))) = v622
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 12, 4))) = v624
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 20, 4))) = v626
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 16, 4))) = v628
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 24, 4))) = v630
	goto L237
L236:
	;
	goto L237
L237:
	;
	goto L234
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = int32(0)
	v891 = int32(1)
	goto L1
L239:
	;
	goto L240
L240:
	;
	v638 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 1))) = uint8(v638)
	v640 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = v640
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 156, 4))) = v638
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 1))) = uint8(v638)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4))) = v638
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 132, 8))) = v640
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 60, 8))) = v640
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 52, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 159, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16840844)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 56, 4))) = v86 + int32(52)
	v663 = v86 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 72, 4))) = v638
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 64, 8))) = v640
	v668, v668__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v663, int32(80), v668, v668__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 104, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 113, 2))) = uint16(v638)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 109, 2))) = uint16(v638)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 28, 4))) = int32(8642653)
	goto L241
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 176, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 8))) = int64(0)
	v685, v685__h = 0x0, 0x1ffffffff
	base.Simd_p_v128_store(m, v86, int32(28), v685, v685__h)
	goto L242
L242:
	;
	v688 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 72, 4))) = v688
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 64, 8))) = int64(0)
	v692, v692__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v663, int32(80), v692, v692__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 104, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 113, 2))) = uint16(v688)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 109, 2))) = uint16(v688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 28, 4))) = int32(8642653)
	goto L245
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v86
	v709 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7545, 1))) = uint8(v709)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v715 = int32(0)
	v716 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8)))
	v717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 80, 4)))
	v728 = m.T0[v727].(func(*base.Module, int32, int32, int32, int32, int64, int32, int32, int32, int32, int32) int32)(m, v712, l0, v20+int32(1460), v715, v716|v717|int64(4096), l2+int32(44), v715, v715, v36, v715)
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L23
	} else {
		goto L246
	}
L245:
	;
	goto L243
L246:
	;
	v730 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7545, 1))) = uint8(v730)
	if v728 != 0 {
		v761 = v709
		goto L26
	} else {
		goto L247
	}
L247:
	;
	v732 = int32(0)
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	if v733 != 0 {
		v761 = v732
		goto L26
	} else {
		goto L248
	}
L248:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 8, 4))) = v20
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4))) = v737
	v740 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v740 == int64(0) {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	if v749 == int32(0) {
		v761 = v732
		goto L26
	} else {
		goto L253
	}
L250:
	;
	v749 = int32(0)
	goto L249
L251:
	;
	goto L252
L252:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 56, 8)))
	v749 = base.B2i32(v745&v740 != int64(0))
	goto L249
L253:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1420, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 148, 4)))
	v756 = F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m, v753+int32(308), l2)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L23
	} else {
		goto L254
	}
L254:
	;
	v761 = v732
	goto L26
L255:
	;
	if v761 != 0 {
		goto L275
	} else {
		goto L276
	}
L256:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 556, 4)))
	if v772 != int32(5) {
		goto L255
	} else {
		goto L257
	}
L257:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 8, 4)))
	if v775 == int32(1054) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v782 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 544, 8))) = v782
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 8, 8))) = v782
	v786 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 17, 2))) = uint16(v786)
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 564, 1))))
	if v788 == v786 {
		goto L263
	} else {
		goto L264
	}
L259:
	;
	if v775 == int32(1630) {
		goto L258
	} else {
		goto L260
	}
L260:
	;
	if v775 != int32(1305) {
		goto L255
	} else {
		goto L261
	}
L261:
	;
	goto L258
L262:
	;
	v805 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v805)
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v807 == int32(2) {
		goto L269
	} else {
		goto L270
	}
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 536, 8))) = int64(0)
	goto L265
L264:
	;
	goto L265
L265:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 688, 4)))
	v796 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 80, 4))) = v796
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 16, 1))) = uint8(v796)
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 560, 4)))
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 564, 1))))
	if v802 != 0 {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v803 = v800
	goto L268
L267:
	;
	v803 = v796
	goto L268
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 556, 4))) = v803
	goto L262
L269:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L23
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	v812 = m.G1
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812+int32(368))), 0, 4)))
	goto L273
L272:
	;
	goto L271
L273:
	;
	v816 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4))) = v816
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v818
	F_my_error(m, int32(1356), v816, v13)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L23
	} else {
		goto L274
	}
L274:
	;
	goto L255
L275:
	;
	v828 = int32(1)
	v830 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v830 == int64(0) {
		goto L279
	} else {
		goto L280
	}
L276:
	;
	goto L277
L277:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 480, 4))) = v857
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 552, 4))) = int32(3)
	v863 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 8)))
	if v863 == int64(0) {
		goto L292
	} else {
		goto L293
	}
L278:
	;
	if v839 != 0 {
		v891 = v828
		goto L1
	} else {
		goto L282
	}
L279:
	;
	v839 = int32(0)
	goto L278
L280:
	;
	goto L281
L281:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v835 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 56, 8)))
	v839 = base.B2i32(v835&v830 != int64(0))
	goto L278
L282:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	if v840 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	if v849 != 0 {
		goto L287
	} else {
		goto L288
	}
L284:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 552, 4)))
	if v844 == int32(0) {
		goto L283
	} else {
		goto L285
	}
L285:
	;
	F__Z14free_tmp_tableP3THDP5TABLE(m, l0, v840)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L23
	} else {
		goto L286
	}
L286:
	;
	goto L283
L287:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 8, 4)))
	m.T0[v851].(func(*base.Module, int32))(m, v849)
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L23
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = int32(0)
	v891 = v828
	goto L1
L290:
	;
	goto L289
L291:
	;
	if v872 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L292:
	;
	v872 = int32(0)
	goto L291
L293:
	;
	goto L294
L294:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 56, 8)))
	v872 = base.B2i32(v868&v863 != int64(0))
	goto L291
L295:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 8, 4))) = v875
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v856
	goto L297
L296:
	;
	goto L297
L297:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 568, 4)))
	if v878 == int32(0) {
		v891 = v4
		goto L1
	} else {
		goto L298
	}
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 484, 4))) = int32(1)
	v891 = v4
	goto L1
}
func F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	v8 = m.G0
	v10 = v8 - int32(1312)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7212, 4)))
	if v12 == int32(0) {
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8744095)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v64
		v68 = int32(0)
		F_my_error(m, int32(1109), v68, v10)
		mBase = m.M
		v72 = m.ExcPending
		if v72 != 0 {
			return int32(0)
		} else {
			v73 = v68
			m.G0 = v10 + int32(1312)
			return v73
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v21 = F_my_hash_search(m, l0+int32(7204), v17, v18+int32(1))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8744095)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v64
				v68 = int32(0)
				F_my_error(m, int32(1109), v68, v10)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					v73 = v68
					m.G0 = v10 + int32(1312)
					return v73
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				if v27 == int32(0) {
					v30 = int32(0)
					base.MemoryFill(m, v10+int32(8), v30, int32(1304))
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v36
					v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 8))) = v38
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 8)))
					v41 = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 564, 4))) = v41
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8))) = v40
					F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v10+int32(764), int32(2), base.I32_wrap_i64(v36), base.I32_wrap_i64(v38), v41, int32(1), int32(8595233), int32(2687))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v57 = F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER(m, l0, v10+int32(8), v21)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							if v57 != 0 {
								v73 = v30
							} else {
								v73 = v21
							}
							m.G0 = v10 + int32(1312)
							return v73
						}
					}
				} else {
					v73 = v21
					m.G0 = v10 + int32(1312)
					return v73
				}
			}
		}
	}
}
func F__ZL21old_password_get_saltPKcmPhPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v251 int32
	_ = v251
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	switch l1 {
	case 0:
		v11 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v11
		v251 = v11
		m.G0 = v9 + int32(16)
		return v251
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16)
		F_my_error(m, int32(1372), int32(0), v9)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v251 = int32(1)
			m.G0 = v9 + int32(16)
			return v251
		}
	case 16:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
		if l0 == int32(0) {
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v29 == int32(0) {
			} else {
				v32 = l0
				v33 = v29
				v34 = l2
				for {
					v39 = v33 - int32(48)
					if base.Ui32(v39&int32(255)) < base.Ui32(int32(10)) {
						v54 = v39
					} else {
						if base.Ui32((v33-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
							v54 = v33 - int32(55)
						} else {
							v54 = v33 - int32(87)
						}
					}
					v55 = int32(255)
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(1))), 0, 1))))
					v61 = v59 - int32(48)
					if base.Ui32(v61&v55) < base.Ui32(int32(10)) {
						v76 = v61
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v59-int32(65))&int32(255)) {
							v76 = v59 - int32(87)
						} else {
							v76 = v59 - int32(55)
						}
					}
					v79 = int32(255)
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(2))), 0, 1))))
					v88 = v86 - int32(48)
					if base.Ui32(v88&v79) < base.Ui32(int32(10)) {
						v103 = v88
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v86-int32(65))&int32(255)) {
							v103 = v86 - int32(87)
						} else {
							v103 = v86 - int32(55)
						}
					}
					v104 = int32(255)
					v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(3))), 0, 1))))
					v111 = v109 - int32(48)
					if base.Ui32(v111&v104) < base.Ui32(int32(10)) {
						v126 = v111
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v109-int32(65))&int32(255)) {
							v126 = v109 - int32(87)
						} else {
							v126 = v109 - int32(55)
						}
					}
					v129 = int32(255)
					v131 = int32(4)
					v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v131)), 0, 1))))
					v138 = v136 - int32(48)
					if base.Ui32(v138&v129) < base.Ui32(int32(10)) {
						v153 = v138
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v136-int32(65))&int32(255)) {
							v153 = v136 - int32(87)
						} else {
							v153 = v136 - int32(55)
						}
					}
					v154 = int32(255)
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(5))), 0, 1))))
					v161 = v159 - int32(48)
					if base.Ui32(v161&v154) < base.Ui32(int32(10)) {
						v176 = v161
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v159-int32(65))&int32(255)) {
							v176 = v159 - int32(87)
						} else {
							v176 = v159 - int32(55)
						}
					}
					v179 = int32(255)
					v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(6))), 0, 1))))
					v188 = v186 - int32(48)
					if base.Ui32(v188&v179) < base.Ui32(int32(10)) {
						v203 = v188
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v186-int32(65))&int32(255)) {
							v203 = v186 - int32(87)
						} else {
							v203 = v186 - int32(55)
						}
					}
					v204 = int32(255)
					v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(7))), 0, 1))))
					v213 = v211 - int32(48)
					if base.Ui32(v213&v204) < base.Ui32(int32(10)) {
						v228 = v213
					} else {
						if base.Ui32(int32(26)) <= base.Ui32((v211-int32(65))&int32(255)) {
							v228 = v211 - int32(87)
						} else {
							v228 = v211 - int32(55)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = (((v54&v55<<(uint(int32(8))%32)+v76&v79<<(uint(int32(4))%32)+v103&v104)<<(uint(int32(8))%32)+v126&v129<<(uint(v131)%32)+v153&v154)<<(uint(int32(8))%32)+v176&v179<<(uint(int32(4))%32)+v203&v204)<<(uint(int32(4))%32) + v228&int32(255)
					v236 = v32 + int32(8)
					v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
					if v237 != 0 {
						v32 = v236
						v33 = v237
						v34 = v34 + int32(4)
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v251 = int32(0)
		m.G0 = v9 + int32(16)
		return v251
	}
}
func F__ZL21rr_unpack_from_bufferILb0ELb0EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int64
	_ = v85
	var v94 int64
	_ = v94
	var v107 int32
	_ = v107
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 8)))
	if v10 != v12 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v107 = int32(-1)
	goto L3
L3:
	;
	return v107
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+base.I32_wrap_i64(v10)<<(uint(int32(2))%32))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v23 = v21 + v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v28 = v26
	goto L7
L5:
	;
	v94 = v10
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v94 + int64(1)
	v107 = int32(0)
	goto L3
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(16))), 0, 1))))
	if v38 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v94 = v85
	goto L6
L9:
	;
	v76 = int32(20)
	v77 = v28 + v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	if v77 != v79+v80*v76 {
		v28 = v77
		goto L7
	} else {
		goto L19
	}
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(8))), 0, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v43)), 0, 1))))
	if v45&v38 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v49 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 102, 1))))
	v54 = v52 | v53
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v54)
	goto L9
L14:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 102, 1))))
	v61 = v57 & (v58 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v61)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 412, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v35, v63, v23+v66, v23+v24, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	goto L9
L19:
	;
	goto L8
}
func F__ZL21rr_unpack_from_bufferILb1ELb0EEiP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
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
	var v86 int64
	_ = v86
	var v96 int64
	_ = v96
	var v110 int32
	_ = v110
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 8)))
	if v11 != v13 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v110 = int32(-1)
	goto L3
L3:
	;
	return v110
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+base.I32_wrap_i64(v11)<<(uint(int32(2))%32))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v24 = v22 + v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v31 = v27
	v37 = v24 + v28
	goto L7
L5:
	;
	v96 = v11
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v96 + int64(1)
	v110 = int32(0)
	goto L3
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(16))), 0, 1))))
	if v42 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v96 = v86
	goto L6
L9:
	;
	v77 = int32(20)
	v78 = v31 + v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v78 != v80+v81*v77 {
		v31 = v78
		v37 = v76
		goto L7
	} else {
		goto L19
	}
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v60 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8))), 0, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v47)), 0, 1))))
	if v49&v42 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v53 == int32(0) {
		v76 = v37
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 102, 1))))
	v58 = v56 | v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v58)
	v76 = v37
	goto L9
L14:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 102, 1))))
	v65 = v61 & (v62 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 412, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v39, v67, v37, v24+v25, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v76 = v71
	goto L9
L19:
	;
	goto L8
}
func F__ZL21xarollback_handlertonP3THDP23transaction_participantPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
