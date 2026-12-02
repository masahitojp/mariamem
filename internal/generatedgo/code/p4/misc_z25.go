package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	v14 = m.G0
	v16 = v14 - int32(608)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 604, 4))) = int32(0)
	v20 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v20)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v33 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v23, v24, v16, int32(base.Ui32(v25)>>(uint(int32(20))%32))&int32(1023), int32(-1), v16+int32(604))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 604, 4)))
	if v420 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L2:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(168))), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(16))), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+int32(28))), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m, v395, v401, v402)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L3
	} else {
		goto L96
	}
L3:
	;
	return int32(0)
L4:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 2))))
	if v37&int32(16384) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v390 = v40
	goto L2
L6:
	;
	goto L7
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 168, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8)))
	if v43 == int64(-1) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v115 != v119 {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v112 != v113 {
		v390 = v110
		goto L2
	} else {
		goto L18
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = v46
	goto L9
L11:
	;
	goto L12
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(54))), 0, 2))))
	v51 = int32(8)
	if base.Ui32((v50<<(uint(v51)%32)|int32(base.Ui32(v50)>>(uint(v51)%32)))&int32(65535)) < base.Ui32(int32(2)) {
		v110 = v47
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
	v63 = int32(8)
	v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
	if int32(0) <= v70 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v73 = int32(-125)
	goto L16
L15:
	;
	v73 = int32(-120)
	goto L16
L16:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(46))), 0, 2))))
	v78 = int32(8)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 2))))
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4)+v88<<(uint(int32(1))%32))), 0, 2))))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
	v106 = base.I32_div_u_s(v100*(v101&int32(63)), int32(100))
	if base.Ui32((v62<<(uint(v63)%32)|int32(base.Ui32(v62)>>(uint(v63)%32))+v73-(v77<<(uint(v78)%32)|int32(base.Ui32(v77)>>(uint(v78)%32))))&int32(65535)-(v92&int32(16383)+v37&int32(8191))) < base.Ui32(v106) {
		v110 = v47
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	v115 = v108
	v116 = v47
	goto L8
L18:
	;
	v115 = v112
	v116 = v110
	goto L8
L19:
	;
	v419 = int32(0)
	goto L1
L20:
	;
	v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 42, 1))))
	if int32(0) <= v355 {
		goto L82
	} else {
		goto L83
	}
L21:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(54))), 0, 2))))
	v124 = int32(8)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4)))
	v136 = (int32(base.Ui32(v131)>>(uint(int32(20))%32)) ^ v131) & int32(1023)
	if v136 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v162 != (v123<<(uint(v124)%32)|int32(base.Ui32(v123)>>(uint(v124)%32)))&int32(65535) {
		goto L20
	} else {
		goto L32
	}
L23:
	;
	v150 = int32(1)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 36, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v152&v150-int32(6))), 0, 1))))
	if v158&int32(16) != 0 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
	v149 = v137
	goto L23
L25:
	;
	goto L26
L26:
	;
	v138 = int32(1)
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 1))))
	if v139&int32(64) == int32(0) {
		v162 = v138
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 64, 4)))
	if v145 == int32(0) {
		v162 = v138
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v149 = v144
	goto L23
L29:
	;
	v161 = v150
	goto L31
L30:
	;
	v161 = int32(2)
	goto L31
L31:
	;
	v162 = v161
	goto L22
L32:
	;
	if v136 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 42, 1))))
	if int32(0) <= v213 {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 1))))
	if v167&int32(64) == int32(0) {
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v179 = v116
	goto L39
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 64, 4)))
	if v173 == int32(0) {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 60, 4)))
	if v189 == int32(0) {
		goto L33
	} else {
		goto L41
	}
L40:
	;
	goto L20
L41:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 37, 1))))
	if v192&int32(2) == int32(0) {
		v179 = v189
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v216 = int32(101)
	goto L45
L44:
	;
	v216 = int32(99)
	goto L45
L45:
	;
	v217 = v118 + v216
	v218 = int32(0)
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217-int32(2))), 0, 2))))
	v227 = int32(8)
	v233 = (v226<<(uint(v227)%32) | int32(base.Ui32(v226)>>(uint(v227)%32))) & int32(65535)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v239 = (v218 - v237) & v217
	v240 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 42, 1))))
	if v240 < v218 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	if v269 == int32(0) {
		v419 = int32(37)
		goto L1
	} else {
		goto L56
	}
L47:
	;
	goto L46
L48:
	;
	if v226 == int32(0) {
		v269 = v218
		goto L47
	} else {
		goto L51
	}
L49:
	;
	v250 = v233
	v251 = int32(116)
	goto L50
L50:
	;
	if base.Ui32(v250) < base.Ui32(v251) {
		v269 = v218
		goto L47
	} else {
		goto L52
	}
L51:
	;
	v250 = (v237 - int32(1)) & (v217 + v233)
	v251 = int32(112)
	goto L50
L52:
	;
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(40))), 0, 2))))
	v258 = int32(8)
	if base.Ui32(v250) <= base.Ui32((v257<<(uint(v258)%32)|int32(base.Ui32(v257)>>(uint(v258)%32)))&int32(65535)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v266 = v250 + v239
	goto L55
L54:
	;
	v266 = int32(0)
	goto L55
L55:
	;
	v269 = v266
	goto L47
L56:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 36, 4)))
	v276 = v274 & int32(1)
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v276-int32(6))), 0, 1))))
	if v280&int32(16) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4)))
	if v307 != 0 {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	if v136 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if l1 != 0 {
		goto L57
	} else {
		goto L67
	}
L60:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 1))))
	if v285&int32(64) == int32(0) {
		goto L59
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if v269 == v23 {
		goto L20
	} else {
		goto L65
	}
L63:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 64, 4)))
	if v290 == int32(0) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v276-int32(6))), 0, 1))))
	if v297&int32(240) != int32(16) {
		goto L20
	} else {
		goto L66
	}
L66:
	;
	goto L59
L67:
	;
	F__Z18lock_update_deletePK11buf_block_tPKh(m, v22, v23)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	goto L57
