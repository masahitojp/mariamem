package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeDecodedCert(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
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
	var v51 int32
	_ = v51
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
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 1))))
	if v5&int32(1) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v10 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	F_wolfSSL_Free(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return
L8:
	;
	goto L4
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 1))))
	if v25&int32(64) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v19 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	F_wolfSSL_Free(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v51 != 0 {
		goto L27
	} else {
		goto L28
	}
L14:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v30 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = v30
	goto L16
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if v38 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L13
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	if v39 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	F_wolfSSL_Free(m, v34)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L25
	}
L21:
	;
	F_wolfSSL_Free(m, v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(0)
	goto L20
L24:
	;
	goto L23
L25:
	;
	if v37 != 0 {
		v34 = v37
		goto L16
	} else {
		goto L26
	}
L26:
	;
	goto L17
L27:
	;
	v53 = v51
	goto L30
L28:
	;
	goto L29
L29:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v70 != 0 {
		goto L41
	} else {
		goto L42
	}
L30:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v57 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	if v58 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	F_wolfSSL_Free(m, v53)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L39
	}
L35:
	;
	F_wolfSSL_Free(m, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L7
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = int32(0)
	goto L34
L38:
	;
	goto L37
L39:
	;
	if v56 != 0 {
		v53 = v56
		goto L30
	} else {
		goto L40
	}
L40:
	;
	goto L31
L41:
	;
	v72 = v70
	goto L44
L42:
	;
	goto L43
L43:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v89 != 0 {
		goto L55
	} else {
		goto L56
	}
L44:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4)))
	if v76 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	if v77 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	F_wolfSSL_Free(m, v72)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L53
	}
L49:
	;
	F_wolfSSL_Free(m, v77)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L7
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(0)
	goto L48
L52:
	;
	goto L51
L53:
	;
	if v75 != 0 {
		v72 = v75
		goto L44
	} else {
		goto L54
	}
L54:
	;
	goto L45
L55:
	;
	v91 = v89
	goto L58
L56:
	;
	goto L57
L57:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v104 != 0 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v95 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	F_wolfSSL_Free(m, v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L7
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	F_wolfSSL_Free(m, v91)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	if v94 != 0 {
		v91 = v94
		goto L58
	} else {
		goto L65
	}
L65:
	;
	goto L59
L66:
	;
	v106 = v104
	goto L69
L67:
	;
	goto L68
L68:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4)))
	if v119 != 0 {
		goto L77
	} else {
		goto L78
	}
L69:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v110 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	F_wolfSSL_Free(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L7
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	F_wolfSSL_Free(m, v106)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L7
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	if v109 != 0 {
		v106 = v109
		goto L69
	} else {
		goto L76
	}
L76:
	;
	goto L70
L77:
	;
	F_wolfSSL_X509_NAME_free(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v122 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L79
L81:
	;
	F_wolfSSL_X509_NAME_free(m, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L7
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	F_FreeSignatureCtx(m, l0+int32(1252))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L7
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	goto L3
}
func F_FreeHandshakeResources(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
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
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v9 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
	if v10 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	F_Free_HS_Hashes(m, v123, l0)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L41
	} else {
		goto L43
	}
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v15 = v13 - v14
	if int32(5) < v15 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v20 = l0 + int32(240)
	if v15 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v30 = base.AtomicFence(m)
	if v28&int32(3) == int32(0) {
		v79 = v29
		v80 = v28
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v15 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	base.MemoryCopy(m, v20, v25+v14, v15)
	goto L10
L13:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v106 != 0 {
		goto L38
	} else {
		goto L39
	}
L14:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v79) {
		goto L29
	} else {
		goto L30
	}
L15:
	;
	if v29 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v37)
	v39 = int32(1)
	v40 = v29 - v39
	v42 = v28 + v39
	if v42&int32(3) == v37 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v79 = v40
	v80 = v42
	goto L14
L18:
	;
	goto L19
L19:
	;
	if v40 == int32(0) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v49)
	v51 = int32(2)
	v52 = v29 - v51
	v54 = v28 + v51
	if v54&int32(3) == v49 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v79 = v52
	v80 = v54
	goto L14
L22:
	;
	goto L23
L23:
	;
	if v52 == int32(0) {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 1))) = uint8(v61)
	v63 = int32(3)
	v64 = v29 - v63
	v66 = v28 + v63
	if v66&v63 == v61 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v79 = v64
	v80 = v66
	goto L14
L26:
	;
	goto L27
L27:
	;
	if v64 == int32(0) {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 3, 1))) = uint8(v73)
	v75 = int32(4)
	v79 = v29 - v75
	v80 = v28 + v75
	goto L14
L29:
	;
	v86 = v79 & int32(-4)
	if v86 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v92 = v79
	v93 = v80
	goto L31
L31:
	;
	if v92 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	base.MemoryFill(m, v80, int32(0), v86)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v92 = v79 & int32(3)
	v93 = v80 + v86
	goto L31
L35:
	;
	v101 = base.AtomicFence(m)
	goto L13
L36:
	;
	if v92 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	base.MemoryFill(m, v93, int32(0), v92)
	goto L35
