package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z18binlog_recover_endy(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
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
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v220 int64
	_ = v220
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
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
	var v261 int32
	_ = v261
	var v263 int64
	_ = v263
	var v265 int64
	_ = v265
	var v269 int64
	_ = v269
	var v275 int64
	_ = v275
	var v280 int32
	_ = v280
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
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
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v366 int32
	_ = v366
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616551, 0, 1))))
	if v8 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = m.G0
	v13 = v11 - int32(4032)
	m.G0 = v13
	goto L5
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	if v352 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L5:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616552, 0, 1))))
	if v16&int32(1) != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4))) = int32(-1)
	goto L4
L7:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L100
	} else {
		goto L101
	}
L8:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v324 < int32(0) {
		goto L4
	} else {
		goto L94
	}
L9:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616553, 0, 1))))
	if v20 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v275 = v269
	goto L83
L11:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8)))
	v269 = v24
	goto L10
L12:
	;
	goto L13
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4)))
	if v26 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v58 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L15:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v30 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v33 = F__ZN15binlog_recovery13open_cur_fileEv(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	v37 = v30
	goto L18
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	v42 = F__Z17crc32_pwrite_pageiPhjm(m, v37, v39, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L21
	}
L19:
	;
	if v33 != 0 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v37 = v36
	goto L18
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if v42 != v45 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612540, 0, 4))) = v48
	if v42 == v48 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	base.MemoryFill(m, v53, int32(0), v42)
	goto L14
L24:
	;
	v261 = int32(27612496)
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8)))
	v265 = v263 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612496, 0, 8))) = v265
	v269 = v265
	goto L10
L25:
	;
	v61 = m.G0
	v63 = v61 - int32(96)
	m.G0 = v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v66 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	m.G0 = v63 + int32(96)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	if v232 < int32(0) {
		goto L24
	} else {
		goto L75
	}
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v71 = int32(0)
	v73 = F__Z16crc32_pread_pageiPhjm(m, v66, v70, v71, v71)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	if v73 <= int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	F__Z17sql_print_warningPKcz(m, int32(8410598), int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m, v82, v63+int32(32))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L33
	}
L32:
	;
	goto L26
L33:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 93, 1))))
	if v87 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__Z17sql_print_warningPKcz(m, int32(8410534), int32(0))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 92, 1))))
	if v94 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L26
L38:
	;
	F__Z17sql_print_warningPKcz(m, int32(8410654), int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L7
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 8)))
	v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v107 = int32(0)
	v109 = F_my_chsize(m, v102, v103<<(uint(v105)%64), v107, v107)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L7
	} else {
		goto L42
	}
L41:
	;
	goto L26
L42:
	;
	if v109 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v111 = m.G1
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(368))), 0, 4)))
	goto L46
L44:
	;
	goto L45
L45:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612536, 0, 4)))
	v126 = base.I64_extend_i32_u(v123 + int32(1))
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 8)))
	if base.Ui64(v127) <= base.Ui64(v126) {
		goto L26
	} else {
		goto L48
	}
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v115
	F__Z17sql_print_warningPKcz(m, int32(8881824), v63+int32(16))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v135 = v126
	v136 = v132
	v137 = v123 + int32(2)
	goto L49
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v147 = F_my_pread(m, v140, v142, v136, v135<<(uint(v144)%64), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L7
	} else {
		goto L51
	}
L50:
	;
	goto L26
L51:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v147) < base.Ui32(v150) {
		goto L26
	} else {
		goto L52
	}
L52:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v154 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v217 = base.I64_extend_i32_u(v137)
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 48, 8)))
	if base.Ui64(v217) < base.Ui64(v220) {
		v135 = v217
		v136 = v216
		v137 = v137 + int32(1)
		goto L49
	} else {
		goto L74
	}
L54:
	;
	v157 = int32(1)
	v160 = v150 - v157
	v161 = int32(0)
	if v160 == v161 {
		v185 = v161
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	if v150 != 0 {
		goto L67
	} else {
		goto L68
	}
L57:
	;
	if v185 == int32(0) {
		v216 = v150
		goto L53
	} else {
		goto L66
	}
L58:
	;
	goto L57
L59:
	;
	v166 = v153
	v167 = v153 + v157
	v168 = v160
	goto L60
L60:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	if v172 == v173 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v185 = v172 - v173
	goto L58
L62:
	;
	v175 = int32(1)
	v180 = v168 - v175
	if v180 != 0 {
		v166 = v166 + v175
		v167 = v167 + v175
		v168 = v180
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	v185 = v161
	goto L58
L66:
	;
	goto L56
L67:
	;
	base.MemoryFill(m, v153, int32(0), v150)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v202 = F_my_pwrite(m, v193, v195, v197, v135<<(uint(v199)%64), int32(16))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L7
	} else {
		goto L70
	}
L70:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if base.Ui32(v205) <= base.Ui32(v202) {
		v216 = v205
		goto L53
	} else {
		goto L71
	}
L71:
	;
	v207 = m.G1
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(368))), 0, 4)))
	goto L72
L72:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v211
	F__Z17sql_print_warningPKcz(m, int32(8882393), v63)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L7
	} else {
		goto L73
	}
L73:
	;
	goto L26
L74:
	;
	goto L50
L75:
	;
	goto L76
L76:
	;
	v236 = F_my_sync(m, v232, int32(16))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612504, 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4))) = int32(-1)
	goto L24
L78:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L7
	} else {
		goto L82
	}
L79:
	;
	if v236 != 0 {
		goto L24
	} else {
		goto L80
	}
L80:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612532, 0, 4)))
	v241 = F_my_close(m, v239, int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L77
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612484, 0, 4)))
	if v280 <= int32(0) {
		goto L8
	} else {
		goto L85
	}
L85:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612448, 0, 8)))
	if base.Ui64(v284) < base.Ui64(v275) {
		goto L8
	} else {
		goto L86
	}
L86:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612492, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v287
	v296 = F_snprintf(m, v13+int32(32), int32(4000), int32(8708570), v13+int32(16))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L7
	} else {
		goto L87
	}
L87:
	;
	v301 = F_my_delete(m, v13+int32(32), int32(16))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L7
	} else {
		goto L88
	}
L88:
	;
	if v301 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v303 = m.G1
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(368))), 0, 4)))
	goto L92
L90:
	;
	goto L91
L91:
	;
	v275 = v275 + int64(1)
	goto L83
L92:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v13 + int32(32)
	F__Z17sql_print_warningPKcz(m, int32(8881940), v13)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L7
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	goto L95
L95:
	;
	v328 = F_my_close(m, v324, int32(0))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L6
L97:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L7
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	return
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v366 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616551, 0, 1))) = uint8(v366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612488, 0, 4))) = v366
	m.G0 = v13 + int32(4032)
	goto L3
L103:
	;
	F_dlfree(m, v352)
	mBase = m.M
	goto L102
L104:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v356 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v360 = F_malloc_usable_size(m, v352)
	mBase = m.M
	v363 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v360))
	goto L103
}
func F__Z18cmp_rec_rec_simplePKhS0_PKtS2_PK12dict_index_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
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
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v387 int32
	_ = v387
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v469 int32
	_ = v469
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v747 int32
	_ = v747
	var v784 int32
	_ = v784
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v913 int32
	_ = v913
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(28))), 0, 4)))
	v26 = int32(base.Ui32(v22)>>(uint(int32(10))%32)) & int32(1023)
	if v26 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v913
L2:
	;
	v793 = l4 + int32(32)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	if base.Ui32(v794&int32(1023)) <= base.Ui32(v784) {
		goto L149
	} else {
		goto L150
	}
L3:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 1))))
	if v206&int32(128) == int32(0) {
		v784 = v198
		goto L2
	} else {
		goto L33
	}
L4:
	;
	v198 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v30 = int32(6)
	v31 = l3 + v30
	v34 = int32(-1)
	v37 = l2 + v30
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
	v40 = v38 & int32(49152)
	if v40 == int32(32768) {
		v48 = v34
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(40))), 0, 4)))
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))))
	v52 = v50 & int32(49152)
	if v52 == int32(32768) {
		v60 = v34
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v40 == int32(49152) {
		v48 = int32(-2)
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v48 = v38 & int32(16383)
	goto L7
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(10))), 0, 1))))
	v71 = F__Z8cmp_datammbPKhmS0_m(m, v62, v63, int32(base.Ui32(v66)>>(uint(int32(6))%32))&int32(1), l0, v48, l1, v60)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	if v52 == int32(49152) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v60 = int32(-2)
	goto L10
L13:
	;
	goto L14
L14:
	;
	v60 = v50 & int32(16383)
	goto L10
L15:
	;
	return int32(0)
L16:
	;
	if v71 != 0 {
		v913 = v71
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v75 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
	v77 = base.B2i32(v75 < int32(-16384))
	if v26 != int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v92 = int32(20)
	v94 = v77
	v97 = v37
	v99 = v31
	v100 = v26 - int32(1)
	goto L21
L19:
	;
	v175 = v77
	goto L20
L20:
	;
	if v175&int32(1) != 0 {
		v784 = v26
		goto L2
	} else {
		goto L32
	}
L21:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))))
	v106 = v104 & int32(16383)
	v109 = v97 + int32(2)
	v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
	v112 = v110 & int32(49152)
	if v112 == int32(32768) {
		v121 = int32(-1)
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v175 = v163
	goto L20
L23:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	v124 = v122 & int32(16383)
	v127 = v99 + int32(2)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))))
	v130 = v128 & int32(49152)
	if v130 == int32(32768) {
		v139 = int32(-1)
		goto L26
	} else {
		goto L27
	}
L24:
	;
	if v112 == int32(49152) {
		v121 = int32(-2)
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v121 = v110&int32(16383) - v106
	goto L23
L26:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(40))), 0, 4)))
	v141 = v140 + v92
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141-int32(8))), 0, 4)))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 1))))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(2))), 0, 1))))
	v156 = F__Z8cmp_datammbPKhmS0_m(m, v145, v146, int32(base.Ui32(v149)>>(uint(int32(6))%32))&int32(1), l0+v106, v121, l1+v124, v139)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L15
	} else {
		goto L29
	}
L27:
	;
	if v130 == int32(49152) {
		v139 = int32(-2)
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v139 = v128&int32(16383) - v124
	goto L26
L29:
	;
	if v156 != 0 {
		v913 = v156
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v160 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
	v163 = base.B2i32(v160 < int32(-16384)) | v94
	v165 = v100 - int32(1)
	if v165 != 0 {
		v92 = v92 + int32(12)
		v94 = v163
		v97 = v109
		v99 = v127
		v100 = v165
		goto L21
	} else {
		goto L31
	}
L31:
	;
	goto L22
L32:
	;
	v198 = v26
	goto L3
L33:
	;
	v211 = int32(0)
	if l5 == v211 {
		v913 = v211
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v215 = m.G0
	v217 = v215 - int32(16)
	m.G0 = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 588, 4)))
	if v220 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v234 = int32(0)
	goto L38
L36:
	;
	goto L37
L37:
	;
	m.G0 = v217 + int32(16)
	return int32(0)
L38:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 116, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v234<<(uint(int32(2))%32))), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 192, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32) int32)(m, v248)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L15
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	v256 = v217 + int32(12)
	if v256 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v747 = v234 + int32(1)
	if v747 != v220 {
		v234 = v747
		goto L38
	} else {
		goto L148
	}
L42:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v720 == int32(0) {
		goto L41
	} else {
		goto L147
	}
L43:
	;
	if v400 == int32(-1) {
		goto L42
	} else {
		goto L91
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4))) = int32(-1)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	goto L49
L47:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 1))))
	if v271&int32(64) != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 52, 4)))
	v269 = v266 + v234*int32(20)
	goto L47
L51:
	;
	v400 = v387
	goto L43
L52:
	;
	v274 = int32(-1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	v279 = int32(base.Ui32(v275)>>(uint(int32(20))%32)) & int32(1023)
	if v279 == int32(0) {
		v387 = v274
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(32))), 0, 4)))
	v307 = v305 & int32(1023)
	if v307 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v284 = int32(0)
	v287 = v282
	goto L56
L56:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(8))), 0, 2))))
	if v293&int32(4095) != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v387 = v274
	goto L51
L58:
	;
	v301 = v284 + int32(1)
	if v279 != v301 {
		v284 = v301
		v287 = v287 + int32(12)
		goto L56
	} else {
		goto L61
	}
L59:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if v296 != v269 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v400 = v284
	goto L43
L61:
	;
	goto L57
L62:
	;
	v387 = int32(-1)
	goto L51