L69:
	;
	v308 = v22 + int32(172)
	goto L71
L70:
	;
	v308 = int32(0)
	goto L71
L71:
	;
	F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m, v22, v308, v116, int32(0), l2)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L3
	} else {
		goto L72
	}
L72:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4)))
	if (int32(base.Ui32(v312)>>(uint(int32(20))%32))^v312)&int32(1023) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v22
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
	v334 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 42, 1))))
	if int32(0) <= v334 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 1))))
	if v320&int32(64) == int32(0) {
		goto L73
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	F__ZN12dict_index_t19clear_instant_alterEv(m, v116)
	mBase = m.M
	goto L73
L77:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 64, 4)))
	if v326 == int32(0) {
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v337 = int32(116)
	goto L81
L80:
	;
	v337 = int32(112)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v331 + v337
	goto L19
L82:
	;
	v358 = int32(-6)
	goto L84
L83:
	;
	v358 = int32(-5)
	goto L84
L84:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v358)), 0, 1))))
	if v360&int32(16) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l0, v33, l2)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L3
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if l1 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v365 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l0, l2)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L3
	} else {
		goto L89
	}
L89:
	;
	v419 = v365
	goto L1
L90:
	;
	F__Z18lock_update_deletePK11buf_block_tPKh(m, v22, v23)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L3
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m, l0)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L3
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l0, v33, l2)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	goto L19
L96:
	;
	v419 = int32(1000)
	goto L1
L97:
	;
	m.G0 = v16 + int32(608)
	return v419
L98:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	if v423 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v429 = v423
	goto L100
L100:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v420, v429)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L3
	} else {
		goto L102
	}
L101:
	;
	goto L97
L102:
	;
	if v439 != 0 {
		v429 = v439
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
}
func F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v327 int32
	_ = v327
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v772 int32
	_ = v772
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v985 int32
	_ = v985
	var v994 int32
	_ = v994
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1040 int32
	_ = v1040
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1092 int32
	_ = v1092
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1131 int32
	_ = v1131
	var v1143 int32
	_ = v1143
	v11 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v11
	v31 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))) = uint8(v31)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 2))))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v37 == int32(52) {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v26 + int32(16)
	return v1143
L2:
	;
	if v354 == int32(0) {
		v1143 = v1121
		goto L1
	} else {
		goto L270
	}
L3:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4)))
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(16))), 0, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112+int32(28))), 0, 4)))
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 12, 4)))
	F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m, v1109, v1115, v1116)
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L15
	} else {
		goto L269
	}
L4:
	;
	if v36 != 0 {
		v1121 = int32(1000)
		goto L2
	} else {
		goto L268
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v1092 = m.ExcPending
	if v1092 != 0 {
		goto L15
	} else {
		goto L267
	}
L6:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 172, 4)))
	if v370 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L7:
	;
	v244 = F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m, v33, int32(0), l4, v26+int32(12))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L15
	} else {
		goto L48
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
	if v41&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v206 = int32(0)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v206 <= v162 {
		goto L44
	} else {
		goto L45
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L15
	} else {
		goto L43
	}
L11:
	;
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	v164 = base.AtomicLoad32_16u(m, v34, int32(178))
	if v162 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L12:
	;
	v45 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v33, l4, int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	return int32(0)
L16:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	v150 = v45
	v156 = v49
	goto L11
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v65 = v51 + int32(16)
	v66 = v11
	v67 = v50
	goto L20
L18:
	;
	v119 = v11
	goto L19
L19:
	;
	v150 = v119 + v50<<(uint(base.B2i32(l7 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v119)))%32) + int32(6)
	v156 = v50
	goto L11
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(8))), 0, 4)))
	if v79 != int32(-1) {
		v100 = v79
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v119 = v104
	goto L19
L22:
	;
	v104 = v100 + v66
	v106 = v67 - int32(1)
	if v106 != 0 {
		v65 = v65 + int32(20)
		v66 = v104
		v67 = v106
		goto L20
	} else {
		goto L29
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v84 = v82 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v84) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v88 = int32(1) << (uint(v84) % 32)
	if v88&int32(10060) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v100 = int32(base.Ui32(v82)>>(uint(int32(8))%32)) & int32(65535)
	goto L22
L26:
	;
	goto L27
L27:
	;
	if v88&int32(22578) == int32(0) {
		goto L10
	} else {
		goto L28
	}
L28:
	;
	v100 = int32(0)
	goto L22
L29:
	;
	goto L21
L30:
	;
	v172 = v164 & int32(7)
	if v172 == int32(0) {
		goto L9
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(v150) <= base.Ui32(int32(16383)) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if base.Ui32(int32(16382)) < base.Ui32(v150) {
		goto L7
	} else {
		goto L35
	}
L34:
	;
	goto L7
L35:
	;
	goto L30
L36:
	;
	v181 = F_compressBound(m, v156<<(uint(int32(1))%32)+int32(2))
	mBase = m.M
	v184 = int32(512)<<(uint(v172)%32) - v181 - int32(106)
	v185 = int32(0)
	if v185 < v184 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if base.Ui32(v188) <= base.Ui32(v150-int32(2)) {
		goto L7
	} else {
		goto L41
	}
L38:
	;
	v188 = v184
	goto L40
L39:
	;
	v188 = v185
	goto L40
L40:
	;
	goto L37
L41:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v150) < base.Ui32(int32(base.Ui32(v194-int32(132))>>(uint(int32(1))%32))) {
		v354 = int32(0)
		v358 = v150
		goto L6
	} else {
		goto L42
	}
L42:
	;
	goto L7
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v213 = int32(-137)
	goto L46
L45:
	;
	v213 = int32(-132)
	goto L46
L46:
	;
	if base.Ui32(v150) < base.Ui32(int32(base.Ui32(v208+v213)>>(uint(int32(1))%32))) {
		v354 = v206
		v358 = v150
		goto L6
	} else {
		goto L47
	}
L47:
	;
	goto L7
L48:
	;
	if v244 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v1143 = int32(32)
	goto L1
L50:
	;
	goto L51
L51:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 36, 4)))
	if v250&int32(1) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v254 = F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m, v33, l4, int32(0))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L15
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v257 = int32(0)
	v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	if v258 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v354 = v244
	v358 = v254
	goto L6
