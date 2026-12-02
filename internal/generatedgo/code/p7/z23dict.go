package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	v11 = m.G0
	v13 = v11 - int32(1280)
	m.G0 = v13
	v23 = F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m, l0, v13+int32(1072), v13+int32(656), v13+int32(444), v13+int32(440))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(1280)
	return v566
L2:
	;
	return int32(0)
L3:
	;
	if v23 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v566 = l0
	goto L1
L5:
	;
	goto L6
L6:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	if v29&int32(128) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v554 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L8:
	;
	if l3 == int32(2) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v36 = int32(5)
	goto L11
L10:
	;
	v36 = int32(1)
	goto L11
L11:
	;
	v39 = l0
	goto L13
L12:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v537 == int32(0) {
		v566 = v530
		goto L1
	} else {
		goto L192
	}
L13:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 49, 1))))
	if v49&int32(8) != 0 {
		goto L7
	} else {
		goto L15
	}
L14:
	;
	goto L164
L15:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	goto L16
L16:
	;
	v53 = int32(18739648)
	goto L20
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(0)
	v95 = int32(2)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v13+int32(16), v95, v13+int32(1072), v13+int32(656), int32(1), v95, int32(8702390), int32(660))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L2
	} else {
		goto L32
	}
L19:
	;
	goto L17
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v65 = int32(1)
	v69 = v64 & int32(2147483647)
	if v69 != v65 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v76 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v72 = v64 - v65
	goto L24
L23:
	;
	v72 = int32(0)
	goto L24
L24:
	;
	if v69 != int32(2147483647) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v76 = v72
	goto L27
L26:
	;
	v76 = int32(0)
	goto L27
L27:
	;
	v78 = base.AtomicRmwCmpxchg32(m, v53, int32(0), v64, v76)
	if v78 != v64 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	goto L19
L30:
	;
	v80 = int32(0)
	if base.B2i32(v63 == v80)&base.B2i32(v80 <= v64) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v53, v69)
	mBase = m.M
	goto L29
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401008, 0, 4)))
	v111 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l1, v13+int32(16), base.F64_convert_i32_u(v109))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	if v111 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v115 = int32(0)
	goto L36
L35:
	;
	v115 = v114
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v115
	goto L37
L37:
	;
	goto L39
L38:
	;
	goto L14
L39:
	;
	v134 = int32(18739648)
	v137 = F___pthread_rwlock_tryrdlock(m, v134)
	mBase = m.M
	if v137 != int32(10) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739692, 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739688, 0, 4)))
	v212 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v52)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v52)*int32(31), v211)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v212<<(uint(int32(2))%32))), 0, 4)))
	if v216 != 0 {
		goto L69
	} else {
		goto L70
	}
L42:
	;
	goto L40
L43:
	;
	goto L42
L44:
	;
	v142 = int32(-100)
	goto L45
L45:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v144 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v157 = F___pthread_rwlock_tryrdlock(m, v134)
	mBase = m.M
	if v157 != int32(10) {
		goto L43
	} else {
		goto L53
	}
L47:
	;
	goto L46
L48:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v147 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v148 = base.AtomicFence(m)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v149 == int32(0) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v152 != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v153 = base.AtomicFence(m)
	v155 = v142 + int32(2)
	if v155 != 0 {
		v142 = v155
		goto L45
	} else {
		goto L52
	}
L52:
	;
	goto L47
L53:
	;
	goto L54
L54:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v164 = int32(2147483647)
	if v163&v164 != v164 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L43
L56:
	;
	v199 = F___pthread_rwlock_tryrdlock(m, v134)
	mBase = m.M
	if v199 == int32(10) {
		goto L54
	} else {
		goto L66
	}
L57:
	;
	goto L58
L58:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v175 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v171, v171+int32(1))
	if v171 != v175 {
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v177 = int32(-1)
	v179 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v163, v177)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v182 = F___timedwait(m, v134, v177)
	mBase = m.M
	goto L61
L60:
	;
	goto L59
L61:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v190 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v186, v186-int32(1))
	if v186 != v190 {
		goto L61
	} else {
		goto L63
	}
L62:
	;
	if v182 == int32(0) {
		goto L56
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	if v182 != int32(27) {
		goto L43
	} else {
		goto L65
	}
L65:
	;
	goto L56
L66:
	;
	goto L55
L67:
	;
	goto L135
L68:
	;
	v277 = int32(0)
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 38, 1))))
	if v278&int32(128) != 0 {
		v530 = v277
		goto L12
	} else {
		goto L93
	}
L69:
	;
	v217 = v216
	goto L72
L70:
	;
	goto L71
L71:
	;
	v240 = int32(0)
	if l3 == int32(3) {
		v530 = v240
		goto L12
	} else {
		goto L76
	}