L38:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
	F_wolfSSL_Free(m, v106-v107)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v111 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 2))) = uint16(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v15
	goto L6
L41:
	;
	return
L42:
	;
	goto L40
L43:
	;
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v128&int32(1048576) == v126 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v156&int32(2048) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L45:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v139&int32(4096) == int32(0) {
		v156 = v139
		goto L44
	} else {
		goto L49
	}
L46:
	;
	if v128&int32(2097152) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v135 == int32(0) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v156 = v138
	goto L44
L49:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v145 = F_wc_FreeRng(m, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v147 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	F_wolfSSL_Free(m, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L41
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v154 = v152 & int32(-4097)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v154
	v156 = v154
	goto L44
L54:
	;
	goto L53
L55:
	;
	F_FreeArrays(m, l0, int32(1))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L41
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v164 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L57
L59:
	;
	v165 = F_wc_FreeRsaKey(m, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L41
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))) = uint8(v173)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v175 != 0 {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v167 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	F_wolfSSL_Free(m, v167)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L41
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4))) = int32(0)
	goto L61
L66:
	;
	goto L65
L67:
	;
	if v175 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))) = uint8(v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v197 != 0 {
		goto L78
	} else {
		goto L79
	}
L70:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v189 != 0 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	F_sp_clear(m, v175+int32(24))
	mBase = m.M
	F_sp_clear(m, v175+int32(2084))
	mBase = m.M
	F_sp_clear(m, v175+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v175+int32(6208))
	mBase = m.M
	goto L73
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	F_wolfSSL_Free(m, v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L41
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = int32(0)
	goto L69
L77:
	;
	goto L76
L78:
	;
	if v197 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	goto L80
L80:
	;
	v236 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))) = uint8(v236)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v238 != 0 {
		goto L98
	} else {
		goto L99
	}
L81:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v230 != 0 {
		goto L94
	} else {
		goto L95
	}
L82:
	;
	v200 = base.AtomicFence(m)
	v202 = v197 & int32(3)
	if v202 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	v226 = base.AtomicFence(m)
	goto L84
L86:
	;
	base.MemoryFill(m, v197, int32(0), int32(104))
	goto L85
L87:
	;
	goto L88
L88:
	;
	v209 = int32(4) - v202
	if v209 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	base.MemoryFill(m, v197, int32(0), v209)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v212 = v197 + v209
	v213 = int32(0)
	base.MemoryFill(m, v212, v213, int32(100))
	if v202 == v213 {
		goto L85
	} else {
		goto L92
	}
L92:
	;
	if v202 == int32(0) {
		goto L85
	} else {
		goto L93
	}
L93:
	;
	base.MemoryFill(m, v212+int32(100), int32(0), v202)
	goto L85
L94:
	;
	F_wolfSSL_Free(m, v230)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L41
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = int32(0)
	goto L80
L97:
	;
	goto L96
L98:
	;
	if v238 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	v258 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v258)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v260 != 0 {
		goto L109
	} else {
		goto L110
	}
L101:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v252 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	F_sp_clear(m, v238+int32(24))
	mBase = m.M
	F_sp_clear(m, v238+int32(2084))
	mBase = m.M
	F_sp_clear(m, v238+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v238+int32(6208))
	mBase = m.M
	goto L104
L103:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	F_wolfSSL_Free(m, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L41
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = int32(0)
	goto L100
L108:
	;
	goto L107
L109:
	;
	if v260 != 0 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	goto L111
L111:
	;
	v280 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1012, 1))) = uint8(v280)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v282 == v280 {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v274 != 0 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	F_sp_clear(m, v260+int32(24))
	mBase = m.M
	F_sp_clear(m, v260+int32(2084))
	mBase = m.M
	F_sp_clear(m, v260+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v260+int32(6208))
	mBase = m.M
	goto L115
L114:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	F_wolfSSL_Free(m, v274)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L41
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4))) = int32(0)
	goto L111
L119:
	;
	goto L118
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = int32(0)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v373 != 0 {
		goto L149
	} else {
		goto L150
	}
L121:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v286 = base.AtomicFence(m)
	if v282&int32(3) == int32(0) {
		v335 = v285
		v336 = v282
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v362 == int32(0) {
		goto L120
	} else {
		goto L147
	}
L123:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v335) {
		goto L138
	} else {
		goto L139
	}
L124:
	;
	if v285 == int32(0) {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))) = uint8(v293)
	v295 = int32(1)
	v296 = v285 - v295
	v298 = v282 + v295
	if v298&int32(3) == v293 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v335 = v296
	v336 = v298
	goto L123
L127:
	;
	goto L128
L128:
	;
	if v296 == int32(0) {
		goto L122
	} else {
		goto L129
	}
L129:
	;
	v305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 1, 1))) = uint8(v305)
	v307 = int32(2)
	v308 = v285 - v307
	v310 = v282 + v307
	if v310&int32(3) == v305 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v335 = v308
	v336 = v310
	goto L123
L131:
	;
	goto L132
L132:
	;
	if v308 == int32(0) {
		goto L122
	} else {
		goto L133
	}
L133:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 2, 1))) = uint8(v317)
	v319 = int32(3)
	v320 = v285 - v319
	v322 = v282 + v319
	if v322&v319 == v317 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v335 = v320
	v336 = v322
	goto L123