L56:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v273 = v259 + int32(16)
	v274 = v257
	v275 = v258
	goto L59
L57:
	;
	v327 = v257
	goto L58
L58:
	;
	v354 = v244
	v358 = v327 + v258<<(uint(base.B2i32(v256 != int32(0))|base.B2i32(base.Ui32(int32(127)) < base.Ui32(v327)))%32) + int32(6)
	goto L6
L59:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-int32(8))), 0, 4)))
	if v287 != int32(-1) {
		v308 = v287
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v327 = v312
	goto L58
L61:
	;
	v312 = v308 + v274
	v314 = v275 - int32(1)
	if v314 != 0 {
		v273 = v273 + int32(20)
		v274 = v312
		v275 = v314
		goto L59
	} else {
		goto L68
	}
L62:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v292 = v290 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v292) {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	v296 = int32(1) << (uint(v292) % 32)
	if v296&int32(10060) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v308 = int32(base.Ui32(v290)>>(uint(int32(8))%32)) & int32(65535)
	goto L61
L65:
	;
	goto L66
L66:
	;
	if v296&int32(22578) == int32(0) {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	v308 = int32(0)
	goto L61
L68:
	;
	goto L60
L69:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(54))), 0, 2))))
	v587 = int32(8)
	v591 = v586<<(uint(v587)%32) | int32(base.Ui32(v586)>>(uint(v587)%32))
	v593 = v591 & int32(65535)
	if base.Ui32(int32(8188)) < base.Ui32(v593) {
		goto L4
	} else {
		goto L125
	}
L70:
	;
	v373 = int32(0)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 28, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 192, 4)))
	if v382&int32(16) != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v520 != 0 {
		goto L107
	} else {
		goto L108
	}
L72:
	;
	v397 = int32(-106)
	goto L74
L73:
	;
	v390 = int32(base.Ui32(v382)>>(uint(int32(1))%32)) & int32(7)
	if v390 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v405 = F_compressBound(m, v398<<(uint(int32(1))%32)&int32(2046)+int32(2))
	mBase = m.M
	v406 = v397 - v405
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 1))))
	if v407&int32(64) != 0 {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v395 = int32(512)<<(uint(v390)%32) - int32(106)
	goto L77
L76:
	;
	v395 = int32(-106)
	goto L77
L77:
	;
	v397 = v395
	goto L74
L78:
	;
	v417 = int32(1)
	if v406 <= int32(0) {
		v520 = v417
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(28))), 0, 4)))
	v416 = int32(base.Ui32(v412) >> (uint(int32(10)) % 32))
	goto L78
L80:
	;
	goto L81
L81:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v416 = v415
	goto L78
L82:
	;
	goto L71
L83:
	;
	v421 = v416 & int32(1023)
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 2))))
	if base.Ui32(v421) <= base.Ui32(v422) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 1))))
	v427 = v425 + int32(5)
	if v421 != 0 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v520 = int32(0)
	goto L82
L87:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 4)))
	v432 = v431
	v436 = v424
	v437 = v427
	v439 = v373
	goto L90
L88:
	;
	v488 = v427
	v490 = v373
	goto L89
L89:
	;
	v495 = int32(0)
	if v495 < v406 {
		goto L103
	} else {
		goto L104
	}
L90:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(8))), 0, 4)))
	if v443 != int32(-1) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v488 = v476
	v490 = v477
	goto L89
L92:
	;
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(9))), 0, 2))))
	if v448&int32(16368) != 0 {
		v473 = v437
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v476 = v437
	v477 = v439
	goto L94
L94:
	;
	v481 = v436 + int32(20)
	if base.Ui32(v481) < base.Ui32(v424+v421*int32(20)) {
		v432 = v432 + int32(12)
		v436 = v481
		v437 = v476
		v439 = v477
		goto L90
	} else {
		goto L102
	}
L95:
	;
	v476 = v473
	v477 = v443 + v439
	goto L94
L96:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(4))), 0, 1))))
	if v453&int32(1) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v473 = v437 + int32(2)
	goto L95
L98:
	;
	if base.Ui32(v443) < base.Ui32(int32(128)) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v473 = v437 + int32(1)
	goto L95
L100:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4)))
	if v459&int32(16711680) != 0 {
		goto L97
	} else {
		goto L101
	}
L101:
	;
	switch v459&int32(255) - int32(5) {
	case 0, 9:
		goto L97
	default:
		goto L99
	}
L102:
	;
	goto L91
L103:
	;
	v498 = v406
	goto L105
L104:
	;
	v498 = v495
	goto L105
L105:
	;
	v499 = int32(1)
	if base.Ui32(int32(base.Ui32(v498-v499)>>(uint(v499)%32))) < base.Ui32(v488+v490+int32(1)) {
		v520 = v417
		goto L82
	} else {
		goto L106
	}
L106:
	;
	goto L86
L107:
	;
	v523 = int32(32)
	if v354 == int32(0) {
		v1143 = v523
		goto L1
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if v36 != 0 {
		goto L69
	} else {
		goto L112
	}
L110:
	;
	F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m, l4, v354)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L15
	} else {
		goto L111
	}
L111:
	;
	v1143 = v523
	goto L1
L112:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 172, 4)))
	if v528 == int32(0) {
		goto L69
	} else {
		goto L113
	}
L113:
	;
	v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v534 = int32(8)
	v541 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	if int32(0) <= v541 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v544 = int32(-125)
	goto L116
L115:
	;
	v544 = int32(-120)
	goto L116
L116:
	;
	v548 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(46))), 0, 2))))
	v549 = int32(8)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
	if v560 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if base.Ui32(v581) <= base.Ui32(v358+(v533<<(uint(v534)%32)|int32(base.Ui32(v533)>>(uint(v534)%32))+v544-(v548<<(uint(v549)%32)|int32(base.Ui32(v548)>>(uint(v549)%32))))&int32(65535)) {
		goto L3
	} else {
		goto L124
	}