L72:
	;
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 8)))
	if v227 == v52 {
		goto L68
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	if v229 != 0 {
		v217 = v229
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	goto L77
L77:
	;
	v241 = int32(18739648)
	goto L81
L80:
	;
	goto L67
L81:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v253 = int32(1)
	v257 = v252 & int32(2147483647)
	if v257 != v253 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v264 != 0 {
		goto L90
	} else {
		goto L91
	}
L83:
	;
	v260 = v252 - v253
	goto L85
L84:
	;
	v260 = int32(0)
	goto L85
L85:
	;
	if v257 != int32(2147483647) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v264 = v260
	goto L88
L87:
	;
	v264 = int32(0)
	goto L88
L88:
	;
	v266 = base.AtomicRmwCmpxchg32(m, v241, int32(0), v252, v264)
	if v266 != v252 {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	goto L82
L90:
	;
	goto L80
L91:
	;
	v268 = int32(0)
	if base.B2i32(v251 == v268)&base.B2i32(v268 <= v252) != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	F___wasilibc_futex_wake_wasix(m, v241, v257)
	mBase = m.M
	goto L90
L93:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 49, 1))))
	if v281&int32(8) != 0 {
		v530 = v277
		goto L12
	} else {
		goto L94
	}
L94:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 28, 4)))
	if v284 == int32(0) {
		v530 = v277
		goto L12
	} else {
		goto L95
	}
L95:
	;
	v288 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v284, int32(92), 4)))))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v288) {
		v530 = v277
		goto L12
	} else {
		goto L96
	}
L96:
	;
	v299 = F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m, v217, v13+int32(864), v13+int32(448), v13+int32(16), v13+int32(12))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	if v299 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v530 = v217
	goto L12
L99:
	;
	goto L100
L100:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v303 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 444, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v304 != v305 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 444, 4))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 440, 4))) = v381
	v384 = v381 + int32(1)
	if v384 != 0 {
		goto L128
	} else {
		goto L129
	}
L104:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l1, v303)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L2
	} else {
		goto L127
	}
L105:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 440, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v307 != v308 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v314 = int32(0)
	if v304 == v314 {
		v338 = v314
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v338 != 0 {
		goto L104
	} else {
		goto L116
	}
L108:
	;
	goto L107
L109:
	;
	v319 = v13 + int32(1072)
	v320 = v13 + int32(864)
	v321 = v304
	goto L110
L110:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	if v325 == v326 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v338 = v325 - v326
	goto L108
L112:
	;
	v328 = int32(1)
	v333 = v321 - v328
	if v333 != 0 {
		v319 = v319 + v328
		v320 = v320 + v328
		v321 = v333
		goto L110
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	goto L111
L115:
	;
	v338 = v314
	goto L108
L116:
	;
	v345 = int32(0)
	if v307 == v345 {
		v369 = v345
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v369 != 0 {
		goto L104
	} else {
		goto L126
	}
L118:
	;
	goto L117
L119:
	;
	v350 = v13 + int32(656)
	v351 = v13 + int32(448)
	v352 = v307
	goto L120
L120:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
	if v356 == v357 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v369 = v356 - v357
	goto L118
L122:
	;
	v359 = int32(1)
	v364 = v352 - v359
	if v364 != 0 {
		v350 = v350 + v359
		v351 = v351 + v359
		v352 = v364
		goto L120
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	v369 = v345
	goto L118
L126:
	;
	v566 = v217
	goto L1
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L103
L128:
	;
	base.MemoryCopy(m, v13+int32(656), v13+int32(448), v384)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v391 = v379 + int32(1)
	if v391 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	base.MemoryCopy(m, v13+int32(1072), v13+int32(864), v391)
	goto L133
L132:
	;
	goto L133
L133:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 38, 1))))
	if v397&int32(128) == int32(0) {
		v39 = v217
		goto L13
	} else {
		goto L134
	}
L134:
	;
	goto L7
L135:
	;
	v404 = int32(0)
	v408 = base.AtomicRmwCmpxchg32(m, int32(18739648), v404, v404, int32(2147483647))
	goto L139
L136:
	;
	if v408 != 0 {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	goto L136
L139:
	;
	goto L141
L141:
	;
	goto L138
L142:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L2
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v415 = F__Z21dict_load_table_on_idy17dict_err_ignore_t(m, v52, v36)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L2
	} else {
		goto L146
	}
L145:
	;
	goto L144
L146:
	;
	goto L147
L147:
	;
	v417 = int32(18739648)
	goto L151
L148:
	;
	if v415 != 0 {
		goto L37
	} else {
		goto L163
	}
L150:
	;
	goto L148
L151:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v429 = int32(1)
	v433 = v428 & int32(2147483647)
	if v433 != v429 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v440 != 0 {
		goto L160
	} else {
		goto L161
	}
L153:
	;
	v436 = v428 - v429
	goto L155
L154:
	;
	v436 = int32(0)
	goto L155
L155:
	;
	if v433 != int32(2147483647) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v440 = v436
	goto L158
L157:
	;
	v440 = int32(0)
	goto L158
L158:
	;
	v442 = base.AtomicRmwCmpxchg32(m, v417, int32(0), v428, v440)
	if v442 != v428 {
		goto L151
	} else {
		goto L159
	}
