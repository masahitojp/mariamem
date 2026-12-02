package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z11current_trxv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	if v9 == int32(0) {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		if v16 != int32(-1) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v19<<(uint(int32(5))%32))), 7552, 4)))
			v27 = v23
		} else {
			v27 = int32(0)
		}
		return v27
	}
}
func F__Z11lock_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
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
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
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
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v411 int32
	_ = v411
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v447 int32
	_ = v447
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if l1 == v5 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v447
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v34 != 0 {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v31 = v19
	v32 = v29
	v33 = v30
	goto L2
L4:
	;
	v29 = l0 + int32(48)
	goto L3
L5:
	;
	if v19 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v23 = l0 + int32(48)
	if v19 != 0 {
		v29 = v23
		goto L3
	} else {
		goto L9
	}
L8:
	;
	v447 = v5
	goto L1
L9:
	;
	v24 = int32(0)
	v31 = v24
	v32 = v23
	v33 = v24
	goto L2
L10:
	;
	if l3&int32(131072) != 0 {
		goto L129
	} else {
		goto L130
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v411
	goto L10
L12:
	;
	if l1 == int32(0) {
		v148 = v31
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v214 = int32(1)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v218 = F_alloc_root(m, v215, l2<<(uint(int32(2))%32))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L36
	} else {
		goto L69
	}
L15:
	;
	if v148 == int32(0) {
		goto L10
	} else {
		goto L48
	}
L16:
	;
	if l1 == v33 {
		v148 = v31
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v42 = l1
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 180, 4)))
	if v51 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	v148 = v143
	goto L15
L20:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v138 != v33 {
		goto L44
	} else {
		goto L45
	}
L21:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 244, 4)))
	if v52 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 224, 4)))
	if v53 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 148, 4)))
	if v54 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4)))
	if v57 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 376, 8))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v60 < int32(2) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v115 != 0 {
		goto L39
	} else {
		goto L40
	}
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 556, 4)))
	if v63 < int32(7) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v66 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 148, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v73 = v66
	goto L30
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v70 != v84 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L26
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	if v101 != 0 {
		v73 = v101
		goto L30
	} else {
		goto L38
	}
L33:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 376, 8)))
	if v86 == int64(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 376, 8)))
	if v89 == v86 {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v91
	F_my_error(m, int32(1442), int32(0), v16)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	v447 = int32(1)
	goto L1
L38:
	;
	goto L31
L39:
	;
	v119 = v115 + int32(4)
	goto L41
L40:
	;
	v119 = int32(0)
	goto L41
L41:
	;
	v120 = F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST(m, l0, v119, v42)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	if v120 == int32(0) {
		goto L20
	} else {
		goto L43
	}
L43:
	;
	v447 = int32(1)
	goto L1
L44:
	;
	v141 = v138
	goto L46
L45:
	;
	v141 = int32(0)
	goto L46
L46:
	;
	if v141 != 0 {
		v42 = v138
		goto L18
	} else {
		goto L47
	}
L47:
	;
	goto L19
L48:
	;
	v159 = int32(3)
	if v33 == int32(0) {
		v411 = v159
		goto L11
	} else {
		goto L49
	}
L49:
	;
	v166 = v33
	goto L50
L50:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 180, 4)))
	if v175 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v191 = v33
	goto L59
L52:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v185 != 0 {
		v166 = v185
		goto L50
	} else {
		goto L58
	}
L53:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 244, 4)))
	if v176 != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 224, 4)))
	if v177 != 0 {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 148, 4)))
	if v178 == int32(0) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 4)))
	if v181 != 0 {
		goto L52
	} else {
		goto L57
	}
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 376, 8))) = int64(0)
	goto L52
L58:
	;
	goto L51
L59:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 180, 4)))
	if v199 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v411 = v159
	goto L11
L61:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	if v213 != 0 {
		v191 = v213
		goto L59
	} else {
		goto L68
	}
L62:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 244, 4)))
	if v200 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 224, 4)))
	if v201 != 0 {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 148, 4)))
	if v202 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 64, 4)))
	if v205 != 0 {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 340, 4)))
	v210 = m.T0[v209].(func(*base.Module, int32, int32) int32)(m, v206, int32(46))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L36
	} else {
		goto L67
	}
L67:
	;
	goto L61
L68:
	;
	goto L60
L69:
	;
	if v218 == int32(0) {
		v447 = v214
		goto L1
	} else {
		goto L70
	}
L70:
	;
	if l1 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v225 = int32(0)
	v227 = l1
	v230 = v218
	goto L74
L72:
	;
	v263 = v218
	goto L73
L73:
	;
	v272 = F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m, l0, v218, (v263-v218)>>(uint(int32(2))%32), l3)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L36
	} else {
		goto L84
	}