L135:
	;
	goto L136
L136:
	;
	if v320 == int32(0) {
		goto L122
	} else {
		goto L137
	}
L137:
	;
	v329 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 3, 1))) = uint8(v329)
	v331 = int32(4)
	v335 = v285 - v331
	v336 = v282 + v331
	goto L123
L138:
	;
	v342 = v335 & int32(-4)
	if v342 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v348 = v335
	v349 = v336
	goto L140
L140:
	;
	if v348 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	base.MemoryFill(m, v336, int32(0), v342)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v348 = v335 & int32(3)
	v349 = v336 + v342
	goto L140
L144:
	;
	v357 = base.AtomicFence(m)
	goto L122
L145:
	;
	if v348 == int32(0) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	base.MemoryFill(m, v349, int32(0), v348)
	goto L144
L147:
	;
	F_wolfSSL_Free(m, v362)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L41
	} else {
		goto L148
	}
L148:
	;
	goto L120
L149:
	;
	F_wolfSSL_Free(m, v373)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L41
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = int32(0)
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
	if v378 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	goto L151
L153:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	if v379 != 0 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	goto L155
L155:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F_TLSX_FreeAll(m, v390, v391)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L41
	} else {
		goto L164
	}
L156:
	;
	F_wolfSSL_Free(m, v379)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L41
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v384 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L158
L160:
	;
	F_wolfSSL_Free(m, v384)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L41
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = int32(0)
	goto L155
