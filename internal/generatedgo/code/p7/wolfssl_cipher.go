package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_parse_cipher_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v591 int32
	_ = v591
	var v599 int32
	_ = v599
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(336)
	m.G0 = v16
	if l2 == v5 {
		v599 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(336)
	return v599
L2:
	;
	if l3 == int32(0) {
		v599 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = l3
	v29 = v5
	v30 = v5
	goto L8
L4:
	;
	v370 = int32(0)
	base.MemoryFill(m, v16+int32(16), v370, int32(300))
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v376 == v370 {
		goto L120
	} else {
		goto L121
	}
L5:
	;
	if l0 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L6:
	;
	v338 = F_SetCipherList_ex(m, l0, l1, l2, l3)
	mBase = m.M
	v599 = base.B2i32(v338 != int32(0))
	goto L1
L7:
	;
	v320 = base.B2i32(v310 == int32(0)) & base.B2i32(v311 == int32(1))
	if v320 != 0 {
		goto L4
	} else {
		goto L110
	}
L8:
	;
	v35 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 327, 1))) = uint8(v35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 326, 1))) = uint8(v35)
	v39 = int32(58)
	v40 = F___strchrnul(m, v28, v39)
	mBase = m.M
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v42 == v39 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v310 = v301
	v311 = v302
	goto L7
L10:
	;
	goto L9
L11:
	;
	if v53 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	if v46 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v46 = v40
	goto L15
L14:
	;
	v46 = int32(0)
	goto L15
L15:
	;
	goto L12
L16:
	;
	v52 = v46 + int32(1)
	v53 = v46 - v28
	goto L11
L17:
	;
	goto L18
L18:
	;
	v51 = F_strlen(m, v28)
	mBase = m.M
	v52 = int32(0)
	v53 = v51
	goto L11
L19:
	;
	v301 = v29
	v302 = v30
	goto L10
L20:
	;
	goto L21
L21:
	;
	v56 = int32(48)
	if base.Ui32(v56) <= base.Ui32(v53) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v59 = v56
	goto L24
L23:
	;
	v59 = v53
	goto L24
L24:
	;
	if v59 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	base.MemoryCopy(m, v16+int32(16), v28, v59)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16)+v59)), 0, 1))) = uint8(v66)
	v68 = int32(1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v69 == int32(5000257) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v301 = v68
	v302 = int32(1)
	goto L10
L29:
	;
	goto L30
L30:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
	if v73 == int64(23727827094750532) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v301 = v68
	v302 = int32(1)
	goto L10
L32:
	;
	goto L33
L33:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v78|(v79^int32(1212631368)) == int32(0) {
		v301 = v68
		v302 = int32(1)
		goto L10
	} else {
		goto L34
	}
L34:
	;
	v86 = v16 + int32(16)
	v88 = v16 + int32(335)
	v90 = v16 + int32(334)
	v92 = v16 + int32(327)
	v94 = v16 + int32(326)
	v96 = v16 + int32(328)
	v101 = F_strchr(m, v86, int32(58))
	mBase = m.M
	if v101 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v296 = int32(1)
	if base.B2i32(v290 == v296)&base.B2i32(v291 == v296) != 0 {
		goto L6
	} else {
		goto L108
	}
L36:
	;
	if v160 != 0 {
		goto L66
	} else {
		goto L67
	}
L37:
	;
	v112 = int32(-592)
	goto L42
L38:
	;
	v104 = v101 - v86
	goto L37
L39:
	;
	goto L40
L40:
	;
	v103 = F_strlen(m, v86)
	mBase = m.M
	v104 = v103
	goto L37
L41:
	;
	v160 = v157
	goto L36
L42:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(18521424))), 0, 4)))
	v118 = F_strncmp(m, v86, v117, v104)
	mBase = m.M
	if v118 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v157 = int32(-173)
	goto L41
L44:
	;
	v153 = v112 + int32(16)
	if v153 != 0 {
		v112 = v153
		goto L42
	} else {
		goto L65
	}
L45:
	;
	if v88 != 0 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v117)), 0, 1))))
	if v122 == int32(0) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(18521428))), 0, 4)))
	v128 = F_strncmp(m, v86, v127, v104)
	mBase = m.M
	if v128 != 0 {
		goto L44
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v127)), 0, 1))))
	if v130 != 0 {
		goto L44
	} else {
		goto L51
	}