L118:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v581 = v564
	goto L117
L119:
	;
	goto L120
L120:
	;
	v566 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(144), 4)))))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v569 = v568 - v566
	v570 = int32(100)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
	v576 = base.I32_div_u_s((v570-v572)*v568, v570)
	if base.Ui32(v576) < base.Ui32(v569) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v578 = v569
	goto L123
L122:
	;
	v578 = v576
	goto L123
L123:
	;
	v581 = v578
	goto L117
L124:
	;
	goto L69
L125:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v600 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	v602 = base.B2i32(int32(0) <= v600)
	if int32(0) <= v600 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v603 = int32(-137)
	goto L128
L127:
	;
	v603 = int32(-132)
	goto L128
L128:
	;
	v604 = v597 + v603
	v613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v614 = int32(8)
	v618 = v613<<(uint(v614)%32) | int32(base.Ui32(v613)>>(uint(v614)%32))
	if int32(0) <= v600 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v621 = int32(-125)
	goto L131
L130:
	;
	v621 = int32(-120)
	goto L131
L131:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(46))), 0, 2))))
	v626 = int32(8)
	v635 = v604 - (int32(base.Ui32(v593<<(uint(int32(1))%32)+int32(4))>>(uint(int32(2))%32)) + (v618+v621-(v625<<(uint(v626)%32)|int32(base.Ui32(v625)>>(uint(v626)%32))))&int32(65535))
	if base.Ui32(v635) <= base.Ui32(v604) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v638 = v635
	goto L134
L133:
	;
	v638 = int32(0)
	goto L134
L134:
	;
	if base.Ui32(v638) < base.Ui32(v358) {
		goto L4
	} else {
		goto L135
	}
L135:
	;
	if v625 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	if v36 != 0 {
		goto L147
	} else {
		goto L148
	}
L137:
	;
	if base.Ui32(v591&int32(65535)) < base.Ui32(int32(2)) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	if base.Ui32(int32(base.Ui32(v597)>>(uint(int32(5))%32))) <= base.Ui32(v638) {
		goto L136
	} else {
		goto L139
	}
L139:
	;
	if int32(0) <= v600 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v655 = int32(-125)
	goto L142
L141:
	;
	v655 = int32(-120)
	goto L142
L142:
	;
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 2))))
	v658 = int32(8)
	v668 = v604 - (v618&int32(65535) + v655 + int32(base.Ui32((v657<<(uint(v658)%32)|int32(base.Ui32(v657)>>(uint(v658)%32)))&int32(32766))>>(uint(int32(1))%32)))
	if base.Ui32(v668) <= base.Ui32(v604) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v671 = v668
	goto L145
L144:
	;
	v671 = int32(0)
	goto L145
L145:
	;
	if base.Ui32(v671) < base.Ui32(v358) {
		goto L4
	} else {
		goto L146
	}
L146:
	;
	goto L136
L147:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1004 = F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb(m, l0, l1, l4, l8, l9, v26+int32(7))
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L15
	} else {
		goto L236
	}
L148:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 172, 4)))
	if v674 != 0 {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 1))))
	if v675&int32(64) == int32(0) {
		goto L147
	} else {
		goto L150
	}
L150:
	;
	if base.Ui32(v591&int32(65535)) < base.Ui32(int32(2)) {
		goto L147
	} else {
		goto L151
	}
L151:
	;
	if base.Ui32(int32(base.Ui32(v597)>>(uint(int32(4))%32))+v358) <= base.Ui32(v638) {
		goto L147
	} else {
		goto L152
	}
L152:
	;
	v688 = int32(8)
	v690 = int32(0)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 168, 4)))
	v702 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(48))), 0, 2))))
	v710 = v699 + (v702<<(uint(v688)%32)|int32(base.Ui32(v702)>>(uint(v688)%32)))&int32(65535)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v710 == v711 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	if v711 == v710 {
		goto L3
	} else {
		goto L191
	}
L154:
	;
	v715 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711-int32(2))), 0, 2))))
	v716 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 42, 1))))
	if v716 < int32(0) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	goto L156
L156:
	;
	goto L153
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v688)), 0, 4))) = v837
	goto L156
L158:
	;
	if v715&int32(65535) == int32(0) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	v784 = int32(8)
	v790 = v715<<(uint(v784)%32) | int32(base.Ui32(v715&int32(65280))>>(uint(v784)%32))
	if base.Ui32(v790&int32(65535)) < base.Ui32(int32(116)) {
		v837 = v690
		goto L157
	} else {
		goto L179
	}
L161:
	;
	v837 = v690
	goto L157
L162:
	;
	goto L163
L163:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v726 = v724 - int32(1)
	v727 = int32(8)
	v737 = v726 & (v711 + (v715<<(uint(v727)%32)|int32(base.Ui32(v715&int32(65280))>>(uint(v727)%32)))&int32(65535))
	if base.Ui32(v737) < base.Ui32(int32(112)) {
		v837 = v690
		goto L157
	} else {
		goto L164
	}
L164:
	;
	v742 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(40))), 0, 2))))
	v743 = int32(8)
	v749 = (v742<<(uint(v743)%32) | int32(base.Ui32(v742)>>(uint(v743)%32))) & int32(65535)
	v750 = base.B2i32(base.Ui32(v749) < base.Ui32(v737))
	if base.Ui32(v749) < base.Ui32(v737) {
		v837 = v690
		goto L157
	} else {
		goto L165
	}
L165:
	;
	v752 = v737 + v699
	if base.Ui32(v749) < base.Ui32(v737) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v753 = int32(0)
	goto L168
L167:
	;
	v753 = v752
	goto L168
L168:
	;
	v755 = v699 + int32(112)
	if v753 == v755 {
		v837 = v690
		goto L157
	} else {
		goto L169
	}
L169:
	;
	v757 = int32(0)
	v760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752-int32(2))), 0, 2))))
	if v760 == v757 {
		v780 = v757
		goto L170
	} else {
		goto L171
	}