L63:
	;
	goto L64
L64:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v313 = int32(0)
	v315 = v310
	goto L67
L67:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	if v319 == v269 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L62
L69:
	;
	if v256 == int32(0) {
		v387 = v313
		goto L51
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v327 = v313 + int32(1)
	if v307 != v327 {
		v313 = v327
		v315 = v315 + int32(12)
		goto L67
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4))) = v313
	v400 = v313
	goto L43
L73:
	;
	goto L68
L91:
	;
	v404 = v400 << (uint(int32(1)) % 32)
	v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6)+v404)), 0, 2))))
	if v406&int32(49152) == int32(16384) {
		goto L42
	} else {
		goto L92
	}
L92:
	;
	if base.Ui32(v406) <= base.Ui32(int32(49151)) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v436 == int32(-1) {
		goto L42
	} else {
		goto L101
	}
L94:
	;
	if v400 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426+v400*int32(12))), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 12, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16, 4)))
	v435 = v431
	v436 = v432
	goto L93
L97:
	;
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+(l2+int32(4)))), 0, 2))))
	v418 = v414 & int32(16383)
	goto L99
L98:
	;
	v418 = int32(0)
	goto L99
L99:
	;
	if base.I32_extend16_s(v406) < int32(-16384) {
		goto L42
	} else {
		goto L100
	}
L100:
	;
	v435 = l0 + v418
	v436 = v406&int32(16383) - v418
	goto L93
L101:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v439 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 102, 1))))
	v444 = v440 & (v441 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v444)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+v400*int32(12))), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 152, 4)))
	v454 = m.T0[v453].(func(*base.Module, int32) int32)(m, v248)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L15
	} else {
		goto L105
	}
L105:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v456) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 1, 1))))
	if v708&int32(2) != 0 {
		goto L41
	} else {
		goto L146
	}
L107:
	;
	v569 = (v548 - v451) & int32(7)
	if v569 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L108:
	;
	v548 = v469
	v550 = v435
	goto L107
L109:
	;
	base.MemoryCopy(m, v545, v435, v436)
	goto L41
L110:
	;
	if v436 == int32(0) {
		goto L41
	} else {
		goto L134
	}
L111:
	;
	v460 = int32(1) << (uint(v456) % 32)
	if v460&int32(4114) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v535 == int32(0) {
		goto L41
	} else {
		goto L133
	}
L113:
	;
	if v460&int32(16416) != 0 {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 192, 4)))
	v519 = m.T0[v518].(func(*base.Module, int32) int32)(m, v248)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L15
	} else {
		goto L125
	}
L116:
	;
	if v456 != int32(6) {
		goto L110
	} else {
		goto L117
	}
L117:
	;
	v469 = v436 + v451
	if v436 == int32(0) {
		goto L106
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(v436) < base.Ui32(int32(16)) {
		goto L108
	} else {
		goto L119
	}
L119:
	;
	if base.B2i32(base.Ui32(v435) < base.Ui32(v469))&base.B2i32(base.Ui32(v451) < base.Ui32(v436+v435)) != 0 {
		goto L108
	} else {
		goto L120
	}
L120:
	;
	v481 = v436 & int32(-16)
	v485 = v469 - int32(16)
	v492 = v435
	v501 = v481
	goto L121
L121:
	;
	v503 = int32(0)
	base.Simd_p_fx196(m, v492, v485, 0x0, 0x0)
	v510 = int32(16)
	v515 = v501 - v510
	if v515 != 0 {
		v485 = v485 - v510
		v492 = v492 + v510
		v501 = v515
		goto L121
	} else {
		goto L123
	}
L122:
	;
	if v436 == v481 {
		goto L106
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	v548 = v469 - v481
	v550 = v435 + v481
	goto L107
L125:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 240, 4)))
	v523 = m.T0[v522].(func(*base.Module, int32) int32)(m, v248)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L15
	} else {
		goto L126
	}
L126:
	;
	if v523 == int32(15) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 228, 4)))
	v529 = m.T0[v528].(func(*base.Module, int32) int32)(m, v248)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L15
	} else {
		goto L130
	}
L128:
	;
	v534 = v451
	goto L129
L129:
	;
	if v436 != 0 {
		v545 = v534
		goto L109
	} else {
		goto L132
	}
L130:
	;
	v532 = F__Z28row_mysql_store_true_var_lenPhmm(m, v451, v436, v454-v529)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L15
	} else {
		goto L131
	}
L131:
	;
	v534 = v532
	goto L129
L132:
	;
	goto L41
L133:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))))
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 102, 1))))
	v540 = v538 | v539
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))) = uint8(v540)
	goto L41
L134:
	;
	v545 = v451
	goto L109
L135:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v451-v548) {
		goto L106
	} else {
		goto L142
	}
L136:
	;
	v600 = v548
	v601 = v550
	goto L135
L137:
	;
	goto L138
L138:
	;
	v573 = v548
	v574 = v550
	v578 = v569
	goto L139
L139:
	;
	v591 = int32(1)
	v592 = v573 - v591
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))) = uint8(v593)
	v596 = v574 + v591
	v598 = v578 - v591
	if v598 != 0 {
		v573 = v592
		v574 = v596
		v578 = v598
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v600 = v592
	v601 = v596
	goto L135
L141:
	;
	goto L140
L142:
	;
	v622 = v600
	v623 = v601
	goto L143
L143:
	;
	v640 = int32(1)
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v640)), 0, 1))) = uint8(v642)
	v644 = int32(2)
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v640)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v644)), 0, 1))) = uint8(v648)
	v650 = int32(3)
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v644)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v650)), 0, 1))) = uint8(v654)
	v656 = int32(4)
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v650)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v656)), 0, 1))) = uint8(v660)
	v662 = int32(5)
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v656)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v662)), 0, 1))) = uint8(v666)
	v668 = int32(6)
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v662)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v668)), 0, 1))) = uint8(v672)
	v674 = int32(7)
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v668)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622-v674)), 0, 1))) = uint8(v678)
	v680 = int32(8)
	v681 = v622 - v680
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+v674)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 1))) = uint8(v684)
	if v681 != v451 {
		v622 = v681
		v623 = v623 + v680
		goto L143
	} else {
		goto L145
	}
L144:
	;
	goto L106
L145:
	;
	goto L144
L146:
	;
	v712 = v469 - int32(1)
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 1))))
	v715 = v713 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 1))) = uint8(v715)
	goto L41
L147:
	;
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))))
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 102, 1))))
	v725 = v723 | v724
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))) = uint8(v725)
	goto L41
L148:
	;
	goto L39
L149:
	;
	return int32(0)
L150:
	;
	goto L151
L151:
	;
	v803 = v784 << (uint(int32(1)) % 32)
	v808 = l2
	v809 = l3
	v817 = v784
	v820 = v784 * int32(12)
	goto L152
L152:
	;
	if v817 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	return int32(0)
L154:
	;
	v828 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v803+int32(4))), 0, 2))))
	v832 = v828 & int32(16383)
	goto L156
L155:
	;
	v832 = int32(0)
	goto L156
L156:
	;
	v837 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v803+int32(6))), 0, 2))))
	v839 = v837 & int32(49152)
	if v839 == int32(32768) {
		v848 = int32(-1)
		goto L157
	} else {
		goto L158
	}
L157:
	;
	if v817 != 0 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	if v839 == int32(49152) {
		v848 = int32(-2)
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v848 = v837&int32(16383) - v832
	goto L157
L160:
	;
	v852 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v803+int32(4))), 0, 2))))
	v856 = v852 & int32(16383)
	goto L162
L161:
	;
	v856 = int32(0)
	goto L162
L162:
	;
	v861 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+v803+int32(6))), 0, 2))))
	v863 = v861 & int32(49152)
	if v863 == int32(32768) {
		v872 = int32(-1)
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(40))), 0, 4)))
	v874 = v873 + v820
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 4)))
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 4, 1))))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 4)))
	v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874+int32(10))), 0, 1))))
	v887 = F__Z8cmp_datammbPKhmS0_m(m, v876, v877, int32(base.Ui32(v880)>>(uint(int32(6))%32))&int32(1), l0+v832, v848, l1+v856, v872)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L15
	} else {
		goto L166
	}
L164:
	;
	if v863 == int32(49152) {
		v872 = int32(-2)
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v872 = v861&int32(16383) - v856
	goto L163
L166:
	;
	if v887 != 0 {
		v913 = v887
		goto L1
	} else {
		goto L167
	}
L167:
	;
	v891 = int32(2)
	v896 = v817 + int32(1)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	if base.Ui32(v896) < base.Ui32(v897&int32(1023)) {
		v808 = v808 + v891
		v809 = v809 + v891
		v817 = v896
		v820 = v820 + int32(12)
		goto L152
	} else {
		goto L168
	}
L168:
	;
	goto L153
}
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v429 int32
	_ = v429
	var v438 int32
	_ = v438
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v611 int64
	_ = v611
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int64
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v634 int64
	_ = v634
	var v639 int64
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v701 int32
	_ = v701
	var v705 int64
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v720 int32
	_ = v720
	var v729 int32
	_ = v729
	var v740 int32
	_ = v740
	var v742 int64
	_ = v742
	var v744 int64
	_ = v744
	var v750 int32
	_ = v750
	var v752 int64
	_ = v752
	var v754 int64
	_ = v754
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v762 int64
	_ = v762
	var v764 int64
	_ = v764
	var v766 int64
	_ = v766
	var v769, v769__h uint64
	_, _ = v769, v769__h
	var v776 int32
	_ = v776
	var v778 int64
	_ = v778
	var v780 int64
	_ = v780
	var v782 int64
	_ = v782
	var v788 int32
	_ = v788
	var v790 int64
	_ = v790
	var v792 int64
	_ = v792
	var v795, v795__h uint64
	_, _ = v795, v795__h
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v804 int64
	_ = v804
	var v806 int64
	_ = v806
	var v809, v809__h uint64
	_, _ = v809, v809__h
	var v816 int32
	_ = v816
	var v818 int64
	_ = v818
	var v820 int64
	_ = v820
	var v826 int32
	_ = v826
	var v828 int64
	_ = v828
	var v831, v831__h uint64
	_, _ = v831, v831__h
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v840 int64
	_ = v840
	var v843, v843__h uint64
	_, _ = v843, v843__h
	var v850 int32
	_ = v850
	var v853, v853__h uint64
	_, _ = v853, v853__h
	var v856 int32
	_ = v856
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v867 int64
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v885 int32
	_ = v885
	var v888, v888__h uint64
	_, _ = v888, v888__h
	var v894 int32
	_ = v894
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	v5 = int32(0)
	v9, v9__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(1312)
	m.G0 = v15
	base.Simd_p_v128_store(m, l3, v5, v9, v9__h)
	base.Simd_p_v128_store(m, l3, int32(16), v9, v9__h)
	base.Simd_p_v128_store(m, l3, int32(32), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 616, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 632, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 624, 8))) = int64(429496729700)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 620, 4))) = v15 + int32(640)
	goto L3
L1:
	;
	v906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))))
	if v906 == int32(1) {
		goto L225
	} else {
		goto L226
	}
L2:
	;
	v894 = int32(0)
	goto L1
L3:
	;
	if l2 == int32(7) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	if v861 != 0 {
		v894 = v856
		goto L1
	} else {
		goto L224
	}
L5:
	;
	v866 = int32(m.ExcTag)
	v867 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v870 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))))
	if v870 == int32(1) {
		goto L215
	} else {
		goto L216
	}
L6:
	;
	switch l2 {
	case 0:
		goto L184
	case 1:
		goto L183
	case 2:
		goto L182
	case 3:
		goto L181
	case 4:
		goto L180
	case 5:
		goto L179
	case 6:
		goto L177
	case 7:
		goto L176
	case 8:
		goto L178
	case 9:
		goto L175
	case 10:
		goto L174
	case 11:
		goto L172
	case 12:
		goto L171
	case 13:
		goto L169
	case 14:
		goto L168
	case 15:
		goto L166
	case 16:
		goto L173
	case 17:
		goto L170
	case 18:
		goto L167
	case 19:
		goto L165
	default:
		v894 = int32(0)
		goto L1
	}
L7:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 160, 4)))
	v644 = m.T0[v643].(func(*base.Module, int32, int32) int32)(m, l1, v15+int32(616))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L5
	} else {
		goto L153
	}
L8:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 132, 4)))
	v622 = m.T0[v621].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L5
	} else {
		goto L146
	}
L9:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if v37 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if int32(8) < l2 {
		goto L7
	} else {
		goto L145
	}