L74:
	;
	v237 = base.B2i32(v227 == v33) | v225
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 180, 4)))
	if v238 != 0 {
		v254 = v230
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v263 = v254
	goto L73
L76:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	if v255 != 0 {
		v225 = v237
		v227 = v255
		v230 = v254
		goto L74
	} else {
		goto L83
	}
L77:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 244, 4)))
	if v239 != 0 {
		v254 = v230
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 224, 4)))
	if v240 != 0 {
		v254 = v230
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 148, 4)))
	if v241 == int32(0) {
		v254 = v230
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 64, 4)))
	if v244 != 0 {
		v254 = v230
		goto L76
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = v241
	v247 = v230 + int32(4)
	if v237&int32(1) != 0 {
		v254 = v247
		goto L76
	} else {
		goto L82
	}
L82:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 148, 4)))
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 376, 8))) = v251
	v254 = v247
	goto L76
L83:
	;
	goto L75
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v272
	if v272 == int32(0) {
		v447 = v214
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 16, 4)))
	if v278 == int32(0) {
		goto L10
	} else {
		goto L86
	}
L86:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 4, 4)))
	switch v281 - int32(32) {
	case 0, 17:
		goto L10
	default:
		goto L87
	}
L87:
	;
	if l1 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	if v33 != 0 {
		goto L107
	} else {
		goto L108
	}
L89:
	;
	if l1 == v33 {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v291 = l1
	goto L91
L91:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 180, 4)))
	if v300 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L88
L93:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	if v322 == int32(0) {
		goto L88
	} else {
		goto L105
	}
L94:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 244, 4)))
	if v301 != 0 {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 224, 4)))
	if v302 != 0 {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 148, 4)))
	if v303 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 64, 4)))
	if v306 != 0 {
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v307 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v311 = v307 + int32(4)
	goto L101
L100:
	;
	v311 = int32(0)
	goto L101
L101:
	;
	v312 = F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST(m, l0, v311, v291)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L36
	} else {
		goto L102
	}
L102:
	;
	if v312 == int32(0) {
		goto L93
	} else {
		goto L103
	}
L103:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v317 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, l0, v316)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L36
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
	v447 = v214
	goto L1
L105:
	;
	if v322 != v33 {
		v291 = v322
		goto L91
	} else {
		goto L106
	}
L106:
	;
	goto L92
L107:
	;
	v344 = v33
	goto L110
L108:
	;
	goto L109
L109:
	;
	v411 = int32(2)
	goto L11
L110:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 180, 4)))
	if v352 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v365 = v33
	goto L119
L112:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v362 != 0 {
		v344 = v362
		goto L110
	} else {
		goto L118
	}
L113:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 244, 4)))
	if v353 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 224, 4)))
	if v354 != 0 {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 148, 4)))
	if v355 == int32(0) {
		goto L112
	} else {
		goto L116
	}
L116:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 64, 4)))
	if v358 != 0 {
		goto L112
	} else {
		goto L117
	}
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 376, 8))) = int64(0)
	goto L112
L118:
	;
	goto L111
L119:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 180, 4)))
	if v376 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L109
L121:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4)))
	if v390 != 0 {
		v365 = v390
		goto L119
	} else {
		goto L128
	}
L122:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 244, 4)))
	if v377 != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 224, 4)))
	if v378 != 0 {
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 148, 4)))
	if v379 == int32(0) {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 64, 4)))
	if v382 != 0 {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 340, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32, int32) int32)(m, v383, int32(46))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L36
	} else {
		goto L127
	}
L127:
	;
	goto L121
L128:
	;
	goto L120
L129:
	;
	v447 = int32(0)
	goto L1
L130:
	;
	goto L131
L131:
	;
	v435 = F__ZN3THD21decide_logging_formatEP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L36
	} else {
		goto L132
	}
L132:
	;
	v447 = base.B2i32(v435 != int32(0))
	goto L1
}
func F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int64
	_ = v54
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v18
	if l3&int32(2048) == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v26 = v25
	goto L3
L2:
	;
	v26 = int32(31536000)
	goto L3
L3:
	;
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v26
	if v16|v18 == v27 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v38 = base.B2i32(v35 != int32(0))
	goto L6
L5:
	;
	v38 = int32(1)
	goto L6
L6:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v39
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 42, 2))) = uint16(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v38)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v44 == v39 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v50 = l1 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547548, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v54, int64(32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = int32(1)
	goto L12
L8:
	;
	v170 = v44
	goto L9
L9:
	;
	m.G0 = v11 + int32(48)
	return v170
L10:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547188, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v150, int64(32))
	v154 = int32(0)
	if l0 == v154 {
		goto L44
	} else {
		goto L45
	}
L11:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v138 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L12:
	;
	v72 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, l0, l1, v11+int32(12))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 22, 1))))
	if v91&int32(32) != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	return int32(0)