L51:
	;
	goto L45
L52:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(18521432))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v134)
	goto L54
L53:
	;
	goto L54
L54:
	;
	if v90 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(18521433))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v138)
	goto L57
L56:
	;
	goto L57
L57:
	;
	if v92 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v140 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v140)
	goto L60
L59:
	;
	goto L60
L60:
	;
	if v94 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(18521434))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v144)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v146 = int32(0)
	if v96 == v146 {
		v157 = v146
		goto L41
	} else {
		goto L64
	}
L64:
	;
	v149 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v149
	v160 = v149
	goto L36
L65:
	;
	goto L43
L66:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 2))))
	if v161^int32(1212433221)|(v164^int32(69)) == int32(0) {
		goto L6
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 335, 1))))
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 326, 1))))
	v279 = base.B2i32(v273 == int32(19)) | base.B2i32(v276 == int32(4))
	if v279 != 0 {
		goto L102
	} else {
		goto L103
	}
L69:
	;
	v171 = v16 + int32(16)
	v174 = int32(43)
	v175 = F___strchrnul(m, v171, v174)
	mBase = m.M
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v177 == v174 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v186 = v171
	v188 = v181
	goto L74
L71:
	;
	v181 = v175
	goto L73
L72:
	;
	v181 = int32(0)
	goto L73
L73:
	;
	goto L70
L74:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8798652, 0, 1))))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	if v199 == int32(0) {
		v222 = v198
		v223 = v199
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L6
L76:
	;
	if v223-v222 == int32(0) {
		goto L6
	} else {
		goto L84
	}
L77:
	;
	goto L76
L78:
	;
	if v198 != v199 {
		v222 = v198
		v223 = v199
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v207 = v186 + int32(1)
	v208 = int32(8798653)
	goto L80
L80:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v212 == int32(0) {
		v222 = v211
		v223 = v212
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v222 = v211
	v223 = v212
	goto L77
L82:
	;
	v215 = int32(1)
	if v211 == v212 {
		v207 = v207 + v215
		v208 = v208 + v215
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	if v188 == int32(0) {
		v290 = v29
		v291 = v30
		goto L35
	} else {
		goto L85
	}
L85:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	if v231 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v232 = v188 + int32(1)
	goto L88
L87:
	;
	v232 = v186
	goto L88
L88:
	;
	v233 = int32(43)
	v234 = F___strchrnul(m, v232, v233)
	mBase = m.M
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	if v236 == v233 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8782264, 0, 1))))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	if v246 == int32(0) {
		v269 = v245
		v270 = v246
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v240 = v234
	goto L92
L91:
	;
	v240 = int32(0)
	goto L92
L92:
	;
	goto L89
L93:
	;
	if v270-v269 != 0 {
		v186 = v232
		v188 = v240
		goto L74
	} else {
		goto L101
	}
L94:
	;
	goto L93
L95:
	;
	if v245 != v246 {
		v269 = v245
		v270 = v246
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v254 = v232 + int32(1)
	v255 = int32(8782265)
	goto L97
L97:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	if v259 == int32(0) {
		v269 = v258
		v270 = v259
		goto L94
	} else {
		goto L99
	}
L98:
	;
	v269 = v258
	v270 = v259
	goto L94
L99:
	;
	v262 = int32(1)
	if v258 == v259 {
		v254 = v254 + v262
		v255 = v255 + v262
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	goto L75
L102:
	;
	v280 = v30
	goto L104
L103:
	;
	v280 = int32(1)
	goto L104
L104:
	;
	if v279 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v282 = int32(1)
	goto L107
L106:
	;
	v282 = v29
	goto L107
L107:
	;
	v290 = v282
	v291 = v280
	goto L35
L108:
	;
	if v52 != 0 {
		v28 = v52
		v29 = v290
		v30 = v291
		goto L8
	} else {
		goto L109
	}
L109:
	;
	v310 = v290
	v311 = v291
	goto L7
L110:
	;
	if v310 != int32(1) {
		goto L6
	} else {
		goto L111
	}
L111:
	;
	if v311 == int32(0) {
		goto L5
	} else {
		goto L112
	}
L112:
	;
	goto L6
L113:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L117
	}
L114:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 14, 2))) = uint16(v344)
	v347 = v16 + int32(14)
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	v349 = int32(3)
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 1, 1))))
	goto L115