L170:
	;
	if v780 != v755 {
		goto L176
	} else {
		goto L177
	}
L171:
	;
	v764 = int32(8)
	v772 = v726 & (v753 + (v760<<(uint(v764)%32)|int32(base.Ui32(v760)>>(uint(v764)%32)))&int32(65535))
	if base.Ui32(v772) < base.Ui32(int32(112)) {
		v780 = int32(0)
		goto L170
	} else {
		goto L172
	}
L172:
	;
	if base.Ui32(v772) <= base.Ui32(v749) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v778 = v772 + v699
	goto L175
L174:
	;
	v778 = int32(0)
	goto L175
L175:
	;
	v780 = v778
	goto L170
L176:
	;
	v783 = v780
	goto L178
L177:
	;
	v783 = int32(0)
	goto L178
L178:
	;
	v837 = v783
	goto L157
L179:
	;
	if v715&int32(65535) == int32(29696) {
		v837 = v690
		goto L157
	} else {
		goto L180
	}
L180:
	;
	v799 = int32(65535)
	v800 = v790 & v799
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(40))), 0, 2))))
	v804 = int32(8)
	v810 = (v803<<(uint(v804)%32) | int32(base.Ui32(v803)>>(uint(v804)%32))) & v799
	if base.Ui32(v810) < base.Ui32(v800) {
		v837 = v690
		goto L157
	} else {
		goto L181
	}
L181:
	;
	v815 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+v800-int32(2))), 0, 2))))
	v816 = int32(8)
	v822 = (v815<<(uint(v816)%32) | int32(base.Ui32(v815)>>(uint(v816)%32))) & int32(65535)
	if base.Ui32(v822) <= base.Ui32(v810) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v826 = v699 + v822
	goto L184
L183:
	;
	v826 = int32(0)
	goto L184
L184:
	;
	if base.Ui32(int32(116)) <= base.Ui32(v822) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v830 = v826
	goto L187
L186:
	;
	v830 = int32(0)
	goto L187
L187:
	;
	if v830 != v699+int32(116) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v835 = v830
	goto L190
L189:
	;
	v835 = int32(0)
	goto L190
L190:
	;
	v837 = v835
	goto L157
L191:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 168, 4)))
	v860 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857+int32(48))), 0, 2))))
	v861 = int32(8)
	v868 = v857 + (v860<<(uint(v861)%32)|int32(base.Ui32(v860)>>(uint(v861)%32)))&int32(65535)
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v872 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869-int32(2))), 0, 2))))
	v873 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 42, 1))))
	if v873 < int32(0) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	if v1000 != 0 {
		goto L3
	} else {
		goto L235
	}
L193:
	;
	v1000 = v994
	goto L192
L194:
	;
	if v872&int32(65535) == int32(0) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L196
L196:
	;
	v937 = int32(8)
	v943 = v872<<(uint(v937)%32) | int32(base.Ui32(v872&int32(65280))>>(uint(v937)%32))
	if base.Ui32(v943&int32(65535)) < base.Ui32(int32(116)) {
		goto L218
	} else {
		goto L219
	}
L197:
	;
	v1000 = int32(0)
	goto L192
L198:
	;
	goto L199
L199:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v885 = v883 - int32(1)
	v886 = int32(8)
	v896 = v885 & (v869 + (v872<<(uint(v886)%32)|int32(base.Ui32(v872&int32(65280))>>(uint(v886)%32)))&int32(65535))
	if base.Ui32(v896) < base.Ui32(int32(112)) {
		v994 = int32(0)
		goto L193
	} else {
		goto L200
	}
L200:
	;
	v899 = int32(0)
	v904 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857+int32(40))), 0, 2))))
	v905 = int32(8)
	v911 = (v904<<(uint(v905)%32) | int32(base.Ui32(v904)>>(uint(v905)%32))) & int32(65535)
	if base.Ui32(v896) <= base.Ui32(v911) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v913 = v896 + v857
	goto L203
L202:
	;
	v913 = v899
	goto L203
L203:
	;
	if v868 != v913 {
		v994 = v899
		goto L193
	} else {
		goto L204
	}
L204:
	;
	v916 = v857 + int32(99)
	if v916 == v869 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v1000 = v913
	goto L192
L206:
	;
	goto L207
L207:
	;
	v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 97, 2))))
	if v918 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v1000 = v869
	goto L192
L209:
	;
	goto L210
L210:
	;
	v921 = int32(8)
	v929 = v885 & (v916 + (v918<<(uint(v921)%32)|int32(base.Ui32(v918)>>(uint(v921)%32)))&int32(65535))
	if base.Ui32(v929) < base.Ui32(int32(112)) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1000 = v869
	goto L192
L212:
	;
	goto L213
L213:
	;
	if base.Ui32(v929) <= base.Ui32(v911) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v935 = v857 + v929
	goto L216
L215:
	;
	v935 = int32(0)
	goto L216
L216:
	;
	if v869 != v935 {
		v994 = v869
		goto L193
	} else {
		goto L217
	}
L217:
	;
	v1000 = v913
	goto L192
L218:
	;
	v1000 = int32(0)
	goto L192
L219:
	;
	goto L220
L220:
	;
	v949 = int32(0)
	v950 = int32(65535)
	v951 = v943 & v950
	v956 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857+int32(40))), 0, 2))))
	v957 = int32(8)
	v961 = v956<<(uint(v957)%32) | int32(base.Ui32(v956)>>(uint(v957)%32))
	if base.Ui32(v951) <= base.Ui32(v961&v950) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v965 = v857 + v951
	goto L223
L222:
	;
	v965 = v949
	goto L223
L223:
	;
	if v868 != v965 {
		v994 = v949
		goto L193
	} else {
		goto L224
	}
L224:
	;
	if v857+int32(101) != v869 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v970 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 99, 2))))
	v971 = int32(8)
	v977 = (v970<<(uint(v971)%32) | int32(base.Ui32(v970)>>(uint(v971)%32))) & int32(65535)
	if base.Ui32(v977) < base.Ui32(int32(116)) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	v994 = v965
	goto L193