L163:
	;
	goto L162
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = int32(0)
	goto L1
}
func F_FreeSckeArgs(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v3 != 0 {
		F_wolfSSL_Free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v8 != 0 {
				F_wolfSSL_Free(m, v8)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v8 != 0 {
			F_wolfSSL_Free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
			return
		}
	}
}
func F_FreeSskeArgs(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	if l1 == int32(0) {
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v5 != 0 {
			F_wolfSSL_Free(m, v5)
			mBase = m.M
			v7 = m.ExcPending
			if v7 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v10 != 0 {
					F_wolfSSL_Free(m, v10)
					mBase = m.M
					v12 = m.ExcPending
					if v12 != 0 {
						return
					} else {
						v13 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v13
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if v15 == v13 {
							return
						} else {
							F_wolfSSL_Free(m, v15)
							mBase = m.M
							v19 = m.ExcPending
							if v19 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
								return
							}
						}
					}
				} else {
					v13 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v13
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v15 == v13 {
						return
					} else {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
							return
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v10 != 0 {
				F_wolfSSL_Free(m, v10)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					v13 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v13
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v15 == v13 {
						return
					} else {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				v13 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v13
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v15 == v13 {
					return
				} else {
					F_wolfSSL_Free(m, v15)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
						return
					}
				}
			}
		}
	}
}
func F___fopen_rb_ca(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v42 int32
	_ = v42
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	base.MemoryFill(m, l0, v3, int32(136))
	v16 = F___wrap_open(m, int32(8460321), int32(1140850688), v3)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v16
		if int32(0) <= v16 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(1)
			v26 = F_fcntl(m, v16, int32(2), v8)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(1024)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1 + int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(3)
			v42 = l0
		} else {
			v42 = v3
		}
		m.G0 = v8 + int32(16)
		return v42
	}
}
func F___fseeko(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if int32(0) <= v7 {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v18 == v19&int32(-1073741825) {
			v68 = int32(0)
		} else {
			v26 = l0 + int32(72)
			v27 = int32(0)
			v29 = base.AtomicRmwCmpxchg32(m, v26, v27, v27, v18)
			if v29 == v27 {
			} else {
				v32 = int32(0)
				v34 = v18 | int32(1073741824)
				v36 = base.AtomicRmwCmpxchg32(m, v26, v32, v32, v34)
				if v36 == v32 {
				} else {
					v39 = v36
					for {
						if v39&int32(1073741824) != 0 {
							v51 = v39
							F___wait(m, v26, int32(0), v51)
							mBase = m.M
						} else {
							v47 = v39 | int32(1073741824)
							v49 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v39, v47)
							if v49 != v39 {
							} else {
								v51 = v47
								F___wait(m, v26, int32(0), v51)
								mBase = m.M
							}
						}
						v55 = int32(0)
						v57 = base.AtomicRmwCmpxchg32(m, v26, v55, v55, v34)
						if v57 != 0 {
							v39 = v57
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v68 = int32(1)
		}
		v71 = base.B2i32(v68 == int32(0))
	} else {
		v71 = int32(1)
	}
	if l2 != int32(1) {
		v81 = l1
	} else {
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v74 == int32(0) {
			v81 = l1
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v81 = l1 - base.I64_extend_i32_s(v74-v77)
		}
	}
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v83 == v84 {
		v95 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v95
		v98 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v98
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v101 = m.T0[v100].(func(*base.Module, int32, int64, int32) int64)(m, l0, v81, l2)
		mBase = m.M
		if v101 < v98 {
			v111 = int32(-1)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v107 & int32(-17)
			v111 = v95
		}
		if v71 == int32(0) {
			v116 = l0 + int32(72)
			for {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
				v120 = int32(0)
				v122 = base.AtomicRmwCmpxchg32(m, v116, v120, v119, v120)
				if v119 != v122 {
					continue
				} else {
					break
				}
				break
			}
			if v119&int32(1073741824) != 0 {
				F___wasilibc_futex_wake_wasix(m, v116, int32(1))
				mBase = m.M
			} else {
			}
		} else {
		}
		return v111
	} else {
		v86 = int32(0)
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v89 = m.T0[v88].(func(*base.Module, int32, int32, int32) int32)(m, l0, v86, v86)
		mBase = m.M
		v92 = m.ExcPending
		if v92 != 0 {
			return int32(0)
		} else {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v93 != 0 {
				v95 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v95
				v98 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v98
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v101 = m.T0[v100].(func(*base.Module, int32, int64, int32) int64)(m, l0, v81, l2)
				mBase = m.M
				if v101 < v98 {
					v111 = int32(-1)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v107 & int32(-17)
					v111 = v95
				}
			} else {
				v111 = int32(-1)
			}
			if v71 == int32(0) {
				v116 = l0 + int32(72)
				for {
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
					v120 = int32(0)
					v122 = base.AtomicRmwCmpxchg32(m, v116, v120, v119, v120)
					if v119 != v122 {
						continue
					} else {
						break
					}
					break
				}
				if v119&int32(1073741824) != 0 {
					F___wasilibc_futex_wake_wasix(m, v116, int32(1))
					mBase = m.M
				} else {
				}
			} else {
			}
			return v111
		}
	}
}
func F_fdatasync(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	v2 = m.Wasi_snapshot_preview1.Fd_datasync(m, l0)
	mBase = m.M
	v4 = v2 & int32(65535)
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = m.G1
		if v4 == int32(76) {
			v13 = int32(8)
		} else {
			v13 = v4
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v13
		return int32(-1)
	}
}
func F_fgetc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if int32(0) <= v4 {
		if v4 == int32(0) {
			v33 = base.AtomicRmwCmpxchg32(m, l0, int32(72), int32(0), int32(1073741823))
			if v33 != 0 {
				v38 = m.G1
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				if v42 == v43&int32(-1073741825) {
				} else {
					v50 = l0 + int32(72)
					v51 = int32(0)
					v53 = base.AtomicRmwCmpxchg32(m, v50, v51, v51, v42)
					if v53 == v51 {
					} else {
						v56 = int32(0)
						v58 = v42 | int32(1073741824)
						v60 = base.AtomicRmwCmpxchg32(m, v50, v56, v56, v58)
						if v60 == v56 {
						} else {
							v63 = v60
							for {
								if v63&int32(1073741824) != 0 {
									v75 = v63
									F___wait(m, v50, int32(0), v75)
									mBase = m.M
								} else {
									v71 = v63 | int32(1073741824)
									v73 = base.AtomicRmwCmpxchg32(m, v50, int32(0), v63, v71)
									if v73 != v63 {
									} else {
										v75 = v71
										F___wait(m, v50, int32(0), v75)
										mBase = m.M
									}
								}
								v79 = int32(0)
								v81 = base.AtomicRmwCmpxchg32(m, v50, v79, v79, v58)
								if v81 != 0 {
									v63 = v81
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			} else {
			}
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v93 != v94 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v93 + int32(1)
				v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
				v102 = v99
				v104 = l0 + int32(72)
				for {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
					v109 = int32(0)
					v111 = base.AtomicRmwCmpxchg32(m, v104, v109, v108, v109)
					if v108 != v111 {
						continue
					} else {
						break
					}
					break
				}
				if v108&int32(1073741824) != 0 {
					F___wasilibc_futex_wake_wasix(m, v104, int32(1))
					mBase = m.M
				} else {
				}
				return v102
			} else {
				v100 = F___uflow(m, l0)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int32(0)
				} else {
					v102 = v100
					v104 = l0 + int32(72)
					for {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
						v109 = int32(0)
						v111 = base.AtomicRmwCmpxchg32(m, v104, v109, v108, v109)
						if v108 != v111 {
							continue
						} else {
							break
						}
						break
					}
					if v108&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, v104, int32(1))
						mBase = m.M
					} else {
					}
					return v102
				}
			}
		} else {
			v9 = m.G1
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(4))), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
			if v13 != v4&int32(1073741823) {
				v33 = base.AtomicRmwCmpxchg32(m, l0, int32(72), int32(0), int32(1073741823))
				if v33 != 0 {
					v38 = m.G1
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
					if v42 == v43&int32(-1073741825) {
					} else {
						v50 = l0 + int32(72)
						v51 = int32(0)
						v53 = base.AtomicRmwCmpxchg32(m, v50, v51, v51, v42)
						if v53 == v51 {
						} else {
							v56 = int32(0)
							v58 = v42 | int32(1073741824)
							v60 = base.AtomicRmwCmpxchg32(m, v50, v56, v56, v58)
							if v60 == v56 {
							} else {
								v63 = v60
								for {
									if v63&int32(1073741824) != 0 {
										v75 = v63
										F___wait(m, v50, int32(0), v75)
										mBase = m.M
									} else {
										v71 = v63 | int32(1073741824)
										v73 = base.AtomicRmwCmpxchg32(m, v50, int32(0), v63, v71)
										if v73 != v63 {
										} else {
											v75 = v71
											F___wait(m, v50, int32(0), v75)
											mBase = m.M
										}
									}
									v79 = int32(0)
									v81 = base.AtomicRmwCmpxchg32(m, v50, v79, v79, v58)
									if v81 != 0 {
										v63 = v81
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				} else {
				}
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v93 != v94 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v93 + int32(1)
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
					v102 = v99
					v104 = l0 + int32(72)
					for {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
						v109 = int32(0)
						v111 = base.AtomicRmwCmpxchg32(m, v104, v109, v108, v109)
						if v108 != v111 {
							continue
						} else {
							break
						}
						break
					}
					if v108&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, v104, int32(1))
						mBase = m.M
					} else {
					}
					return v102
				} else {
					v100 = F___uflow(m, l0)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						v102 = v100
						v104 = l0 + int32(72)
						for {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
							v109 = int32(0)
							v111 = base.AtomicRmwCmpxchg32(m, v104, v109, v108, v109)
							if v108 != v111 {
								continue
							} else {
								break
							}
							break
						}
						if v108&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v104, int32(1))
							mBase = m.M
						} else {
						}
						return v102
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v17 != v18 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17 + int32(1)
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
					return v23
				} else {
					v25 = F___uflow(m, l0)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						return v25
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v17 != v18 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17 + int32(1)
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			return v23
		} else {
			v25 = F___uflow(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				return v25
			}
		}
	}
}
func F_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v43 int64
	_ = v43
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v63 int64
	_ = v63
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	v13 = m.G0
	v15 = v13 - int32(4112)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997536, 0, 4)))
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4))))
	if base.Ui64(l3) < base.Ui64(v19) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = l3
	goto L3