L115:
	;
	if base.B2i32(v348 == v349)&base.B2i32(base.Ui32(v349) < base.Ui32(v351)) != 0 {
		goto L113
	} else {
		goto L116
	}
L116:
	;
	v599 = int32(1)
	goto L1
L117:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 2))) = uint16(v358)
	v361 = v16 + int32(12)
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v363 = int32(3)
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 1, 1))))
	goto L118
L118:
	;
	if base.B2i32(v362 == v363)&base.B2i32(base.Ui32(v363) < base.Ui32(v365)) != 0 {
		goto L4
	} else {
		goto L119
	}
L119:
	;
	v599 = int32(1)
	goto L1
L120:
	;
	v386 = F_SetCipherList_ex(m, l0, l1, l2, l3)
	mBase = m.M
	if v386 != int32(1) {
		v599 = v370
		goto L1
	} else {
		goto L123
	}
L121:
	;
	if v376 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	base.MemoryCopy(m, v16+int32(16), l2+int32(4), v376)
	goto L120
L123:
	;
	if l1 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if l0 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 805, 1))))
	if v391&int32(64) != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v599 = int32(1)
	goto L1
L127:
	;
	v400 = int32(1)
	if v376 == int32(0) {
		v599 = v400
		goto L1
	} else {
		goto L130
	}
L128:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 3, 1))))
	if v398 != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v599 = int32(1)
	goto L1
L130:
	;
	v404 = l2 + int32(4)
	v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v320 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v409 = int32(0)
	v410 = v405
	goto L134
L132:
	;
	goto L133
L133:
	;
	v502 = int32(0)
	v503 = v405
	goto L150
L134:
	;
	v423 = v410 & int32(65535)
	if base.Ui32(int32(298)) < base.Ui32(v423) {
		v599 = v400
		goto L1
	} else {
		goto L136
	}
L135:
	;
	v599 = v400
	goto L1
L136:
	;
	v428 = v16 + int32(16) + v409
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	if v423 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v497 = (v409 + int32(2)) & int32(65535)
	if base.Ui32(v497) < base.Ui32(v376) {
		v409 = v497
		v410 = v482
		goto L134
	} else {
		goto L149
	}
L138:
	;
	v435 = int32(0)
	goto L141
L139:
	;
	goto L140
L140:
	;
	if v429&int32(255) == int32(19) {
		v482 = v410
		goto L137
	} else {
		goto L148
	}
L141:
	;
	v444 = v435 + v404
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	if v445 == v429&int32(255) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	goto L140
L143:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1, 1))))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1, 1))))
	if v449 == v450 {
		v482 = v410
		goto L137
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v455 = (v435 + int32(2)) & int32(65535)
	if base.Ui32(v455) < base.Ui32(v423) {
		v435 = v455
		goto L141
	} else {
		goto L147
	}
L146:
	;
	goto L145
L147:
	;
	goto L142
L148:
	;
	v474 = v423 + v404
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))) = uint8(v429)
	v477 = v410 + int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v477)
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 1, 1))) = uint8(v479)
	v482 = v477
	goto L137
L149:
	;
	goto L135
L150:
	;
	v516 = v503 & int32(65535)
	if base.Ui32(int32(299)) <= base.Ui32(v516) {
		v599 = v400
		goto L1
	} else {
		goto L152
	}
L151:
	;
	v599 = v400
	goto L1
L152:
	;
	v521 = v16 + int32(16) + v502
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	if v516 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v591 = (v502 + int32(2)) & int32(65535)
	if base.Ui32(v591) < base.Ui32(v376) {
		v502 = v591
		v503 = v576
		goto L150
	} else {
		goto L168
	}
L154:
	;
	v528 = int32(0)
	goto L157
L155:
	;
	goto L156
L156:
	;
	if v522&int32(255) != int32(19) {
		v576 = v503
		goto L153
	} else {
		goto L164
	}
L157:
	;
	v537 = v528 + v404
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
	if v538 == v522&int32(255) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L156