L228:
	;
	v1000 = v869
	goto L192
L229:
	;
	goto L230
L230:
	;
	if base.Ui32(v977) <= base.Ui32(v961&int32(65535)) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v985 = v857 + v977
	goto L233
L232:
	;
	v985 = int32(0)
	goto L233
L233:
	;
	if v869 != v985 {
		v994 = v869
		goto L193
	} else {
		goto L234
	}
L234:
	;
	goto L227
L235:
	;
	goto L147
L236:
	;
	if v1004 != 0 {
		v1121 = v1004
		goto L2
	} else {
		goto L237
	}
L237:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v1007 = F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m, l1, l4, l2, l3, v1006, l9)
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L15
	} else {
		goto L238
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1007
	if v1007 != 0 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	if v36 != 0 {
		goto L258
	} else {
		goto L259
	}
L240:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1062 = base.B2i32(v1001 != v1010)
	goto L239
L241:
	;
	goto L242
L242:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 172, 4)))
	if v1012 != 0 {
		goto L4
	} else {
		goto L243
	}
L243:
	;
	v1013 = int32(37)
	v1014 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l9)
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L15
	} else {
		goto L244
	}
L244:
	;
	if v1014 != 0 {
		v1121 = v1013
		goto L2
	} else {
		goto L245
	}
L245:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1021 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	v1023 = base.B2i32(int32(0) <= v1021)
	if int32(0) <= v1021 {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1024 = int32(-137)
	goto L248
L247:
	;
	v1024 = int32(-132)
	goto L248
L248:
	;
	v1025 = v1018 + v1024
	if int32(0) <= v1021 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1028 = int32(-125)
	goto L251
L250:
	;
	v1028 = int32(-120)
	goto L251
L251:
	;
	v1031 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v1032 = int32(8)
	v1040 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 2))))
	v1051 = v1025 - (v1028 + (v1031<<(uint(v1032)%32)|int32(base.Ui32(v1031)>>(uint(v1032)%32)))&int32(65535) + int32(base.Ui32((v1040<<(uint(v1032)%32)|int32(base.Ui32(v1040)>>(uint(v1032)%32)))&int32(32766))>>(uint(int32(1))%32)))
	if base.Ui32(v1051) <= base.Ui32(v1025) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1054 = v1051
	goto L254
L253:
	;
	v1054 = int32(0)
	goto L254
L254:
	;
	if v1054 != v638 {
		v1121 = v1013
		goto L2
	} else {
		goto L255
	}
L255:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v1057 = F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m, l1, l4, l2, l3, v1056, l9)
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		goto L15
	} else {
		goto L256
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1057
	if v1057 == int32(0) {
		v1121 = v1013
		goto L2
	} else {
		goto L257
	}
L257:
	;
	v1062 = int32(1)
	goto L239
L258:
	;
	if l0&int32(2) != 0 {
		goto L263
	} else {
		goto L264
	}
L259:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v1066&int32(16) != 0 {
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v1070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 37, 1))))
	if v1070&int32(64) != 0 {
		goto L258
	} else {
		goto L261
	}
L261:
	;
	F__Z32btr_search_update_hash_on_insertP9btr_cur_tb(m, l1, v1062)
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L15
	} else {
		goto L262
	}
L262:
	;
	goto L258
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v354
	v1143 = int32(0)
	goto L1
L264:
	;
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))))
	if v1077&int32(1) == int32(0) {
		goto L263
	} else {
		goto L265
	}
L265:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	F__Z18lock_update_insertPK11buf_block_tPKh(m, v34, v1082)
	mBase = m.M
	v1084 = m.ExcPending
	if v1084 != 0 {
		goto L15
	} else {
		goto L266
	}
L266:
	;
	goto L263
L267:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L268:
	;
	goto L3
L269:
	;
	v1121 = int32(1000)
	goto L2
L270:
	;
	F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m, l4, v354)
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		goto L15
	} else {
		goto L271
	}
L271:
	;
	v1143 = v1121
	goto L1
}
func F__Z25fill_optimizer_trace_infoP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v53 int32
	_ = v53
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
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	v4 = int32(0)
	v6 = int64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10276, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10272, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 1))))
		if v15 != 0 {
			v16 = int32(8951523)
			v28 = v16
			v29 = int32(18519724)
			v30 = v6
			v31 = int64(1)
			v32 = v4
			v33 = v4
			v34 = v16
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
			v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4))))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4)))
			v28 = v22
			v29 = v20
			v30 = v24
			v31 = v6
			v32 = v21
			v33 = v25
			v34 = v26
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
		v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32) int32)(m, v36, v28, v32, v29)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4)))
			v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32) int32)(m, v44, v34, v33, v46)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v51 = int32(1)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 72, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32, int64, int32) int32)(m, v53, v30, v51)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4)))
					v64 = m.T0[v63].(func(*base.Module, int32, int64, int32) int32)(m, v60, v31, int32(1))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v12)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							if v66 != 0 {
								v79 = v51
							} else {
								v79 = int32(0)
							}
							return v79
						}
					}
				}
			}
		}
	} else {
		v79 = int32(0)
		return v79
	}
}
func F__Z25innobase_quote_identifierPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v12 = int32(96)
	goto L2
L1:
	;
	return
L2:
	;
	if l1 == int32(0) {
		v26 = v12
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L1
L4:
	;
	v52 = int32(m.ExcTag)
	v53 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v56 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v56 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v27 = base.I32_extend8_s(v26)
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l0, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L11
	}
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	if v15 == int32(0) {
		v26 = v12
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v18 = F_strlen(m, l2)
	mBase = m.M
	v19 = F__Z29get_quote_char_for_identifierP3THDPKcm(m, v15, l2, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if v19 != int32(-1) {
		v26 = v19
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v23 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	v32 = l2
	goto L12
L12:
	;
	v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v36 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l0, v27)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L22
	}
L14:
	;
	if v36 == v26 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l0, v36)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l0, v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v32 = v32 + int32(1)
	goto L12