L12:
	;
	v42 = F__ZN4VDecC2EP4Item(m, v15+int32(556), l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v44 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v894 = int32(1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	v49 = v15 + int32(536)
	v54 = F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m, v44, v49, v15+int32(544), v15+int32(16))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 1))) = uint8(v54)
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v56)))
	goto L17
L17:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 548, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))) = uint8(v60)
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 536, 8)))
	if base.Ui64(int64(9223372036854775807)) <= base.Ui64(v62) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v894 = base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v62))
	goto L1
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v67 = v15 + int32(20)
	v68 = int32(0)
	v69 = int32(512)
	base.MemoryFill(m, v67, v68, v69)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 532, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(16058544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 800, 4))) = v69
	v77 = v15 + int32(800)
	v80 = int32(32)
	v89 = m.G0
	v90 = int32(16)
	v91 = v89 - v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
	v97 = base.I32_rem_s(v93-int32(1), int32(9))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v90)), 0, 4)))
	if v93 == v68 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L21
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v62
	v611 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 544, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8))) = v611
	goto L18
L22:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 40, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 1168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8500222)
	v602 = m.T0[v591].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v15+int32(800), int32(512), v594, v15)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L5
	} else {
		goto L143
	}
L23:
	;
	v223 = v212 & int32(65535)
	if int32(0)-v223 == v92 {
		goto L48
	} else {
		goto L49
	}
L24:
	;
	v212 = int32(0)
	v217 = v100
	goto L23
L25:
	;
	goto L26
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v104 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v163 = base.I32_rem_u_s((v150-int32(1))&int32(65535), int32(9))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(int32(2))%32))), 16035024, 4)))
	if v154 < v166 {
		goto L42
	} else {
		goto L43
	}
L28:
	;
	v150 = v93
	v152 = v100
	v154 = v104
	goto L27
L29:
	;
	goto L30
L30:
	;
	v106 = v100 + int32(4)
	v109 = v93 + (v97 ^ int32(-1))
	v111 = v109 & int32(65535)
	if v111 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v212 = int32(0)
	v217 = v106
	goto L23
L32:
	;
	goto L33
L33:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if v115 != 0 {
		v150 = v109
		v152 = v106
		v154 = v115
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v125 = v111
	v129 = v100 + int32(8)
	goto L36
L35:
	;
	v150 = v133
	v152 = v138 - int32(4)
	v154 = v136
	goto L27
L36:
	;
	v133 = v125 - int32(9)
	v135 = v133 & int32(65535)
	if v135 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v212 = int32(0)
	v217 = v129
	goto L23
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v138 = v129 + int32(4)
	if v136 == int32(0) {
		v125 = v135
		v129 = v138
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L35
L42:
	;
	v174 = v150
	v175 = v163
	goto L45
L43:
	;
	v198 = v150
	goto L44
L44:
	;
	v212 = v198
	v217 = v152
	goto L23
L45:
	;
	v182 = int32(1)
	v183 = v174 - v182
	v185 = v175 - v182
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v154 < v190 {
		v174 = v183
		v175 = v185
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v198 = v183
	goto L44
L47:
	;
	goto L46
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = int32(0)
	v231 = int32(1)
	v232 = v91 + int32(12)
	goto L50
L49:
	;
	v231 = v223
	v232 = v217
	goto L50
L50:
	;
	v234 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
	goto L52
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v231) <= base.Ui32(int32(1)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v239 = int32(1)
	goto L56
L55:
	;
	v239 = v231
	goto L56
L56:
	;
	goto L58
L58:
	;
	goto L59
L59:
	;
	v245 = v234 + (v239 + (base.B2i32(v92 != int32(0)) + v92))
	goto L62
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v288
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v288)), 0, 1))) = uint8(v296)
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
	if v298 != 0 {
		goto L88
	} else {
		goto L89
	}
L62:
	;
	goto L63
L63:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v256 = v254 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v256
	if v245 < v254 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v287 = v92
	v288 = v245
	v290 = v231
	v291 = v92
	goto L60
L74:
	;
	goto L75
L75:
	;
	v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
	v260 = int32(0)
	v261 = v245 - v256
	v266 = v261 - base.B2i32(v92 != v260)&base.B2i32(v92 < v261)
	v267 = v92 - v266
	v268 = base.B2i32(v92 < v266)
	if v92 < v266 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v269 = v260
	goto L78
L77:
	;
	v269 = v267
	goto L78
L78:
	;
	v271 = int32(0)
	if v92 < v266 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v276 = v267
	goto L81
L80:
	;
	v276 = v271
	goto L81
L81:
	;
	goto L82
L82:
	;
	goto L84
L84:
	;
	goto L85
L85:
	;
	goto L87
L87:
	;
	v287 = v269
	v288 = v259 + (v269 + v239 + base.B2i32(v269 != v271))
	v290 = v276 + v231
	v291 = v269
	goto L60
L88:
	;
	v299 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v299)
	v303 = v15 + int32(21)
	goto L90
L89:
	;
	v303 = v67
	goto L90
L90:
	;
	if v291 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v459 = v239 - v290 - base.B2i32(v290 == int32(0))
	if v459 != 0 {
		goto L116
	} else {
		goto L117
	}
L92:
	;
	v306 = v303 + v239
	v307 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v307)
	v310 = v306 + int32(1)
	if int32(0) < v291 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v314 = int32(0)
	if v314 < v290 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v429 = v310
	goto L95
L95:
	;
	if v287 == v291 {
		goto L91
	} else {
		goto L114
	}
L96:
	;
	v317 = int32(8)
	goto L98
L97:
	;
	v317 = v314
	goto L98
L98:
	;
	v320 = base.I32_div_s(v317+v290, int32(9))
	v326 = v232 + v320<<(uint(int32(2))%32)
	v327 = v291
	v330 = v310
	goto L99
L99:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v339 = int32(9)
	if base.Ui32(v339) <= base.Ui32(v327) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v429 = v409
	goto L95
L101:
	;
	v342 = v339
	goto L103
L102:
	;
	v342 = v327
	goto L103
L103:
	;
	if v342&int32(1) != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v346 = base.I32_div_s(v338, int32(100000000))
	v348 = v346 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v348)
	v350 = int32(1)
	v360 = v330 + v350
	v361 = (v346*int32(-100000000) + v338) * int32(10)
	v362 = v342 - v350
	goto L106
L105:
	;
	v360 = v330
	v361 = v338
	v362 = v342
	goto L106
L106:
	;
	if v327 != int32(1) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v371 = v360
	v372 = v361
	v375 = v362
	goto L110
L108:
	;
	v409 = v360
	goto L109
L109:
	;
	v419 = int32(9)
	if v419 < v327 {
		v326 = v326 + int32(4)
		v327 = v327 - v419
		v330 = v409
		goto L99
	} else {
		goto L113
	}
L110:
	;
	v380 = base.I32_div_s(v372, int32(100000000))
	v381 = int32(48)
	v382 = v380 + v381
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v382)
	v388 = v380*int32(-100000000) + v372
	v390 = base.I32_div_s(v388, int32(10000000))
	v392 = v390 + v381
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(1))), 0, 1))) = uint8(v392)
	v399 = int32(2)
	v400 = v371 + v399
	v402 = v375 - v399
	if v402 != 0 {
		v371 = v400
		v372 = v390*int32(-1000000000) + v388*int32(100)
		v375 = v402
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v409 = v400
	goto L109
L112:
	;
	goto L111
L113:
	;
	goto L100
L114:
	;
	v438 = v287 - v291
	if v438 == int32(0) {
		goto L91
	} else {
		goto L115
	}
L115:
	;
	base.MemoryFill(m, v429, v80, v438)
	goto L91
L116:
	;
	if v459 != 0 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v462 = v303
	goto L118
L118:
	;
	if v290 != 0 {
		goto L123
	} else {
		goto L124
	}
L119:
	;
	base.MemoryFill(m, v303, v80, v459)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v462 = v303 + v459
	goto L118
L122:
	;
	goto L22
L123:
	;
	if v290 <= int32(0) {
		goto L122
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v573 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v573)
	goto L122
L126:
	;
	v469 = base.I32_div_u_s(v290+int32(8), int32(9))
	v473 = v462 + v290
	v475 = v232 + v469<<(uint(int32(2))%32)
	v481 = v290
	goto L127
L127:
	;
	v488 = v475 - int32(4)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4)))
	v490 = int32(9)
	if base.Ui32(v490) <= base.Ui32(v481) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L122
L129:
	;
	if v481 != int32(1) {
		goto L136
	} else {
		goto L137
	}
L130:
	;
	v493 = v490
	goto L132
L131:
	;
	v493 = v481
	goto L132
L132:
	;
	if v493&int32(1) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v510 = v473
	v511 = v489
	v512 = v493
	goto L129
L134:
	;
	goto L135
L135:
	;
	v498 = int32(1)
	v499 = v473 - v498
	v501 = base.I32_div_s(v489, int32(10))
	v506 = v501*int32(246) + v489 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))) = uint8(v506)
	v510 = v499
	v511 = v501
	v512 = v493 - v498
	goto L129
L136:
	;
	v523 = v511
	v524 = v510 - int32(2)
	v527 = v512
	goto L139
L137:
	;
	v555 = v510
	goto L138
L138:
	;
	v569 = int32(9)
	if v569 < v481 {
		v473 = v555
		v475 = v488
		v481 = v481 - v569
		goto L127
	} else {
		goto L142
	}
L139:
	;
	v532 = base.I32_div_s(v523, int32(10))
	v534 = base.I32_div_s(v523, int32(100))
	v535 = int32(246)
	v538 = int32(48)
	v539 = v532 + v534*v535 + v538
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 1))) = uint8(v539)
	v547 = v532*v535 + v523 + v538
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524+int32(1))), 0, 1))) = uint8(v547)
	v549 = int32(2)
	v550 = v524 - v549
	v552 = v527 - v549
	if v552 != 0 {
		v523 = v534
		v524 = v550
		v527 = v552
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v555 = v550 + int32(2)
	goto L138
L141:
	;
	goto L140
L142:
	;
	goto L128
L143:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v15+int32(800))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L5
	} else {
		goto L144
	}
L144:
	;
	goto L18
L145:
	;
	goto L8
L146:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
	if v624 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v894 = int32(1)
	goto L1
L148:
	;
	goto L149
L149:
	;
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	v627 = int32(1)
	v631 = (v626 ^ v627) & base.B2i32(v622 < int64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))) = uint8(v631)
	v634 = v622 >> (uint(int64(63)) % 64)
	if v626&v627 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v639 = v622
	goto L152
L151:
	;
	v639 = v622 ^ v634 - v634
	goto L152
L152:
	;
	v701 = v626
	v705 = v639
	v706 = v5
	v707 = v5
	goto L6
L153:
	;
	if v644 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v894 = int32(1)
	goto L1
L155:
	;
	goto L156
L156:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 4, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 8, 4)))
	v651 = v649 + v650
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 4)))
	if v650 == int32(0) {
		v688 = v649
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v701 = v688
	v705 = int64(0)
	v706 = v651 - v688
	v707 = v652
	goto L6
L158:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 40, 4)))
	v658 = v650
	v659 = v649
	goto L160
L159:
	;
	if v670 != int32(45) {
		v688 = v659
		goto L157
	} else {
		goto L164
	}
L160:
	;
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+int32(1)+v670)), 0, 1))))
	if v672&int32(8) == int32(0) {
		goto L159
	} else {
		goto L162
	}
L161:
	;
	v688 = v651
	goto L157
L162:
	;
	v677 = int32(1)
	v680 = v658 - v677
	if v680 != 0 {
		v658 = v680
		v659 = v659 + v677
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v683 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))) = uint8(v683)
	v688 = v659 + v683
	goto L157
L165:
	;
	v856 = int32(1)
	v861 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(2), v15+int32(752), v856)
	mBase = m.M
	goto L4
L166:
	;
	v850 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(2), v15+int32(752), int32(0))
	mBase = m.M
	if v850 != 0 {
		goto L212
	} else {
		goto L213
	}
L167:
	;
	v834 = int32(1)
	v839 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(3), v15+int32(752), v834)
	mBase = m.M
	if v839 != 0 {
		v894 = v834
		goto L1
	} else {
		goto L211
	}
L168:
	;
	v826 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(3), v15+int32(752), int32(0))
	mBase = m.M
	if v826 != 0 {
		goto L208
	} else {
		goto L209
	}
L169:
	;
	v816 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(2), v15+int32(752), int32(0))
	mBase = m.M
	if v816 != 0 {
		goto L205
	} else {
		goto L206
	}
