package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_uca_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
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
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v212 int32
	_ = v212
	var v234 int32
	_ = v234
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v354 int32
	_ = v354
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v504 int32
	_ = v504
	var v526 int32
	_ = v526
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v557 int32
	_ = v557
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966744, 0, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v557
L2:
	;
	v22 = m.T0[v20].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l3 != l4 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v22 != 0 {
		v557 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	if v31 == l4 {
		goto L57
	} else {
		goto L58
	}
L9:
	;
	v29 = l1
	v31 = l3
	goto L12
L10:
	;
	v251 = l1
	goto L11
L11:
	;
	v557 = base.B2i32(v251 != l2)
	goto L1
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v31, l4)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v251 = v248
	goto L11
L14:
	;
	if v47 <= int32(0) {
		v557 = int32(1)
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v51 == l7 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v54 = v31 + v47
	v56 = base.B2i32(l5 != v51) | base.B2i32(base.Ui32(l4) <= base.Ui32(v54))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v54, l4)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	v69 = v54
	goto L19
L19:
	;
	v72 = int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v29, l2)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	if v64 <= int32(0) {
		v557 = int32(1)
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v69 = v54 + v64
	goto L19
L22:
	;
	if v77 <= int32(0) {
		v557 = v72
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v56&base.B2i32(v81 == l6) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v101 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	goto L26
L26:
	;
	v248 = v29 + v77
	if v69 != l4 {
		v29 = v248
		v31 = v69
		goto L12
	} else {
		goto L56
	}
L27:
	;
	if v234 != 0 {
		v557 = v72
		goto L1
	} else {
		goto L55
	}
L28:
	;
	goto L27
L29:
	;
	v102 = base.B2i32(v86 != v81)
	v103 = int32(255)
	v107 = int32(8)
	v108 = int32(base.Ui32(v86) >> (uint(v107) % 32))
	v112 = int32(base.Ui32(v81) >> (uint(v107) % 32))
	v116 = int32(4)
	v124 = v101
	goto L32
L30:
	;
	goto L31
L31:
	;
	v234 = int32(0)
	goto L28
L32:
	;
	if v124&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	v135 = int32(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 4)))
	v137 = v136 + v116
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(4))), 0, 4)))
	if base.Ui32(v140) < base.Ui32(v86) {
		v159 = v135
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v212 = int32(base.Ui32(v124) >> (uint(int32(1)) % 32))
	if v212 != 0 {
		v116 = v116 + int32(40)
		v124 = v212
		goto L32
	} else {
		goto L54
	}
L37:
	;
	if base.Ui32(v140) < base.Ui32(v81) {
		v197 = v102
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(4))), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v108<<(uint(int32(2))%32))), 0, 4)))
	if v148 == int32(0) {
		v159 = v135
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v108)), 0, 1))))
	v159 = v148 + v86&v103*v153<<(uint(int32(1))%32)
	goto L37
L40:
	;
	if v197 != 0 {
		v234 = v197
		goto L28
	} else {
		goto L53
	}
L41:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(4))), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v112<<(uint(int32(2))%32))), 0, 4)))
	if v165 == int32(0) {
		v197 = v102
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if v159 == int32(0) {
		v197 = v102
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v170 = int32(1)
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v112)), 0, 1))))
	v178 = v165 + v81&v103*v174<<(uint(v170)%32)
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))))
	if v171 != v179 {
		v234 = v170
		goto L28
	} else {
		goto L44
	}
L44:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v108)), 0, 1))))
	if base.Ui32(v174) < base.Ui32(v182) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v186 = F_memcmp(m, v159, v178, v174<<(uint(int32(1))%32))
	mBase = m.M
	if v186 != 0 {
		v234 = v170
		goto L28
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v192 = v182 << (uint(int32(1)) % 32)
	v193 = F_memcmp(m, v159, v178, v192)
	mBase = m.M
	if base.Ui32(v174) <= base.Ui32(v182) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v174<<(uint(int32(1))%32))), 0, 2))))
	v197 = v190
	goto L40
L49:
	;
	v197 = v193
	goto L40
L50:
	;
	goto L51
L51:
	;
	if v193 != 0 {
		v234 = v170
		goto L28
	} else {
		goto L52
	}
L52:
	;
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v192)), 0, 2))))
	v197 = v196
	goto L40
L53:
	;
	goto L36
L54:
	;
	goto L33
L55:
	;
	goto L26
L56:
	;
	goto L13
L57:
	;
	v557 = int32(0)
	goto L1
L58:
	;
	goto L59
L59:
	;
	v268 = v29
	v270 = v31
	goto L61
L60:
	;
	if v268 == l2 {
		goto L73
	} else {
		goto L74
	}
L61:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 20, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v270, l4)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L5
	} else {
		goto L63
	}
L62:
	;
	v557 = int32(0)
	goto L1
L63:
	;
	if v286 <= int32(0) {
		v557 = int32(1)
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if l7 == v290 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v292 = v270 + v286
	if v292 != l4 {
		v270 = v292
		goto L61
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if l6 != v290 {
		goto L60
	} else {
		goto L69
	}
L68:
	;
	v557 = int32(0)
	goto L1
L69:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 20, 4)))
	v301 = m.T0[v300].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v268, l2)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L5
	} else {
		goto L70
	}