L2:
	;
	v21 = v19
	goto L3
L3:
	;
	v22 = base.I32_wrap_i64(v21)
	v24 = F_my_malloc(m, v22, int32(0))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v29 = int32(0)
	v31 = F_my_seek(m, l2, int64(0), v29, v29)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v35 = v24
	goto L9
L8:
	;
	v35 = v15 + int32(16)
	goto L9
L9:
	;
	if v24 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	m.G0 = v15 + int32(4112)
	return v118
L11:
	;
	if v15+int32(16) != v35 {
		goto L31
	} else {
		goto L32
	}
L12:
	;
	v37 = v22
	goto L14
L13:
	;
	v37 = int32(4096)
	goto L14
L14:
	;
	v38 = base.I64_extend_i32_u(v37)
	if base.Ui64(v38) < base.Ui64(l3) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v43 = l3
	goto L18
L16:
	;
	v63 = l3
	goto L17
L17:
	;
	v72 = base.I32_wrap_i64(v63)
	v74 = F_my_read(m, l2, v35, v72, int32(4))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L25
	}
L18:
	;
	v53 = F_my_read(m, l2, v35, v37, int32(4))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v63 = v58
	goto L17
L20:
	;
	if v53 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v56 = F_my_write(m, l1, v35, v37, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	if v56 != 0 {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v58 = v43 - v38
	if base.Ui64(v38) < base.Ui64(v58) {
		v43 = v58
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	if v74 != 0 {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v77 = F_my_write(m, l1, v35, v72, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v77 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v79 = int32(0)
	if v35 == v15+int32(16) {
		v118 = v79
		goto L10
	} else {
		goto L29
	}
L29:
	;
	F_my_free(m, v35)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v118 = v79
	goto L10
L31:
	;
	F_my_free(m, v35)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v102 = m.G1
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(368))), 0, 4)))
	goto L35
L34:
	;
	goto L33
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l4
	F_mi_check_print_error(m, l0, int32(8696377), v15)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v118 = int32(1)
	goto L10
}
func F_filter_flush_bitmap_pages(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	v5 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	v6 = base.I64_rem_u_s(l1, v5)
	return base.B2i32(v6 == int64(0))
}
func F_find_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v210 int32
	_ = v210
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v235 int32
	_ = v235
	v8 = int32(0)
	v13, v13__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v8
	if l2 == v8 {
		v53 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v60 = l1 - v53 + l2
	if v60 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v30 = l1
	goto L3
L3:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(1)+v36)), 0, 1))))
	if v38&int32(8) == int32(0) {
		v53 = v30
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v53 = v44
	goto L1
L5:
	;
	v44 = v30 + int32(1)
	if base.Ui32(v44) < base.Ui32(l2+l1) {
		v30 = v44
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v77 = v53 - v75 + v60
	if v77 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v63 = base.B2i32(v61 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v63)
	if v63 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v72)
	v75 = v53
	goto L7
L11:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v67 != int32(43) {
		v75 = v53
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v75 = v53 + int32(1)
	goto L7
L14:
	;
	goto L13
L15:
	;
	v122 = v75 - v115 + v77
	if v122 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	v115 = v75
	goto L15
L17:
	;
	goto L18
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v92 = v75
	goto L19
L19:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(1)+v98)), 0, 1))))
	if v100&int32(8) == int32(0) {
		v115 = v92
		goto L15
	} else {
		goto L21
	}