L170:
	;
	v798 = int32(1)
	v803 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(4), v15+int32(752), v798)
	mBase = m.M
	if v803 != 0 {
		v894 = v798
		goto L1
	} else {
		goto L204
	}
L171:
	;
	v788 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(4), v15+int32(752), int32(0))
	mBase = m.M
	if v788 != 0 {
		goto L201
	} else {
		goto L202
	}
L172:
	;
	v776 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(3), v15+int32(752), int32(0))
	mBase = m.M
	if v776 != 0 {
		goto L198
	} else {
		goto L199
	}
L173:
	;
	v756 = int32(1)
	v761 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(5), v15+int32(752), v756)
	mBase = m.M
	if v761 != 0 {
		v894 = v756
		goto L1
	} else {
		goto L197
	}
L174:
	;
	v750 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(2), v15+int32(752), int32(0))
	mBase = m.M
	if v750 != 0 {
		goto L194
	} else {
		goto L195
	}
L175:
	;
	v740 = F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m, v701, v706, v707, int32(2), v15+int32(752), int32(0))
	mBase = m.M
	if v740 != 0 {
		goto L191
	} else {
		goto L192
	}
L176:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v705
	goto L2
L177:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v705
	goto L2
L178:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8))) = v705
	goto L2
L179:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v705)
	goto L2
L180:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = uint32(v705)
	goto L2
L181:
	;
	if base.Ui64(int64(613566756)) < base.Ui64(v705) {
		goto L188
	} else {
		goto L189
	}
L182:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = uint32(v705)
	goto L2
L183:
	;
	if base.Ui64(int64(1431655765)) < base.Ui64(v705) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = uint32(v705)
	goto L2
L185:
	;
	v720 = int32(-1)
	goto L187
L186:
	;
	v720 = base.I32_wrap_i64(v705) * int32(3)
	goto L187
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v720
	goto L2
L188:
	;
	v729 = int32(-1)
	goto L190
L189:
	;
	v729 = base.I32_wrap_i64(v705) * int32(7)
	goto L190
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v729
	goto L2
L191:
	;
	v894 = int32(1)
	goto L1
L192:
	;
	goto L193
L193:
	;
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = uint32(v742)
	v744 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = uint32(v744)
	goto L2
L194:
	;
	v894 = int32(1)
	goto L1
L195:
	;
	goto L196
L196:
	;
	v752 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = uint32(v752)
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v754)
	goto L2
L197:
	;
	v762 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = uint32(v762)
	v764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v764)
	v766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v766
	v769, v769__h = base.Simd_p_v128_load(m, v15, int32(776))
	base.Simd_p_v128_store(m, l3, int32(24), v769, v769__h)
	goto L2
L198:
	;
	v894 = int32(1)
	goto L1
L199:
	;
	goto L200
L200:
	;
	v778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = uint32(v778)
	v780 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v780)
	v782 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v782
	goto L2
L201:
	;
	v894 = int32(1)
	goto L1
L202:
	;
	goto L203
L203:
	;
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = uint32(v790)
	v792 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v792)
	v795, v795__h = base.Simd_p_v128_load(m, v15, int32(768))
	base.Simd_p_v128_store(m, l3, int32(16), v795, v795__h)
	goto L2
L204:
	;
	v804 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v804)
	v806 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v806
	v809, v809__h = base.Simd_p_v128_load(m, v15, int32(768))
	base.Simd_p_v128_store(m, l3, int32(24), v809, v809__h)
	goto L2
L205:
	;
	v894 = int32(1)
	goto L1
L206:
	;
	goto L207
L207:
	;
	v818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v818)
	v820 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v820
	goto L2
L208:
	;
	v894 = int32(1)
	goto L1
L209:
	;
	goto L210
L210:
	;
	v828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = uint32(v828)
	v831, v831__h = base.Simd_p_v128_load(m, v15, int32(760))
	base.Simd_p_v128_store(m, l3, int32(16), v831, v831__h)
	goto L2
L211:
	;
	v840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 752, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v840
	v843, v843__h = base.Simd_p_v128_load(m, v15, int32(760))
	base.Simd_p_v128_store(m, l3, int32(24), v843, v843__h)
	goto L2
L212:
	;
	v894 = int32(1)
	goto L1
L213:
	;
	goto L214
L214:
	;
	v853, v853__h = base.Simd_p_v128_load(m, v15, int32(752))
	base.Simd_p_v128_store(m, l3, int32(16), v853, v853__h)
	goto L2
L215:
	;
	v873 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))) = uint8(v873)
	goto L218
L216:
	;
	goto L217
L217:
	;
	{
		m.ExcTag = uint32(v866)
		m.ExcVals[0] = uint64(v867)
		m.ExcPending = 1
	}
	goto L222
L218:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 620, 4)))
	F_my_free(m, v875)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	goto L217
L220:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	goto L219
L222:
	;
	return int32(0)
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	v888, v888__h = base.Simd_p_v128_load(m, v15, int32(752))
	base.Simd_p_v128_store(m, l3, int32(24), v888, v888__h)
	goto L2
L225:
	;
	v909 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))) = uint8(v909)
	goto L228
L226:
	;
	goto L227
L227:
	;
	m.G0 = v15 + int32(1312)
	return v894
L228:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 620, 4)))
	F_my_free(m, v911)
	mBase = m.M
	v913 = m.ExcPending
	if v913 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	goto L227
L230:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L222
	} else {
		goto L232
	}
L231:
	;
	goto L229
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z18innodb_preshutdownv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v102 int64
	_ = v102
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744408, 0, 1))))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v4 + int32(16)
	return
L2:
	;
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744408, 0, 1))) = uint8(v9)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v12 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v189 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4))) = v189
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v192 == v189 {
		goto L53
	} else {
		goto L54
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if int32(1) < v16 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v20) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v24&int32(1) == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v29 = int32(0)
	v33 = m.G0
	v35 = v33 - int32(16)
	m.G0 = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v29
	v42 = F___pthread_mutex_lock(m, int32(18637888))
	mBase = m.M
	v43 = int32(18637952)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
	if v44 != v43 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v79 == int32(0) {
		goto L4
	} else {
		goto L24
	}
L10:
	;
	v49 = v44
	goto L13
L11:
	;
	goto L12
L12:
	;
	v76 = F___pthread_mutex_unlock(m, int32(18637888))
	mBase = m.M
	goto L22
L13:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v52 = v35 + int32(12)
	v54 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v49, int32(112), 4)))))
	switch v54 - int32(2) {
	case 0:
		goto L18
	case 1, 2:
		goto L17
	case 3:
		v62 = v52
		goto L16
	default:
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v68 != int32(18637952) {
		v49 = v68
		goto L13
	} else {
		goto L20
	}
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v63 + int32(1)
	goto L15
L17:
	;
	v62 = v35 + int32(8)
	goto L16
L18:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 72, 8)))
	if v57 != int64(0) {
		v62 = v52
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	goto L14
L22:
	;
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	m.G0 = v35 + int32(16)
	goto L9
L24:
	;
	goto L25
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 8))) = int64(1000000)
	v94 = m.G0
	v96 = v94 - int32(16)
	m.G0 = v96
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 8)))
	if v98 <= int64(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L4
L27:
	;
	v133 = int32(0)
	v137 = m.G0
	v139 = v137 - int32(16)
	m.G0 = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4))) = v133
	v146 = F___pthread_mutex_lock(m, int32(18637888))
	mBase = m.M
	v147 = int32(18637952)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
	if v148 != v147 {
		goto L38
	} else {
		goto L39
	}
L28:
	;
	m.G0 = v96 + int32(16)
	goto L27
L29:
	;
	v102 = base.I64_div_u_s(v98, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v102
	v106 = v102*int64(3294967296) + v98
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = uint32(v106)
	v108 = m.G1
	goto L30
L30:
	;
	v114 = F_clock_nanosleep(m, v96)
	mBase = m.M
	if v114 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L28
L32:
	;
	v115 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v114
	v119 = int32(-1)
	goto L34
L33:
	;
	v119 = int32(0)
	goto L34
L34:
	;
	if v119 != int32(-1) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v122 == int32(27) {
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	if v183 != 0 {
		goto L25
	} else {
		goto L52
	}
L38:
	;
	v153 = v148
	goto L41
L39:
	;
	goto L40
L40:
	;
	v180 = F___pthread_mutex_unlock(m, int32(18637888))
	mBase = m.M
	goto L50
L41:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v156 = v139 + int32(12)
	v158 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v153, int32(112), 4)))))
	switch v158 - int32(2) {
	case 0:
		goto L46
	case 1, 2:
		goto L45
	case 3:
		v166 = v156
		goto L44
	default:
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v172 != int32(18637952) {
		v153 = v172
		goto L41
	} else {
		goto L48
	}
L44:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v167 + int32(1)
	goto L43
L45:
	;
	v166 = v139 + int32(8)
	goto L44
L46:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 72, 8)))
	if v161 != int64(0) {
		v166 = v156
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	goto L42
L50:
	;
	goto L51
L51:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	m.G0 = v139 + int32(16)
	goto L37
L52:
	;
	goto L26
L53:
	;
	F__Z21fts_optimize_shutdownv(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	F__Z18srv_purge_shutdownv(m)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L56
	} else {
		goto L59
	}
L56:
	;
	return
L57:
	;
	F__Z19dict_stats_shutdownv(m)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))) = uint8(v200)
	goto L55
L59:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586852, 0, 4)))
	if v205 == int32(0) {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	F__Z24fil_crypt_set_thread_cntj(m, int32(0))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L1
}
func F__Z18lock_update_insertPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v277 int32
	_ = v277
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v316 int32
	_ = v316
	var v317 int64
	_ = v317
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 42, 1))))
	if v27 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return
L2:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+(v105+v26))), 0, 2))))
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v116 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v21+int32(12), int32(27585512), v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	if v25&int32(65535) == int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v71 = int32(8)
	v77 = v25<<(uint(v71)%32) | int32(base.Ui32(v25&int32(65280))>>(uint(v71)%32))
	v79 = v77 & int32(65535)
	if base.Ui32(v79) < base.Ui32(int32(116)) {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v38 = int32(8)
	v48 = (v35 - int32(1)) & (l1 + (v25<<(uint(v38)%32)|int32(base.Ui32(v25&int32(65280))>>(uint(v38)%32)))&int32(65535))
	if base.Ui32(v48) < base.Ui32(int32(112)) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(40))), 0, 2))))
	v54 = int32(8)
	if base.Ui32((v53<<(uint(v54)%32)|int32(base.Ui32(v53)>>(uint(v54)%32)))&int32(65535)) < base.Ui32(v48) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(4))), 0, 2))))
	v65 = int32(8)
	v105 = v48
	v106 = v64<<(uint(v65)%32) | int32(base.Ui32(v64)>>(uint(v65)%32))
	v108 = int32(-4)
	goto L2
L9:
	;
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(40))), 0, 2))))
	v85 = int32(8)
	if base.Ui32((v84<<(uint(v85)%32)|int32(base.Ui32(v84)>>(uint(v85)%32)))&int32(65535)) < base.Ui32(v79) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(5))), 0, 2))))
	v96 = int32(8)
	v105 = v77 & int32(65535)
	v106 = v95<<(uint(v96)%32) | int32(base.Ui32(v95)>>(uint(v96)%32))
	v108 = int32(-5)
	goto L2
L11:
	;
	goto L54
L12:
	;
	return
L13:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v119 == int32(0) {
		v332 = v118
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v122 = int32(65528)
	v124 = int32(3)
	v126 = int32(8)
	v134 = int32(base.Ui32((v111<<(uint(v126)%32)|int32(base.Ui32(v111)>>(uint(v126)%32)))&v122) >> (uint(v124) % 32))
	v136 = int32(base.Ui32(v134) >> (uint(v124) % 32))
	v140 = int32(1) << (uint(v134&int32(7)) % 32)
	v143 = v119
	goto L15
L15:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 40, 8)))
	if v159 != v115 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v332 = v118
	goto L11
L17:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
	if v327 != 0 {
		v143 = v327
		goto L15
	} else {
		goto L53
	}
L18:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 48, 4)))
	if base.Ui32(v161) <= base.Ui32(v134) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v136)), 64, 1))))
	if v140&v164 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v172 = v143
	goto L21
L21:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v190 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v188, int32(64), 4)))))
	if v190 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v332 = v326
	goto L11
L23:
	;
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 40, 8)))
	v300 = v172
	goto L45
