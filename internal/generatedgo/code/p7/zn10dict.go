package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10dict_sys_t15load_sys_tablesEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	v1 = int32(0)
	v7 = m.G0
	goto L1
L1:
	;
	v10 = int32(0)
	v14 = base.AtomicRmwCmpxchg32(m, int32(18741824), v10, v10, int32(2147483647))
	goto L5
L2:
	;
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	goto L2
L5:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v26 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, int32(16876624), int32(1))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L13
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L10
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4))) = v26
	goto L16
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L97
L16:
	;
	if v26 == int32(0) {
		v114 = v1
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v308 = int32(1)
	goto L15
L18:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L11
	} else {
		goto L96
	}
L19:
	;
	v119 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, int32(16876632), int32(1))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L18
	} else {
		goto L43
	}
L20:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	if v31 != int32(3) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v106 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4))) = v106
	F__Z15sql_print_errorPKcz(m, int32(8756395), v106)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L18
	} else {
		goto L42
	}
L22:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	if v34&int32(1047552) != int32(7168) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 2))))
	if v39&int32(1024) == int32(0) {
		v114 = v1
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v45 = v39 & int32(64511)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 2))) = uint16(v45)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	if v48 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741912, 0, 4)))
	v58 = v26 + v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v59 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L14
L29:
	;
	if v66 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v57)), 0, 4))) = v61
	v66 = v61
	goto L29
L31:
	;
	goto L32
L32:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741908, 0, 4))) = v64
	v66 = v64
	goto L29
L33:
	;
	v69 = v66 + v57
	goto L35
L34:
	;
	v69 = int32(18741900)
	goto L35
L35:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(0)
	v74 = int32(18741900)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4))) = v76 - int32(1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741928, 0, 4)))
	v82 = v26 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = int32(0)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v86
	if v86 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v81)), 4, 4))) = v26
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4))) = v26
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v93 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4))) = v26
	goto L41
L40:
	;
	goto L41
L41:
	;
	v98 = int32(18741916)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4))) = v100 + int32(1)
	v114 = int32(0)
	goto L19
L42:
	;
	v114 = int32(1)
	goto L19
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4))) = v119
	if v119 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v211 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, int32(16876640), int32(1))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L18
	} else {
		goto L72
	}
L45:
	;
	v205 = v114
	goto L44
L46:
	;
	goto L47
L47:
	;
	v124 = int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 88, 4)))
	if v125 != v124 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v199 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4))) = v199
	F__Z15sql_print_errorPKcz(m, int32(8735561), v199)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L18
	} else {
		goto L71
	}
L49:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 40, 4)))
	if v128&int32(1047552) != int32(7168) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 2))))
	if v133&int32(1024) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v205 = v114
	goto L44
L52:
	;
	goto L53
L53:
	;
	v139 = v133 & int32(64511)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 2))) = uint16(v139)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	if v142 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L18
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741912, 0, 4)))
	v152 = v119 + v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v153 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L14
L58:
	;
	if v160 != 0 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v151)), 0, 4))) = v155
	v160 = v155
	goto L58
L60:
	;
	goto L61
L61:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741908, 0, 4))) = v158
	v160 = v158
	goto L58
L62:
	;
	v163 = v160 + v151
	goto L64
L63:
	;
	v163 = int32(18741900)
	goto L64
L64:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4))) = v164
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8))) = int64(0)
	v168 = int32(18741900)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4))) = v170 - int32(1)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741928, 0, 4)))
	v176 = v119 + v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = int32(0)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v180
	if v180 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v175)), 4, 4))) = v119
	goto L67
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4))) = v119
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v187 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4))) = v119
	goto L70
L69:
	;
	goto L70
L70:
	;
	v192 = int32(18741916)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4))) = v194 + int32(1)
	v205 = v114
	goto L44
L71:
	;
	v205 = v124
	goto L44
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4))) = v211
	if v211 == int32(0) {
		v308 = v205
		goto L15
	} else {
		goto L73
	}
L73:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 88, 4)))
	if v216 != int32(1) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v290 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4))) = v290
	F__Z15sql_print_errorPKcz(m, int32(8762679), v290)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L18
	} else {
		goto L95
	}
L75:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 40, 4)))
	if v219&int32(1047552) != int32(6144) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 48, 2))))
	if v224&int32(1024) == int32(0) {
		v308 = v205
		goto L15
	} else {
		goto L77
	}
L77:
	;
	v230 = v224 & int32(64511)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 48, 2))) = uint16(v230)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	if v233 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L18
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741912, 0, 4)))
	v243 = v211 + v242
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	if v244 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L14
L82:
	;
	if v251 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v242)), 0, 4))) = v246
	v251 = v246
	goto L82
L84:
	;
	goto L85
L85:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741908, 0, 4))) = v249
	v251 = v249
	goto L82
L86:
	;
	v254 = v251 + v242
	goto L88
L87:
	;
	v254 = int32(18741900)
	goto L88
L88:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4))) = v255
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 8))) = int64(0)
	v259 = int32(18741900)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4))) = v261 - int32(1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741928, 0, 4)))
	v267 = v211 + v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4))) = int32(0)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4))) = v271
	if v271 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v266)), 4, 4))) = v211
	goto L91
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741924, 0, 4))) = v211
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v278 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4))) = v211
	goto L94
L93:
	;
	goto L94
L94:
	;
	v283 = int32(18741916)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4))) = v285 + int32(1)
	v308 = v205
	goto L15
L95:
	;
	goto L17
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	v312 = int32(18741824)
	goto L101
L98:
	;
	return v308
L100:
	;
	goto L98
L101:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v324 = int32(1)
	v328 = v323 & int32(2147483647)
	if v328 != v324 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v335 != 0 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v331 = v323 - v324
	goto L105
L104:
	;
	v331 = int32(0)
	goto L105
L105:
	;
	if v328 != int32(2147483647) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v335 = v331
	goto L108
L107:
	;
	v335 = int32(0)
	goto L108
L108:
	;
	v337 = base.AtomicRmwCmpxchg32(m, v312, int32(0), v323, v335)
	if v337 != v323 {
		goto L101
	} else {
		goto L109
	}
L109:
	;
	goto L102
L110:
	;
	goto L100
L111:
	;
	v339 = int32(0)
	if base.B2i32(v322 == v339)&base.B2i32(v339 <= v323) != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	F___wasilibc_futex_wake_wasix(m, v312, v328)
	mBase = m.M
	goto L110
}