L70:
	;
	if v301 <= int32(0) {
		v557 = int32(1)
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v306 = v270 + v286
	if v306 != l4 {
		v268 = v268 + v301
		v270 = v306
		goto L61
	} else {
		goto L72
	}
L72:
	;
	goto L62
L73:
	;
	v557 = int32(-1)
	goto L1
L74:
	;
	goto L75
L75:
	;
	v311 = int32(1)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 20, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v270, l4)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	if v316 <= int32(0) {
		v557 = v311
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v320 = v270 + v316
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v321 != l5 {
		v334 = v320
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v338 = v268
	goto L83
L79:
	;
	if base.Ui32(l4) <= base.Ui32(v320) {
		v334 = v320
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 20, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v320, l4)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	if v328 <= int32(0) {
		v557 = v311
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v334 = v328 + v320
	goto L78
L83:
	;
	if v338 == l2 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v557 = v544
	goto L1
L85:
	;
	v557 = int32(-1)
	goto L1
L86:
	;
	goto L87
L87:
	;
	v354 = v338
	goto L89
L88:
	;
	v544 = F_my_wildcmp_uca_impl(m, l0, v376, l2, v334, l4, l5, l6, l7, l8+int32(1))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L5
	} else {
		goto L123
	}
L89:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 20, 4)))
	v372 = m.T0[v371].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v354, l2)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L5
	} else {
		goto L91
	}
L90:
	;
	v557 = int32(-1)
	goto L1
L91:
	;
	if v372 <= int32(0) {
		v557 = int32(1)
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v376 = v354 + v372
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v393 != 0 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	if v526 == int32(0) {
		goto L88
	} else {
		goto L121
	}
L94:
	;
	goto L93
L95:
	;
	v394 = base.B2i32(v377 != v378)
	v395 = int32(255)
	v399 = int32(8)
	v400 = int32(base.Ui32(v377) >> (uint(v399) % 32))
	v404 = int32(base.Ui32(v378) >> (uint(v399) % 32))
	v408 = int32(4)
	v416 = v393
	goto L98
L96:
	;
	goto L97
L97:
	;
	v526 = int32(0)
	goto L94
L98:
	;
	if v416&int32(1) != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	v427 = int32(0)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 4)))
	v429 = v428 + v408
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429-int32(4))), 0, 4)))
	if base.Ui32(v432) < base.Ui32(v377) {
		v451 = v427
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v504 = int32(base.Ui32(v416) >> (uint(int32(1)) % 32))
	if v504 != 0 {
		v408 = v408 + int32(40)
		v416 = v504
		goto L98
	} else {
		goto L120
	}
L103:
	;
	if base.Ui32(v432) < base.Ui32(v378) {
		v489 = v394
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+int32(4))), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+v400<<(uint(int32(2))%32))), 0, 4)))
	if v440 == int32(0) {
		v451 = v427
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+v400)), 0, 1))))
	v451 = v440 + v377&v395*v445<<(uint(int32(1))%32)
	goto L103
L106:
	;
	if v489 != 0 {
		v526 = v489
		goto L94
	} else {
		goto L119
	}
L107:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+int32(4))), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v404<<(uint(int32(2))%32))), 0, 4)))
	if v457 == int32(0) {
		v489 = v394
		goto L106
	} else {
		goto L108
	}
L108:
	;
	if v451 == int32(0) {
		v489 = v394
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v462 = int32(1)
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 2))))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+v404)), 0, 1))))
	v470 = v457 + v378&v395*v466<<(uint(v462)%32)
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 2))))
	if v463 != v471 {
		v526 = v462
		goto L94
	} else {
		goto L110
	}
L110:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+v400)), 0, 1))))
	if base.Ui32(v466) < base.Ui32(v474) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v478 = F_memcmp(m, v451, v470, v466<<(uint(int32(1))%32))
	mBase = m.M
	if v478 != 0 {
		v526 = v462
		goto L94
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v484 = v474 << (uint(int32(1)) % 32)
	v485 = F_memcmp(m, v451, v470, v484)
	mBase = m.M
	if base.Ui32(v466) <= base.Ui32(v474) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v466<<(uint(int32(1))%32))), 0, 2))))
	v489 = v482
	goto L106
L115:
	;
	v489 = v485
	goto L106
L116:
	;
	goto L117
L117:
	;
	if v485 != 0 {
		v526 = v462
		goto L94
	} else {
		goto L118
	}
L118:
	;
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470+v484)), 0, 2))))
	v489 = v488
	goto L106
L119:
	;
	goto L102
L120:
	;
	goto L99
L121:
	;
	if v376 != l2 {
		v354 = v376
		goto L89
	} else {
		goto L122
	}
L122:
	;
	goto L90
L123:
	;
	if int32(0) < v544 {
		v338 = v376
		goto L83
	} else {
		goto L124
	}
L124:
	;
	goto L84
}
func F_my_wildcmp_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_utf8mb4_general_ci_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