L24:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 56, 4)))
	if v193&int32(2048) != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v193&int32(1024) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v199 = base.B2i32(v134 == int32(1))
	goto L28
L27:
	;
	v199 = int32(1)
	goto L28
L28:
	;
	if v199 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(1300))), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(1304))), 0, 4)))
	if v206 != v209 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	v216 = v206
	goto L33
L31:
	;
	goto L32
L32:
	;
	goto L40
L33:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v230 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v241 = v216 + int32(4)
	if v241 != v209 {
		v216 = v241
		goto L33
	} else {
		goto L39
	}
L36:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	if v211 != v233 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4)))
	if v235&int32(7) == int32(3) {
		goto L23
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	goto L34
L40:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16872520), v193&int32(7)|int32(512), v267, v115, v268, int32(base.Ui32(v106&v122)>>(uint(v124)%32)), v202, v203, int32(0))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L23
L42:
	;
	v272 = int32(m.ExcTag)
	v273 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZN9LockGuardD2Ev(m, v116)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L12
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	{
		m.ExcTag = uint32(v272)
		m.ExcVals[0] = uint64(v273)
		m.ExcPending = 1
	}
	goto L12
L45:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4)))
	if v316 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L22
L47:
	;
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 40, 8)))
	if v317 != v297 {
		v300 = v316
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 48, 4)))
	if base.Ui32(v319) <= base.Ui32(v134) {
		v300 = v316
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v136)), 64, 1))))
	if v140&v322 == int32(0) {
		v300 = v316
		goto L45
	} else {
		goto L52
	}
L52:
	;
	v172 = v316
	goto L21
L53:
	;
	goto L16
L54:
	;
	v347 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v351 = int32(0)
	v352 = base.AtomicRmwSub32(m, v332&int32(-64), v351, int32(-2147483648))
	v353 = int32(27585464)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v355 == v351 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L67
L57:
	;
	v380 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	goto L55
L58:
	;
	v359 = F___private_cond_signal(m, v353, int32(1))
	mBase = m.M
	goto L57
L59:
	;
	goto L60
L60:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
	if v360 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v362 = int32(27585472)
	goto L64
L62:
	;
	goto L63
L63:
	;
	goto L57
L64:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
	v369 = base.AtomicRmwCmpxchg32(m, v362, int32(0), v365, v365+int32(1))
	if v365 != v369 {
		goto L64
	} else {
		goto L66
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v362, int32(1))
	mBase = m.M
	goto L63
L66:
	;
	goto L65
L67:
	;
	v384 = int32(27585408)
	goto L71
L68:
	;
	goto L1
L70:
	;
	goto L68
L71:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v396 = int32(1)
	v400 = v395 & int32(2147483647)
	if v400 != v396 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v407 != 0 {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	v403 = v395 - v396
	goto L75
L74:
	;
	v403 = int32(0)
	goto L75
L75:
	;
	if v400 != int32(2147483647) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v407 = v403
	goto L78
L77:
	;
	v407 = int32(0)
	goto L78
L78:
	;
	v409 = base.AtomicRmwCmpxchg32(m, v384, int32(0), v395, v407)
	if v409 != v395 {
		goto L71
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	goto L70
L81:
	;
	v411 = int32(0)
	if base.B2i32(v394 == v411)&base.B2i32(v411 <= v395) != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	F___wasilibc_futex_wake_wasix(m, v384, v400)
	mBase = m.M
	goto L80
}
func F__Z18log_resize_releasev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	v4 = m.G0
	v5 = int32(27744040)
	for {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
		v17 = int32(1)
		v21 = v16 & int32(2147483647)
		if v21 != v17 {
			v24 = v16 - v17
		} else {
			v24 = int32(0)
		}
		if v21 != int32(2147483647) {
			v28 = v24
		} else {
			v28 = int32(0)
		}
		v30 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v16, v28)
		if v30 != v16 {
			continue
		} else {
			break
		}
		break
	}
	if v28 != 0 {
	} else {
		v32 = int32(0)
		if base.B2i32(v15 == v32)&base.B2i32(v32 <= v16) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, v5, v21)
			mBase = m.M
		}
	}
	v44 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743960), int32(0), 8)))))
	v45 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v50 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743896), int32(0), 8)))))
		v51 = F__ZN17group_commit_lock7releaseEy(m, int32(27743872), v50)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v45|v51 != int64(0) {
				if base.Ui64(v51) < base.Ui64(v45) {
					v64 = v45
				} else {
					v64 = v51
				}
				F__Z15log_write_up_toybPK19completion_callback(m, v64, int32(1), int32(0))
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(1040)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v14 + int32(1040)
	return v224
L2:
	;
	F_my_dirend(m, l1)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L45
	} else {
		goto L59
	}
L3:
	;
	v202 = F__Z16rm_dir_w_symlinkPKcc(m, l2, int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L45
	} else {
		goto L55
	}
L4:
	;
	v22 = v4
	v23 = v4
	v24 = v4
	goto L7
L5:
	;
	goto L6
L6:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v186 != 0 {
		goto L2
	} else {
		goto L53
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v28 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v181 != 0 {
		goto L2
	} else {
		goto L50
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = v31 + v24<<(uint(int32(3))%32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v38 = F_strrchr(m, v35, int32(47))
	mBase = m.M
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v175 = v22
	v176 = v23
	goto L11
L11:
	;
	goto L8
L12:
	;
	v167 = v24 + int32(1)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v167) < base.Ui32(v168) {
		v22 = v160
		v23 = v161
		v24 = v167
		goto L7
	} else {
		goto L49
	}
L13:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 1))))
	if v61 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L14:
	;
	v160 = v22
	v161 = v23 + int32(1)
	goto L12
L15:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v44 != int32(46) {
		goto L14
	} else {
		goto L22
	}
L16:
	;
	v39 = v38
	goto L18
L17:
	;
	v39 = v35
	goto L18
L18:
	;
	v41 = F_strchr(m, v39, int32(46))
	mBase = m.M
	if v41 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v43 = v41
	goto L21
L20:
	;
	v42 = F_strend(m, v39)
	mBase = m.M
	v43 = v42
	goto L21
L21:
	;
	goto L15
L22:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	if v47 != int32(102) {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	if v50 != int32(114) {
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
	if v53 != int32(109) {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
	if v56 == int32(45) {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	goto L14
L27:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8825485)
	v108 = int32(16)
	v109 = v14 + v108
	v112 = m.G0
	v114 = v112 - v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4))) = v14
	if l2 != 0 {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 40, 4)))
	v74 = v43 + int32(6)
	v79 = v61
	goto L29
L29:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v68+int32(1)))), 0, 1))))
	if v83&int32(4) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v160 = v22
	v161 = v23 + int32(1)
	goto L12
L31:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v86 != 0 {
		v74 = v74 + int32(1)
		v79 = v86
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L27
L35:
	;
	v143 = int32(8951523)
	v146 = F_fn_format(m, v14+int32(528), v14+int32(16), v143, v143, int32(260))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L45
	} else {
		goto L46
	}
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	v117 = v109
	v118 = l2
	v119 = v116
	goto L39
L37:
	;
	v132 = v109
	goto L38
L38:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v137)
	goto L35
L39:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v122)
	if v122 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v132 = v117
	goto L38
L41:
	;
	v124 = int32(1)
	v117 = v117 + v124
	v118 = v118 + v124
	goto L39
L42:
	;
	goto L43
L43:
	;
	v129 = v119 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v131 != 0 {
		v118 = v131
		v119 = v129
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	return int32(0)
L46:
	;
	v151 = F_my_handler_delete_with_symlink(m, v146, int32(16))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if v151 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v160 = v22 + int32(1)
	v161 = v23
	goto L12
L49:
	;
	v175 = v160
	v176 = v161
	goto L11
L50:
	;
	F_my_dirend(m, l1)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L45
	} else {
		goto L51
	}
L51:
	;
	if v176 == int32(0) {
		v194 = v175
		goto L3
	} else {
		goto L52
	}
L52:
	;
	v224 = v175
	goto L1
L53:
	;
	F_my_dirend(m, l1)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L45
	} else {
		goto L54
	}
L54:
	;
	v194 = v4
	goto L3
L55:
	;
	if v202 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v204 = int32(-1)
	goto L58
L57:
	;
	v204 = v194
	goto L58
L58:
	;
	v224 = v204
	goto L1
L59:
	;
	v224 = int32(-1)
	goto L1
}
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = F___wrap_close(m, l0)
	if v2 != 0 {
		v3 = int32(0)
		v7 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, v3, int32(8625482), int32(1), v3)
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v2 == int32(0))
		}
	} else {
		return base.B2i32(v2 == int32(0))
	}
}
func F__Z18page_zip_set_allocPvP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(12525)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(12526)
	return
}
func F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int64
	_ = v138
	var v141 int64
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v184 int64
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int64
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v318 int32
	_ = v318
	var v319, v319__h uint64
	_, _ = v319, v319__h
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v493 int32
	_ = v493
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v576, v576__h uint64
	_, _ = v576, v576__h
	var v582, v582__h uint64
	_, _ = v582, v582__h
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v596 int32
	_ = v596
	var v599, v599__h uint64
	_, _ = v599, v599__h
	var v604 int32
	_ = v604
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v732 int32
	_ = v732
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v913 int32
	_ = v913
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v984 int32
	_ = v984
	var v995 int32
	_ = v995
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1028 int64
	_ = v1028
	var v1030 int64
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1039 int64
	_ = v1039
	var v1042 int64
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1053 int32
	_ = v1053
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1069 int32
	_ = v1069
	var v1081 int32
	_ = v1081
	var v1085 int64
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1113 int32
	_ = v1113
	var v1119 int64
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1144 int32
	_ = v1144
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161, v1161__h uint64
	_, _ = v1161, v1161__h
	var v1164 int32
	_ = v1164
	var v1169 int64
	_ = v1169
	var v1172 int64
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1183 int32
	_ = v1183
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1211 int32
	_ = v1211
	var v1215 int64
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1249 int64
	_ = v1249
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1260, v1260__h uint64
	_, _ = v1260, v1260__h
	var v1263 int32
	_ = v1263
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1322 int32
	_ = v1322
	var v1326 int32
	_ = v1326
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1332 int64
	_ = v1332
	var v1334 int64
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1341 int64
	_ = v1341
	var v1344 int64
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1355 int32
	_ = v1355
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1383 int32
	_ = v1383
	var v1387 int64
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1421 int64
	_ = v1421
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int64
	_ = v1429
	var v1431 int64
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1448 int32
	_ = v1448
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1467 int32
	_ = v1467
	var v1471 int32
	_ = v1471
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1520 int32
	_ = v1520
	var v1525 int64
	_ = v1525
	var v1528 int64
	_ = v1528
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1539 int32
	_ = v1539
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1567 int32
	_ = v1567
	var v1571 int64
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1599 int32
	_ = v1599
	var v1604 int64
	_ = v1604
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1614 int32
	_ = v1614
	var v1622 int32
	_ = v1622
	var v1633 int32
	_ = v1633
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1653 int64
	_ = v1653
	var v1656 int64
	_ = v1656
	var v1659 int32
	_ = v1659
	var v1661 int32
	_ = v1661
	var v1667 int32
	_ = v1667
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1683 int32
	_ = v1683
	var v1695 int32
	_ = v1695
	var v1699 int64
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1734 int64
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1745 int64
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1757 int32
	_ = v1757
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1767 int32
	_ = v1767
	var v1774 int32
	_ = v1774
	var v1779 int32
	_ = v1779
	var v1784 int32
	_ = v1784
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v28 = base.AtomicLoad32_16u(m, l0, int32(178))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(54))), 0, 2))))
	if v31 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v118 = l1 - int32(5)
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v126 = v119<<(uint(int32(2))%32)&int32(-128) | v77&int32(127)
	v127 = int32(255)
	if v126&v127 != v77&v127 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v34 = v28 & int32(7)
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8443974), int32(8703457), int32(3707))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v37 = int32(512) << (uint(v34) % 32)
	goto L7
L6:
	;
	v37 = int32(0)
	goto L7
L7:
	;
	v39 = int32(8)
	v44 = int32(65535)
	v63 = v37 - (v31<<(uint(v39)%32)|int32(base.Ui32(v31)>>(uint(v39)%32)))&v44<<(uint(int32(1))%32)
	goto L8
L8:
	;
	v76 = v26 + v63
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))))
	v78 = int32(8)
	if (v77<<(uint(v78)%32)|int32(base.Ui32(v77)>>(uint(v78)%32)))&int32(16383) == (v24+v44)&l1&v44 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L4