L20:
	;
	v115 = v106
	goto L15
L21:
	;
	v106 = v92 + int32(1)
	if base.Ui32(v106) < base.Ui32(v75+v77) {
		v92 = v106
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	return v235
L24:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v210 | int32(4)
	v214, v214__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l3, int32(16), v214, v214__h)
	base.Simd_p_v128_store(m, l3, int32(0), v13, v13__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(-1)
	v235 = int32(1)
	goto L23
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v133 = v131 + int32(1)
	v143 = int32(0)
	v144 = v122
	goto L29
L28:
	;
	if v177&int32(255) != 0 {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v148 = v144 + (v115 - int32(2))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(1))), 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v151)), 0, 1))))
	if v153&int32(20) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v177 = v173
	v178 = int32(0)
	goto L28
L31:
	;
	v175 = v144 - int32(1)
	if v175 != 0 {
		v143 = v173
		v144 = v175
		goto L29
	} else {
		goto L41
	}
L32:
	;
	if v153&int32(8) != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	v177 = v143
	v178 = v144
	goto L28
L35:
	;
	v173 = v143
	goto L31
L36:
	;
	goto L37
L37:
	;
	v160 = int32(1)
	if v144 == v160 {
		v173 = v160
		goto L31
	} else {
		goto L38
	}
L38:
	;
	if v151 != int32(84) {
		v173 = v160
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v165)), 0, 1))))
	if v167&int32(4) == int32(0) {
		v173 = v160
		goto L31
	} else {
		goto L40
	}
L40:
	;
	goto L34
L41:
	;
	goto L30
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v181 | int32(1)
	goto L44
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v178
	if v178 == int32(0) {
		goto L24
	} else {
		goto L45
	}
L45:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v192)), 1, 1))))
	if v194&int32(4) != 0 {
		v235 = int32(0)
		goto L23
	} else {
		goto L46
	}
L46:
	;
	goto L24
}
func F_find_type_eol(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v222 int32
	_ = v222
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v489 int32
	_ = v489
	v5 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v19 == v5 {
		v489 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v489
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 == int32(0) {
		v489 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = l2 & int32(1)
	v29 = l2 & int32(8)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v30) < base.Ui32(l3) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v466
	v489 = v462 + int32(1)
	goto L1
L5:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v450 == l3 {
		v489 = v5
		goto L1
	} else {
		goto L89
	}
L6:
	;
	v405 = v22 + int32(4)
	v408 = v23
	v410 = v5
	goto L83
L7:
	;
	if v390 != 0 {
		v437 = v389
		v438 = v390
		v441 = v393
		goto L5
	} else {
		goto L82
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519884, 0, 4)))
	v39 = v23
	v40 = v5
	v41 = v5
	v44 = v5
	v48 = v5
	goto L11
L9:
	;
	goto L10
L10:
	;
	if v29 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L11:
	;
	if v29 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v389 = v269
	v390 = v270
	v393 = v273
	goto L7
L13:
	;
	if v163 != 0 {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	v154 = v135
	v163 = v152
	goto L13
L15:
	;
	v135 = l3
	v138 = v39 + (l3 - v30)
	goto L14
L16:
	;
	v55 = v30
	v58 = v39
	goto L19
L17:
	;
	goto L18
L18:
	;
	v87 = v30
	v90 = v39
	goto L24
L19:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	switch v72 - int32(44) {
	case 0, 17:
		v135 = v55
		v138 = v58
		goto L14
	default:
		goto L21
	}
L21:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v72)), 0, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v77)), 0, 1))))
	if v76 != v79 {
		v154 = v55
		v163 = v77
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v81 = int32(1)
	v84 = v55 + v81
	if v84 != l3 {
		v55 = v84
		v58 = v58 + v81
		goto L19
	} else {
		goto L23
	}
L23:
	;
	goto L15
L24:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v104)), 0, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v107)), 0, 1))))
	if v106 != v109 {
		v154 = v87
		v163 = v107
		goto L13
	} else {
		goto L26
	}
L25:
	;
	goto L15
L26:
	;
	v111 = int32(1)
	v114 = v87 + v111
	if v114 != l3 {
		v87 = v114
		v90 = v90 + v111
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v283 = v48 + int32(1)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v283<<(uint(int32(2))%32))), 0, 4)))
	if v287 != 0 {
		v39 = v287
		v40 = v269
		v41 = v270
		v44 = v273
		v48 = v283
		goto L11
	} else {
		goto L54
	}
L29:
	;
	if v163 != 0 {
		goto L50
	} else {
		goto L51
	}
L30:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	switch v239 - int32(44) {
	case 0, 17:
		v269 = v40
		v270 = v41
		v273 = v44
		goto L28
	default:
		v243 = v222
		goto L29
	}