L22:
	;
	goto L3
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v60 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	{
		m.ExcTag = uint32(v52)
		m.ExcVals[0] = uint64(v53)
		m.ExcPending = 1
	}
	goto L30
L26:
	;
	goto L25
L27:
	;
	F_dlfree(m, v60)
	mBase = m.M
	goto L26
L28:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v64 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v68 = F_malloc_usable_size(m, v60)
	mBase = m.M
	v71 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v68))
	goto L27
L30:
	;
	return
}
func F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v68 int64
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int64
	_ = v201
	var v206 int32
	_ = v206
	var v212 int64
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(576)
	m.G0 = v14
	if l4 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 352, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 344, 4)))
		v18 = v17
		v19 = v16
	} else {
		v18 = v7
		v19 = v7
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 552, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 548, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 544, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 540, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 536, 4))) = l0
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 532, 4))) = v26
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v26)
	v30 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 524, 8))) = v30
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 573, 1))) = uint8(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 568, 4))) = v26
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v37 = int32(1)
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v42 = (v36 ^ v37) & base.B2i32(v39 < v30)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 572, 1))) = uint8(v42)
	v45 = v39 >> (uint(int64(63)) % 64)
	if v36&v37 != 0 {
		v50 = v39
	} else {
		v50 = v39 ^ v45 - v45
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 8))) = v50
	v53 = v14 + int32(560)
	v55 = v14 + int32(524)
	if l3&int32(24) != 0 {
		v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
		v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
		if base.Ui64(int64(98991231239999)) < base.Ui64(v61-int64(999999995960)) {
			if base.Ui64(int64(876494160000)) <= base.Ui64(v61) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(2)
				v124 = int32(1)
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
				v78 = F_number_to_time_only(m, v60, v61, v76, int32(87649415), l2, v55)
				mBase = m.M
				v124 = base.B2i32(v78 != int32(0))
			}
		} else {
			if v60 != 0 {
				if base.Ui64(int64(876494160000)) <= base.Ui64(v61) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(2)
					v124 = int32(1)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
					v78 = F_number_to_time_only(m, v60, v61, v76, int32(87649415), l2, v55)
					mBase = m.M
					v124 = base.B2i32(v78 != int32(0))
				}
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
				v68 = F_number_to_datetime_or_date(m, v61, v66, l2, int64(33554432), v55)
				mBase = m.M
				v124 = base.B2i32(v68 == int64(-1))
			}
		}
	} else {
		if l3&int32(4) != 0 {
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
			if base.Ui64(v83) <= base.Ui64(int64(9999999)) {
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
				v114 = v86
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
				v118 = F_number_to_time_only(m, base.I32_extend8_s(v114), v83, v116, int32(838), l2, v55)
				mBase = m.M
				v120 = v118
			} else {
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
				if base.Ui64(int64(99991231235959)) < base.Ui64(v83) {
					v114 = v87
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
					v118 = F_number_to_time_only(m, base.I32_extend8_s(v114), v83, v116, int32(838), l2, v55)
					mBase = m.M
					v120 = v118
				} else {
					if v87&int32(1) != 0 {
						v114 = v87
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
						v118 = F_number_to_time_only(m, base.I32_extend8_s(v114), v83, v116, int32(838), l2, v55)
						mBase = m.M
						v120 = v118
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
						v96 = F_number_to_datetime_or_date(m, v83, v92, l2, base.I64_extend_i32_u(l3&int32(58720256)), v55)
						mBase = m.M
						v120 = base.I32_wrap_i64(int64(base.Ui64(v96) >> (uint(int64(63)) % 64)))
					}
				}
			}
			v124 = base.B2i32(v120 != int32(0))
		} else {
			v100 = int32(1)
			v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
			if v101 == v100 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(2)
				v124 = v100
			} else {
				v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
				v111 = F_number_to_datetime_or_date(m, v106, v107, l2, base.I64_extend_i32_u(l3&int32(58720256)), v55)
				mBase = m.M
				v124 = base.B2i32(v111 == int64(-1))
			}
		}
	}
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 13, 1))))
	if v126 == int32(1) {
		v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v129 | int32(1)
	} else {
	}
	if v124 != 0 {
		if l3&int32(4) != 0 {
			v137 = int32(2)
		} else {
			v137 = int32(1)
		}
		if l3&int32(1) != 0 {
			v141 = v137
		} else {
			v141 = int32(-2)
		}
		v142, v142__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l2, int32(16), v142, v142__h)
		base.Simd_p_v128_store(m, l2, int32(0), v142, v142__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v141
	} else {
	}
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 524, 4)))
	if v149 == int32(0) {
		v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		v318 = v152
		m.G0 = v14 + int32(576)
		return base.B2i32(v318 == int32(-2))
	} else {
		v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v155 = v14 + int32(12)
		v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
		if v158 != 0 {
			v159 = int32(10)
		} else {
			v159 = int32(-10)
		}
		v164 = m.G0
		v166 = v164 - int32(80)
		if int64(0) <= v153 {
			if v153 != int64(0) {
				v183 = v153
				v184 = v155
				v185 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 1))) = uint8(v185)
				v188 = v166 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v183) {
					v191 = v183
					v194 = v188
					for {
						v199 = v194 - int32(1)
						v201 = base.I64_div_u_s(v191, int64(10))
						v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v191+v201*int64(4294967286)))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v206)
						if base.Ui64(int64(21474836479)) < base.Ui64(v191) {
							v191 = v201
							v194 = v199
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v191) < base.Ui64(int64(10)) {
						v243 = v199
					} else {
						v212 = v201
						v215 = v199
						v222 = base.I32_wrap_i64(v212)
						v223 = v215
						for {
							v228 = v223 - int32(1)
							v230 = base.I32_div_u_s(v222, int32(10))
							v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
							if base.Ui32(int32(9)) < base.Ui32(v222) {
								v222 = v230
								v223 = v228
								continue
							} else {
								break
							}
							break
						}
						v243 = v228
					}
				} else {
					v212 = v183
					v215 = v188
					v222 = base.I32_wrap_i64(v212)
					v223 = v215
					for {
						v228 = v223 - int32(1)
						v230 = base.I32_div_u_s(v222, int32(10))
						v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
						if base.Ui32(int32(9)) < base.Ui32(v222) {
							v222 = v230
							v223 = v228
							continue
						} else {
							break
						}
						break
					}
					v243 = v228
				}
				v251 = v184 - int32(1)
				v252 = v243
				for {
					v256 = int32(1)
					v257 = v251 + v256
					v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))) = uint8(v258)
					if v258 != 0 {
						v251 = v257
						v252 = v252 + v256
						continue
					} else {
						break
					}
					break
				}
			} else {
				v179 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))) = uint16(v179)
			}
		} else {
			if int32(0) <= v159 {
				if v153 != int64(0) {
					v183 = v153
					v184 = v155
					v185 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 1))) = uint8(v185)
					v188 = v166 - int32(-64)
					if base.Ui64(int64(2147483648)) <= base.Ui64(v183) {
						v191 = v183
						v194 = v188
						for {
							v199 = v194 - int32(1)
							v201 = base.I64_div_u_s(v191, int64(10))
							v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v191+v201*int64(4294967286)))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v206)
							if base.Ui64(int64(21474836479)) < base.Ui64(v191) {
								v191 = v201
								v194 = v199
								continue
							} else {
								break
							}
							break
						}
						if base.Ui64(v191) < base.Ui64(int64(10)) {
							v243 = v199
						} else {
							v212 = v201
							v215 = v199
							v222 = base.I32_wrap_i64(v212)
							v223 = v215
							for {
								v228 = v223 - int32(1)
								v230 = base.I32_div_u_s(v222, int32(10))
								v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
								if base.Ui32(int32(9)) < base.Ui32(v222) {
									v222 = v230
									v223 = v228
									continue
								} else {
									break
								}
								break
							}
							v243 = v228
						}
					} else {
						v212 = v183
						v215 = v188
						v222 = base.I32_wrap_i64(v212)
						v223 = v215
						for {
							v228 = v223 - int32(1)
							v230 = base.I32_div_u_s(v222, int32(10))
							v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
							if base.Ui32(int32(9)) < base.Ui32(v222) {
								v222 = v230
								v223 = v228
								continue
							} else {
								break
							}
							break
						}
						v243 = v228
					}
					v251 = v184 - int32(1)
					v252 = v243
					for {
						v256 = int32(1)
						v257 = v251 + v256
						v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))) = uint8(v258)
						if v258 != 0 {
							v251 = v257
							v252 = v252 + v256
							continue
						} else {
							break
						}
						break
					}
				} else {
					v179 = int32(48)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))) = uint16(v179)
				}
			} else {
				v171 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v171)
				v183 = int64(0) - v153
				v184 = v14 + int32(13)
				v185 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 1))) = uint8(v185)
				v188 = v166 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v183) {
					v191 = v183
					v194 = v188
					for {
						v199 = v194 - int32(1)
						v201 = base.I64_div_u_s(v191, int64(10))
						v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v191+v201*int64(4294967286)))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v206)
						if base.Ui64(int64(21474836479)) < base.Ui64(v191) {
							v191 = v201
							v194 = v199
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v191) < base.Ui64(int64(10)) {
						v243 = v199
					} else {
						v212 = v201
						v215 = v199
						v222 = base.I32_wrap_i64(v212)
						v223 = v215
						for {
							v228 = v223 - int32(1)
							v230 = base.I32_div_u_s(v222, int32(10))
							v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
							if base.Ui32(int32(9)) < base.Ui32(v222) {
								v222 = v230
								v223 = v228
								continue
							} else {
								break
							}
							break
						}
						v243 = v228
					}
				} else {
					v212 = v183
					v215 = v188
					v222 = base.I32_wrap_i64(v212)
					v223 = v215
					for {
						v228 = v223 - int32(1)
						v230 = base.I32_div_u_s(v222, int32(10))
						v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v230*int32(246)+v222)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v236)
						if base.Ui32(int32(9)) < base.Ui32(v222) {
							v222 = v230
							v223 = v228
							continue
						} else {
							break
						}
						break
					}
					v243 = v228
				}
				v251 = v184 - int32(1)
				v252 = v243
				for {
					v256 = int32(1)
					v257 = v251 + v256
					v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))) = uint8(v258)
					if v258 != 0 {
						v251 = v257
						v252 = v252 + v256
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 524, 4)))
		if v273 == int32(0) {
			v318 = v272
			m.G0 = v14 + int32(576)
			return base.B2i32(v318 == int32(-2))
		} else {
			v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 548, 4)))
			v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 544, 4)))
			v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 540, 4)))
			v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 536, 4)))
			v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 552, 4)))
			v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 32, 4)))
			if int32(0) <= v281 {
				if v281 == int32(2) {
					v288 = int32(8635950)
				} else {
					v288 = int32(8634776)
				}
				if v281 != 0 {
					v290 = v288
				} else {
					v290 = int32(8623518)
				}
				v301 = v290
			} else {
				v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4)))
				if v292&int32(24) != 0 {
					v301 = int32(8577805)
				} else {
					if v292&int32(4) != 0 {
						v299 = int32(8635950)
					} else {
						v299 = int32(8634776)
					}
					v301 = v299
				}
			}
			F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v279, int32(base.Ui32(v281)>>(uint(int32(31))%32)), v273, v301, v278, v277, v276, v14+int32(12))
			mBase = m.M
			v307 = m.ExcPending
			if v307 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v315 = m.ExcPending
				if v315 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v318 = v272
				m.G0 = v14 + int32(576)
				return base.B2i32(v318 == int32(-2))
			}
		}
	}
}
func F__Z25mark_unsupported_functionPKcPvj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5 | l2
	if base.Ui32(v5) < base.Ui32(l2) {
		if l0 != 0 {
			v10 = l0
		} else {
			v10 = int32(8951523)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v10
	} else {
	}
	return int32(0)
}