L10:
	;
	v87 = v63 + int32(2)
	if base.Ui32(v26+v87) < base.Ui32(v26+v37) {
		v63 = v87
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v126)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v138) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v240 = v26
	goto L16
L16:
	;
	v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))))
	v243 = v240 + v242
	v245 = l1 - int32(4)
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 2))))
	v247 = int32(8)
	v255 = int32(base.Ui32((v246<<(uint(v247)%32)|int32(base.Ui32(v246)>>(uint(v247)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	v257 = v255 - int32(1)
	if base.Ui32(int32(64)) <= base.Ui32(v257) {
		goto L39
	} else {
		goto L40
	}
L17:
	;
	v213 = v26 - v133 + v63
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v214&int32(1) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L18:
	;
	v141 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v141))
	goto L17
L19:
	;
	goto L20
L20:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v146 = v144 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v146)
	if v144&int32(3) == int32(1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v152 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v160 = v157
	v161 = v152 << (uint(int32(3)) % 32)
	goto L24
L24:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v164 != l0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	v196 = int32(8)
	v199 = v161 - v196
	if v199 != 0 {
		v160 = v160 + v196
		v161 = v199
		goto L24
	} else {
		goto L34
	}
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(4))), 0, 4)))
	if v168&int32(6) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if v168&int32(16) != 0 {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(4))), 0, 4))) = v168 | int32(16)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v180&int32(8) != 0 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v184 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v184) < base.Ui64(int64(2)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v192 = int32(8)
	goto L33
L32:
	;
	v192 = int32(0)
	goto L33
L33:
	;
	v193 = v185&int32(247) | v192
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v193)
	goto L17
L34:
	;
	goto L25
L35:
	;
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v220 = int32(1)
	v224 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v219, l0, v220, v220, v213&int32(65535))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L12
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v236 = v213 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v236)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v240 = v238
	goto L16
L38:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v226)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 516, 4))) = v224 - v228 - int32(7)
	goto L37
L39:
	;
	v263 = int32(base.Ui32(v257)>>(uint(int32(7))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v263)
	v267 = v243 + int32(1)
	goto L41
L40:
	;
	v267 = v243
	goto L41
L41:
	;
	v268 = int32(1)
	v269 = v257 << (uint(v268) % 32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))) = uint8(v269)
	v272 = v267 + v268
	v274 = l3 + int32(4)
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	v277 = v275 & int32(8191)
	if v277 == int32(5) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(42))), 0, 2))))
	v512 = base.AtomicLoad32_16u(m, l0, int32(178))
	v514 = v512 & int32(7)
	if v514 != 0 {
		goto L67
	} else {
		goto L68
	}
L43:
	;
	v493 = v272
	goto L42
L44:
	;
	goto L45
L45:
	;
	v280 = l1 - v277
	v282 = v277 - int32(5)
	if base.Ui32(v282) < base.Ui32(int32(16)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v354 = v338 + v277
	v357 = (v354 - l1) & int32(7)
	if v357 != 0 {
		goto L57
	} else {
		goto L58
	}
L47:
	;
	v338 = v118
	v341 = v272
	goto L46
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v118) <= base.Ui32(v272) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v293 = v282 & int32(-16)
	v295 = v272 + v293
	v303 = l1 - int32(21)
	v304 = v272
	v306 = v293
	goto L53
L51:
	;
	if base.Ui32(v267+v277-int32(4)) <= base.Ui32(v280) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v338 = v118
	v341 = v272
	goto L46
L53:
	;
	v318 = int32(0)
	base.Simd_p_fx196(m, v303, v304, 0x0, 0x0)
	v325 = int32(16)
	v330 = v306 - v325
	if v330 != 0 {
		v303 = v303 - v325
		v304 = v304 + v325
		v306 = v330
		goto L53
	} else {
		goto L55
	}
L54:
	;
	if v293 == v282 {
		v493 = v295
		goto L42
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v338 = v118 - v293
	v341 = v295
	goto L46
L57:
	;
	v364 = v338
	v366 = v357
	v367 = v341
	goto L60
L58:
	;
	v394 = v338
	v397 = v341
	goto L59
L59:
	;
	if base.Ui32(int32(-8)) < base.Ui32(l1-v354) {
		v493 = v397
		goto L42
	} else {
		goto L63
	}
L60:
	;
	v380 = int32(1)
	v381 = v364 - v380
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v382)
	v385 = v367 + v380
	v387 = v366 - v380
	if v387 != 0 {
		v364 = v381
		v366 = v387
		v367 = v385
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v394 = v381
	v397 = v385
	goto L59
L62:
	;
	goto L61
L63:
	;
	v419 = v394
	v422 = v397
	goto L64
L64:
	;
	v435 = int32(1)
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v435)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))) = uint8(v437)
	v441 = int32(2)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v441)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v435)), 0, 1))) = uint8(v443)
	v447 = int32(3)
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v447)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v441)), 0, 1))) = uint8(v449)
	v453 = int32(4)
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v453)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v447)), 0, 1))) = uint8(v455)
	v459 = int32(5)
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v459)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v453)), 0, 1))) = uint8(v461)
	v465 = int32(6)
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v465)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v459)), 0, 1))) = uint8(v467)
	v471 = int32(7)
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v471)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v465)), 0, 1))) = uint8(v473)
	v477 = int32(8)
	v478 = v419 - v477
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v471)), 0, 1))) = uint8(v479)
	v482 = v422 + v477
	if v478 != v280 {
		v419 = v478
		v422 = v482
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v493 = v482
	goto L42
L66:
	;
	goto L65
L67:
	;
	v517 = int32(512) << (uint(v514) % 32)
	goto L69
L68:
	;
	v517 = int32(0)
	goto L69
L69:
	;
	v528 = v506 + (v517 - (v509<<(uint(int32(9))%32)|int32(base.Ui32(v509)>>(uint(int32(7))%32)))&int32(65534)) + int32(4)
	v529 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 2))))
	if v529 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709750), int32(8703457), int32(3845))
	mBase = m.M
	v1784 = m.ExcPending
	if v1784 != 0 {
		goto L12
	} else {
		goto L322
	}
L71:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892763), int32(8703457), int32(3604))
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L12
	} else {
		goto L321
	}
L72:
	;
	v1646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1633)), 0, 1))))
	if v1646 != 0 {
		goto L70
	} else {
		goto L288
	}
L73:
	;
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))))
	if v532&int32(64) != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v1467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v1471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v1467<<(uint(int32(1))%32))), 0, 2))))
	v1475 = v1471&int32(16383) - int32(4)
	if v1475 != 0 {
		goto L246
	} else {
		goto L247
	}
L76:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v539 = int32(base.Ui32(v535)>>(uint(int32(10))%32)) & int32(1023)
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 1, 1))))
	if v540&int32(64) != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v1458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v1462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v1458<<(uint(int32(1))%32))), 0, 2))))
	v1464 = v1462 & int32(16383)
	if v1464 != 0 {
		goto L243
	} else {
		goto L244
	}
L79:
	;
	v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	if v543 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	goto L81
L81:
	;
	if v539 != 0 {
		goto L212
	} else {
		goto L213
	}
L82:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v690 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687+int32(42))), 0, 2))))
	v691 = int32(8)
	v702 = v528 + (v690<<(uint(v691)%32)|int32(base.Ui32(v690)>>(uint(v691)%32)))&int32(32767)*int32(-13) + int32(26)
	if v672 != 0 {
		goto L97
	} else {
		goto L98
	}
L83:
	;
	v672 = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	if base.Ui32(v543) < base.Ui32(int32(4)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v639 = v614<<(uint(int32(1))%32) + l3 + int32(4)
	v640 = v613
	v641 = v614
	goto L94
L87:
	;
	v613 = int32(0)
	v614 = v543
	goto L86
L88:
	;
	goto L89
L89:
	;
	v558 = v543 & int32(65532)
	v565 = v543<<(uint(int32(1))%32) + l3 - int32(2)
	v566 = v558
	v576, v576__h = 0x0, 0x0
	goto L90
L90:
	;
	v582, v582__h = base.Simd_p_v128_load64_zero(m, v565, int32(0))
	v592, v592__h = base.Simd_p_fx178(m, v576, v576__h, v582, v582__h, 0xc000c000c000c000, 0xc000c000c000c000, 0x4000400040004000, 0x4000400040004000, 0x100000001, 0x100000001)
	v596 = v566 - int32(4)
	if v596 != 0 {
		v565 = v565 - int32(8)
		v566 = v596
		v576, v576__h = v592, v592__h
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v599, v599__h = base.Simd_p_fx96(m, v592, v592__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v599, v599__h)
	v604 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v543 == v558 {
		v672 = v604
		goto L82
	} else {
		goto L93
	}
L92:
	;
	goto L91
L93:
	;
	v613 = v604
	v614 = v543 & int32(3)
	goto L86
L94:
	;
	v655 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 2))))
	v660 = v640 + base.B2i32(v655&int32(49152) == int32(16384))
	v664 = v641 - int32(1)
	if v664 != 0 {
		v639 = v639 - int32(2)
		v640 = v660
		v641 = v664
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v672 = v660
	goto L82
L96:
	;
	goto L95
L97:
	;
	v703 = int32(0)
	v704 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 2))))
	v705 = int32(8)
	v713 = int32(base.Ui32((v704<<(uint(v705)%32)|int32(base.Ui32(v704)>>(uint(v705)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	v715 = v713 - int32(2)
	if v715 == v703 {
		v913 = v703
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v965 = v702
	v968 = v543
	goto L99
L99:
	;
	if v968&int32(65535) == int32(0) {
		goto L145
	} else {
		goto L146
	}
L100:
	;
	v920 = v913 * int32(-20)
	v922 = base.AtomicLoad32_16u(m, l0, int32(178))
	if l4 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L101:
	;
	v720 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(54))), 0, 2))))
	if v720 == int32(0) {
		v913 = v703
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v723 = int32(8)
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v742 = int32(-2)
	v746 = (v720<<(uint(v723)%32) | int32(base.Ui32(v720)>>(uint(v723)%32))) & int32(65535)
	v749 = v715
	v752 = v703
	goto L103
L103:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v761 = base.AtomicLoad32_16u(m, l0, int32(178))
	v763 = v761 & int32(7)
	if v763 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v913 = v892
	goto L100
L105:
	;
	v766 = int32(512) << (uint(v763) % 32)
	goto L107
L106:
	;
	v766 = int32(0)
	goto L107
L107:
	;
	v769 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758+v766+v742)), 0, 2))))
	v770 = int32(8)
	v777 = (int32(0)-v732)&l1 + (v769<<(uint(v770)%32)|int32(base.Ui32(v769)>>(uint(v770)%32)))&int32(16383)
	v780 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777-int32(4))), 0, 2))))
	if base.Ui32(int32(base.Ui32((v780<<(uint(v770)%32)|int32(base.Ui32(v780)>>(uint(v770)%32)))&int32(65528))>>(uint(int32(3))%32))) < base.Ui32(v713) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 4)))
	v803 = v801 & int32(1023)
	goto L112
L109:
	;
	v891 = v749
	v892 = v752
	goto L110
L110:
	;
	v896 = v746 - int32(1)
	if v896 != 0 {
		v742 = v742 - int32(2)
		v746 = v896
		v749 = v891
		v752 = v892
		goto L103
	} else {
		goto L135
	}
L111:
	;
	v886 = v879 + v752
	v888 = v749 - int32(1)
	if v888 == int32(0) {
		v913 = v886
		goto L100
	} else {
		goto L134
	}
L112:
	;
	goto L114
L114:
	;
	if base.Ui32(v803) <= base.Ui32(int32(1)) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v809 = int32(1)
	goto L117
L116:
	;
	v809 = v803
	goto L117
L117:
	;
	v811 = v777 - int32(6)
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v823 = v811 - int32(base.Ui32(int32(base.Ui32(v801)>>(uint(int32(10))%32))&int32(1023)+int32(7))>>(uint(int32(3))%32))
	v825 = v821
	v826 = int32(1)
	v827 = v811
	v828 = int32(0)
	v830 = v809
	goto L118
L118:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4)))
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 1, 1))))
	if v833&int32(1) != 0 {
		v850 = v826
		v851 = v827
		goto L121
	} else {
		goto L122
	}
L119:
	;
	goto L111
L120:
	;
	v885 = v830 - int32(1)
	if v885 != 0 {
		v823 = v876
		v825 = v825 + int32(12)
		v826 = v877
		v827 = v878
		v828 = v879
		v830 = v885
		goto L118
	} else {
		goto L133
	}