L31:
	;
	if base.Ui32(v154) < base.Ui32(l3) {
		v269 = v40
		v270 = v41
		v273 = v44
		goto L28
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if base.Ui32(l3) <= base.Ui32(v154) {
		v204 = v154
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if v29 != 0 {
		v222 = v154
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v243 = v154
	goto L29
L36:
	;
	v462 = v48
	v466 = v204
	goto L4
L37:
	;
	v175 = v154
	v178 = l3 - v154
	goto L38
L38:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v192 != int32(32) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v462 = v48
	v466 = l3
	goto L4
L40:
	;
	if v29 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	v199 = int32(1)
	v202 = v178 - v199
	if v202 != 0 {
		v175 = v175 + v199
		v178 = v202
		goto L38
	} else {
		goto L49
	}
L43:
	;
	if base.Ui32(v175) < base.Ui32(l3) {
		v269 = v40
		v270 = v41
		v273 = v44
		goto L28
	} else {
		goto L48
	}
L44:
	;
	switch v192 - int32(44) {
	case 0, 17:
		v204 = v175
		goto L36
	default:
		goto L43
	}
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(l3) <= base.Ui32(v175) {
		v243 = v175
		goto L29
	} else {
		goto L47
	}
L47:
	;
	v269 = v40
	v270 = v41
	v273 = v44
	goto L28
L48:
	;
	v222 = v175
	goto L30
L49:
	;
	goto L39
L50:
	;
	v261 = v27
	goto L52
L51:
	;
	v261 = int32(0)
	goto L52
L52:
	;
	if v261 != 0 {
		v269 = v40
		v270 = v41
		v273 = v44
		goto L28
	} else {
		goto L53
	}
L53:
	;
	v269 = v48
	v270 = v41 + int32(1)
	v273 = v243
	goto L28
L54:
	;
	goto L12
L55:
	;
	if v27 == int32(0) {
		goto L6
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if v27 != 0 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v295 = v22 + int32(4)
	v298 = v23
	v299 = v5
	goto L59
L59:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	if v312 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v489 = v5
	goto L1
L61:
	;
	v462 = v299
	v466 = v30
	goto L4
L62:
	;
	goto L63
L63:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	if v317 != 0 {
		v295 = v295 + int32(4)
		v298 = v317
		v299 = v299 + int32(1)
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L60
L65:
	;
	v323 = v22 + int32(4)
	v326 = v23
	v327 = v5
	goto L68
L66:
	;
	goto L67
L67:
	;
	v351 = v22 + int32(4)
	v354 = v23
	v355 = v5
	v356 = v5
	v358 = v5
	v359 = v5
	goto L74
L68:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	if v340 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v489 = v5
	goto L1
L70:
	;
	v462 = v327
	v466 = v30
	goto L4
L71:
	;
	goto L72
L72:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	if v345 != 0 {
		v323 = v323 + int32(4)
		v326 = v345
		v327 = v327 + int32(1)
		goto L68
	} else {
		goto L73
	}
L73:
	;
	goto L69
L74:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	if v368 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v389 = v376
	v390 = v377
	v393 = v378
	goto L7
L76:
	;
	v462 = v358
	v466 = v30
	goto L4
L77:
	;
	goto L78
L78:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	switch v371 - int32(44) {
	case 0, 17:
		v376 = v355
		v377 = v356
		v378 = v359
		goto L79
	default:
		goto L80
	}
L79:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	if v381 != 0 {
		v351 = v351 + int32(4)
		v354 = v381
		v355 = v376
		v356 = v377
		v358 = v358 + int32(1)
		v359 = v378
		goto L74
	} else {
		goto L81
	}
L80:
	;
	v376 = v358
	v377 = v356 + int32(1)
	v378 = v30
	goto L79
L81:
	;
	goto L75
L82:
	;
	v489 = v5
	goto L1
L83:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if v422 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v437 = v426 - int32(1)
	v438 = v426
	v441 = v30
	goto L5
L85:
	;
	v462 = v410
	v466 = v30
	goto L4
L86:
	;
	goto L87
L87:
	;
	v426 = v410 + int32(1)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	if v427 != 0 {
		v405 = v405 + int32(4)
		v408 = v427
		v410 = v426
		goto L83
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	v452 = int32(-1)
	if l2&int32(1) != 0 {
		v489 = v452
		goto L1
	} else {
		goto L90
	}
L90:
	;
	if v438 != int32(1) {
		v489 = v452
		goto L1
	} else {
		goto L91
	}
L91:
	;
	v462 = v437
	v466 = v441
	goto L4
}
func F_flush_cached_blocks_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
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
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	v15 = l0 + int32(108)
	v16 = F___pthread_mutex_unlock(m, v15)
	mBase = m.M
	F_my_qsort(m, l2, (l3-l2)>>(uint(int32(2))%32), int32(4), int32(785))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v26 = F___pthread_mutex_lock(m, v15)
	mBase = m.M
	if l2 == l3 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	v30 = m.G1
	v33 = l2
	v41 = int32(0)
	goto L6
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	if v45&int32(512) != 0 {
		v122 = v45
		v125 = v41
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return v125
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v122 & int32(-17)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	if v129 != 0 {
		goto L24
	} else {
		goto L25
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v45 | int32(256)
	v51 = F___pthread_mutex_unlock(m, v15)
	mBase = m.M
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 8)))
	v62 = F_my_pwrite(m, l1, v52+v53, v55-v52, v58+base.I64_extend_i32_u(v52), int32(36))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v64 = F___pthread_mutex_lock(m, v15)
	mBase = m.M
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v65 + int64(1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	if v62 == int32(0) {
		v77 = v69
		v79 = v41
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v77 & int32(-257)
	v84 = v44 + int32(8)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v86 != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v73 = v69 | int32(1)
	if v41 != 0 {
		v77 = v73
		v79 = v41
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v74 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v76 = v74
	goto L16
L15:
	;
	v76 = int32(-1)
	goto L16
L16:
	;
	v77 = v73
	v79 = v76
	goto L11
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = v85
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v90 = v88
	goto L19
L18:
	;
	v90 = int32(0)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v99 = v92 + (v93-int32(1))&l1<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v101
	if v101 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v84
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v44
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	if v105&int32(32) == int32(0) {
		v122 = v105
		v125 = v79
		goto L8
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v105 & int32(-33)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v114 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v113 - v114
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v117 - v114
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	v122 = v121
	v125 = v79
	goto L8
L24:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 84, 4)))
	v136 = v130
	goto L27
L25:
	;
	goto L26
L26:
	;
	switch l4 {
	case 0, 3:
		goto L41
	default:
		goto L42
	}
L27:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 84, 4)))
	v145 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 84, 4))) = v145
	v148 = v136 + int32(4)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v150 == v145 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = int32(0)
	goto L26