L15:
	;
	if v72 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	if v76 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L13
L19:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v11+int32(20))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 772, 4))) = int32(0)
	v85 = F__ZN18Open_table_context24recover_from_failed_openEv(m, v11+int32(12))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	if v85 == int32(0) {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	goto L11
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 344, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(8781794)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v95
	F_my_error(m, int32(1347), int32(0), v11)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 556, 4))) = l2
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 648, 8))) = v106
	base.Simd_p_fx312(m, l1, v89)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v120 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L11
L27:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v121 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 552, 4))) = l2
	if l2 == int32(0) {
		v147 = v89
		goto L10
	} else {
		goto L35
	}
L30:
	;
	v125 = v121 + int32(4)
	goto L32
L31:
	;
	v125 = int32(0)
	goto L32
L32:
	;
	v126 = F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST(m, l0, v125, l1)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	if v126 != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v147 = v89
	goto L10
L35:
	;
	v132 = F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m, l0, v50, int32(1), l3)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L14
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v132
	if v132 != 0 {
		v147 = v89
		goto L10
	} else {
		goto L37
	}
L37:
	;
	goto L11
L38:
	;
	v141 = F__Z19trans_rollback_stmtP3THD(m, l0)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L14
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v143 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L14
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v147 = int32(0)
	goto L10
L43:
	;
	v170 = v147
	goto L9
L44:
	;
	v160 = F__current_thd(m)
	mBase = m.M
	v161 = v160
	goto L46
L45:
	;
	v161 = l0
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 7168, 4))) = int32(0)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 7164, 4))) = v154
	goto L43
}
func F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
	if l1 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v10 == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
			return int32(0)
		} else {
			if v10 == l0+int32(40) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
				return int32(0)
			} else {
				F_my_free(m, v10)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
					return int32(0)
				}
			}
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l4)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v30 = l3 + base.B2i32(v26 == int32(0))
			if base.Ui32(v30) <= base.Ui32(int32(8)) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v35 = l0 + int32(40)
				if v33 == v35 {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
					v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						if v63 == int32(0) {
							v68 = v30 - int32(1)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69)), 0, 1))) = uint8(v71)
							v73 = v68
						} else {
							v73 = v30
						}
						if v73 == int32(0) {
						} else {
							if v73 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								base.MemoryCopy(m, v78, l2, v73)
							}
						}
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
						v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l4)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							if v82 == int32(4) {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v86 + int32(20)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
							return int32(0)
						}
					}
				} else {
					if v33 != 0 {
						F_my_free(m, v33)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v35
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
							v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								if v63 == int32(0) {
									v68 = v30 - int32(1)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v71 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69)), 0, 1))) = uint8(v71)
									v73 = v68
								} else {
									v73 = v30
								}
								if v73 == int32(0) {
								} else {
									if v73 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										base.MemoryCopy(m, v78, l2, v73)
									}
								}
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
								v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l4)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									if v82 == int32(4) {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v86 + int32(20)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
									return int32(0)
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v35
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
						v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							if v63 == int32(0) {
								v68 = v30 - int32(1)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69)), 0, 1))) = uint8(v71)
								v73 = v68
							} else {
								v73 = v30
							}
							if v73 == int32(0) {
							} else {
								if v73 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									base.MemoryCopy(m, v78, l2, v73)
								}
							}
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
							v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l4)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								if v82 == int32(4) {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v86 + int32(20)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
								return int32(0)
							}
						}
					}
				}
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v40 == v30 {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
					v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						if v63 == int32(0) {
							v68 = v30 - int32(1)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69)), 0, 1))) = uint8(v71)
							v73 = v68
						} else {
							v73 = v30
						}
						if v73 == int32(0) {
						} else {
							if v73 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								base.MemoryCopy(m, v78, l2, v73)
							}
						}
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
						v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l4)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							if v82 == int32(4) {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v86 + int32(20)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
							return int32(0)
						}
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v42 == l0+int32(40) {
						v46 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v46
						v49 = v46
					} else {
						v49 = v42
					}
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412724, 0, 4)))
					v53 = F_my_realloc(m, v49, v30, int32(69712))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v53
						if v53 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4)))
							v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								if v63 == int32(0) {
									v68 = v30 - int32(1)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v71 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69)), 0, 1))) = uint8(v71)
									v73 = v68
								} else {
									v73 = v30
								}
								if v73 == int32(0) {
								} else {
									if v73 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										base.MemoryCopy(m, v78, l2, v73)
									}
								}
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 52, 4)))
								v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l4)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									if v82 == int32(4) {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v86 + int32(20)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
									return int32(0)
								}
							}
						} else {
							return int32(1)
						}
					}
				}
			}
		}
	}
}