L159:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1, 1))))
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 1, 1))))
	if v542 == v543 {
		v576 = v503
		goto L153
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	v548 = (v528 + int32(2)) & int32(65535)
	if base.Ui32(v548) < base.Ui32(v516) {
		v528 = v548
		goto L157
	} else {
		goto L163
	}
L162:
	;
	goto L161
L163:
	;
	goto L158
L164:
	;
	if v516 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	base.MemoryCopy(m, l2+int32(6), v404, v516)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v568 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v568)
	v571 = v503 + int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v571)
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))) = uint8(v573)
	v576 = v571
	goto L153
L168:
	;
	goto L151
}
func F_wolfSSL_set_cipher_list_bytes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	v4 = int32(0)
	if l0 == v4 {
		v215 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v215
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == int32(0) {
		v215 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = F_AllocateSuites(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v10 != 0 {
		v215 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = int32(0)
	if v15 == v16 {
		v189 = v16
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v215 = base.B2i32(v212 != int32(0))
	goto L1
L8:
	;
	v212 = v189
	goto L7
L9:
	;
	if l1 == int32(0) {
		v189 = v16
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if l2&int32(1) != 0 {
		v189 = v16
		goto L8
	} else {
		goto L11
	}
L11:
	;
	if l2 < int32(2) {
		v189 = v16
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v40 = v16
	v41 = v16
	v42 = v16
	v43 = v16
	v46 = v16
	goto L13
L13:
	;
	v50 = int32(0)
	v51 = l1 + v43
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	v54 = F_GetCipherNameInternal(m, v52, v53)
	mBase = m.M
	v57 = F_strcmp(m, v54, int32(8632386))
	mBase = m.M
	if v57 == v50 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v156 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L15:
	;
	if v43+int32(3) < l2 {
		v40 = v150
		v41 = v151
		v42 = v152
		v43 = v43 + int32(2)
		v46 = v156
		goto L13
	} else {
		goto L42
	}
L16:
	;
	v150 = v40
	v151 = v41
	v152 = v42
	v156 = v46
	goto L15
L17:
	;
	if v41 <= int32(0) {
		v92 = v50
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if v92 != v41 {
		goto L16
	} else {
		goto L27
	}
L19:
	;
	v66 = v50
	goto L20
L20:
	;
	v76 = v15 + v66
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 1))))
	if v52 == v79 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v92 = v86
	goto L18
L22:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(5))), 0, 1))))
	if v83 == v53 {
		v92 = v66
		goto L18
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v86 = v66 + int32(2)
	if v86 < v41 {
		v66 = v86
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L21
L27:
	;
	if int32(298) < v41 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v212 = int32(0)
	goto L7
L29:
	;
	goto L30
L30:
	;
	v106 = v41 + (v15 + int32(4))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v52)
	v108 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v108)), 0, 1))) = uint8(v53)
	v113 = v41 + int32(2)
	switch v52 {
	case 0:
		goto L34
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto L32
	case 19:
		v150 = v108
		v151 = v113
		v152 = v108
		v156 = v108
		goto L15
	default:
		goto L35
	}
L31:
	;
	v150 = v108
	v151 = v113
	v152 = v131
	v156 = v108
	goto L15
L32:
	;
	if v42 != 0 {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	v131 = int32(1)
	goto L31
L34:
	;
	if v53&int32(254) != int32(198) {
		goto L32
	} else {
		goto L38
	}
L35:
	;
	if v52 != int32(192) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	if v53&int32(254) == int32(180) {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	goto L33
L39:
	;
	v131 = v42
	goto L31
L40:
	;
	v128 = F_strstr(m, v54, int32(8798727))
	mBase = m.M
	if v128 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v150 = v40
	v151 = v113
	v152 = v108
	v156 = v108
	goto L15
L42:
	;
	goto L14
L43:
	;
	v212 = int32(0)
	goto L7
L44:
	;
	goto L45
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v151)
	if v150 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v174 = int32(2)
	goto L48
L47:
	;
	v174 = int32(0)
	goto L48
L48:
	;
	v176 = int32(1)
	F_InitSuitesHashSigAlgo(m, v15+int32(304), v174|v152, v176, v150, v150, v15+int32(2))
	mBase = m.M
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 1))))
	v182 = v180 | v176
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 1))) = uint8(v182)
	v189 = int32(1)
	goto L8
}