L121:
	;
	v854 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825+int32(9))), 0, 2))))
	if v854&int32(16368) != 0 {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	if v826&int32(255) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v841 = v827
	v842 = v826
	goto L125
L124:
	;
	v838 = int32(1)
	v841 = v827 - v838
	v842 = v838
	goto L125
L125:
	;
	v844 = v842 << (uint(int32(1)) % 32)
	v845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 1))))
	if v842&v845 == int32(0) {
		v850 = v844
		v851 = v841
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v876 = v823
	v877 = v844
	v878 = v841
	v879 = v828
	goto L120
L127:
	;
	v876 = v823
	v877 = v850
	v878 = v851
	v879 = v828
	goto L120
L128:
	;
	goto L129
L129:
	;
	v858 = v823 - int32(1)
	v859 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 1))))
	if int32(0) <= v859 {
		v876 = v858
		v877 = v850
		v878 = v851
		v879 = v828
		goto L120
	} else {
		goto L130
	}
L130:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 4, 4)))
	if v862&int32(16711680) != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v876 = v823 - int32(2)
	v877 = v850
	v878 = v851
	v879 = v828 + int32(base.Ui32(v859)>>(uint(int32(6))%32))&int32(1)
	goto L120
L132:
	;
	switch v862&int32(255) - int32(5) {
	case 0, 9:
		goto L131
	default:
		v876 = v858
		v877 = v850
		v878 = v851
		v879 = v828
		goto L120
	}
L133:
	;
	goto L119
L134:
	;
	v891 = v888
	v892 = v886
	goto L110
L135:
	;
	goto L104
L136:
	;
	v951 = base.AtomicLoad32_16u(m, l0, int32(178))
	if base.Ui32(int32(base.Ui32(v951)>>(uint(int32(6))%32))) < base.Ui32(v672+v913) {
		goto L71
	} else {
		goto L143
	}
L137:
	;
	v925 = int32(6)
	v928 = base.AtomicRmwAdd32_16u(m, l0, int32(178), v672<<(uint(v925)%32))
	v932 = int32(base.Ui32(v922)>>(uint(v925)%32)) * int32(-20)
	if v920 == v932 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v934 = v702 + v932
	v937 = v934 + v672*int32(-20)
	v938 = v920 - v932
	if v938 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	base.MemoryCopy(m, v937, v934, v938)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m, l5, l0, v937-v940, v934-v940, v938)
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L12
	} else {
		goto L142
	}
L142:
	;
	goto L136
L143:
	;
	v955 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v965 = v920 + v702
	v968 = v955
	goto L99
L144:
	;
	v1313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v1294<<(uint(int32(1))%32))), 0, 2))))
	v1316 = l1 - v1297 + v1313&int32(16383)
	if v1316 != 0 {
		goto L209
	} else {
		goto L210
	}
L145:
	;
	v1294 = int32(0)
	v1296 = v493
	v1297 = l1
	goto L144
L146:
	;
	goto L147
L147:
	;
	v984 = int32(1)
	v995 = v528 + v255*int32(-13) + int32(13)
	v1003 = int32(0)
	v1005 = v965
	v1006 = v493
	v1007 = l1
	goto L148
L148:
	;
	if v1003 == v539 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v1294 = v1285
	v1296 = v1278
	v1297 = v1279
	goto L144
L150:
	;
	v1284 = v1275 + int32(1)
	v1285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	if base.Ui32(v1284) < base.Ui32(v1285) {
		v1003 = v1284
		v1005 = v1277
		v1006 = v1278
		v1007 = v1279
		goto L148
	} else {
		goto L208
	}
L151:
	;
	if v539 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	v1144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(6)+v1003<<(uint(int32(1))%32))), 0, 2))))
	if v1144&int32(49152) != int32(16384) {
		v1275 = v1003
		v1277 = v1005
		v1278 = v1006
		v1279 = v1007
		goto L150
	} else {
		goto L182
	}
L154:
	;
	v1020 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v539<<(uint(v984)%32))), 0, 2))))
	v1024 = v1020 & int32(16383)
	goto L156
L155:
	;
	v1024 = int32(0)
	goto L156
L156:
	;
	v1025 = v1024 + l1
	v1026 = v1025 - v1007
	if v1026 != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	base.MemoryCopy(m, v1006, v1007, v1026)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 5, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 5, 8))) = v1028
	v1030 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 0, 8))) = v1030
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1033 = v995 - v1032
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1039) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1113&int32(1) == int32(0) {
		goto L178
	} else {
		goto L179
	}
L161:
	;
	v1042 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v1042))
	goto L160
L162:
	;
	goto L163
L163:
	;
	v1045 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1047 = v1045 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1047)
	if v1045&int32(3) == int32(1) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	goto L160
L165:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1053 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1061 = v1058
	v1062 = v1053 << (uint(int32(3)) % 32)
	goto L167
L167:
	;
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	if v1065 != l0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L164
L169:
	;
	v1097 = int32(8)
	v1100 = v1062 - v1097
	if v1100 != 0 {
		v1061 = v1061 + v1097
		v1062 = v1100
		goto L167
	} else {
		goto L177
	}
L170:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061+int32(4))), 0, 4)))
	if v1069&int32(6) == int32(0) {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	if v1069&int32(16) != 0 {
		goto L164
	} else {
		goto L172
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061+int32(4))), 0, 4))) = v1069 | int32(16)
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1081&int32(8) != 0 {
		goto L164
	} else {
		goto L173
	}
L173:
	;
	v1085 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v1086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1085) < base.Ui64(int64(2)) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v1093 = int32(8)
	goto L176
L175:
	;
	v1093 = int32(0)
	goto L176
L176:
	;
	v1094 = v1086&int32(247) | v1093
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1094)
	goto L160
L177:
	;
	goto L168
L178:
	;
	v1119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1124 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1119, l0, int32(13), int32(1), v1033&int32(65535))
	mBase = m.M
	v1125 = m.ExcPending
	if v1125 != 0 {
		goto L12
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	v1135 = int32(13)
	v1136 = v1033 + v1135
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1136)
	v1275 = v539 + v984
	v1277 = v1005
	v1278 = v1026 + v1006
	v1279 = v1025 + v1135
	goto L150
L181:
	;
	base.MemoryCopy(m, v1124, v1033+v1034, int32(13))
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 516, 4))) = v1124 - v1128 + int32(5)
	goto L180
L182:
	;
	v1151 = l1 + v1144&int32(16383)
	v1153 = v1151 - int32(20)
	v1154 = v1153 - v1007
	if v1154 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	base.MemoryCopy(m, v1006, v1007, v1154)
	goto L185
L184:
	;
	goto L185
L185:
	;
	v1157 = v1005 - int32(20)
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1153)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 16, 4))) = v1158
	v1160 = int32(0)
	base.Simd_p_fx0(m, v1153, v1157)
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1169) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v1243 = v1157 - v1164
	v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1244&int32(1) == int32(0) {
		goto L204
	} else {
		goto L205
	}
L187:
	;
	v1172 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v1172))
	goto L186
L188:
	;
	goto L189
L189:
	;
	v1175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1177 = v1175 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1177)
	if v1175&int32(3) == int32(1) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	goto L186
L191:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1183 == int32(0) {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1191 = v1188
	v1192 = v1183 << (uint(int32(3)) % 32)
	goto L193
L193:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4)))
	if v1195 != l0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	goto L190
L195:
	;
	v1227 = int32(8)
	v1230 = v1192 - v1227
	if v1230 != 0 {
		v1191 = v1191 + v1227
		v1192 = v1230
		goto L193
	} else {
		goto L203
	}
L196:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191+int32(4))), 0, 4)))
	if v1199&int32(6) == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	if v1199&int32(16) != 0 {
		goto L190
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191+int32(4))), 0, 4))) = v1199 | int32(16)
	v1211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1211&int32(8) != 0 {
		goto L190
	} else {
		goto L199
	}
L199:
	;
	v1215 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v1216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1215) < base.Ui64(int64(2)) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1223 = int32(8)
	goto L202
L201:
	;
	v1223 = int32(0)
	goto L202
L202:
	;
	v1224 = v1216&int32(247) | v1223
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1224)
	goto L186
L203:
	;
	goto L194
L204:
	;
	v1249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1254 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1249, l0, int32(20), int32(1), v1243&int32(65535))
	mBase = m.M
	v1255 = m.ExcPending
	if v1255 != 0 {
		goto L12
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	v1272 = v1243 + int32(20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1272)
	v1275 = v1003
	v1277 = v1157
	v1278 = v1006 + v1154
	v1279 = v1151
	goto L150
L207:
	;
	v1256 = v1243 + v1164
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 16, 4))) = v1257
	v1259 = int32(0)
	base.Simd_p_fx0(m, v1256, v1254)
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 516, 4))) = v1254 - v1263 + int32(12)
	goto L206
L208:
	;
	goto L149
L209:
	;
	base.MemoryCopy(m, v1296, v1297, v1316)
	goto L211
L210:
	;
	goto L211
L211:
	;
	v1633 = v1316 + v1296
	goto L72
L212:
	;
	v1322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v539<<(uint(int32(1))%32))), 0, 2))))
	v1326 = v1322 & int32(16383)
	goto L214
L213:
	;
	v1326 = int32(0)
	goto L214
L214:
	;
	if v1326 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	base.MemoryCopy(m, v493, l1, v1326)
	goto L217
L216:
	;
	goto L217
L217:
	;
	v1330 = v528 + v257*int32(-13)
	v1331 = l1 + v1326
	v1332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 5, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1330)), 5, 8))) = v1332
	v1334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1330)), 0, 8))) = v1334
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1341) {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v1415 = v1330 - v1336
	v1416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1416&int32(1) == int32(0) {
		goto L236
	} else {
		goto L237
	}
L219:
	;
	v1344 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v1344))
	goto L218
L220:
	;
	goto L221
L221:
	;
	v1347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1349 = v1347 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1349)
	if v1347&int32(3) == int32(1) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	goto L218
L223:
	;
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1355 == int32(0) {
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1363 = v1360
	v1364 = v1355 << (uint(int32(3)) % 32)
	goto L225
L225:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	if v1367 != l0 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	goto L222
L227:
	;
	v1399 = int32(8)
	v1402 = v1364 - v1399
	if v1402 != 0 {
		v1363 = v1363 + v1399
		v1364 = v1402
		goto L225
	} else {
		goto L235
	}
L228:
	;
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363+int32(4))), 0, 4)))
	if v1371&int32(6) == int32(0) {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	if v1371&int32(16) != 0 {
		goto L222
	} else {
		goto L230
	}
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363+int32(4))), 0, 4))) = v1371 | int32(16)
	v1383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1383&int32(8) != 0 {
		goto L222
	} else {
		goto L231
	}
L231:
	;
	v1387 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v1388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1387) < base.Ui64(int64(2)) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v1395 = int32(8)
	goto L234
L233:
	;
	v1395 = int32(0)
	goto L234
L234:
	;
	v1396 = v1388&int32(247) | v1395
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1396)
	goto L218
L235:
	;
	goto L226
L236:
	;
	v1421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1426 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1421, l0, int32(13), int32(1), v1415&int32(65535))
	mBase = m.M
	v1427 = m.ExcPending
	if v1427 != 0 {
		goto L12
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	v1440 = v1326 + v493
	v1441 = int32(13)
	v1442 = v1415 + v1441
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1442)
	v1444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v1448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v1444<<(uint(int32(1))%32))), 0, 2))))
	v1453 = v1448&int32(16383) - v1326 - v1441
	if v1453 != 0 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v1428 = v1415 + v1336
	v1429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 5, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 5, 8))) = v1429
	v1431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 0, 8))) = v1431
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 516, 4))) = v1426 - v1433 + int32(5)
	goto L238
L240:
	;
	base.MemoryCopy(m, v1440, v1331+int32(13), v1453)
	goto L242
L241:
	;
	goto L242
L242:
	;
	v1633 = v1453 + v1440
	goto L72
L243:
	;
	base.MemoryCopy(m, v493, l1, v1464)
	goto L245
L244:
	;
	goto L245
L245:
	;
	v1633 = v1464 + v493
	goto L72
L246:
	;
	base.MemoryCopy(m, v493, l1, v1475)
	goto L248
L247:
	;
	goto L248
L248:
	;
	v1477 = v1475 + v493
	v1480 = v528 - v257<<(uint(int32(2))%32)
	v1481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 0, 1))))
	v1482 = l1 + v1475
	v1483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 1))))
	if v1481 != v1483 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	v1513 = int32(0)
	v1514 = base.B2i32(v1511 == v1513)
	if v1514 == v1513 {
		goto L260
	} else {
		goto L261
	}