L159:
	;
	goto L152
L160:
	;
	goto L150
L161:
	;
	v444 = int32(0)
	if base.B2i32(v427 == v444)&base.B2i32(v444 <= v428) != 0 {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	F___wasilibc_futex_wake_wasix(m, v417, v433)
	mBase = m.M
	goto L160
L163:
	;
	goto L38
L164:
	;
	v453 = int32(18739648)
	v456 = F___pthread_rwlock_tryrdlock(m, v453)
	mBase = m.M
	if v456 != int32(10) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v530 = v240
	goto L12
L167:
	;
	goto L165
L168:
	;
	goto L167
L169:
	;
	v461 = int32(-100)
	goto L170
L170:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v463 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v476 = F___pthread_rwlock_tryrdlock(m, v453)
	mBase = m.M
	if v476 != int32(10) {
		goto L168
	} else {
		goto L178
	}
L172:
	;
	goto L171
L173:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v466 != 0 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v467 = base.AtomicFence(m)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v468 == int32(0) {
		goto L172
	} else {
		goto L175
	}
L175:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v471 != 0 {
		goto L172
	} else {
		goto L176
	}
L176:
	;
	v472 = base.AtomicFence(m)
	v474 = v461 + int32(2)
	if v474 != 0 {
		v461 = v474
		goto L170
	} else {
		goto L177
	}
L177:
	;
	goto L172
L178:
	;
	goto L179
L179:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v483 = int32(2147483647)
	if v482&v483 != v483 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	goto L168
L181:
	;
	v518 = F___pthread_rwlock_tryrdlock(m, v453)
	mBase = m.M
	if v518 == int32(10) {
		goto L179
	} else {
		goto L191
	}
L182:
	;
	goto L183
L183:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v494 = base.AtomicRmwCmpxchg32(m, v453, int32(4), v490, v490+int32(1))
	if v490 != v494 {
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v496 = int32(-1)
	v498 = base.AtomicRmwCmpxchg32(m, v453, int32(0), v482, v496)
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v501 = F___timedwait(m, v453, v496)
	mBase = m.M
	goto L186
L185:
	;
	goto L184
L186:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v509 = base.AtomicRmwCmpxchg32(m, v453, int32(4), v505, v505-int32(1))
	if v505 != v509 {
		goto L186
	} else {
		goto L188
	}
L187:
	;
	if v501 == int32(0) {
		goto L181
	} else {
		goto L189
	}
L188:
	;
	goto L187
L189:
	;
	if v501 != int32(27) {
		goto L168
	} else {
		goto L190
	}
L190:
	;
	goto L181
L191:
	;
	goto L180
L192:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l1, v537)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L2
	} else {
		goto L193
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v566 = v530
	goto L1
L194:
	;
	v566 = int32(0)
	goto L1
L195:
	;
	goto L196
L196:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l1, v554)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L2
	} else {
		goto L197
	}
L197:
	;
	v560 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v560
	v566 = v560
	goto L1
}
func F__Z23dict_stats_rename_indexPKcS0_S0_S0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v8 = m.G0
	v10 = v8 - int32(528)
	m.G0 = v10
	v15 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16871020), v10+int32(16))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v15 == int32(0) {
			v22 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16871196), v10+int32(16))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v24 = v22
				if v24 == int32(0) {
					v48 = F__Z16pars_info_createv(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8708477), l0)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8647193), l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8664680), l2)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8422987), l3)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v63 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v48, int32(16871712), l4)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											v65 = v63
											m.G0 = v10 + int32(528)
											return v65
										}
									}
								}
							}
						}
					}
				} else {
					v27 = int32(47)
					if v24 == v27 {
						v65 = v27
						m.G0 = v10 + int32(528)
						return v65
					} else {
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405098, 0, 1))))
						if v31 != 0 {
							v65 = v27
							m.G0 = v10 + int32(528)
							return v65
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(16)
							F__Z15sql_print_errorPKcz(m, int32(8517121), v10)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v65 = v27
								m.G0 = v10 + int32(528)
								return v65
							}
						}
					}
				}
			}
		} else {
			v24 = v15
			if v24 == int32(0) {
				v48 = F__Z16pars_info_createv(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8708477), l0)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8647193), l1)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8664680), l2)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v48, int32(8422987), l3)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									v63 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v48, int32(16871712), l4)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v65 = v63
										m.G0 = v10 + int32(528)
										return v65
									}
								}
							}
						}
					}
				}
			} else {
				v27 = int32(47)
				if v24 == v27 {
					v65 = v27
					m.G0 = v10 + int32(528)
					return v65
				} else {
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405098, 0, 1))))
					if v31 != 0 {
						v65 = v27
						m.G0 = v10 + int32(528)
						return v65
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(16)
						F__Z15sql_print_errorPKcz(m, int32(8517121), v10)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v65 = v27
							m.G0 = v10 + int32(528)
							return v65
						}
					}
				}
			}
		}
	}
}