L29:
	;
	if v136 != v129 {
		v136 = v144
		goto L27
	} else {
		goto L39
	}
L30:
	;
	v154 = F___private_cond_signal(m, v148, int32(1))
	mBase = m.M
	goto L29
L31:
	;
	goto L32
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4)))
	if v155 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v157 = v136 + int32(12)
	goto L36
L34:
	;
	goto L35
L35:
	;
	goto L29
L36:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v164 = base.AtomicRmwCmpxchg32(m, v157, int32(0), v160, v160+int32(1))
	if v160 != v164 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	F___wasilibc_futex_wake_wasix(m, v157, int32(1))
	mBase = m.M
	goto L35
L38:
	;
	goto L37
L39:
	;
	goto L28
L40:
	;
	v320 = v33 + int32(4)
	if v320 != l3 {
		v33 = v320
		v41 = v125
		goto L6
	} else {
		goto L77
	}
L41:
	;
	F_unreg_request_1(m, l0, v44, int32(1))
	mBase = m.M
	goto L40
L42:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 2))))
	if v190&int32(644) != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	if v196 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L40
L45:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v197 | int32(8)
	v201 = F__my_thread_var(m)
	mBase = m.M
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 24, 4)))
	if v203 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	F_unreg_request_1(m, l0, v44, int32(0))
	mBase = m.M
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	if v235&int32(128) != 0 {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	v207 = v201 + int32(4)
	goto L51
L49:
	;
	goto L50
L50:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4))) = v224 & int32(-9)
	goto L47
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 4))) = v207
	v214 = F_pthread_cond_wait(m, v207, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 64, 4))) = int32(0)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 24, 4)))
	if v218 != 0 {
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	goto L52
L54:
	;
	goto L44
L55:
	;
	if v235&int32(1) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v44 == v242 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	if v263 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(0)
	goto L58
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v246
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v44 == v250 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v252
	goto L65
L64:
	;
	goto L65
L65:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v254 != v44 {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v256
	goto L59
L67:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v266 - int32(1)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v270 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4))) = v270
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v274 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4))) = v273
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v277 = v276
	goto L72
L71:
	;
	v277 = v270
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v277
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	F_unlink_hash_1(m, l0, v279)
	mBase = m.M
	v281 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = v281
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 8))) = int64(0)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v44
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v290 + int32(1)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	if v294 == v281 {
		goto L54
	} else {
		goto L73
	}
L73:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 84, 4)))
	v300 = v297
	goto L74
L74:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 84, 4))) = int32(0)
	v308 = F_pthread_cond_signal(m, v300+int32(4))
	mBase = m.M
	if v300 != v294 {
		v300 = v303
		goto L74
	} else {
		goto L76
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = int32(0)
	goto L54
L76:
	;
	goto L75
L77:
	;
	goto L7
}
func F_flush_pending(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5820, 4)))
	if v7 == int32(16) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		v11 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v10 + v11
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5816, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v14)), 0, 1))) = uint8(v16)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v18 + v11
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v22)), 0, 1))) = uint8(v24)
		v26 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5816, 2))) = uint16(v26)
		v45 = v26
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5820, 4))) = v45
	} else {
		if v7 < int32(8) {
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v31 + int32(1)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5816, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v35)), 0, 1))) = uint8(v37)
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5817, 1))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5816, 2))) = uint16(v39)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5820, 4)))
			v45 = v41 - int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5820, 4))) = v45
		}
	}
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v48) < base.Ui32(v49) {
		v51 = v48
	} else {
		v51 = v49
	}
	if v51 == int32(0) {
	} else {
		if v51 != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
			base.MemoryCopy(m, v54, v55, v51)
		} else {
		}
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v57 + v51
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v60 + v51
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63 + v51
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v66 - v51
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v69 - v51
		if v69 != v51 {
		} else {
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v73
		}
	}
	return
}
func F_free_charsets(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4))) = int32(0)
	F_my_hash_free(m, int32(18933504))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		F_my_hash_free(m, int32(18933568))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	}
}