L250:
	;
	v1510 = v1482
	v1511 = int32(4)
	v1512 = v1480
	goto L249
L251:
	;
	goto L252
L252:
	;
	v1486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 1, 1))))
	v1487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 1, 1))))
	if v1486 != v1487 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1489 = int32(1)
	v1510 = v1482 + v1489
	v1511 = int32(3)
	v1512 = v1480 + v1489
	goto L249
L254:
	;
	goto L255
L255:
	;
	v1494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 2, 1))))
	v1495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 2, 1))))
	if v1494 != v1495 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1497 = int32(2)
	v1510 = v1482 + v1497
	v1511 = v1497
	v1512 = v1480 + v1497
	goto L249
L257:
	;
	goto L258
L258:
	;
	v1502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 3, 1))))
	v1503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 3, 1))))
	if v1502 == v1503 {
		v1633 = v1477
		goto L72
	} else {
		goto L259
	}
L259:
	;
	v1505 = int32(3)
	v1510 = v1482 + v1505
	v1511 = int32(1)
	v1512 = v1480 + v1505
	goto L249
L260:
	;
	base.MemoryCopy(m, v1512, v1510, v1511)
	goto L262
L261:
	;
	goto L262
L262:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1525) {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	v1599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1599&int32(1) == int32(0) {
		goto L281
	} else {
		goto L282
	}
L264:
	;
	v1528 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v1528))
	goto L263
L265:
	;
	goto L266
L266:
	;
	v1531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1533 = v1531 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1533)
	if v1531&int32(3) == int32(1) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	goto L263
L268:
	;
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1539 == int32(0) {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1547 = v1544
	v1548 = v1539 << (uint(int32(3)) % 32)
	goto L270
L270:
	;
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 0, 4)))
	if v1551 != l0 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L267
L272:
	;
	v1583 = int32(8)
	v1586 = v1548 - v1583
	if v1586 != 0 {
		v1547 = v1547 + v1583
		v1548 = v1586
		goto L270
	} else {
		goto L280
	}
L273:
	;
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547+int32(4))), 0, 4)))
	if v1555&int32(6) == int32(0) {
		goto L272
	} else {
		goto L274
	}
L274:
	;
	if v1555&int32(16) != 0 {
		goto L267
	} else {
		goto L275
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547+int32(4))), 0, 4))) = v1555 | int32(16)
	v1567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1567&int32(8) != 0 {
		goto L267
	} else {
		goto L276
	}
L276:
	;
	v1571 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v1572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1571) < base.Ui64(int64(2)) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1579 = int32(8)
	goto L279
L278:
	;
	v1579 = int32(0)
	goto L279
L279:
	;
	v1580 = v1572&int32(247) | v1579
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1580)
	goto L263
L280:
	;
	goto L271
L281:
	;
	v1604 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1609 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1604, l0, v1511, int32(1), (v1512-v1520)&int32(65535))
	mBase = m.M
	v1610 = m.ExcPending
	if v1610 != 0 {
		goto L12
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	v1622 = v1480 + int32(4) - v1520
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1622)
	v1633 = v1477
	goto L72
L284:
	;
	if v1514 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	base.MemoryCopy(m, v1609, v1512, v1511)
	goto L287
L286:
	;
	goto L287
L287:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 516, 4))) = v1609 + v1511 - v1614 - int32(8)
	goto L283
L288:
	;
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))))
	v1653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1653) {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	v1727 = v1647 + v1648
	v1728 = v1633 - v1727
	v1729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1729&int32(1) != 0 {
		goto L307
	} else {
		goto L308
	}
L290:
	;
	v1656 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v1656))
	goto L289
L291:
	;
	goto L292
L292:
	;
	v1659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1661 = v1659 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1661)
	if v1659&int32(3) == int32(1) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	goto L289
L294:
	;
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1667 == int32(0) {
		goto L293
	} else {
		goto L295
	}
L295:
	;
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1675 = v1672
	v1676 = v1667 << (uint(int32(3)) % 32)
	goto L296
L296:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675)), 0, 4)))
	if v1679 != l0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L293
L298:
	;
	v1711 = int32(8)
	v1714 = v1676 - v1711
	if v1714 != 0 {
		v1675 = v1675 + v1711
		v1676 = v1714
		goto L296
	} else {
		goto L306
	}
L299:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675+int32(4))), 0, 4)))
	if v1683&int32(6) == int32(0) {
		goto L298
	} else {
		goto L300
	}
L300:
	;
	if v1683&int32(16) != 0 {
		goto L293
	} else {
		goto L301
	}
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1675+int32(4))), 0, 4))) = v1683 | int32(16)
	v1695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1695&int32(8) != 0 {
		goto L293
	} else {
		goto L302
	}
L302:
	;
	v1699 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v1700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1699) < base.Ui64(int64(2)) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1707 = int32(8)
	goto L305
L304:
	;
	v1707 = int32(0)
	goto L305
L305:
	;
	v1708 = v1700&int32(247) | v1707
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1708)
	goto L289
L306:
	;
	goto L297
L307:
	;
	v1761 = v1728 + v1648
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1761)
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1764 = v1633 - v1763
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v1764)
	v1767 = base.AtomicLoad32_16u(m, l0, int32(178))
	if v1767&int32(8) == int32(0) {
		goto L318
	} else {
		goto L319
	}
L308:
	;
	if base.Ui32(v1728) <= base.Ui32(int32(490)) {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v1734 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1736 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1734, l0, v1728, int32(1), v1648)
	mBase = m.M
	v1737 = m.ExcPending
	if v1737 != 0 {
		goto L12
	} else {
		goto L312
	}
L310:
	;
	goto L311
L311:
	;
	v1745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v1747 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1745, l0, v1728, int32(0), v1648)
	mBase = m.M
	v1748 = m.ExcPending
	if v1748 != 0 {
		goto L12
	} else {
		goto L316
	}
L312:
	;
	if v1728 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	base.MemoryCopy(m, v1736, v1727, v1728)
	goto L315
L314:
	;
	goto L315
L315:
	;
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1739)), 516, 4))) = v1728 + v1736 - v1739 - int32(8)
	goto L307
L316:
	;
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749)), 516, 4))) = v1747 - v1749 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l5+int32(160), v1727, v1728)
	mBase = m.M
	v1757 = m.ExcPending
	if v1757 != 0 {
		goto L12
	} else {
		goto L317
	}
L317:
	;
	goto L307
L318:
	;
	v1774 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(8))
	goto L320
L319:
	;
	goto L320
L320:
	;
	return
L321:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L322:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z18rtree_mbr_from_wkbPKhjjPd(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l0
	v16 = l2
	v18 = int32(2)
	for {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(9218868437227405311)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 8))) = int64(-4503599627370497)
		v28 = v18 - int32(1)
		if v28 != 0 {
			v16 = v16 + int32(16)
			v18 = v28
			continue
		} else {
			break
		}
		break
	}
	v34 = F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m, v9+int32(12), l0+l1, int32(2), l2, int32(1))
	mBase = m.M
	m.G0 = v9 + int32(16)
	return
}
func F__Z18srv_purge_shutdownv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v127 int64
	_ = v127
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v256 int32
	_ = v256
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = base.AtomicLoad32_8u(m, int32(27584905), int32(0))
	if v12 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893516), int32(8701563), int32(1622))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L7
	} else {
		goto L76
	}
L2:
	;
	m.G0 = v8 + int32(16)
	return
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L10
	}
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405098, 0, 1))))
	if v18 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619192, 0, 4))) = int32(5000)
	F__ZNSt3__25mutex4lockEv(m, int32(27743696))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619188, 0, 4))) = int32(32)
	v29 = int32(1)
	base.AtomicStore32_8(m, int32(27743720), int32(0), v29)
	F__ZNSt3__25mutex6unlockEv(m, int32(27743696))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	v39 = v35
	goto L11
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v156 = int32(0)
	base.AtomicStore32_8(m, int32(27584905), v156, v156)
	F__ZN5tpool13waitable_task7disableEv(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L7
	} else {
		goto L50
	}
L13:
	;
	goto L12
L14:
	;
	v138 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L7
	} else {
		goto L46
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v45 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v47 = v8 + int32(12)
	v48 = int32(0)
	v51 = m.G0
	v53 = v51 - int32(16)
	m.G0 = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v48
	v60 = F___pthread_mutex_lock(m, int32(18637888))
	mBase = m.M
	v61 = int32(18637952)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
	if v62 != v61 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v101 = F__ZN9trx_sys_t12history_sizeEv(m)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L32
	}
L18:
	;
	v67 = v62
	goto L21
L19:
	;
	goto L20
L20:
	;
	v94 = F___pthread_mutex_unlock(m, int32(18637888))
	mBase = m.M
	if v47 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v70 = v53 + int32(12)
	v72 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v67, int32(112), 4)))))
	switch v72 - int32(2) {
	case 0:
		goto L26
	case 1, 2:
		goto L25
	case 3:
		v80 = v70
		goto L24
	default:
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v86 != int32(18637952) {
		v67 = v86
		goto L21
	} else {
		goto L28
	}
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v81 + int32(1)
	goto L23
L25:
	;
	v80 = v53 + int32(8)
	goto L24
L26:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 8)))
	if v75 != int64(0) {
		v80 = v70
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	goto L22
L29:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v95
	goto L31
L30:
	;
	goto L31
L31:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	m.G0 = v53 + int32(16)
	goto L17
L32:
	;
	if v101 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v97 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	if v97 == int32(0) {
		goto L13
	} else {
		goto L45
	}
L36:
	;
	v108 = m.G0
	v110 = v108 - int32(16)
	m.G0 = v110
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8))) = int64(0)
	v115 = int64(1000000000)
	v118 = F___wasi_clock_time_get(m, int32(0), v115, v110+int32(8))
	mBase = m.M
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8)))
	v121 = base.I64_div_u_s(v119, v115)
	goto L42
L37:
	;
	if v39 != v101 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v104 != 0 {
		goto L13
	} else {
		goto L39
	}
L39:
	;
	goto L36
L40:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27743776, 0, 8)))
	if v121-v127 < int64(15) {
		goto L14
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	m.G0 = v110 + int32(16)
	goto L40
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27743776, 0, 8))) = v121
	goto L14
L45:
	;
	goto L14
L46:
	;
	v142 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27584908), int32(0), 4)))))
	if v142 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	m.T0[v147].(func(*base.Module, int32, int32))(m, v144, int32(27743352))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	F__ZN5tpool13waitable_task4waitEv(m, int32(27743352))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	v39 = v138
	goto L11
L50:
	;
	F__ZN5tpool13waitable_task4waitEv(m, int32(27743120))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	F__ZNSt3__25mutex4lockEv(m, int32(27743736))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L52
	}
L52:
	;
	goto L53
L53:
	;
	goto L56
L54:
	;
	F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L7
	} else {
		goto L68
	}
L55:
	;
	v210 = int32(m.ExcTag)
	v211 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F__ZNSt3__25mutex6unlockEv(m, int32(27743736))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L7
	} else {
		goto L67
	}
L56:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
	if v173 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743768, 0, 4))) = int32(0)
	F__ZN5tpool13waitable_task4waitEv(m, int32(27743584))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L55
	} else {
		goto L66
	}
L58:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743728, 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4)))
	F__Z22destroy_background_thdP3THD(m, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L55
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743728, 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v184
	v186 = int32(27743732)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4))) = v188 - int32(1)
	if v180 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L56
L63:
	;
	F_dlfree(m, v180)
	mBase = m.M
	goto L62
L64:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v195 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v199 = F_malloc_usable_size(m, v180)
	mBase = m.M
	v202 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v199))
	goto L63
L66:
	;
	goto L54
L67:
	;
	{
		m.ExcTag = uint32(v210)
		m.ExcVals[0] = uint64(v211)
		m.ExcPending = 1
	}
	goto L7
L68:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v222 != 0 {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v224&int32(1) != 0 {
		goto L2
	} else {
		goto L70
	}
L70:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v228&int32(1) == int32(0) {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405098, 0, 1))))
	if v234 != 0 {
		goto L2
	} else {
		goto L72
	}
L72:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v236 != 0 {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547824, 0, 1))))
	if v238&int32(1) != 0 {
		goto L2
	} else {
		goto L74
	}
L74:
	;
	F__Z30fsp_system_tablespace_truncateb(m, int32(1))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L7
	} else {
		goto L75
	}
L75:
	;
	goto L2
L76:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
