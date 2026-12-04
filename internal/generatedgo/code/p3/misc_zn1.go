package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10Alter_infoC2ERKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v181, v181__h uint64
	_, _ = v181, v181__h
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v294 int32
	_ = v294
	var v295, v295__h uint64
	_, _ = v295, v295__h
	var v298 int32
	_ = v298
	var v299, v299__h uint64
	_, _ = v299, v299__h
	var v302 int64
	_ = v302
	var v304 int32
	_ = v304
	var v305, v305__h uint64
	_, _ = v305, v305__h
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int64
	_ = v317
	var v319 int32
	_ = v319
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v329 int32
	_ = v329
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	v12 = m.G0
	v13, v13__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v13, v13__h)
	v16 = int32(16)
	v20 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, l0+v16, l1+v16, l2)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = int32(28)
	v25 = l0 + v24
	v28 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v25, l1+v24, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = int32(40)
	v31 = l0 + v30
	v34 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v31, l1+v30, l2)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v36 = int32(52)
	v37 = l0 + v36
	v40 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v37, l1+v36, l2)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v42 = int32(-64)
	v43 = l0 - v42
	v46 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v43, l1-v42, l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v48
	v50 = int32(80)
	v54 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, l0+v50, l1+v50, l2)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v56 = int32(92)
	v60 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, l0+v56, l1+v56, l2)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v66
	v70 = int32(124)
	v74 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, l0+v70, l1+v70, l2)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l0 + int32(140)
	v85 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = l0 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = l0 + int32(176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v85
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	if v111 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v117 = v110
	v119 = v110 + int32(4)
	v120 = v111
	goto L13
L11:
	;
	goto L12
L12:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v155 != 0 {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	goto L15
L14:
	;
	goto L12
L15:
	;
	v126 = F_alloc_root(m, l2, int32(16))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v126 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v134 = int32(0)
	base.Simd_p_fx0(m, v120, v126)
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v126
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	if v142 != 0 {
		v117 = v139
		v119 = v139 + int32(4)
		v120 = v142
		goto L13
	} else {
		goto L23
	}
L23:
	;
	goto L14
L24:
	;
	v161 = v154
	v163 = v155
	v164 = v154 + int32(4)
	goto L27
L25:
	;
	goto L26
L26:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v202 = v200
	goto L38
L27:
	;
	goto L29
L28:
	;
	goto L26
L29:
	;
	v170 = F_alloc_root(m, l2, int32(24))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v170 != 0 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 8))) = v178
	v180 = int32(0)
	base.Simd_p_fx0(m, v163, v170)
	goto L36
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v170
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	if v188 != 0 {
		v161 = v185
		v163 = v188
		v164 = v185 + int32(4)
		goto L27
	} else {
		goto L37
	}
L37:
	;
	goto L28
L38:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	if v212 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	if v220 != 0 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32, int32) int32)(m, v212, l2)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4))) = v215
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v202 = v218
	goto L38
L44:
	;
	v226 = v219
	v228 = v220
	v229 = v219 + int32(4)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v267 = v265
	goto L58
L47:
	;
	goto L49
L48:
	;
	goto L46
L49:
	;
	v235 = F_alloc_root(m, l2, int32(20))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v235 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v243
	v245 = int32(0)
	base.Simd_p_fx0(m, v228, v235)
	goto L56
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = v235
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	if v253 != 0 {
		v226 = v250
		v228 = v253
		v229 = v250 + int32(4)
		goto L47
	} else {
		goto L57
	}
L57:
	;
	goto L48
L58:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v277 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	return l0
L60:
	;
	v278 = m.G0
	goto L63
L61:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	v280 = F_alloc_root(m, l2, int32(152))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v280 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	m.ExcPending = 0
	m.G0 = v278
	F__ZSt9terminatev(m)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L1
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v288
	v290 = int32(24)
	v294 = int32(8)
	v298 = int32(44)
	base.Simd_p_fx306(m, v277, v280)
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 36, 8))) = v302
	v304 = int32(60)
	base.Simd_p_fx114(m, v277, v280)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 84, 4))) = v308
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 76, 4))) = v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 80, 4)))
	if v308 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4))) = v280
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v267 = v337
	goto L58
L71:
	;
	v315 = v312
	goto L73
L72:
	;
	v315 = v280 + int32(76)
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 80, 4))) = v315
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 88, 8))) = v317
	v319 = int32(96)
	base.Simd_p_fx206(m, v277, v280)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 112, 4))) = v323
	v325 = int32(132)
	v329 = int32(116)
	base.Simd_p_fx593(m, v277, v280)
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 148, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 148, 2))) = uint16(v333)
	goto L70
}
func F__ZN10Rpl_filter5db_okEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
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
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	v7 = l0 + int32(200)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v7 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v115
L2:
	;
	v10 = int32(1)
	if l1 == int32(0) {
		v115 = v10
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v14 = l0 + int32(216)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v14 == v15 {
		v115 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = l0 + int32(212)
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v28 = base.B2i32(v24 == v14) | base.B2i32(v24 == int32(0))
	if v28 != 0 {
		v115 = v28
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v115 = v28
	goto L1
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v35 == int32(0) {
		v58 = v34
		v59 = v35
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v59-v58 != 0 {
		v21 = v24 + int32(8)
		goto L7
	} else {
		goto L18
	}
L11:
	;
	goto L10
L12:
	;
	if v34 != v35 {
		v58 = v34
		v59 = v35
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v39 = int32(1)
	v43 = v31 + v39
	v44 = l1 + v39
	goto L14
L14:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v48 == int32(0) {
		v58 = v47
		v59 = v48
		goto L11
	} else {
		goto L16
	}
L15:
	;
	v58 = v47
	v59 = v48
	goto L11
L16:
	;
	v51 = int32(1)
	if v47 == v48 {
		v43 = v43 + v51
		v44 = v44 + v51
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L8
L19:
	;
	return int32(1)
L20:
	;
	goto L21
L21:
	;
	v69 = l0 + int32(196)
	goto L22
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v74 = int32(0)
	v76 = base.B2i32(v72 != v7) & base.B2i32(v72 != v74)
	if v76 == v74 {
		v115 = v76
		goto L1
	} else {
		goto L24
	}
L23:
	;
	v115 = v76
	goto L1
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v85 == int32(0) {
		v108 = v84
		v109 = v85
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v109-v108 != 0 {
		v69 = v72 + int32(8)
		goto L22
	} else {
		goto L33
	}
L26:
	;
	goto L25
L27:
	;
	if v84 != v85 {
		v108 = v84
		v109 = v85
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v89 = int32(1)
	v93 = v81 + v89
	v94 = l1 + v89
	goto L29
L29:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v98 == int32(0) {
		v108 = v97
		v109 = v98
		goto L26
	} else {
		goto L31
	}
L30:
	;
	v108 = v97
	v109 = v98
	goto L26
L31:
	;
	v101 = int32(1)
	if v97 == v98 {
		v93 = v93 + v101
		v94 = v94 + v101
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	goto L23
}
func F__ZN10Rpl_filterC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = int64(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v2
	v8 = int32(16010256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = l0 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = l0 + int32(232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = l0 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = l0 + int32(216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = l0 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = l0 + int32(200)
	return l0
}
func F__ZN10Stat_table11update_statEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3212, 4))) = v4
	v7 = l0 + int32(44)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v7, v8, v9, v4, int32(0))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3220, 4)))
		v19 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v15, v16, v17, v7, int32(-1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 424, 4)))
				if v25 != 0 {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
					base.MemoryCopy(m, v26, v27, v25)
				} else {
				}
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
				m.T0[v30].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v36 = F__ZN7handler13ha_update_rowEPKhS1_(m, v33, v34, v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							v41 = base.B2i32(v36 != int32(169))
						} else {
							v41 = int32(0)
						}
						if v41 != 0 {
							v51 = v36
						} else {
							v51 = int32(0)
						}
						return base.B2i32(v51 != int32(0))
					}
				}
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
				m.T0[v44].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v49 = F__ZN7handler12ha_write_rowEPKh(m, v47, v48)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v51 = v49
						return base.B2i32(v51 != int32(0))
					}
				}
			}
		}
	}
}
func F__ZN11Sys_var_bit14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v21 int64
	_ = v21
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = l1 + v6 + int32(1800)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v10 != base.B2i32(v11 != int64(0)) {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
		v21 = v15 | v5
	} else {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
		v21 = v17 & (v5 ^ int64(-1))
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v21
	return int32(0)
}
func F__ZN11With_clause5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	v12 = F__ZN6String6appendEPKcm(m, l2, int32(8922271), int32(5))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v14 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v19 = F__ZN6String6appendEPKcm(m, l2, int32(8922985), int32(10))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v21 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	v31 = v21
	goto L10
L8:
	;
	goto L9
L9:
	;
	return
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v33 != v31 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v37 = F__ZN6String6appendEPKcm(m, l2, int32(8930938), int32(2))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v39 = m.G0
	v41 = v39 - int32(16)
	m.G0 = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v46 = F__ZN6String6appendEPKcm(m, l2, v44, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4)))
	if v48 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	F__Z17list_strlex_printP3THDP6StringP4ListI13Lex_ident_sysEb(m, l1, l2, v31+int32(108))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v55 = F__ZN6String6appendEPKcm(m, l2, int32(8897631), int32(5))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 124, 4)))
	F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m, v57, l2, l3|int32(512))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v60 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 14, 1))) = uint8(v60)
	v65 = F__ZN6String6appendEPKcm(m, l2, v41+int32(14), int32(1))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 120, 4)))
	if v67 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v70 = F__ZN6String6appendEPKcm(m, l2, int32(8927787), int32(7))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	m.G0 = v41 + int32(16)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v136 != 0 {
		v31 = v136
		goto L10
	} else {
		goto L38
	}
L27:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 120, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v74 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v122 = F__ZN6String6appendEPKcm(m, l2, int32(8927017), int32(10))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L37
	}
L29:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	v81 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v77, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if v84 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v91 = v84
	v92 = v83
	goto L32
L32:
	;
	v96 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 15, 1))) = uint8(v96)
	v101 = F__ZN6String6appendEPKcm(m, l2, v41+int32(15), int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	goto L28
L34:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(4))), 0, 4)))
	v107 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v103, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v110 != 0 {
		v91 = v110
		v92 = v109
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	goto L26
L38:
	;
	goto L11
}
func F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	v5 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v12 <= v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v19 = v5
	v21 = v5
	v24 = v12
	goto L4
L3:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L20
	} else {
		goto L29
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v35 = v19
	v38 = v26 + v19<<(uint(int32(2))%32)
	goto L6
L5:
	;
	if v21 == int32(0) {
		goto L1
	} else {
		goto L28
	}
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if base.Ui32(v42) < base.Ui32(v30) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v89 = v35 + int32(1)
	if v89 < v24 {
		v35 = v89
		v38 = v38 + int32(4)
		goto L6
	} else {
		goto L27
	}
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if base.Ui32(int32(-3)) < base.Ui32(v60-int32(3)) {
		goto L8
	} else {
		goto L16
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v42<<(uint(int32(2))%32))), 0, 4)))
	if v48 != 0 {
		v59 = v48
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if base.Ui32(v50) <= base.Ui32(v42) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v42<<(uint(int32(2))%32))), 0, 4)))
	if v56 == int32(0) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v59 = v56
	goto L9
L16:
	;
	if v21 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v68 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8494227))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	F__ZN11Json_writer12start_objectEv(m, l2)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L20
	} else {
		goto L23
	}
L20:
	;
	return
L21:
	;
	F__ZN11Json_writer11start_arrayEv(m, v68)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	goto L19
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	m.T0[v75].(func(*base.Module, int32, int32, int32, int32))(m, v59, l1, l2, l3)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v80 = int32(1)
	v82 = v35 + v80
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v82 < v83 {
		v19 = v82
		v21 = v80
		v24 = v83
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L3
L27:
	;
	goto L7
L28:
	;
	goto L3
L29:
	;
	goto L1
}
func F__ZN12Opt_hints_qb21append_hint_argumentsEP3THD14opt_hints_enumP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	switch l2 - int32(7) {
	case 0:
		v11 = int32(136)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		m.T0[v15].(func(*base.Module, int32, int32, int32))(m, v13, l1, l3)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	case 1:
		v11 = int32(144)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		m.T0[v15].(func(*base.Module, int32, int32, int32))(m, v13, l1, l3)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	default:
		return
	case 5:
		v11 = int32(160)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		m.T0[v15].(func(*base.Module, int32, int32, int32))(m, v13, l1, l3)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN12PageOperator13save_old_pageEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v3 = int32(0)
	v6 = m.G0
	if l1 == v3 {
		v96 = v3
		return v96
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v9 == int32(0) {
			v69 = l0 + int32(60)
			v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v72 == int32(0) {
					return int32(13)
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					if v88 != 0 {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
						base.MemoryCopy(m, v89, v90, v88)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
					v96 = int32(0)
					return v96
				}
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			if v14 == l1 {
				v96 = v3
				return v96
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if v16 == int32(0) {
					v69 = l0 - int32(-64)
					v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v72 == int32(0) {
							return int32(13)
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							if v88 != 0 {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
								base.MemoryCopy(m, v89, v90, v88)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
							v96 = int32(0)
							return v96
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
					if v21 == l1 {
						v96 = v3
						return v96
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
						if v23 == int32(0) {
							v69 = l0 + int32(68)
							v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								m.ExcPending = 0
								m.G0 = v6
								F__ZSt9terminatev(m)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v72 == int32(0) {
									return int32(13)
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									if v88 != 0 {
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
										base.MemoryCopy(m, v89, v90, v88)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
									v96 = int32(0)
									return v96
								}
							}
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
							if v28 == l1 {
								v96 = v3
								return v96
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
								if v30 == int32(0) {
									v69 = l0 + int32(72)
									v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										m.ExcPending = 0
										m.G0 = v6
										F__ZSt9terminatev(m)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v72 == int32(0) {
											return int32(13)
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											if v88 != 0 {
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
												base.MemoryCopy(m, v89, v90, v88)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
											v96 = int32(0)
											return v96
										}
									}
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
									if v35 == l1 {
										v96 = v3
										return v96
									} else {
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										if v37 == int32(0) {
											v69 = l0 + int32(76)
											v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												m.ExcPending = 0
												m.G0 = v6
												F__ZSt9terminatev(m)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v72 == int32(0) {
													return int32(13)
												} else {
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
													if v88 != 0 {
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
														base.MemoryCopy(m, v89, v90, v88)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
													v96 = int32(0)
													return v96
												}
											}
										} else {
											v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
											if v42 == l1 {
												v96 = v3
												return v96
											} else {
												v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
												if v44 == int32(0) {
													v69 = l0 + int32(80)
													v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
													mBase = m.M
													v73 = m.ExcPending
													if v73 != 0 {
														m.ExcPending = 0
														m.G0 = v6
														F__ZSt9terminatev(m)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v72 == int32(0) {
															return int32(13)
														} else {
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
															if v88 != 0 {
																v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
																base.MemoryCopy(m, v89, v90, v88)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
															v96 = int32(0)
															return v96
														}
													}
												} else {
													v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
													if v49 == l1 {
														v96 = v3
														return v96
													} else {
														v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														if v51 == int32(0) {
															v69 = l0 + int32(84)
															v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
															mBase = m.M
															v73 = m.ExcPending
															if v73 != 0 {
																m.ExcPending = 0
																m.G0 = v6
																F__ZSt9terminatev(m)
																mBase = m.M
																v81 = m.ExcPending
																if v81 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v72 == int32(0) {
																	return int32(13)
																} else {
																	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
																	if v88 != 0 {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
																		base.MemoryCopy(m, v89, v90, v88)
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
																	v96 = int32(0)
																	return v96
																}
															}
														} else {
															v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
															if v56 == l1 {
																v96 = v3
																return v96
															} else {
																v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
																if v58 == int32(0) {
																	v69 = l0 + int32(88)
																	v72 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
																	mBase = m.M
																	v73 = m.ExcPending
																	if v73 != 0 {
																		m.ExcPending = 0
																		m.G0 = v6
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v81 = m.ExcPending
																		if v81 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v72 == int32(0) {
																			return int32(13)
																		} else {
																			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
																			if v88 != 0 {
																				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
																				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
																				base.MemoryCopy(m, v89, v90, v88)
																			} else {
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = l1
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v72
																			v96 = int32(0)
																			return v96
																		}
																	}
																} else {
																	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
																	if v65 != l1 {
																		v67 = int32(37)
																	} else {
																		v67 = int32(0)
																	}
																	return v67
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
func F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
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
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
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
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v238 int32
	_ = v238
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(1)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v16 == v15 {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
		if v19 != 0 {
			v238 = v15
		} else {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v20)
			v238 = int32(0)
		}
		m.G0 = v13 + int32(16)
		return v238
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v26 = v24 + v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 4)))
		if v31 == int32(1) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v26)
			v38 = int32(2)
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 2))) = uint16(v26)
			v38 = int32(3)
		}
		v39 = v38 + v28
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v40 != 0 {
			if v40 != 0 {
				base.MemoryFill(m, v39, int32(0), v40)
			} else {
			}
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v45 = v39 + v43
		} else {
			v45 = v39
		}
		if v23 != v22 {
			v50 = v23
			for {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 484, 4)))
				if v60 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 396, 4)))
					if v85 == int32(0) {
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 124, 4)))
						base.MemoryCopy(m, v45+v90, v92, v85)
					}
				} else {
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 506, 1))))
					if v63 != int32(1) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 396, 4)))
						if v85 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 124, 4)))
							base.MemoryCopy(m, v45+v90, v92, v85)
						}
					} else {
						v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(8))), 0, 2))))
						v69 = v39 + v68
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(10))), 0, 1))))
						v74 = v70 | v73
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 396, 4)))
						if v76 == int32(0) {
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4)))
							base.MemoryFill(m, v45+v81, int32(0), v76)
						}
					}
				}
				v96 = v50 + int32(12)
				if v96 != v22 {
					v50 = v96
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 36, 4)))
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4)))
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 3568, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 3568, 4))) = v113 + int32(1)
		v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
		v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4)))
		v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 10112, 8)))
		v121 = v119 + int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 10112, 8))) = v121
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 48, 4)))
		v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4544, 8)))
		if base.Ui64(v124) < base.Ui64(v121) {
			F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v118)
			mBase = m.M
			v129 = m.ExcPending
			if v129 != 0 {
				return int32(0)
			} else {
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1064, 4)))
				if v130 == int32(0) {
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 648, 4)))
					v135 = m.T0[v134].(func(*base.Module, int32, int32) int32)(m, v110, v109)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return int32(0)
					} else {
						v194 = v135
						if v194 == int32(0) {
							v238 = int32(0)
							m.G0 = v13 + int32(16)
							return v238
						} else {
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 96, 4)))
							v205 = m.T0[v204].(func(*base.Module, int32, int32, int32) int32)(m, v201, v194, int32(3))
							mBase = m.M
							v206 = m.ExcPending
							if v206 != 0 {
								return int32(0)
							} else {
								if v205 == int32(0) {
									v238 = int32(1)
									m.G0 = v13 + int32(16)
									return v238
								} else {
									v210 = int32(1)
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v218 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l1, v211, v212, l0+int32(32), v194, v210, v13+int32(15))
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										return int32(0)
									} else {
										if v218 != 0 {
											v220 = int32(-1)
										} else {
											v220 = v210
										}
										if v218 != 0 {
											v238 = v220
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
											if v221&int32(1) != 0 {
												v238 = v220
											} else {
												v238 = int32(0)
											}
										}
										m.G0 = v13 + int32(16)
										return v238
									}
								}
							}
						}
					}
				} else {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 32, 4)))
					v141 = m.G0
					v143 = v141 - int32(16)
					m.G0 = v143
					v146 = F_gettimeofday(m, v143)
					mBase = m.M
					if v146 == int32(0) {
						v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 8)))
						v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
						v158 = v149 + v150*int64(1000000)
					} else {
						v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
						v158 = v155 + int64(1)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v158
					m.G0 = v143 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8))) = v158
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10640, 4)))
					if v165 != 0 {
						v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10648, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8))) = v166 + (v158 - v167)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10640, 4))) = int32(0)
					} else {
					}
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 648, 4)))
					v175 = m.T0[v174].(func(*base.Module, int32, int32) int32)(m, v110, v109)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						return int32(0)
					} else {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1064, 4)))
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 32, 4)))
						v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = v181 + int64(1)
						v185 = F_my_timer_microseconds(m)
						mBase = m.M
						v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 8)))
						v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8))) = v185 - v186 + v188
						F__Z24process_gap_time_trackerP3THDy(m, v179, v185)
						mBase = m.M
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 24, 4)))
						if v192 != 0 {
							F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v179, v192, v185)
							mBase = m.M
						} else {
						}
						v194 = v175
						if v194 == int32(0) {
							v238 = int32(0)
							m.G0 = v13 + int32(16)
							return v238
						} else {
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 96, 4)))
							v205 = m.T0[v204].(func(*base.Module, int32, int32, int32) int32)(m, v201, v194, int32(3))
							mBase = m.M
							v206 = m.ExcPending
							if v206 != 0 {
								return int32(0)
							} else {
								if v205 == int32(0) {
									v238 = int32(1)
									m.G0 = v13 + int32(16)
									return v238
								} else {
									v210 = int32(1)
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v218 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l1, v211, v212, l0+int32(32), v194, v210, v13+int32(15))
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										return int32(0)
									} else {
										if v218 != 0 {
											v220 = int32(-1)
										} else {
											v220 = v210
										}
										if v218 != 0 {
											v238 = v220
										} else {
											v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
											if v221&int32(1) != 0 {
												v238 = v220
											} else {
												v238 = int32(0)
											}
										}
										m.G0 = v13 + int32(16)
										return v238
									}
								}
							}
						}
					}
				}
			}
		} else {
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1064, 4)))
			if v130 == int32(0) {
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 648, 4)))
				v135 = m.T0[v134].(func(*base.Module, int32, int32) int32)(m, v110, v109)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return int32(0)
				} else {
					v194 = v135
					if v194 == int32(0) {
						v238 = int32(0)
						m.G0 = v13 + int32(16)
						return v238
					} else {
						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 96, 4)))
						v205 = m.T0[v204].(func(*base.Module, int32, int32, int32) int32)(m, v201, v194, int32(3))
						mBase = m.M
						v206 = m.ExcPending
						if v206 != 0 {
							return int32(0)
						} else {
							if v205 == int32(0) {
								v238 = int32(1)
								m.G0 = v13 + int32(16)
								return v238
							} else {
								v210 = int32(1)
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								v218 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l1, v211, v212, l0+int32(32), v194, v210, v13+int32(15))
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									if v218 != 0 {
										v220 = int32(-1)
									} else {
										v220 = v210
									}
									if v218 != 0 {
										v238 = v220
									} else {
										v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
										if v221&int32(1) != 0 {
											v238 = v220
										} else {
											v238 = int32(0)
										}
									}
									m.G0 = v13 + int32(16)
									return v238
								}
							}
						}
					}
				}
			} else {
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 32, 4)))
				v141 = m.G0
				v143 = v141 - int32(16)
				m.G0 = v143
				v146 = F_gettimeofday(m, v143)
				mBase = m.M
				if v146 == int32(0) {
					v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 8)))
					v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8)))
					v158 = v149 + v150*int64(1000000)
				} else {
					v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
					v158 = v155 + int64(1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v158
				m.G0 = v143 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8))) = v158
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10640, 4)))
				if v165 != 0 {
					v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
					v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10648, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8))) = v166 + (v158 - v167)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10640, 4))) = int32(0)
				} else {
				}
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 648, 4)))
				v175 = m.T0[v174].(func(*base.Module, int32, int32) int32)(m, v110, v109)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1064, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 32, 4)))
					v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = v181 + int64(1)
					v185 = F_my_timer_microseconds(m)
					mBase = m.M
					v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 8)))
					v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 8))) = v185 - v186 + v188
					F__Z24process_gap_time_trackerP3THDy(m, v179, v185)
					mBase = m.M
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 24, 4)))
					if v192 != 0 {
						F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v179, v192, v185)
						mBase = m.M
					} else {
					}
					v194 = v175
					if v194 == int32(0) {
						v238 = int32(0)
						m.G0 = v13 + int32(16)
						return v238
					} else {
						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 96, 4)))
						v205 = m.T0[v204].(func(*base.Module, int32, int32, int32) int32)(m, v201, v194, int32(3))
						mBase = m.M
						v206 = m.ExcPending
						if v206 != 0 {
							return int32(0)
						} else {
							if v205 == int32(0) {
								v238 = int32(1)
								m.G0 = v13 + int32(16)
								return v238
							} else {
								v210 = int32(1)
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								v218 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l1, v211, v212, l0+int32(32), v194, v210, v13+int32(15))
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									if v218 != 0 {
										v220 = int32(-1)
									} else {
										v220 = v210
									}
									if v218 != 0 {
										v238 = v220
									} else {
										v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
										if v221&int32(1) != 0 {
											v238 = v220
										} else {
											v238 = int32(0)
										}
									}
									m.G0 = v13 + int32(16)
									return v238
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12Sql_cmd_call7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	v8 = m.G0
	v10 = v8 - int32(560)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(16771120)
	v16 = int32(1)
	v23 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v12+int32(3528), v13, v16, int32(0), v10+int32(40))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 != 0 {
			v96 = v16
			m.G0 = v10 + int32(560)
			return v96
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, l1, v28, int32(1))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v39 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, l1+int32(248), v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 != 0 {
							v96 = v16
							m.G0 = v10 + int32(560)
							return v96
						} else {
							v41 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v41)
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4))) = v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(16437196)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
							if v47 != 0 {
								v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 8)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v47
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v48, int64(32))
								v58 = v10 + int32(44)
								v63 = F_my_snprintf(m, v58, int32(512), int32(8505069), v10+int32(16))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v66 = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v66
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8775622)
									F_my_error(m, int32(1305), int32(0), v10)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v96 = v16
										m.G0 = v10 + int32(560)
										return v96
									}
								}
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
								v66 = v65
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8775622)
								F_my_error(m, int32(1305), int32(0), v10)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v96 = v16
									m.G0 = v10 + int32(560)
									return v96
								}
							}
						}
					}
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
					if v75 != 0 {
						if v75&int32(1) != 0 {
							v80 = int32(8533334)
						} else {
							v80 = int32(8550935)
						}
						v81 = F__ZN7sp_head26is_not_allowed_in_functionEPKc(m, v32, v80)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							if v81 != 0 {
								v96 = v16
								m.G0 = v10 + int32(560)
								return v96
							} else {
								v83 = F__ZL13do_execute_spP3THDP7sp_head(m, l1, v32)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									if v83 != 0 {
										v96 = v16
									} else {
										v85 = int32(0)
										v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1936, 1))))
										if v86&int32(2) == v85 {
											v96 = v85
										} else {
											v91 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))) = uint8(v91)
											v96 = v85
										}
									}
									m.G0 = v10 + int32(560)
									return v96
								}
							}
						}
					} else {
						v83 = F__ZL13do_execute_spP3THDP7sp_head(m, l1, v32)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							if v83 != 0 {
								v96 = v16
							} else {
								v85 = int32(0)
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1936, 1))))
								if v86&int32(2) == v85 {
									v96 = v85
								} else {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))) = uint8(v91)
									v96 = v85
								}
							}
							m.G0 = v10 + int32(560)
							return v96
						}
					}
				}
			}
		}
	}
}
func F__ZN12Write_record12write_recordEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int64
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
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
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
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
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int64
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int64
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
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
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v415 int32
	_ = v415
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int64
	_ = v476
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int64
	_ = v504
	var v505 int64
	_ = v505
	var v509 int64
	_ = v509
	var v523 int64
	_ = v523
	var v529 int32
	_ = v529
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
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int64
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int64
	_ = v562
	var v563 int32
	_ = v563
	var v564 int64
	_ = v564
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v576 int64
	_ = v576
	var v577 int64
	_ = v577
	var v578 int64
	_ = v578
	var v580 int64
	_ = v580
	var v584 int64
	_ = v584
	var v586 int64
	_ = v586
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v623 int32
	_ = v623
	var v637 int32
	_ = v637
	var v638 int64
	_ = v638
	var v639 int64
	_ = v639
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v657 int32
	_ = v657
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int64
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int64
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int64
	_ = v718
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v753 int64
	_ = v753
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v777 int64
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v899 int64
	_ = v899
	var v902, v902__h uint64
	_, _ = v902, v902__h
	var v903 int32
	_ = v903
	var v905 int64
	_ = v905
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int64
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1028 int64
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int64
	_ = v1059
	var v1062 int64
	_ = v1062
	var v1064 int64
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1069 int64
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int64
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1107 int32
	_ = v1107
	var v1123 int32
	_ = v1123
	var v1124 int64
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1128 int64
	_ = v1128
	var v1131 int64
	_ = v1131
	var v1136 int32
	_ = v1136
	var v1144 int64
	_ = v1144
	var v1150 int32
	_ = v1150
	var v1151 int64
	_ = v1151
	var v1152 int64
	_ = v1152
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int64
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	v2 = int32(0)
	v11 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v11
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v28 + int64(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v11
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	switch v38 {
	case 0:
		goto L4
	case 1:
		goto L2
	case 2:
		goto L3
	default:
		v1136 = v2
		v1144 = v11
		goto L1
	}
L1:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8)))
	v1152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 24, 8))) = v1151 + v1152
	if v1144|v1151 == int64(0) {
		goto L305
	} else {
		goto L306
	}
L2:
	;
	v643 = v19 + int32(8)
	v644 = m.G0
	v646 = v644 - int32(16)
	m.G0 = v646
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 36, 4)))
	v651 = F__ZN7handler12ha_write_rowEPKh(m, v649, v650)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L6
	} else {
		goto L167
	}
L3:
	;
	v134 = v19 + int32(8)
	v135 = m.G0
	v137 = v135 - int32(16)
	m.G0 = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 36, 4)))
	v142 = F__ZN7handler12ha_write_rowEPKh(m, v140, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L6
	} else {
		goto L37
	}
L4:
	;
	v40 = v19 + int32(8)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4)))
	v44 = F__ZN7handler12ha_write_rowEPKh(m, v42, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v1136 = v132
	v1144 = v11
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v44 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 1))))
	if v49 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v90 + int64(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 10008, 8)))
	if v95 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1888, 1))))
	if v69&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	switch v44 - int32(146) {
	case 0, 3:
		v62 = int32(1)
		goto L15
	default:
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v66 = F__ZN12Write_record11on_ha_errorEi(m, l0, v44)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L19
	}
L15:
	;
	if v62 == int32(0) {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 96, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v56, v44, int32(-1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v62 = v60
	goto L15
L18:
	;
	goto L14
L19:
	;
	v132 = v66
	goto L5
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
	m.T0[v78].(func(*base.Module, int32, int32, int32))(m, v75, v44, int32(2048))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 380, 4)))
	m.T0[v86].(func(*base.Module, int32, int64))(m, v83, v84)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v132 = int32(0)
	goto L5
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 424, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 10008, 8))) = v100
	goto L27
L26:
	;
	goto L27
L27:
	;
	v102 = int32(1)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v103 == v102 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v132 = v130
	goto L5
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 140, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v109 = int32(0)
	v110 = int32(1)
	v114 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v107, v108, v109, v110, v110, v109, v109)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L6
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v116 = int32(0)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v117 == v116 {
		v132 = v116
		goto L5
	} else {
		goto L34
	}
L32:
	;
	if v114 != 0 {
		v130 = v102
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 48, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32, int32) int32)(m, v117, v121+int32(1968))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v130 = int32(base.Ui32(v126) >> (uint(int32(31)) % 32))
	goto L28
L36:
	;
	m.G0 = v137 + int32(16)
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v638 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 16, 8))) = v638 + v639
	v1136 = v623
	v1144 = v638
	goto L1
L37:
	;
	if v142 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v146 + int64(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 10008, 8)))
	if v151 == int64(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v186 = F__ZN12Write_record24prepare_handle_duplicateEi(m, l0, v142)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L6
	} else {
		goto L53
	}
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 424, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 10008, 8))) = v156
	goto L43
L42:
	;
	goto L43
L43:
	;
	v158 = int32(1)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v159 == v158 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 140, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v165 = int32(0)
	v166 = int32(1)
	v170 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v163, v164, v165, v166, v166, v165, v165)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L6
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v172 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	if v170 != 0 {
		v623 = v158
		goto L36
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v623 = int32(0)
	goto L36
L50:
	;
	goto L51
L51:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 48, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32) int32)(m, v172, v177+int32(1968))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L6
	} else {
		goto L52
	}
L52:
	;
	v623 = int32(base.Ui32(v182) >> (uint(int32(31)) % 32))
	goto L36
L53:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v186 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 380, 4)))
	m.T0[v192].(func(*base.Module, int32, int64))(m, v189, v190)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L6
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 424, 4)))
	if v199 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v623 = v195 ^ int32(1)
	goto L36
L58:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 52, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 36, 4)))
	base.MemoryCopy(m, v200, v201, v199)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 424, 4)))
	if v205 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 36, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 40, 4)))
	base.MemoryCopy(m, v206, v207, v205)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 368, 4)))
	v217 = int32(base.Ui32(v211+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v217 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 15, 1))) = uint8(v221)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 72, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 76, 4)))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 68, 1))))
	v233 = F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m, v224, v225, v227, v228, v229, int32(1), v137+int32(15))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L6
	} else {
		goto L68
	}
L65:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 352, 4)))
	base.MemoryFill(m, v218, int32(0), v217)
	goto L67
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	if v233 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 380, 4)))
	m.T0[v239].(func(*base.Module, int32, int64))(m, v236, v237)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L6
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 15, 1))))
	if v245 != 0 {
		v623 = v221
		goto L36
	} else {
		goto L73
	}
L72:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v623 = v242 ^ int32(1)
	goto L36
L73:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 776, 4)))
	if v248 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 84, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 32, 4)))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 68, 1))))
	v284 = F__ZN10TABLE_LIST17view_check_optionEP3THDb(m, v280, v282, v283)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L6
	} else {
		goto L89
	}
L75:
	;
	if v262 != 0 {
		goto L82
	} else {
		goto L83
	}
L76:
	;
	v262 = int32(0)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 16, 1))))
	if v251&int32(2) == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v262 = int32(1)
	goto L75
L80:
	;
	goto L81
L81:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 340, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 336, 4)))
	v259 = F_bitmap_is_subset(m, v257, v258)
	mBase = m.M
	v262 = base.B2i32(v259 != int32(0))
	goto L75
L82:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v265 = F__Z14compare_recordPK5TABLE(m, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L6
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v270 = int32(1)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 124, 4)))
	if v272 == int32(0) {
		v277 = v270
		goto L74
	} else {
		goto L87
	}
L85:
	;
	if v265 == int32(0) {
		v277 = int32(0)
		goto L74
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	F__ZN5TABLE32evaluate_update_default_functionEv(m, v271)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L6
	} else {
		goto L88
	}
L88:
	;
	v277 = v270
	goto L74
L89:
	;
	if v284 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v284 != int32(1) {
		v623 = v221
		goto L36
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 380, 4)))
	m.T0[v302].(func(*base.Module, int32, int64))(m, v299, v300)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L6
	} else {
		goto L95
	}
L93:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 380, 4)))
	m.T0[v292].(func(*base.Module, int32, int64))(m, v289, v290)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L6
	} else {
		goto L94
	}
L94:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v623 = v295 ^ int32(1)
	goto L36
L95:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 48, 8))) = v306 + int64(1)
	if v277 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 40, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 36, 4)))
	v314 = F__ZN7handler13ha_update_rowEPKhS1_(m, v311, v312, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L6
	} else {
		goto L100
	}
L97:
	;
	v523 = v11
	goto L98
L98:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v529 != int32(1) {
		goto L142
	} else {
		goto L143
	}
L99:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4)))
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 424, 8)))
	v505 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 424, 8))) = v505
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v505
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v509 + int64(1)
	v523 = v504
	goto L98
L100:
	;
	if v314 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	if v314 == int32(169) {
		goto L99
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v343 + int64(1)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 776, 4)))
	if v349 == int32(0) {
		goto L99
	} else {
		goto L112
	}
L104:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 68, 1))))
	if v319 != int32(1) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v341 = F__ZN12Write_record11on_ha_errorEi(m, l0, v314)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L6
	} else {
		goto L111
	}
L106:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 96, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32, int32, int32) int32)(m, v323, v314, int32(-1))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L6
	} else {
		goto L107
	}
L107:
	;
	if v327 != 0 {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 1888, 1))))
	if v330&int32(1) != 0 {
		v623 = v221
		goto L36
	} else {
		goto L109
	}
L109:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 40, 4)))
	m.T0[v337].(func(*base.Module, int32, int32, int32))(m, v334, v314, int32(2048))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L110
	}
L110:
	;
	v623 = v221
	goto L36
L111:
	;
	v623 = v341
	goto L36
L112:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 72, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 776, 4)))
	if v355 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if v450 != 0 {
		goto L128
	} else {
		goto L129
	}
L114:
	;
	v450 = int32(0)
	goto L113
L115:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 533, 1))))
	if v358&int32(1) == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
	if v364 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v371 = v363
	v376 = v364
	goto L120
L118:
	;
	goto L119
L119:
	;
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 533, 1))) = uint8(v415)
	goto L114
L120:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 712, 4)))
	v383 = m.T0[v382].(func(*base.Module, int32) int32)(m, v376)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L6
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 4, 4)))
	if v398 != 0 {
		v371 = v397
		v376 = v398
		goto L120
	} else {
		goto L127
	}
L123:
	;
	if v383 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 152, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 12, 4)))
	if v388 != v347 {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 99, 1))))
	if v390&int32(32) != 0 {
		goto L122
	} else {
		goto L126
	}
L126:
	;
	v393 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 522, 1))) = uint8(v393)
	v450 = v393
	goto L113
L127:
	;
	goto L121
L128:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v451 != int32(1) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v484 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 533, 1))) = uint8(v484)
	goto L99
L131:
	;
	v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8))) = v476 + int64(1)
	goto L130
L132:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 424, 4)))
	if v456 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 44, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 36, 4)))
	base.MemoryCopy(m, v457, v458, v456)
	goto L135
L134:
	;
	goto L135
L135:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v461 = F__Z23vers_insert_history_rowP5TABLE(m, v460)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L6
	} else {
		goto L136
	}
L136:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 424, 4)))
	if v465 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 36, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 44, 4)))
	base.MemoryCopy(m, v466, v467, v465)
	goto L139
L138:
	;
	goto L139
L139:
	;
	if v461 == int32(0) {
		goto L131
	} else {
		goto L140
	}
L140:
	;
	v471 = F__ZN12Write_record11on_ha_errorEi(m, l0, v461)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L6
	} else {
		goto L141
	}
L141:
	;
	v623 = v471
	goto L36
L142:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 505, 1))))
	if v555 == int32(1) {
		goto L148
	} else {
		goto L149
	}
L143:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 140, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v535 = int32(1)
	v538 = int32(0)
	v540 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v533, v534, v535, v535, v535, v538, v538)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L6
	} else {
		goto L144
	}
L144:
	;
	if v540 == int32(0) {
		goto L142
	} else {
		goto L145
	}
L145:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 4, 4)))
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 380, 4)))
	m.T0[v548].(func(*base.Module, int32, int64))(m, v545, v546)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L6
	} else {
		goto L146
	}
L146:
	;
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v623 = v551 ^ int32(1)
	goto L36
L147:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v605 == int32(0) {
		v623 = v221
		goto L36
	} else {
		goto L163
	}
L148:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 128, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 116, 4)))
	v562 = m.T0[v561].(func(*base.Module, int32) int64)(m, v559)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L6
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	if v523 == int64(0) {
		goto L147
	} else {
		goto L161
	}
L151:
	;
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 416, 8)))
	if base.Ui64(v564-int64(1)) < base.Ui64(v562) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 8, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 32, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 2116, 4)))
	if v571 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	goto L147
L155:
	;
	v584 = v562 + int64(1)
	goto L157
L156:
	;
	v576 = base.I64_extend_i32_u(v571)
	v577 = v562 + v576
	v578 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 2120, 4))))
	v580 = base.I64_rem_u_s(v577-v578, v576)
	v584 = v577 - v580
	goto L157
L157:
	;
	if base.Ui64(v584) <= base.Ui64(v562) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v586 = int64(-1)
	goto L160
L159:
	;
	v586 = v584
	goto L160
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 416, 8))) = v586
	goto L154
L161:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 380, 4)))
	m.T0[v596].(func(*base.Module, int32, int64))(m, v594, v523)
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L6
	} else {
		goto L162
	}
L162:
	;
	goto L147
L163:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 48, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4)))
	v614 = m.T0[v613].(func(*base.Module, int32, int32) int32)(m, v605, v609+int32(1968))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L6
	} else {
		goto L164
	}
L164:
	;
	v623 = int32(base.Ui32(v614) >> (uint(int32(31)) % 32))
	goto L36
L165:
	;
	m.G0 = v646 + int32(16)
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v1125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v1125 == int32(1) {
		goto L302
	} else {
		goto L303
	}
L166:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 4, 4)))
	v1059 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 424, 8)))
	if v1059 == int64(0) {
		goto L287
	} else {
		goto L288
	}
L167:
	;
	if v651 == int32(0) {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v657 = v651
	goto L169
L169:
	;
	v671 = F__ZN12Write_record24prepare_handle_duplicateEi(m, l0, v657)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L6
	} else {
		goto L171
	}
L170:
	;
	goto L166
L171:
	;
	if v671 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 4, 4)))
	v675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 380, 4)))
	m.T0[v677].(func(*base.Module, int32, int64))(m, v674, v675)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L6
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v683 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v1107 = v680 ^ int32(1)
	goto L165
L176:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if v702 != int32(1) {
		goto L181
	} else {
		goto L182
	}
L177:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v688 = m.T0[v683].(func(*base.Module, int32, int32) int32)(m, v686, v687)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L6
	} else {
		goto L178
	}
L178:
	;
	if v688 == int32(0) {
		goto L176
	} else {
		goto L179
	}
L179:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 4, 4)))
	v694 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4)))
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 380, 4)))
	m.T0[v696].(func(*base.Module, int32, int64))(m, v693, v694)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L6
	} else {
		goto L180
	}
L180:
	;
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v1107 = v699 ^ int32(1)
	goto L165
L181:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 140, 4)))
	v759 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 15, 1))) = uint8(v759)
	v761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v761 != int32(1) {
		v785 = v757
		goto L203
	} else {
		goto L204
	}
L182:
	;
	v705 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 2))))
	v706 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 2))))
	if v705 != v706 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 40, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 36, 4)))
	v712 = F__ZN7handler13ha_update_rowEPKhS1_(m, v709, v710, v711)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L6
	} else {
		goto L184
	}
L184:
	;
	if v712 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	if v712 == int32(169) {
		goto L166
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v718 + int64(1)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 776, 4)))
	if v724 == int32(0) {
		goto L166
	} else {
		goto L190
	}
L188:
	;
	v716 = F__ZN12Write_record11on_ha_errorEi(m, l0, v712)
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L6
	} else {
		goto L189
	}
L189:
	;
	v1107 = v716
	goto L165
L190:
	;
	v727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 533, 1))))
	if v727 != int32(1) {
		goto L166
	} else {
		goto L191
	}
L191:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v730 != int32(1) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v753 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 8))) = v753 + int64(1)
	goto L166
L193:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 424, 4)))
	if v733 != 0 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 44, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 36, 4)))
	base.MemoryCopy(m, v734, v735, v733)
	goto L196
L195:
	;
	goto L196
L196:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v738 = F__Z23vers_insert_history_rowP5TABLE(m, v737)
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L6
	} else {
		goto L197
	}
L197:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 424, 4)))
	if v742 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 36, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 44, 4)))
	base.MemoryCopy(m, v743, v744, v742)
	goto L200
L199:
	;
	goto L200
L200:
	;
	if v738 == int32(0) {
		goto L192
	} else {
		goto L201
	}
L201:
	;
	v748 = F__ZN12Write_record11on_ha_errorEi(m, l0, v738)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L6
	} else {
		goto L202
	}
L202:
	;
	v1107 = v748
	goto L165
L203:
	;
	v787 = m.G0
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 40, 4)))
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v789 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L204:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 32, 4)))
	v766 = int32(0)
	v771 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v758, v764, int32(2), v766, int32(1), v646+int32(15), v766)
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L6
	} else {
		goto L205
	}
L205:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v771 == int32(0) {
		v785 = v773
		goto L203
	} else {
		goto L206
	}
L206:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 4, 4)))
	v777 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 380, 4)))
	m.T0[v779].(func(*base.Module, int32, int64))(m, v776, v777)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L6
	} else {
		goto L207
	}
L207:
	;
	v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v1107 = v782 ^ int32(1)
	goto L165
L208:
	;
	if v1002 != 0 {
		goto L275
	} else {
		goto L276
	}
L209:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 4)))
	v993 = F__ZN7handler13ha_delete_rowEPKh(m, v992, v788)
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L6
	} else {
		goto L274
	}
L210:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 32, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 48, 4)))
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 4692, 1))))
	if v794&int32(2) != 0 {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 776, 4)))
	if v798 == int32(2) {
		goto L209
	} else {
		goto L212
	}
L212:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 116, 4)))
	v802 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 782, 2))))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+v802<<(uint(int32(2))%32))), 0, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 4, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 12, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 36, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	v814 = m.T0[v813].(func(*base.Module, int32, int32) int32)(m, v806, v788+(v807-v809))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L6
	} else {
		goto L213
	}
L213:
	;
	if v814 == int32(0) {
		goto L209
	} else {
		goto L214
	}
L214:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 340, 4)))
	v822 = m.T0[v821].(func(*base.Module, int32, int32) int32)(m, v818, int32(18))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L6
	} else {
		goto L215
	}
L215:
	;
	if v822 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 424, 4)))
	if v827 != 0 {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	v985 = v822
	goto L218
L218:
	;
	m.G0 = v787
	v1002 = v985
	goto L208
L219:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 44, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 36, 4)))
	base.MemoryCopy(m, v828, v829, v827)
	goto L221
L220:
	;
	goto L221
L221:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 424, 4)))
	if v832 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 36, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 40, 4)))
	base.MemoryCopy(m, v833, v834, v832)
	goto L224
L223:
	;
	goto L224
L224:
	;
	v836 = int32(0)
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 120, 4)))
	if v838 != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 596, 4)))
	v847 = v787 - (v840*int32(24)+int32(15))&int32(-16)
	m.G0 = v847
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 120, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 4)))
	if v852 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v921 = v836
	goto L227
L227:
	;
	F__ZN5TABLE15vers_update_endEv(m, v785)
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		goto L6
	} else {
		goto L246
	}
L228:
	;
	v921 = v847
	goto L227
L229:
	;
	goto L228
L230:
	;
	goto L232
L232:
	;
	goto L233
L233:
	;
	v892 = v852
	v893 = v847
	v894 = v851 + int32(4)
	goto L240
L240:
	;
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 96, 1))))
	if v896&int32(16) != 0 {
		goto L242
	} else {
		goto L243
	}
L241:
	;
	goto L229
L242:
	;
	v899 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 16, 8))) = v899
	v903 = int32(0)
	base.Simd_p_fx324(m, v892, v893)
	v905 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 156, 8))) = v905
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 164, 8))) = v905
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 172, 2))) = uint16(v903)
	v913 = v893 + int32(24)
	goto L244
L243:
	;
	v913 = v893
	goto L244
L244:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 4)))
	if v914 != 0 {
		v892 = v914
		v893 = v913
		v894 = v894 + int32(4)
		goto L240
	} else {
		goto L245
	}
L245:
	;
	goto L241
L246:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 116, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v926 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 780, 2))))
	v927 = int32(2)
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+v926<<(uint(v927)%32))), 0, 4)))
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 4, 4)))
	v932 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 782, 2))))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+v932<<(uint(v927)%32))), 0, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 4, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 268, 4)))
	v940 = m.T0[v939].(func(*base.Module, int32, int32, int32) int32)(m, v930, v931, v937)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L6
	} else {
		goto L247
	}
L247:
	;
	if v940 <= int32(0) {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 4)))
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 40, 4)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 36, 4)))
	v947 = F__ZN7handler13ha_update_rowEPKhS1_(m, v944, v945, v946)
	mBase = m.M
	v948 = m.ExcPending
	if v948 != 0 {
		goto L6
	} else {
		goto L251
	}
L249:
	;
	v949 = v836
	goto L250
L250:
	;
	if v921 != 0 {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v949 = v947
	goto L250
L252:
	;
	F__ZN5TABLE19restore_blob_valuesEP6Stringb(m, v785, v921, int32(1))
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L6
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	if v949 != 0 {
		goto L259
	} else {
		goto L260
	}
L255:
	;
	goto L254
L256:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 340, 4)))
	v982 = m.T0[v981].(func(*base.Module, int32, int32) int32)(m, v978, int32(19))
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L6
	} else {
		goto L273
	}
L257:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 424, 4)))
	if v971 != 0 {
		goto L270
	} else {
		goto L271
	}
L258:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 40, 4)))
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 424, 4)))
	if v963 != 0 {
		goto L266
	} else {
		goto L267
	}
L259:
	;
	if v949 == int32(121) {
		goto L258
	} else {
		goto L262
	}
L260:
	;
	goto L261
L261:
	;
	if v940 <= int32(0) {
		goto L257
	} else {
		goto L265
	}
L262:
	;
	if v949 == int32(141) {
		goto L258
	} else {
		goto L263
	}
L263:
	;
	if v949 == int32(163) {
		goto L258
	} else {
		goto L264
	}
L264:
	;
	v976 = v949
	goto L256
L265:
	;
	goto L258
L266:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 36, 4)))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 44, 4)))
	base.MemoryCopy(m, v964, v965, v963)
	goto L268
L267:
	;
	goto L268
L268:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 4)))
	v968 = F__ZN7handler13ha_delete_rowEPKh(m, v967, v961)
	mBase = m.M
	v969 = m.ExcPending
	if v969 != 0 {
		goto L6
	} else {
		goto L269
	}
L269:
	;
	v976 = v968
	goto L256
L270:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 36, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 44, 4)))
	base.MemoryCopy(m, v972, v973, v971)
	goto L272
L271:
	;
	goto L272
L272:
	;
	v976 = int32(0)
	goto L256
L273:
	;
	v985 = v976
	goto L218
L274:
	;
	m.G0 = v787
	v1002 = v993
	goto L208
L275:
	;
	v1003 = F__ZN12Write_record11on_ha_errorEi(m, l0, v1002)
	mBase = m.M
	v1004 = m.ExcPending
	if v1004 != 0 {
		goto L6
	} else {
		goto L278
	}
L276:
	;
	goto L277
L277:
	;
	v1005 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v1005 + int64(1)
	v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v1009 != int32(1) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1107 = v1003
	goto L165
L279:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 4)))
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 36, 4)))
	v1039 = F__ZN7handler12ha_write_rowEPKh(m, v1037, v1038)
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L6
	} else {
		goto L285
	}
L280:
	;
	v1012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 15, 1))))
	if v1012&int32(1) != 0 {
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 32, 4)))
	v1018 = int32(1)
	v1020 = int32(0)
	v1022 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v758, v1016, int32(2), v1018, v1018, v1020, v1020)
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L6
	} else {
		goto L282
	}
L282:
	;
	if v1022 == int32(0) {
		goto L279
	} else {
		goto L283
	}
L283:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 4, 4)))
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4)))
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 380, 4)))
	m.T0[v1030].(func(*base.Module, int32, int64))(m, v1027, v1028)
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L6
	} else {
		goto L284
	}
L284:
	;
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v1107 = v1033 ^ int32(1)
	goto L165
L285:
	;
	if v1039 != 0 {
		v657 = v1039
		goto L169
	} else {
		goto L286
	}
L286:
	;
	goto L170
L287:
	;
	v1062 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 424, 8))) = v1062
	goto L289
L288:
	;
	goto L289
L289:
	;
	v1064 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 8))) = v1064 + int64(1)
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1069 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 10008, 8)))
	if v1069 == int64(0) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 4, 4)))
	v1074 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1073)), 424, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1068)), 10008, 8))) = v1074
	goto L292
L291:
	;
	goto L292
L292:
	;
	v1076 = int32(1)
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v1077 == v1076 {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 140, 4)))
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1083 = int32(0)
	v1084 = int32(1)
	v1088 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v1081, v1082, v1083, v1084, v1084, v1083, v1083)
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		goto L6
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v1090 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	if v1088 != 0 {
		v1107 = v1076
		goto L165
	} else {
		goto L297
	}
L297:
	;
	goto L295
L298:
	;
	v1107 = int32(0)
	goto L165
L299:
	;
	goto L300
L300:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 48, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 4)))
	v1100 = m.T0[v1099].(func(*base.Module, int32, int32) int32)(m, v1090, v1095+int32(1968))
	mBase = m.M
	v1101 = m.ExcPending
	if v1101 != 0 {
		goto L6
	} else {
		goto L301
	}
L301:
	;
	v1107 = int32(base.Ui32(v1100) >> (uint(int32(31)) % 32))
	goto L165
L302:
	;
	v1128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 16, 8))) = v1128 + v1124
	v1136 = v1107
	v1144 = v1124
	goto L1
L303:
	;
	goto L304
L304:
	;
	v1131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 8, 8))) = v1131 + v1124
	v1136 = v1107
	v1144 = v1124
	goto L1
L305:
	;
	m.G0 = v19 + int32(16)
	return v1136
L306:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 4, 4)))
	v1160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 16, 8)))
	if v1160&int64(281474976710657) == int64(0) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 112, 4)))
	v1166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 10, 1))))
	if v1166&int32(1) == int32(0) {
		goto L305
	} else {
		goto L310
	}
L308:
	;
	goto L309
L309:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 9936, 4)))
	v1173 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 28, 1))) = uint8(v1173)
	goto L305
L310:
	;
	goto L309
}
func F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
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
	v5 = l4
	v6 = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v19 = int32(64)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4)))
	if v20 != int32(1) {
		v112 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l6
	v116 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v116
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 2))) = uint16(v112)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4)))
	if v125 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
	if v24 == int32(0) {
		v112 = v19
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 1))))
	if v28&int32(16) != 0 {
		v112 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(644))), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v35&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v81 = v33*v51 + v24 - v51
	v87 = int32(1) - v33
	goto L18
L6:
	;
	v57 = v33*v42 + v34 - v42
	v63 = int32(1) - v33
	goto L12
L7:
	;
	if v33 == int32(0) {
		v112 = v19
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v33 == int32(0) {
		v112 = v19
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v42 = int32(120)
	goto L6
L11:
	;
	v51 = int32(120)
	goto L5
L12:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v67&int32(1) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v112 = int32(0) - v63
	goto L1
L14:
	;
	v74 = int32(1)
	v75 = v63 + v74
	if v75 != v74 {
		v57 = v57 - int32(120)
		v63 = v75
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v112 = v19
	goto L1
L18:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v91&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v112 = int32(0) - v87
	goto L1
L20:
	;
	v98 = int32(1)
	v99 = v87 + v98
	if v99 != v98 {
		v81 = v81 - int32(120)
		v87 = v99
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v112 = v19
	goto L1
L24:
	;
	v128 = int32(0)
	if v6 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	return l0
L27:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v136 = base.B2i32(v131|v132 != int32(0))
	goto L29
L28:
	;
	v136 = v128
	goto L29
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 428, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	if v136 != 0 {
		v149 = v128
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))) = uint8(v149)
	goto L26
L33:
	;
	if v141 != 0 {
		v149 = v128
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 776, 4)))
	v149 = base.B2i32(v146 != int32(2))
	goto L32
}
func F__ZN12fil_system_t19set_use_doublewriteEm(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v2 = int32(27588888)
	v3 = F___pthread_mutex_lock(m, v2)
	mBase = m.M
	v4 = int32(27589020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4))) = l0
	v7 = F___pthread_mutex_unlock(m, v2)
	mBase = m.M
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 1))))
	v11 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589020, 0, 4)))
	v17 = base.B2i32(v10 == v11) & base.B2i32(base.Ui32(v14) < base.Ui32(int32(2)))
	base.AtomicStore32_8(m, int32(18741618), v11, v17)
	return
}
func F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	v14 = m.G0
	v15 = int32(16)
	v16 = v14 - v15
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27549896, 0, 4)))
	v22 = F_my_malloc(m, int32(192), v15)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(192)
			F_my_error(m, int32(1037), int32(0), v16)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v67 = int32(1)
				m.G0 = v16 + int32(16)
				return v67
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v39 = v35 + v36 + int32(12)
			if v39 != 0 {
				base.MemoryCopy(m, v22, l1, v39)
			} else {
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 184, 8))) = l8
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 8))) = l7
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 8))) = l6
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 8))) = l5
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 8))) = l4
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 8))) = l2
			v48 = l0 - int32(-64)
			v49 = F___pthread_mutex_lock(m, v48)
			mBase = m.M
			v50 = F_my_hash_insert(m, l0, v22)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				if v50 != 0 {
					v52 = F___pthread_mutex_unlock(m, v48)
					mBase = m.M
					F_my_free(m, v22)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v67 = int32(1)
						m.G0 = v16 + int32(16)
						return v67
					}
				} else {
					v57 = F__ZN17ibb_file_oob_refs11oob_ref_incEyP7LF_PINSb(m, l2, l3, int32(1))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v57 == int64(1) {
							F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS(m, l2, l3)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v63 = F___pthread_mutex_unlock(m, v48)
								mBase = m.M
								v67 = int32(0)
								m.G0 = v16 + int32(16)
								return v67
							}
						} else {
							v63 = F___pthread_mutex_unlock(m, v48)
							mBase = m.M
							v67 = int32(0)
							m.G0 = v16 + int32(16)
							return v67
						}
					}
				}
			}
		}
	}
}
func F__ZN12in_timestamp9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v17 = F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m, v6+int32(-44), v15, l1, int32(1))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 26, 1))))
		if v21 == int32(0) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			if v24 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v30 = v28 - int32(5)
				if base.Ui32(v30) < base.Ui32(int32(3)) {
					v38 = v30<<(uint(int32(1))%32) + int32(2)
				} else {
					v38 = int32(0)
				}
				F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v6+int32(-16), v27, v38)
				mBase = m.M
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v51 = base.B2i32(v48 == int32(0))
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = int64(0)
				v51 = int32(1)
			}
			v56 = int32(32)
			base.Simd_p_fx545(m, v8, l0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v51)
			v61 = l0 + v56
		} else {
			v61 = int32(0)
		}
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
		if v63 == int32(1) {
			v66 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))) = uint8(v66)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			F_my_free(m, v68)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 - int32(-64)
				return v61
			}
		} else {
			m.G0 = v8 - int32(-64)
			return v61
		}
	}
}
func F__ZN13JOIN_TAB_SCAN5closeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var __phi22 int32
	_ = __phi22
	var v23 int32
	_ = v23
	var __phi23 int32
	_ = __phi23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	v20 = v7 - int32(824)
	if v18 == v20 {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v18 = v10
	goto L2
L4:
	;
	goto L5
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 664, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	v18 = v12 + v13*int32(824)
	goto L2
L6:
	;
	__phi22 = v20
	__phi23 = v7
	v22 = __phi22
	v23 = __phi23
	goto L7
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(176))), 0, 4)))
	if v30 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L1
L9:
	;
	v32 = v23 - int32(752)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(328))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 472, 4))) = v64
	v67 = v22 - int32(824)
	if v67 != v18 {
		__phi22 = v67
		__phi23 = v22
		v22 = __phi22
		v23 = __phi23
		goto L7
	} else {
		goto L16
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v36 == v37 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v39 = v36
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(496))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 472, 4))) = v48
	v51 = v39 + int32(824)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v51 != v53 {
		v39 = v51
		goto L13
	} else {
		goto L15
	}
L14:
	;
	goto L10
L15:
	;
	goto L14
L16:
	;
	goto L8
}
func F__ZN13Key_part_spec26init_multiple_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v42 int32
	_ = v42
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v12 = v10 & int64(1024)
	if v12 == int64(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 440, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v15
			F_my_error(m, int32(1073), int32(0), v8)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return base.B2i32(v12 == int64(0))
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v28 != 0 {
			m.G0 = v8 + int32(16)
			return base.B2i32(v12 == int64(0))
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 484, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v32) <= base.Ui32(int32(3072)) {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 484, 4)))
					v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v42 = v38 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42
						m.G0 = v8 + int32(16)
						return base.B2i32(v12 == int64(0))
					}
				} else {
					v42 = int32(3073)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v42
					m.G0 = v8 + int32(16)
					return base.B2i32(v12 == int64(0))
				}
			}
		}
	}
}
func F__ZN13Opt_hints_key11append_nameEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	m.T0[v12].(func(*base.Module, int32, int32, int32))(m, v10, l1, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = int32(32)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v15)
		v20 = F__ZN6String6appendEPKcm(m, l2, v8+int32(15), int32(1))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v24 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v22, v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				m.G0 = v8 + int32(16)
				return
			}
		}
	}
}
func F__ZN13PageConverterD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859584)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN5mtr_tD2Ev(m, l0-int32(-64))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L10
	} else {
		goto L13
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = v12
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	goto L6
L5:
	;
	goto L1
L6:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v9, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v20 != 0 {
		v16 = v20
		goto L4
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L5
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16859464)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v40 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	if l0 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	goto L16
L18:
	;
	F_dlfree(m, v40)
	mBase = m.M
	goto L17
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v44 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v48 = F_malloc_usable_size(m, v40)
	mBase = m.M
	v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
	goto L18
L21:
	;
	return
L22:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L21
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v56 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v60 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
	goto L22
}
func F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	v6, v6__h = 0x0, 0x0
	v7 = int32(0)
	v9 = m.G0
	v11, v11__h = base.Simd_p_v128_load(m, l2, v7)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v13 = int32(18485424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v13
	base.Simd_p_v128_store(m, l0, int32(24), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v13
	base.Simd_p_v128_store(m, l0, int32(48), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v13
	base.Simd_p_v128_store(m, l0, int32(72), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 2))) = uint16(v7)
	base.Simd_p_v128_store(m, l0, int32(96), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v13
	base.Simd_p_v128_store(m, l0, int32(120), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v12
	base.Simd_p_v128_store(m, l0, v7, v11, v11__h)
	base.Simd_p_v128_store(m, l0, int32(144), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 2))) = uint16(v7)
	base.Simd_p_v128_store(m, l0, int32(168), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 2))) = uint16(v7)
	base.Simd_p_v128_store(m, l0, int32(192), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 2))) = uint16(v7)
	base.Simd_p_v128_store(m, l0, int32(216), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v7
	base.Simd_p_v128_store(m, l0, int32(240), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 2))) = uint16(v7)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, l0, int32(268), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = l1
	F__ZN13Sql_condition24set_builtin_message_textEPKc(m, l0, l3)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		v92 = int32(m.ExcTag)
		v93 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F__ZN6StringD2Ev(m, l0+int32(264))
		mBase = m.M
		v99 = m.ExcPending
		if v99 != 0 {
		} else {
			F__ZN19Sql_condition_itemsD2Ev(m, l0+int32(20))
			mBase = m.M
			v101 = m.ExcPending
			if v101 != 0 {
			} else {
				{
					m.ExcTag = uint32(v92)
					m.ExcVals[0] = uint64(v93)
					m.ExcPending = 1
				}
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = l4
		return l0
	}
}
func F__ZN13TRP_ROR_UNION10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v132 int64
	_ = v132
	var v134 float64
	_ = v134
	v9 = m.G0
	v11 = F__Znwm(m, int32(160))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16757624)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = int64(64)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v11 + int32(52)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v39
	goto L3
L3:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414860, 0, 4)))
	v44 = v11 + int32(100)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v42, v44, v45, int32(0), int32(65536))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v44
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v68 != v69 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v50 = int32(m.ExcTag)
	v51 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	if v11 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	{
		m.ExcTag = uint32(v50)
		m.ExcVals[0] = uint64(v51)
		m.ExcPending = 1
	}
	goto L1
L8:
	;
	F_dlfree(m, v11)
	mBase = m.M
	goto L7
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v57 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v61 = F_malloc_usable_size(m, v11)
	mBase = m.M
	v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
	goto L8
L11:
	;
	v75 = v68
	goto L14
L12:
	;
	goto L13
L13:
	;
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v132
	v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v134
	return v11
L14:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, v79, l1, int32(0), v44)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(18586424)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v90
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v116 + int32(1)
	v121 = v75 + int32(4)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v121 != v122 {
		v75 = v121
		goto L14
	} else {
		goto L29
	}
L17:
	;
	if v83 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	goto L21
L19:
	;
	goto L20
L20:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	m.T0[v103].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L28
	}
L21:
	;
	v85 = m.G1
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(372))), 0, 4)))
	goto L24
L22:
	;
	if v90 != 0 {
		goto L16
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	v90 = F_thd_alloc(m, v88, int32(8))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(0)
	goto L20
L28:
	;
	return int32(0)
L29:
	;
	goto L15
}
func F__ZN13my_var_sp_row7set_rowEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v10 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = m.G0
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v17<<(uint(int32(2))%32))), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 568, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = int32(3)
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))))
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(base.B2i32(v32&int64(6291456) != int64(0)))
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))) = uint8(v38)
			v40 = F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE(m, v24, l1, l2)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v42 = int32(m.ExcTag)
				v43 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v14
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v26
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 1))) = uint8(v28)
				{
					m.ExcTag = uint32(v42)
					m.ExcVals[0] = uint64(v43)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v26
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 28, 1))) = uint8(v28)
				return base.B2i32(v40 != int32(0))
			}
		}
	}
}
func F__ZN14Gtid_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	v9 = m.G0
	v11 = v9 - int32(4288)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4096, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4104, 4))) = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4108, 1))) = uint8(v17)
	if v17&int32(2) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v17) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v25 = int32(13)
	v33 = v11 + int32(4096) | v25
	v34 = v25
	goto L1
L3:
	;
	goto L4
L4:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4109, 8))) = v28
	v33 = v11 + int32(4117)
	v34 = int32(21)
	goto L1
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4096)+v34)), 0, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 5, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 1))) = uint8(v44)
	v47 = v34 + int32(6)
	v48 = v44 + v42
	if v48 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v56 = v34
	goto L7
L7:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 521, 1))))
	if v59 == int32(0) {
		v99 = v56
		goto L11
	} else {
		goto L12
	}
L8:
	;
	base.MemoryCopy(m, v11+int32(4096)+v47, l0+int32(100), v48)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v56 = v47 + v48
	goto L7
L11:
	;
	if base.Ui32(int32(18)) < base.Ui32(v99) {
		goto L23
	} else {
		goto L24
	}
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4096)+v56)), 0, 1))) = uint8(v59)
	v66 = int32(1)
	v67 = v56 + v66
	if v59&v66 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 522, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4096)+v67)), 0, 1))) = uint8(v73)
	v77 = v56 + int32(2)
	goto L15
L14:
	;
	v77 = v67
	goto L15
L15:
	;
	if v59&int32(12) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4096)+v77)), 0, 8))) = v83
	v87 = v77 + int32(8)
	goto L18
L17:
	;
	v87 = v77
	goto L18
L18:
	;
	if v59&int32(16) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = v87
	goto L11
L20:
	;
	goto L21
L21:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4096)+v87)), 0, 4))) = uint32(v95)
	v99 = v87 + int32(4)
	goto L11
L22:
	;
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8)))
	v116 = base.I64_extend_i32_u(v114)
	if base.Ui64(v116) < base.Ui64(v115) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v114 = v99
	goto L22
L24:
	;
	goto L25
L25:
	;
	v103 = int32(19)
	v105 = v103 - v99
	if v105 == int32(0) {
		v114 = v103
		goto L22
	} else {
		goto L26
	}
L26:
	;
	base.MemoryFill(m, v11+int32(4096)+v99, int32(0), v105)
	v114 = v103
	goto L22
L27:
	;
	m.G0 = v11 + int32(4288)
	return v200
L28:
	;
	v118 = int32(1)
	v120 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, base.I32_wrap_i64(v115))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v169 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v114)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L31
	} else {
		goto L53
	}
L31:
	;
	return int32(0)
L32:
	;
	if v120 != 0 {
		v200 = v118
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v126 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v11+int32(4096), v114)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if v126 != 0 {
		v200 = v118
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8)))
	v129 = v128 - v116
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8))) = v129
	v131 = base.I32_wrap_i64(v129)
	if v131 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryFill(m, v11, int32(0), v131)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if v129 != int64(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v142 = v129
	goto L42
L40:
	;
	goto L41
L41:
	;
	v165 = F__ZN16Log_event_writer12write_footerEv(m, l1)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L31
	} else {
		goto L52
	}
L42:
	;
	v144 = int64(4096)
	if base.Ui64(v144) <= base.Ui64(v142) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	v147 = v144
	goto L46
L45:
	;
	v147 = v142
	goto L46
L46:
	;
	v149 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v11, base.I32_wrap_i64(v147))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L31
	} else {
		goto L47
	}
L47:
	;
	if v149 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v200 = int32(1)
	goto L27
L49:
	;
	goto L50
L50:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8)))
	v153 = v152 - v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8))) = v153
	if v153 != int64(0) {
		v142 = v153
		goto L42
	} else {
		goto L51
	}
L51:
	;
	goto L43
L52:
	;
	v200 = base.B2i32(v165 != int32(0))
	goto L27
L53:
	;
	if v169 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v200 = int32(1)
	goto L27
L55:
	;
	goto L56
L56:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v172 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v176 = F_crc32_z(m, v173, v11+int32(4096), v114)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v176
	goto L59
L58:
	;
	goto L59
L59:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v180 = int32(1)
	v182 = l1 + v179>>(uint(v180)%32)
	if v179&v180 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v178)), 0, 4)))
	v190 = v189
	goto L62
L61:
	;
	v190 = v178
	goto L62
L62:
	;
	v191 = m.T0[v190].(func(*base.Module, int32, int32, int32) int32)(m, v182, v11+int32(4096), v114)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L31
	} else {
		goto L63
	}
L63:
	;
	if v191 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v200 = int32(1)
	goto L27
L65:
	;
	goto L66
L66:
	;
	v194 = F__ZN16Log_event_writer12write_footerEv(m, l1)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L31
	} else {
		goto L67
	}
L67:
	;
	v200 = base.B2i32(v194 != int32(0))
	goto L27
}
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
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
	var v108 int32
	_ = v108
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v10 = v6 & int32(-64)
	v12 = int32(0)
	v13 = base.AtomicRmwSub32(m, v10, v12, int32(-2147483648))
	v14 = int32(27587640)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v16 == v12 {
		v20 = F___private_cond_signal(m, v14, int32(1))
		mBase = m.M
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
		if v21 != 0 {
			v23 = int32(27587648)
			for {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
				v30 = base.AtomicRmwCmpxchg32(m, v23, int32(0), v26, v26+int32(1))
				if v26 != v30 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v23, int32(1))
			mBase = m.M
		} else {
		}
	}
	v41 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	v43 = v5 & int32(-64)
	if v10 == v43 {
	} else {
		v46 = F___pthread_mutex_lock(m, int32(27587616))
		mBase = m.M
		v48 = int32(0)
		v49 = base.AtomicRmwSub32(m, v43, v48, int32(-2147483648))
		v50 = int32(27587640)
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
		if v52 == v48 {
			v56 = F___private_cond_signal(m, v50, int32(1))
			mBase = m.M
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
			if v57 != 0 {
				v59 = int32(27587648)
				for {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
					v66 = base.AtomicRmwCmpxchg32(m, v59, int32(0), v62, v62+int32(1))
					if v62 != v66 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v59, int32(1))
				mBase = m.M
			} else {
			}
		}
		v77 = F___pthread_mutex_unlock(m, int32(27587616))
		mBase = m.M
	}
	v81 = int32(27587584)
	for {
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
		v93 = int32(1)
		v97 = v92 & int32(2147483647)
		if v97 != v93 {
			v100 = v92 - v93
		} else {
			v100 = int32(0)
		}
		if v97 != int32(2147483647) {
			v104 = v100
		} else {
			v104 = int32(0)
		}
		v106 = base.AtomicRmwCmpxchg32(m, v81, int32(0), v92, v104)
		if v106 != v92 {
			continue
		} else {
			break
		}
		break
	}
	if v104 != 0 {
	} else {
		v108 = int32(0)
		if base.B2i32(v91 == v108)&base.B2i32(v108 <= v92) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, v81, v97)
			mBase = m.M
		}
	}
	return
}
func F__ZN14Sequence_shareD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16883024)
	v8 = int32(18968632)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v10 = int32(18999864)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4)))
	v13 = F_list_delete(m, v12, l0+int32(12))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4))) = v13
	v16 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	v19 = F_pthread_mutex_destroy(m, l0+int32(24))
	mBase = m.M
	if l0 == int32(0) {
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v26 == int32(0) {
		} else {
			v30 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v33 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v30))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	v2 = int32(0)
	v12 = base.AtomicRmwAdd32(m, l0, v2, int32(2))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744952, 0, 4)))
	v18 = v16 * int32(50)
	if v18 == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v160 = base.AtomicFence(m)
	return
L2:
	;
	v116 = l0 + int32(4)
	v118 = v106
	goto L30
L3:
	;
	v23 = v14
	goto L6
L4:
	;
	goto L5
L5:
	;
	v48 = v18 & int32(6)
	v53 = v14
	goto L13
L6:
	;
	v29 = int32(0)
	v30 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(0), 4)))))
	if v30&int32(1) == v29 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(1)
	v36 = int32(0)
	v37 = base.AtomicRmwOr32(m, l0, v36, v35)
	if v37&v35 == v36 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	v42 = v30
	goto L10
L10:
	;
	v44 = v23 - int32(1)
	if v44 != 0 {
		v23 = v44
		goto L6
	} else {
		goto L12
	}
L11:
	;
	v42 = v37
	goto L10
L12:
	;
	v106 = v42
	goto L2
L13:
	;
	v59 = int32(0)
	v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(0), 4)))))
	if v60&int32(1) == v59 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v65 = int32(1)
	v66 = int32(0)
	v67 = base.AtomicRmwOr32(m, l0, v66, v65)
	if v67&v65 == v66 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	v72 = v60
	goto L17
L17:
	;
	v74 = v53 - int32(1)
	if v74 == int32(0) {
		v106 = v72
		goto L2
	} else {
		goto L19
	}
L18:
	;
	v72 = v67
	goto L17
L19:
	;
	if v48 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v78 = v48
	goto L23
L21:
	;
	v88 = v18
	goto L22
L22:
	;
	if base.Ui32(v18) < base.Ui32(int32(8)) {
		v53 = v74
		goto L13
	} else {
		goto L26
	}
L23:
	;
	v86 = v78 - int32(1)
	if v86 != 0 {
		v78 = v86
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v88 = v18 & int32(-7)
	goto L22
L25:
	;
	goto L24
L26:
	;
	v96 = v88
	goto L27
L27:
	;
	v104 = v96 - int32(8)
	if v104 != 0 {
		v96 = v104
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v53 = v74
	goto L13
L29:
	;
	goto L28
L30:
	;
	if v118&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L1
L32:
	;
	goto L35
L33:
	;
	goto L34
L34:
	;
	v147 = int32(1)
	v149 = base.AtomicRmwOr32(m, l0, int32(0), v147)
	if v149&v147 != 0 {
		v118 = v149
		goto L30
	} else {
		goto L44
	}
L35:
	;
	v127 = F___pthread_mutex_lock(m, v116)
	mBase = m.M
	goto L38
L36:
	;
	v146 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(0), 4)))))
	v118 = v146
	goto L30
L38:
	;
	v137 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(0), 4)))))
	if v118 == v137 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v141 = F___pthread_mutex_unlock(m, v116)
	mBase = m.M
	goto L36
L40:
	;
	v140 = F___pthread_cond_timedwait(m, l0+int32(28), v116, int32(0))
	mBase = m.M
	goto L43
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L38
L44:
	;
	goto L31
}
func F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v136 int32
	_ = v136
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv(m, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L39
	} else {
		goto L40
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744952, 0, 4)))
	v16 = v14 * int32(50)
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return
L4:
	;
	v21 = v10
	goto L7
L5:
	;
	goto L6
L6:
	;
	v50 = v16 & int32(6)
	v55 = v10
	goto L17
L7:
	;
	v29 = int32(0)
	goto L9
L9:
	;
	v39 = base.AtomicRmwCmpxchg32(m, l0, int32(124), v29, v29+int32(1))
	v40 = base.B2i32(v29 == v39)
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v29 == v39 {
		goto L3
	} else {
		goto L15
	}
L11:
	;
	if int32(0) <= v39 {
		v29 = v39
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	goto L13
L15:
	;
	v46 = v21 - int32(1)
	if v46 != 0 {
		v21 = v46
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L1
L17:
	;
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L1
L19:
	;
	v62 = v50
	goto L22
L20:
	;
	v72 = v16
	goto L21
L21:
	;
	if base.B2i32(base.Ui32(v16) < base.Ui32(int32(8))) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v70 = v62 - int32(1)
	if v70 != 0 {
		v62 = v70
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v72 = v16 & int32(-7)
	goto L21
L24:
	;
	goto L23
L25:
	;
	v82 = v72
	goto L28
L26:
	;
	goto L27
L27:
	;
	v101 = int32(0)
	goto L31
L28:
	;
	v90 = v82 - int32(8)
	if v90 != 0 {
		v82 = v90
		goto L28
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	goto L29
L31:
	;
	v111 = base.AtomicRmwCmpxchg32(m, l0, int32(124), v101, v101+int32(1))
	v112 = base.B2i32(v101 == v111)
	if v112 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v101 == v111 {
		goto L3
	} else {
		goto L37
	}
L33:
	;
	if int32(0) <= v111 {
		v101 = v111
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	goto L35
L37:
	;
	v118 = v55 - int32(1)
	if v118 != 0 {
		v55 = v118
		goto L17
	} else {
		goto L38
	}
L38:
	;
	goto L18
L39:
	;
	return
L40:
	;
	return
}
func F__ZN15Cached_item_int3cmpEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v12 == v13 {
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if v7 == v16 {
				v21 = int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v7
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v12)
				v21 = int32(1)
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v7
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v12)
			v21 = int32(1)
		}
		return v21
	}
}
func F__ZN15Dep_module_expr22get_next_unbound_valueEP20Dep_analysis_contextPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v32
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v8 = v7
	goto L5
L3:
	;
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v22
	if v21 == v22 {
		v32 = v22
		goto L1
	} else {
		goto L11
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v32 = v15
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
	if v20 != 0 {
		v8 = v12
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))))
	if v28 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v29 = int32(0)
	goto L14
L13:
	;
	v29 = v21
	goto L14
L14:
	;
	return v29
}
func F__ZN15Dep_value_table25init_unbound_modules_iterEPc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	v6 = (l1 + int32(7)) & int32(-8)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v7
	if v7 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v7, v6)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v15
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 1))) = uint8(v19)
			return v6
		}
	} else {
		v19 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 1))) = uint8(v19)
		return v6
	}
}
func F__ZN15Gtid_index_baseD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16950876)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		v6 = m.G0
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN15binlog_recovery13open_cur_fileEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614708, 0, 4)))
	if int32(0) <= v10 {
		v14 = F_my_close(m, v10, int32(0))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614668, 0, 4)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614672, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v17
			v27 = F_snprintf(m, int32(27614727), int32(4000), int32(8708725), v7+int32(16))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v33 = F_my_open(m, int32(27614727), int32(335544320), int32(0))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614708, 0, 4))) = v33
					if int32(0) <= v33 {
						v70 = v33
						v74 = F_my_seek(m, v70, int64(0), int32(2), int32(0))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614680, 0, 8))) = v74
							v89 = int32(0)
							m.G0 = v7 + int32(32)
							return v89
						}
					} else {
						v38 = m.G1
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						if v42 != int32(44) {
							v57 = m.G1
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
							F_my_error(m, int32(29), int32(16), v7)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v89 = int32(1)
								m.G0 = v7 + int32(32)
								return v89
							}
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614712, 0, 4)))
							if v46 != 0 {
								v57 = m.G1
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
								F_my_error(m, int32(29), int32(16), v7)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v89 = int32(1)
									m.G0 = v7 + int32(32)
									return v89
								}
							} else {
								v51 = F_my_open(m, int32(27614727), int32(335581184), int32(0))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614708, 0, 4))) = v51
									if int32(0) <= v51 {
										v70 = v51
										v74 = F_my_seek(m, v70, int64(0), int32(2), int32(0))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614680, 0, 8))) = v74
											v89 = int32(0)
											m.G0 = v7 + int32(32)
											return v89
										}
									} else {
										v57 = m.G1
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
										F_my_error(m, int32(29), int32(16), v7)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v89 = int32(1)
											m.G0 = v7 + int32(32)
											return v89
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
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614668, 0, 4)))
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614672, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v17
		v27 = F_snprintf(m, int32(27614727), int32(4000), int32(8708725), v7+int32(16))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v33 = F_my_open(m, int32(27614727), int32(335544320), int32(0))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614708, 0, 4))) = v33
				if int32(0) <= v33 {
					v70 = v33
					v74 = F_my_seek(m, v70, int64(0), int32(2), int32(0))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614680, 0, 8))) = v74
						v89 = int32(0)
						m.G0 = v7 + int32(32)
						return v89
					}
				} else {
					v38 = m.G1
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					if v42 != int32(44) {
						v57 = m.G1
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
						F_my_error(m, int32(29), int32(16), v7)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v89 = int32(1)
							m.G0 = v7 + int32(32)
							return v89
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614712, 0, 4)))
						if v46 != 0 {
							v57 = m.G1
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
							F_my_error(m, int32(29), int32(16), v7)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v89 = int32(1)
								m.G0 = v7 + int32(32)
								return v89
							}
						} else {
							v51 = F_my_open(m, int32(27614727), int32(335581184), int32(0))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614708, 0, 4))) = v51
								if int32(0) <= v51 {
									v70 = v51
									v74 = F_my_seek(m, v70, int64(0), int32(2), int32(0))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614680, 0, 8))) = v74
										v89 = int32(0)
										m.G0 = v7 + int32(32)
										return v89
									}
								} else {
									v57 = m.G1
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v62
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(27614727)
									F_my_error(m, int32(29), int32(16), v7)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v89 = int32(1)
										m.G0 = v7 + int32(32)
										return v89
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
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 9936, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v6+int32(296), l0+int32(2400))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 236, 8))) = v13
		base.Simd_p_fx576(m, l0, v6)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		F__Z19ha_close_connectionP3THD(m, v23)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			base.MemoryCopy(m, v26+int32(7552), l0, int32(2048))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v31+int32(296), l0+int32(2408))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2424, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7536, 4))) = v39
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2428, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 10340, 4))) = v42
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2416, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 10184, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2432, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2458, 1))) = uint8(v48)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 508, 4)))
				if v51 != 0 {
					v52 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1592, 1))) = uint8(v52)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4))) = int32(0)
				return
			}
		}
	}
}
func F__ZN16Diagnostics_area14set_eof_statusEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	switch v3 - int32(4) {
	case 0:
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
		if v6 != 0 {
			return
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v7 + v9
			return
		}
	case 1, 2:
		return
	default:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = int64(0)
			v18 = int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
			v18 = v17
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v18
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
		if v22 != 0 {
			v23 = int32(4)
		} else {
			v23 = int32(2)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v23
		if v22 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = int32(4)
		}
		return
	}
}
func F__ZN16Diagnostics_area16set_error_statusEjPKcS1_RK27Sql_user_condition_identityPK13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if v7 != int32(6) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v13)
	v15 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v17
	goto L6
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = int32(5)
	goto L3
L5:
	;
	goto L4
L6:
	;
	v23 = l0 + int32(18)
	v24 = l2
	v25 = int32(511)
	goto L9
L8:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v41)
	goto L5
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	if v27 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v31 = int32(1)
	v32 = v23 + v31
	v36 = v25 - v31
	if v36 != 0 {
		v23 = v32
		v24 = v24 + v31
		v25 = v36
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
}
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int64
	_ = v19
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int64
	_ = v67
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 653, 2))) = uint16(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 8))) = l1
	v19 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4))) = l0 + int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4))) = l0 + int32(612)
	v44 = l0 + int32(568)
	if l2 != 0 {
		F__Z14init_sql_allocjP11st_mem_rootjjm(m, int32(0), v44, int32(2048), int32(1024), int32(65536))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			v54 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 653, 1))) = uint8(v54)
			v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
			v59 = base.B2i32(v56 == int32(0))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v44
			v61 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 2))) = uint16(v61)
			v67 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8))) = v67
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = l0 + int32(656)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0 + int32(688)
			if v59 != 0 {
				v77 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v77
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = int64(0)
				v83 = v77
			} else {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
				v83 = v82
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v83
			v85 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v85)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v85
			return l0
		}
	} else {
		v59 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v44
		v61 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v61
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 2))) = uint16(v61)
		v67 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8))) = v67
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v67
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = l0 + int32(656)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0 + int32(688)
		if v59 != 0 {
			v77 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v77
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = int64(0)
			v83 = v77
		} else {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
			v83 = v82
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v83
		v85 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v85)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v85
		return l0
	}
}
func F__ZN16LooseScan_picker13set_from_prevEP8POSITION(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 1))))
	if v3 == int32(1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v14 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v14)
			return
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v10
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v12
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v14)
		return
	}
}
func F__ZN16Rotate_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16754452)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	if v7&int32(2) != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		F_my_free(m, v10)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v23 == int32(0) {
				return l0
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v26&int32(1) == int32(0) {
					return l0
				} else {
					F_my_free(m, v23)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v23 == int32(0) {
			return l0
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v26&int32(1) == int32(0) {
				return l0
			} else {
				F_my_free(m, v23)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN16Time_zone_offsetD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16844984)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN17Aggregator_simple12arg_val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return float64(0)
	} else {
		return v7
	}
}
func F__ZN17Aggregator_simple15arg_val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 168, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN17Aggregator_simple3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 900, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN17Firstmatch_picker9check_qepEP4JOINjyPK13st_join_tablePdS5_PyP16sj_strategy_enumP8POSITION(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 float64
	_ = v106
	var v109 int32
	_ = v109
	var v113 float64
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v130 int32
	_ = v130
	var v134 float64
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 float64
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 668, 4)))
	if v20 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
		v157 = int32(0)
		m.G0 = v18 + int32(16)
		return v157
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 600, 4)))
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 93, 1))))
		if v24&int32(1) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
			v157 = int32(0)
			m.G0 = v18 + int32(16)
			return v157
		} else {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8)))
			if v29 != int64(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
				v157 = int32(0)
				m.G0 = v18 + int32(16)
				return v157
			} else {
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 8)))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
				v36 = v32 & (v33 ^ int64(-1))
				v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 8)))
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 8)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8)))
				v40 = v38 | v39
				if v37|v40&l3 != int64(0) {
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 440, 8)))
					if v36 != (v46|l3)&v36 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = l3
					}
				}
				v53 = int32(0)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v54 == int32(61) {
					v157 = v53
					m.G0 = v18 + int32(16)
					return v157
				} else {
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					if v57&v40 != int64(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
						v157 = v53
						m.G0 = v18 + int32(16)
						return v157
					} else {
						v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
						v64 = v63 | v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v64
						if l3&v64 != int64(0) {
							v157 = v53
							m.G0 = v18 + int32(16)
							return v157
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10300, 4)))
							if v70 != 0 {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4)))
								if v71 == int32(0) {
									v80 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v80)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16259480)
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v84
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v84
									if v84 == v80 {
										v96 = F__ZN18Json_writer_object3addEPKcS1_(m, v18, int32(8415121), int32(8594166))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											v143 = int32(m.ExcTag)
											v144 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v18
											v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
											} else {
												{
													m.ExcTag = uint32(v143)
													m.ExcVals[0] = uint64(v144)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if l2 != v98 {
												F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													v143 = int32(m.ExcTag)
													v144 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v18
													v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
													} else {
														{
															m.ExcTag = uint32(v143)
															m.ExcVals[0] = uint64(v144)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
													if v130 == int32(0) {
														v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v157 = int32(1)
															m.G0 = v18 + int32(16)
															return v157
														}
													} else {
														v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
														v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
															v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v157 = int32(1)
																	m.G0 = v18 + int32(16)
																	return v157
																}
															}
														}
													}
												}
											} else {
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
												v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1866, 1))))
												if v101&int32(32) == int32(0) {
													F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
														if v130 == int32(0) {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														} else {
															v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
															v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
																v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																	v143 = int32(m.ExcTag)
																	v144 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v18
																	v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v148 = m.ExcPending
																	if v148 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v143)
																			m.ExcVals[0] = uint64(v144)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v155 = m.ExcPending
																	if v155 != 0 {
																		return int32(0)
																	} else {
																		v157 = int32(1)
																		m.G0 = v18 + int32(16)
																		return v157
																	}
																}
															}
														}
													}
												} else {
													v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
													if base.F64_ne(v106, float64(0)) != 0 {
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
														v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l2*int32(296))), 24, 8)))
														*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_div(v106, v113)
													} else {
													}
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
													v120 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l2*int32(296))), 289, 1))) = uint8(v120)
													v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
													if v130 == int32(0) {
														v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v157 = int32(1)
															m.G0 = v18 + int32(16)
															return v157
														}
													} else {
														v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
														v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
															v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v157 = int32(1)
																	m.G0 = v18 + int32(16)
																	return v157
																}
															}
														}
													}
												}
											}
										}
									} else {
										F__ZN11Json_writer12start_objectEv(m, v84)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											v96 = F__ZN18Json_writer_object3addEPKcS1_(m, v18, int32(8415121), int32(8594166))
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												v143 = int32(m.ExcTag)
												v144 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v18
												v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
												} else {
													{
														m.ExcTag = uint32(v143)
														m.ExcVals[0] = uint64(v144)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 != v98 {
													F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
														if v130 == int32(0) {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														} else {
															v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
															v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
																v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																	v143 = int32(m.ExcTag)
																	v144 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v18
																	v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v148 = m.ExcPending
																	if v148 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v143)
																			m.ExcVals[0] = uint64(v144)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v155 = m.ExcPending
																	if v155 != 0 {
																		return int32(0)
																	} else {
																		v157 = int32(1)
																		m.G0 = v18 + int32(16)
																		return v157
																	}
																}
															}
														}
													}
												} else {
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
													v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1866, 1))))
													if v101&int32(32) == int32(0) {
														F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
														mBase = m.M
														v124 = m.ExcPending
														if v124 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
															v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
															if v130 == int32(0) {
																v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v157 = int32(1)
																	m.G0 = v18 + int32(16)
																	return v157
																}
															} else {
																v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
																v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
																mBase = m.M
																v136 = m.ExcPending
																if v136 != 0 {
																	v143 = int32(m.ExcTag)
																	v144 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v18
																	v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v148 = m.ExcPending
																	if v148 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v143)
																			m.ExcVals[0] = uint64(v144)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
																	v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																		v143 = int32(m.ExcTag)
																		v144 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v18
																		v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																		mBase = m.M
																		v148 = m.ExcPending
																		if v148 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v143)
																				m.ExcVals[0] = uint64(v144)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																		mBase = m.M
																		v155 = m.ExcPending
																		if v155 != 0 {
																			return int32(0)
																		} else {
																			v157 = int32(1)
																			m.G0 = v18 + int32(16)
																			return v157
																		}
																	}
																}
															}
														}
													} else {
														v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
														if base.F64_ne(v106, float64(0)) != 0 {
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
															v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l2*int32(296))), 24, 8)))
															*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_div(v106, v113)
														} else {
														}
														v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
														v120 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l2*int32(296))), 289, 1))) = uint8(v120)
														v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
														if v130 == int32(0) {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														} else {
															v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
															v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
																v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																	v143 = int32(m.ExcTag)
																	v144 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v18
																	v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v148 = m.ExcPending
																	if v148 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v143)
																			m.ExcVals[0] = uint64(v144)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																	mBase = m.M
																	v155 = m.ExcPending
																	if v155 != 0 {
																		return int32(0)
																	} else {
																		v157 = int32(1)
																		m.G0 = v18 + int32(16)
																		return v157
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
									v74 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v74)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16259480)
									v96 = F__ZN18Json_writer_object3addEPKcS1_(m, v18, int32(8415121), int32(8594166))
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										v143 = int32(m.ExcTag)
										v144 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v18
										v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
										} else {
											{
												m.ExcTag = uint32(v143)
												m.ExcVals[0] = uint64(v144)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if l2 != v98 {
											F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												v143 = int32(m.ExcTag)
												v144 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v18
												v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
												} else {
													{
														m.ExcTag = uint32(v143)
														m.ExcVals[0] = uint64(v144)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
												if v130 == int32(0) {
													v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return int32(0)
													} else {
														v157 = int32(1)
														m.G0 = v18 + int32(16)
														return v157
													}
												} else {
													v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
													v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
														v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														}
													}
												}
											}
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
											v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1866, 1))))
											if v101&int32(32) == int32(0) {
												F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													v143 = int32(m.ExcTag)
													v144 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v18
													v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
													} else {
														{
															m.ExcTag = uint32(v143)
															m.ExcVals[0] = uint64(v144)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
													if v130 == int32(0) {
														v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v157 = int32(1)
															m.G0 = v18 + int32(16)
															return v157
														}
													} else {
														v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
														v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
															v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
																v143 = int32(m.ExcTag)
																v144 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v18
																v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v143)
																		m.ExcVals[0] = uint64(v144)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	v157 = int32(1)
																	m.G0 = v18 + int32(16)
																	return v157
																}
															}
														}
													}
												}
											} else {
												v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
												if base.F64_ne(v106, float64(0)) != 0 {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
													v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l2*int32(296))), 24, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_div(v106, v113)
												} else {
												}
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
												v120 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l2*int32(296))), 289, 1))) = uint8(v120)
												v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
												if v130 == int32(0) {
													v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return int32(0)
													} else {
														v157 = int32(1)
														m.G0 = v18 + int32(16)
														return v157
													}
												} else {
													v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
													v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
														v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v74 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v74)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16259480)
								v96 = F__ZN18Json_writer_object3addEPKcS1_(m, v18, int32(8415121), int32(8594166))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									v143 = int32(m.ExcTag)
									v144 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v18
									v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
									} else {
										{
											m.ExcTag = uint32(v143)
											m.ExcVals[0] = uint64(v144)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if l2 != v98 {
										F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											v143 = int32(m.ExcTag)
											v144 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v18
											v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
											} else {
												{
													m.ExcTag = uint32(v143)
													m.ExcVals[0] = uint64(v144)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
											if v130 == int32(0) {
												v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													v157 = int32(1)
													m.G0 = v18 + int32(16)
													return v157
												}
											} else {
												v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
												v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													v143 = int32(m.ExcTag)
													v144 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v18
													v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
													} else {
														{
															m.ExcTag = uint32(v143)
															m.ExcVals[0] = uint64(v144)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
													v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v157 = int32(1)
															m.G0 = v18 + int32(16)
															return v157
														}
													}
												}
											}
										}
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1866, 1))))
										if v101&int32(32) == int32(0) {
											F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m, l1, v98, l2, l3, int32(0), l5, l6)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												v143 = int32(m.ExcTag)
												v144 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v18
												v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
												} else {
													{
														m.ExcTag = uint32(v143)
														m.ExcVals[0] = uint64(v144)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
												if v130 == int32(0) {
													v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return int32(0)
													} else {
														v157 = int32(1)
														m.G0 = v18 + int32(16)
														return v157
													}
												} else {
													v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
													v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
														v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
															v143 = int32(m.ExcTag)
															v144 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v18
															v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v143)
																	m.ExcVals[0] = uint64(v144)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																v157 = int32(1)
																m.G0 = v18 + int32(16)
																return v157
															}
														}
													}
												}
											}
										} else {
											v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
											if base.F64_ne(v106, float64(0)) != 0 {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
												v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+l2*int32(296))), 24, 8)))
												*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_div(v106, v113)
											} else {
											}
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
											v120 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+l2*int32(296))), 289, 1))) = uint8(v120)
											v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v126
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(3)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
											if v130 == int32(0) {
												v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													v157 = int32(1)
													m.G0 = v18 + int32(16)
													return v157
												}
											} else {
												v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
												v135 = F__ZN18Json_writer_object3addEPKcd(m, v18, int32(8458825), v134)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													v143 = int32(m.ExcTag)
													v144 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v18
													v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
													} else {
														{
															m.ExcTag = uint32(v143)
															m.ExcVals[0] = uint64(v144)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
													v139 = F__ZN18Json_writer_object3addEPKcd(m, v135, int32(8436255), v138)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
														v143 = int32(m.ExcTag)
														v144 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v18
														v147 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
														} else {
															{
																m.ExcTag = uint32(v143)
																m.ExcVals[0] = uint64(v144)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v154 = F__ZN18Json_writer_objectD2Ev(m, v18)
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															v157 = int32(1)
															m.G0 = v18 + int32(16)
															return v157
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
func F__ZN17Gis_multi_polygon13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v9 = int32(1)
	v10 = int32(4)
	v11 = l2 + v10
	v14 = F__ZN13Binary_string7reserveEmm(m, v11, v10, int32(512))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v117
L2:
	;
	return int32(0)
L3:
	;
	if v14 != 0 {
		v117 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v18 + int32(4)
	v24 = F__ZN13Binary_string7reserveEmm(m, v11, int32(5), int32(512))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v24 != 0 {
		v117 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v31 = int32(0)
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v34 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v33 + v34
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v37)), 0, 1))) = uint8(v34)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42)), 0, 4))) = int32(3)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v46 + int32(4)
	v51 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(40))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v8)), 0, 4))) = v95
	v117 = int32(0)
	goto L1
L9:
	;
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	v55 = F__ZN11Gis_polygon13init_from_wktEP15Gis_read_streamP6String(m, v33, l1, l2)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	if v55 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	v60 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(41))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if v60 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(1)
L19:
	;
	goto L20
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v65) <= base.Ui32(v64) {
		v87 = v64
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v95 = v31 + int32(1)
	if base.Ui32(v65) <= base.Ui32(v87) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v67 = v64
	goto L23
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76)), 1, 1))))
	if v78&int32(8) == int32(0) {
		v87 = v67
		goto L21
	} else {
		goto L25
	}
L24:
	;
	v87 = v84
	goto L21
L25:
	;
	v84 = v67 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v84
	if v84 != v65 {
		v67 = v84
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L8
L28:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v97 != int32(44) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v100 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v87 + v100
	v106 = F__ZN13Binary_string7reserveEmm(m, v11, int32(5), int32(512))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L30
	}
L30:
	;
	if v106 == int32(0) {
		v31 = v95
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v117 = v100
	goto L1
}
func F__ZN17Lex_field_type_st24set_handler_length_flagsEPK12Type_handlerRK21Lex_length_and_dec_stj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v6
	if l3&int32(32) != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v15
			return
		}
	} else {
		return
	}
}
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v10-int32(1))), 0, 1))))
		if v14 != int32(32) {
			v25 = F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m, l0)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = v25
				m.G0 = v6 + int32(16)
				return v27
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v8
			F_my_error(m, int32(1458), int32(0), v6)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v27 = int32(1)
				m.G0 = v6 + int32(16)
				return v27
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v8
		F_my_error(m, int32(1458), int32(0), v6)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v27 = int32(1)
			m.G0 = v6 + int32(16)
			return v27
		}
	}
}
func F__ZN17Opt_trace_contextD2Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = m.G0
	F__ZN17Opt_trace_context13delete_tracesEv(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_delete_dynamic(m, l0)
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN17Table_read_cursorD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17025544)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v10 == int32(0) {
				if l0 == int32(0) {
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v28 == int32(0) {
					} else {
						v32 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			} else {
				F_end_slave_io_cache(m, v10)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					F_my_free(m, v15)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l0 == int32(0) {
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v28 == int32(0) {
							} else {
								v32 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return
					}
				}
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v10 == int32(0) {
			if l0 == int32(0) {
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v28 == int32(0) {
				} else {
					v32 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		} else {
			F_end_slave_io_cache(m, v10)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				F_my_free(m, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l0 == int32(0) {
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v28 == int32(0) {
						} else {
							v32 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return
				}
			}
		}
	}
}
func F__ZN17XID_cache_element3keyEPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + v5 + int32(8)
	return l0 + int32(16)
}
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v7 != 0 {
		v22 = v2
	} else {
		v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v9 == v10+base.I64_extend_i32_s(v11-v12) {
			v22 = int32(1)
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
			v22 = base.B2i32(v17&int32(10) == int32(0))
		}
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v23 != int32(-1) {
		v26 = int32(65536)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		if base.Ui32(v26) <= base.Ui32(v27) {
			v30 = v26
		} else {
			v30 = v27
		}
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v39 = base.B2i32(base.Ui64(base.I64_extend_i32_u(v30)) < base.Ui64(v32+base.I64_extend_i32_s(v33-v34)))
	} else {
		v39 = v2
	}
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v40
	if v7 != 0 {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
		m.T0[v45].(func(*base.Module, int32))(m, v7)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
			v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))))
			v52 = v50
			v55 = F_reinit_io_cache(m, l0, int32(2), v52, int32(1))
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return
			} else {
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v57
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470768, 0, 4)))
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 238, 1))))
				if v62 != 0 {
					v63 = v60
				} else {
					v63 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v63
				if v22 != 0 {
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v66 + int32(1)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					if v70 == int32(0) {
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v74 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
					}
				}
				if v39 != 0 {
					F_truncate_io_cache(m, l0)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return
					} else {
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
						return
					}
				} else {
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
					return
				}
			}
		}
	} else {
		v52 = int64(0)
		v55 = F_reinit_io_cache(m, l0, int32(2), v52, int32(1))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return
		} else {
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v57
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470768, 0, 4)))
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 238, 1))))
			if v62 != 0 {
				v63 = v60
			} else {
				v63 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v63
			if v22 != 0 {
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v66 + int32(1)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				if v70 == int32(0) {
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v74 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
				}
			}
			if v39 != 0 {
				F_truncate_io_cache(m, l0)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return
				} else {
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
					return
				}
			} else {
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v83)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v83
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(-1)
				return
			}
		}
	}
}
func F__ZN17fsp_xdes_old_page6insertEjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v15 = int32(base.Ui32(l1) >> (uint(v14) % 32))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v15) < base.Ui32((v16-v17)>>(uint(int32(2))%32)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v139
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v15<<(uint(int32(2))%32))), 0, 4)))
	if v25 != 0 {
		v139 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	goto L10
L5:
	;
	goto L4
L6:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v139 = v136
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v15<<(uint(int32(2))%32))), 0, 4))) = v86
	goto L6
L8:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v126 = v125
	goto L7
L9:
	;
	if base.Ui32(v100) <= base.Ui32(v103) {
		v126 = v97
		goto L7
	} else {
		goto L42
	}
L10:
	;
	v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v32 = base.I64_extend_i32_u(l1) | v29<<(uint(int64(32))%64)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L40
	} else {
		goto L41
	}
L13:
	;
	if v71 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	goto L13
L15:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v38 = v37
	v42 = v36
	goto L18
L16:
	;
	goto L17
L17:
	;
	v71 = int32(0)
	goto L14
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
	v47 = v45 & int32(-17)
	if base.B2i32(v47 != int32(2))&base.B2i32(int32(4) != v47) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	if v55 == v32 {
		v71 = v54
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v61 = v42 - int32(1)
	if v61 != 0 {
		v38 = v38 + int32(8)
		v42 = v61
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L19
L25:
	;
	v80 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v32, int32(4), int32(0), int32(16), l2, v11+int32(12))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L12
	} else {
		goto L28
	}
L26:
	;
	v84 = v71
	goto L27
L27:
	;
	v86 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L30
	}
L28:
	;
	if v80 == int32(0) {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v84 = v80
	goto L27
L30:
	;
	if v86 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v139 = int32(13)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v92 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 168, 4)))
	base.MemoryCopy(m, v93, v94, v92)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = (v96 - v97) >> (uint(int32(2)) % 32)
	if base.Ui32(v15) < base.Ui32(v100) {
		v126 = v97
		goto L7
	} else {
		goto L37
	}
L37:
	;
	v103 = v15 + int32(1)
	if base.Ui32(v103) <= base.Ui32(v100) {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m, l0, v103-v100)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L12
	} else {
		goto L39
	}
L39:
	;
	goto L8
L40:
	;
	return int32(0)
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v97 + v103<<(uint(int32(2))%32)
	v126 = v97
	goto L7
}
func F__ZN17group_commit_lock11set_pendingEy(m *base.Module, l0 int32, l1 int64) {
	var v2 int64
	_ = v2
	var v4 int64
	_ = v4
	var v10 int32
	_ = v10
	v2 = l1
	v4 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(m.M, base.AtomicEA(m, l0, int32(24), 8)))))
	if base.Ui64(v2) < base.Ui64(v4) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895102), int32(8705957), int32(186))
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		atomic.StoreUint64((*uint64)(unsafe.Add(m.M, base.AtomicEA(m, l0, int32(32), 8))), uint64(v2))
		return
	}
}
func F__ZN17group_commit_lockC2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6, v6__h uint64
	_, _ = v6, v6__h
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	v6, v6__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, l0, v2, v6, v6__h)
	base.Simd_p_v128_store(m, l0, int32(44), v6, v6__h)
	return
}
func F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int64
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int64
	_ = v162
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v172 int64
	_ = v172
	var v175 int64
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v210 int64
	_ = v210
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v223 int64
	_ = v223
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v236 int64
	_ = v236
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v381 int64
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v456 int64
	_ = v456
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int64
	_ = v468
	var v469 int32
	_ = v469
	var v471 int64
	_ = v471
	var v478 int64
	_ = v478
	var v481 int64
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int64
	_ = v489
	var v495 int32
	_ = v495
	var v498 int64
	_ = v498
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v506 int32
	_ = v506
	var v508 int64
	_ = v508
	var v509 int64
	_ = v509
	var v511 int64
	_ = v511
	var v516 int64
	_ = v516
	var v523 int64
	_ = v523
	var v524 int64
	_ = v524
	var v529 int64
	_ = v529
	var v536 int64
	_ = v536
	var v537 int64
	_ = v537
	var v542 int64
	_ = v542
	var v549 int64
	_ = v549
	var v550 int64
	_ = v550
	var v552 int32
	_ = v552
	var v557 int64
	_ = v557
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v582 int64
	_ = v582
	var v592 int32
	_ = v592
	var v593 int64
	_ = v593
	var v594 int64
	_ = v594
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int64
	_ = v619
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	v13 = m.G0
	v15 = v13 - int32(4144)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4096, 8))) = l0
	v22 = F_lf_hash_search(m, int32(27589608), l1, v15+int32(4096), int32(8))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			v27 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v22, int32(24), 8)))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v27
			v29 = int32(0)
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v29))
			v654 = v29
			m.G0 = v15 + int32(4144)
			return v654
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(-1)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
			v37 = F___wrap_malloc(m, v36)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v42
					F_my_error(m, int32(1037), int32(0), v15)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v654 = int32(1)
						m.G0 = v15 + int32(4144)
						return v654
					}
				} else {
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4096, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 8))) = v49
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614412, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v52
					v60 = F_snprintf(m, v15+int32(96), int32(4000), int32(8708725), v15+int32(80))
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v66 = F_my_open(m, v15+int32(96), int32(67108864), int32(0))
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							if v66 < int32(0) {
								v70 = m.G1
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(368))), 0, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v74
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v15 + int32(96)
								F_my_error(m, int32(1024), int32(0), v15+int32(16))
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									if v37 == int32(0) {
									} else {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v88 == int32(0) {
										} else {
											v92 = F_malloc_usable_size(m, v37)
											mBase = m.M
											v95 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v92))
										}
									}
									F_dlfree(m, v37)
									mBase = m.M
									v654 = int32(1)
									m.G0 = v15 + int32(4144)
									return v654
								}
							} else {
								v98 = int32(0)
								v100 = F__Z16crc32_pread_pageiPhjm(m, v66, v37, v98, v98)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									v103 = F_my_close(m, v66, int32(0))
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										if v100 <= int32(0) {
											if v37 == int32(0) {
											} else {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v110 == int32(0) {
												} else {
													v114 = F_malloc_usable_size(m, v37)
													mBase = m.M
													v117 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v114))
												}
											}
											F_dlfree(m, v37)
											mBase = m.M
											v119 = m.G1
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v123
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v15 + int32(96)
											F_my_error(m, int32(1024), int32(0), v15+int32(32))
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												v654 = int32(1)
												m.G0 = v15 + int32(4144)
												return v654
											}
										} else {
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 508, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
											v145 = base.I64_extend_i32_u(int32(-1))
											v146 = v37 + int32(508)
											v150 = (v37 + int32(15)) & int32(-16)
											if base.Ui32(v146) < base.Ui32(v150) {
												v250 = v37
												v251 = v145
											} else {
												if v37 == v150 {
													v250 = v37
													v251 = v145
												} else {
													v153 = int32(0)
													v156 = (v153 - v37) & int32(3)
													if v156 == v153 {
														v180 = v37
														v183 = v145
													} else {
														v159 = v37
														v162 = v145
														v163 = v156
														for {
															v165 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
															v172 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v165^v162&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
															v175 = v172 ^ int64(base.Ui64(v162)>>(uint(int64(8))%64))
															v176 = int32(1)
															v177 = v159 + v176
															v179 = v163 - v176
															if v179 != 0 {
																v159 = v177
																v162 = v175
																v163 = v179
																continue
															} else {
																break
															}
															break
														}
														v180 = v177
														v183 = v175
													}
													if base.Ui32(int32(-4)) < base.Ui32(v37-v150) {
														v250 = v150
														v251 = v183
													} else {
														v189 = v180
														v192 = v183
														for {
															v195 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
															v196 = int64(255)
															v200 = int32(2)
															v202 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v195^v192&v196)<<(uint(v200)%32))), 16323072, 4))))
															v203 = int64(8)
															v205 = v202 ^ int64(base.Ui64(v192)>>(uint(v203)%64))
															v210 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(1))), 0, 1))))
															v217 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v210^v205&v196)<<(uint(v200)%32))), 16323072, 4))))
															v218 = int64(base.Ui64(v205)>>(uint(v203)%64)) ^ v217
															v223 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v200)), 0, 1))))
															v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v223^v218&v196)<<(uint(v200)%32))), 16323072, 4))))
															v231 = int64(base.Ui64(v218)>>(uint(v203)%64)) ^ v230
															v236 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(3))), 0, 1))))
															v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v236^v231&v196)<<(uint(v200)%32))), 16323072, 4))))
															v244 = int64(base.Ui64(v231)>>(uint(v203)%64)) ^ v243
															v246 = v189 + int32(4)
															if v246 != v150 {
																v189 = v246
																v192 = v244
																continue
															} else {
																break
															}
															break
														}
														v250 = v150
														v251 = v244
													}
												}
											}
											v254 = v146 - v250
											if int32(16) <= v254 {
												v259 = base.I32_wrap_i64(v251)
												v261 = v250
												v263 = v146 - v250
												for {
													v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(12))), 0, 4)))
													v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(8))), 0, 4)))
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(4))), 0, 4)))
													v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
													v275 = v274 ^ v259
													v276 = int32(6)
													v278 = int32(1020)
													v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v275)>>(uint(v276)%32))&v278)), 16325120, 4)))
													v281 = int32(255)
													v283 = int32(2)
													v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275&v281<<(uint(v283)%32))), 16324096, 4)))
													v287 = int32(14)
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v275)>>(uint(v287)%32))&v278)), 16326144, 4)))
													v293 = int32(22)
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v275)>>(uint(v293)%32))&v278)), 16323072, 4)))
													v299 = v273 ^ (v280 ^ v285 ^ v291 ^ v297)
													v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v299)>>(uint(v276)%32))&v278)), 16325120, 4)))
													v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299&v281<<(uint(v283)%32))), 16324096, 4)))
													v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v299)>>(uint(v287)%32))&v278)), 16326144, 4)))
													v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v299)>>(uint(v293)%32))&v278)), 16323072, 4)))
													v323 = v270 ^ (v304 ^ v309 ^ v315 ^ v321)
													v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v276)%32))&v278)), 16325120, 4)))
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323&v281<<(uint(v283)%32))), 16324096, 4)))
													v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v287)%32))&v278)), 16326144, 4)))
													v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v293)%32))&v278)), 16323072, 4)))
													v347 = v267 ^ (v328 ^ v333 ^ v339 ^ v345)
													v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v347)>>(uint(v276)%32))&v278)), 16325120, 4)))
													v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347&v281<<(uint(v283)%32))), 16324096, 4)))
													v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v347)>>(uint(v287)%32))&v278)), 16326144, 4)))
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v347)>>(uint(v293)%32))&v278)), 16323072, 4)))
													v370 = v352 ^ v357 ^ v363 ^ v369
													v371 = int32(16)
													v372 = v261 + v371
													v374 = v263 - v371
													if int32(15) < v374 {
														v259 = v370
														v261 = v372
														v263 = v374
														continue
													} else {
														break
													}
													break
												}
												v380 = v372
												v381 = base.I64_extend_i32_u(v370)
												v382 = v374
											} else {
												v380 = v250
												v381 = v251
												v382 = v254
											}
											if int32(8) <= v382 {
												v388 = base.I32_wrap_i64(v381)
												v390 = v380
												v392 = v146 - v380
												for {
													v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(4))), 0, 4)))
													v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
													v398 = v397 ^ v388
													v399 = int32(6)
													v401 = int32(1020)
													v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v398)>>(uint(v399)%32))&v401)), 16325120, 4)))
													v404 = int32(255)
													v406 = int32(2)
													v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398&v404<<(uint(v406)%32))), 16324096, 4)))
													v410 = int32(14)
													v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v398)>>(uint(v410)%32))&v401)), 16326144, 4)))
													v416 = int32(22)
													v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v398)>>(uint(v416)%32))&v401)), 16323072, 4)))
													v422 = v396 ^ (v403 ^ v408 ^ v414 ^ v420)
													v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v422)>>(uint(v399)%32))&v401)), 16325120, 4)))
													v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422&v404<<(uint(v406)%32))), 16324096, 4)))
													v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v422)>>(uint(v410)%32))&v401)), 16326144, 4)))
													v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v422)>>(uint(v416)%32))&v401)), 16323072, 4)))
													v445 = v427 ^ v432 ^ v438 ^ v444
													v446 = int32(8)
													v447 = v390 + v446
													v449 = v392 - v446
													if int32(7) < v449 {
														v388 = v445
														v390 = v447
														v392 = v449
														continue
													} else {
														break
													}
													break
												}
												v455 = v447
												v456 = base.I64_extend_i32_u(v445)
											} else {
												v455 = v380
												v456 = v381
											}
											if v455 == v146 {
												v557 = v456
											} else {
												v462 = (v146 - v455) & int32(3)
												if v462 == int32(0) {
													v486 = v455
													v489 = v456
												} else {
													v465 = v455
													v468 = v456
													v469 = v462
													for {
														v471 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 1))))
														v478 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v471^v468&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
														v481 = v478 ^ int64(base.Ui64(v468)>>(uint(int64(8))%64))
														v482 = int32(1)
														v483 = v465 + v482
														v485 = v469 - v482
														if v485 != 0 {
															v465 = v483
															v468 = v481
															v469 = v485
															continue
														} else {
															break
														}
														break
													}
													v486 = v483
													v489 = v481
												}
												if base.Ui32(int32(-4)) < base.Ui32(v455-v146) {
													v557 = v489
												} else {
													v495 = v486
													v498 = v489
													for {
														v501 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
														v502 = int64(255)
														v506 = int32(2)
														v508 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v501^v498&v502)<<(uint(v506)%32))), 16323072, 4))))
														v509 = int64(8)
														v511 = v508 ^ int64(base.Ui64(v498)>>(uint(v509)%64))
														v516 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(1))), 0, 1))))
														v523 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v516^v511&v502)<<(uint(v506)%32))), 16323072, 4))))
														v524 = int64(base.Ui64(v511)>>(uint(v509)%64)) ^ v523
														v529 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+v506)), 0, 1))))
														v536 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v529^v524&v502)<<(uint(v506)%32))), 16323072, 4))))
														v537 = int64(base.Ui64(v524)>>(uint(v509)%64)) ^ v536
														v542 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(3))), 0, 1))))
														v549 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v542^v537&v502)<<(uint(v506)%32))), 16323072, 4))))
														v550 = int64(base.Ui64(v537)>>(uint(v509)%64)) ^ v549
														v552 = v495 + int32(4)
														if v552 != v146 {
															v495 = v552
															v498 = v550
															continue
														} else {
															break
														}
														break
													}
													v557 = v550
												}
											}
											v566 = int32(1)
											if base.Ui32(v566) < base.Ui32(v136) {
												if v37 == int32(0) {
												} else {
													v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v575 == int32(0) {
													} else {
														v579 = F_malloc_usable_size(m, v37)
														mBase = m.M
														v582 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v579))
													}
												}
												F_dlfree(m, v37)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v15 + int32(96)
												F_my_error(m, int32(3000), int32(0), v15+int32(48))
												mBase = m.M
												v592 = m.ExcPending
												if v592 != 0 {
													return int32(0)
												} else {
													v654 = v566
													m.G0 = v15 + int32(4144)
													return v654
												}
											} else {
												if v137 != int32(17694462) {
													if v37 == int32(0) {
													} else {
														v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v575 == int32(0) {
														} else {
															v579 = F_malloc_usable_size(m, v37)
															mBase = m.M
															v582 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v579))
														}
													}
													F_dlfree(m, v37)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v15 + int32(96)
													F_my_error(m, int32(3000), int32(0), v15+int32(48))
													mBase = m.M
													v592 = m.ExcPending
													if v592 != 0 {
														return int32(0)
													} else {
														v654 = v566
														m.G0 = v15 + int32(4144)
														return v654
													}
												} else {
													if v135 == base.I32_wrap_i64(v557)^int32(-1) {
														v593 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 8)))
														v594 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 8)))
														if v37 == int32(0) {
														} else {
															v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v598 == int32(0) {
															} else {
																v602 = F_malloc_usable_size(m, v37)
																mBase = m.M
																v605 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v602))
															}
														}
														F_dlfree(m, v37)
														mBase = m.M
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v594
														v608 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4096, 8)))
														if l1 != 0 {
															v617 = l1
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4104, 8))) = v608
															v619 = int64(0)
															atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4112), 8))), uint64(v619))
															atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4120), 8))), uint64(v619))
															atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4128), 8))), uint64(v594))
															atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4136), 8))), uint64(v593))
															v632 = F_lf_hash_insert(m, int32(27589608), v617, v15+int32(4104))
															mBase = m.M
															v633 = m.ExcPending
															if v633 != 0 {
																return int32(0)
															} else {
																if v632 != 0 {
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 8))) = v608
																	if v632 < int32(0) {
																		v639 = int32(8410030)
																	} else {
																		v639 = int32(8522327)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v639
																	F__Z15sql_print_errorPKcz(m, int32(8518495), v15-int32(-64))
																	mBase = m.M
																	v645 = m.ExcPending
																	if v645 != 0 {
																		return int32(0)
																	} else {
																		if l1 == int32(0) {
																			F_lf_pinbox_put_pins(m, v617)
																			mBase = m.M
																			v649 = m.ExcPending
																			if v649 != 0 {
																				return int32(0)
																			} else {
																				v654 = base.B2i32(v632 != int32(0))
																				m.G0 = v15 + int32(4144)
																				return v654
																			}
																		} else {
																			v654 = base.B2i32(v632 != int32(0))
																			m.G0 = v15 + int32(4144)
																			return v654
																		}
																	}
																} else {
																	if l1 == int32(0) {
																		F_lf_pinbox_put_pins(m, v617)
																		mBase = m.M
																		v649 = m.ExcPending
																		if v649 != 0 {
																			return int32(0)
																		} else {
																			v654 = base.B2i32(v632 != int32(0))
																			m.G0 = v15 + int32(4144)
																			return v654
																		}
																	} else {
																		v654 = base.B2i32(v632 != int32(0))
																		m.G0 = v15 + int32(4144)
																		return v654
																	}
																}
															}
														} else {
															v610 = F_lf_pinbox_get_pins(m, int32(27589628))
															mBase = m.M
															v611 = m.ExcPending
															if v611 != 0 {
																return int32(0)
															} else {
																if v610 != 0 {
																	v617 = v610
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4104, 8))) = v608
																	v619 = int64(0)
																	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4112), 8))), uint64(v619))
																	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4120), 8))), uint64(v619))
																	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4128), 8))), uint64(v594))
																	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(4136), 8))), uint64(v593))
																	v632 = F_lf_hash_insert(m, int32(27589608), v617, v15+int32(4104))
																	mBase = m.M
																	v633 = m.ExcPending
																	if v633 != 0 {
																		return int32(0)
																	} else {
																		if v632 != 0 {
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 8))) = v608
																			if v632 < int32(0) {
																				v639 = int32(8410030)
																			} else {
																				v639 = int32(8522327)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v639
																			F__Z15sql_print_errorPKcz(m, int32(8518495), v15-int32(-64))
																			mBase = m.M
																			v645 = m.ExcPending
																			if v645 != 0 {
																				return int32(0)
																			} else {
																				if l1 == int32(0) {
																					F_lf_pinbox_put_pins(m, v617)
																					mBase = m.M
																					v649 = m.ExcPending
																					if v649 != 0 {
																						return int32(0)
																					} else {
																						v654 = base.B2i32(v632 != int32(0))
																						m.G0 = v15 + int32(4144)
																						return v654
																					}
																				} else {
																					v654 = base.B2i32(v632 != int32(0))
																					m.G0 = v15 + int32(4144)
																					return v654
																				}
																			}
																		} else {
																			if l1 == int32(0) {
																				F_lf_pinbox_put_pins(m, v617)
																				mBase = m.M
																				v649 = m.ExcPending
																				if v649 != 0 {
																					return int32(0)
																				} else {
																					v654 = base.B2i32(v632 != int32(0))
																					m.G0 = v15 + int32(4144)
																					return v654
																				}
																			} else {
																				v654 = base.B2i32(v632 != int32(0))
																				m.G0 = v15 + int32(4144)
																				return v654
																			}
																		}
																	}
																} else {
																	v613 = int32(0)
																	F_my_error(m, int32(1041), v613, v613)
																	mBase = m.M
																	v616 = m.ExcPending
																	if v616 != 0 {
																		return int32(0)
																	} else {
																		v654 = v566
																		m.G0 = v15 + int32(4144)
																		return v654
																	}
																}
															}
														}
													} else {
														if v37 == int32(0) {
														} else {
															v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v575 == int32(0) {
															} else {
																v579 = F_malloc_usable_size(m, v37)
																mBase = m.M
																v582 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v579))
															}
														}
														F_dlfree(m, v37)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v15 + int32(96)
														F_my_error(m, int32(3000), int32(0), v15+int32(48))
														mBase = m.M
														v592 = m.ExcPending
														if v592 != 0 {
															return int32(0)
														} else {
															v654 = v566
															m.G0 = v15 + int32(4144)
															return v654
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
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = v7 << (uint(int32(1)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	v11 = l2 * v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l1 == v12 {
		v15 = F_my_malloc(m, v11, int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v18 = int32(base.Ui32(v11) >> (uint(int32(1)) % 32))
			if v18 == int32(0) {
				v32 = v15
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v15, v21, v18)
				v32 = v15
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
			return
		}
	} else {
		v24 = F_my_realloc(m, v12, v11, int32(0))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v32 = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
			return
		}
	}
}
func F__ZN18Explain_basic_joinD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v2 = int32(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16950956)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v10 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16785752)
	goto L12
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = v13
	v18 = v2
	v19 = v2
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v18)), 0, 4)))
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	F__ZN20Explain_table_accessD2Ev(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v30 = v17
	goto L8
L8:
	;
	v34 = v19 + int32(1)
	if base.Ui32(v34) < base.Ui32(v30) {
		v17 = v30
		v18 = v18 + int32(4)
		v19 = v34
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v30 = v29
	goto L8
L11:
	;
	goto L5
L12:
	;
	F_delete_dynamic(m, l0+int32(16))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return l0
L14:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN18Incident_log_event15write_data_bodyEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v11)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v18 = F_crc32_z(m, v14, v9+int32(15), int32(1))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v18
	} else {
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = int32(1)
	v23 = l1 + v20>>(uint(v21)%32)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v20&v21 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v24)), 0, 4)))
		v30 = v29
	} else {
		v30 = v24
	}
	v31 = int32(1)
	v35 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v23, v9+int32(15), v31)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		if v35 != 0 {
			v65 = v31
			m.G0 = v9 + int32(16)
			return v65
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v39 == int32(0) {
				v65 = int32(0)
				m.G0 = v9 + int32(16)
				return v65
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				if v44 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
					v46 = F_crc32_z(m, v45, v43, v39)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v46
				} else {
				}
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v49 = int32(1)
				v51 = l1 + v48>>(uint(v49)%32)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v48&v49 != 0 {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v52)), 0, 4)))
					v58 = v57
				} else {
					v58 = v52
				}
				v59 = m.T0[v58].(func(*base.Module, int32, int32, int32) int32)(m, v51, v43, v39)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					v65 = base.B2i32(v59 != int32(0))
					m.G0 = v9 + int32(16)
					return v65
				}
			}
		}
	}
}
func F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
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
	var v65 int64
	_ = v65
	if l1 != int32(1) {
		if l2 != 0 {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
			v29 = F_alloc_root(m, v27, int32(1304))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
				if v29 == int32(0) {
					return
				} else {
					base.MemoryFill(m, v29, int32(0), int32(1304))
					v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 8))) = v37
					v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 8))) = v39
					v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8)))
					v42 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 578, 1))) = uint8(v42)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4))) = int32(13)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 8))) = v41
					F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v29+int32(756), int32(2), base.I32_wrap_i64(v37), base.I32_wrap_i64(v39), int32(4), v42, int32(8595252), int32(2687))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 656, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 656, 4))) = v59
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 756, 4))) = int32(9)
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 672, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 672, 8))) = v65
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
						return
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
			return
		}
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
		if v10&int32(1) == int32(0) {
			if l2 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
				v29 = F_alloc_root(m, v27, int32(1304))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
					if v29 == int32(0) {
						return
					} else {
						base.MemoryFill(m, v29, int32(0), int32(1304))
						v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 8))) = v37
						v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 8))) = v39
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8)))
						v42 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 578, 1))) = uint8(v42)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4))) = int32(13)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 8))) = v41
						F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v29+int32(756), int32(2), base.I32_wrap_i64(v37), base.I32_wrap_i64(v39), int32(4), v42, int32(8595252), int32(2687))
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 656, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 656, 4))) = v59
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 756, 4))) = int32(9)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 672, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 672, 8))) = v65
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
							return
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
				return
			}
		} else {
			v16 = int32(0)
			F_my_error(m, int32(1213), v16, v16)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v21 = int32(1)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7536, 4)))
				if v22 != 0 {
					v23 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10450, 1))) = uint8(v23)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10449, 1))) = uint8(v21)
				return
			}
		}
	}
}
func F__ZN18User_var_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v542 int32
	_ = v542
	var v543, v543__h uint64
	_, _ = v543, v543__h
	var v544, v544__h uint64
	_, _ = v544, v544__h
	var v547 int32
	_ = v547
	var v552, v552__h uint64
	_, _ = v552, v552__h
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v757 int32
	_ = v757
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v827 int32
	_ = v827
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v885 int32
	_ = v885
	var v889, v889__h uint64
	_, _ = v889, v889__h
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v944 int32
	_ = v944
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(112)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 98, 1))) = uint8(v19)
	v21 = int32(1)
	if v19 == v21 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(112)
	return v1256
L2:
	;
	v1087 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))) = uint8(v1087)
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1090 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 14, 1))) = uint8(v1090)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 13, 1))) = uint8(v1089)
	if v1089 != 0 {
		goto L132
	} else {
		goto L133
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	v1081 = v21
	v1082 = v17
	v1084 = v3
	v1085 = v3
	v1086 = v15 + int32(16)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 99, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v30
	switch v28 {
	case 0:
		goto L8
	case 1:
		goto L11
	case 2:
		goto L10
	default:
		v1256 = int32(0)
		goto L1
	case 4:
		goto L9
	}
L6:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = v1078
	v1081 = int32(10)
	v1082 = v1074
	v1084 = v1078
	v1085 = v1077
	v1086 = v1076
	goto L2
L7:
	;
	v1074 = v1069
	v1076 = v1071
	v1077 = int32(0)
	goto L6
L8:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v1069 = v17
	v1071 = v1067
	goto L7
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = v44 + int32(20)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 17, 1))) = uint8(v49)
	v51 = v48 + v49
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))) = uint8(v51)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v54 = int32(16)
	v57 = v15 + v54 | int32(2)
	v58 = int32(255)
	v61 = v49 & v58
	v88 = m.G0
	v90 = v88 - v54
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
	if v93 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v39
	v1074 = v17
	v1076 = v15 + int32(16)
	v1077 = int32(1)
	goto L6
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v34
	v1069 = v17
	v1071 = v15 + int32(16)
	goto L7
L12:
	;
	v1032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))))
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 17, 1))))
	v1035 = v1032 - v1033
	v1036 = int32(9)
	v1037 = base.I32_div_s(v1035, v1036)
	v1038 = int32(-36)
	v1040 = int32(2)
	v1043 = int32(16037232)
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037*v1038+v1035<<(uint(v1040)%32)+v1043)), 0, 4)))
	v1047 = base.I32_div_u_s(v1033, v1036)
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047*v1038+v1033<<(uint(v1040)%32)+v1043)), 0, 4)))
	goto L131
L13:
	;
	v94 = int32(-1)
	goto L15
L14:
	;
	v94 = int32(0)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v94
	v96 = int32(9)
	v97 = base.I32_div_u_s(v61, v96)
	v98 = int32(-9)
	v100 = v97*v98 + v61
	v101 = int32(2)
	v103 = int32(16037232)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v101)%32)+v103)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v108 = base.I32_div_s(v106, v96)
	v111 = v108*v98 + v106
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111<<(uint(v101)%32)+v103)), 0, 4)))
	v118 = v108 << (uint(v101) % 32)
	v119 = v116 + v118
	v120 = v51&v58 - v61
	v122 = base.I32_div_s(v120, v96)
	v125 = v122*v98 + v120
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125<<(uint(v101)%32)+v103)), 0, 4)))
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	v135 = base.I32_rem_s(v131-int32(1), v96)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(16))), 0, 4)))
	if v131 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v340 = v311 & int32(65535)
	if int32(0)-v340 == v119 {
		goto L41
	} else {
		goto L42
	}
L17:
	;
	v310 = v138
	v311 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	if v142 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v233 = base.I32_rem_u_s((v201-int32(1))&int32(65535), int32(9))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233<<(uint(int32(2))%32))), 16037152, 4)))
	if v202 < v236 {
		goto L35
	} else {
		goto L36
	}
L21:
	;
	v201 = v131
	v202 = v142
	v203 = v138
	goto L20
L22:
	;
	goto L23
L23:
	;
	v144 = v138 + int32(4)
	v147 = v131 + (v135 ^ int32(-1))
	v149 = v147 & int32(65535)
	if v149 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v310 = v144
	v311 = int32(0)
	goto L16
L25:
	;
	goto L26
L26:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v153 != 0 {
		v201 = v147
		v202 = v153
		v203 = v144
		goto L20
	} else {
		goto L27
	}
L27:
	;
	v156 = v149
	v158 = v138 + int32(8)
	goto L29
L28:
	;
	v201 = v187
	v202 = v190
	v203 = v192 - int32(4)
	goto L20
L29:
	;
	v187 = v156 - int32(9)
	v189 = v187 & int32(65535)
	if v189 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v310 = v158
	v311 = int32(0)
	goto L16
L31:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v192 = v158 + int32(4)
	if v190 == int32(0) {
		v156 = v189
		v158 = v192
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
	goto L28
L35:
	;
	v238 = v233
	v241 = v201
	goto L38
L36:
	;
	v281 = v201
	goto L37
L37:
	;
	v310 = v203
	v311 = v281
	goto L16
L38:
	;
	v268 = int32(1)
	v269 = v241 - v268
	v271 = v238 - v268
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v202 < v276 {
		v238 = v271
		v241 = v269
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v281 = v269
	goto L37
L40:
	;
	goto L39
L41:
	;
	v343 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v343
	v349 = v90 + int32(12)
	v350 = int32(1)
	v351 = v343
	goto L43
L42:
	;
	v349 = v310
	v350 = v120
	v351 = v94
	goto L43
L43:
	;
	v352 = int32(2)
	v353 = v97 << (uint(v352) % 32)
	v354 = v353 + v105
	v356 = v122 << (uint(v352) % 32)
	v357 = v356 + v130
	v360 = base.I32_div_u_s(v340, int32(9))
	v363 = v360*int32(-9) + v340
	if v350 < v340 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v119 <= v354 {
		goto L58
	} else {
		goto L59
	}
L45:
	;
	v370 = int32(0)
	if v370 < v363 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v382 = int32(2)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363<<(uint(v382)%32)+int32(16037232))), 0, 4)))
	v389 = v386 + v360<<(uint(v382)%32)
	if v357 <= v389 {
		v395 = v349
		v396 = v363
		v397 = v360
		v399 = v57
		goto L44
	} else {
		goto L54
	}
L48:
	;
	v373 = int32(4)
	goto L50
L49:
	;
	v373 = v370
	goto L50
L50:
	;
	v376 = int32(0)
	if v376 < v125 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v379 = int32(-4)
	goto L53
L52:
	;
	v379 = v376
	goto L53
L53:
	;
	v395 = v349 + (v360-v122)<<(uint(int32(2))%32) + v373 + v379
	v396 = v125
	v397 = v122
	v399 = v57
	goto L44
L54:
	;
	v391 = v357 - v389
	if v391 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	base.MemoryFill(m, v57, v351, v391)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v395 = v349
	v396 = v363
	v397 = v360
	v399 = v391 + v57
	goto L44
L58:
	;
	if v111 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v412 = v100
	v413 = v97
	v414 = v354
	goto L60
L60:
	;
	if v396 != 0 {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v412 = v409
	v413 = v410
	v414 = v411
	goto L60
L62:
	;
	v409 = v111
	v410 = v108
	v411 = v354
	goto L61
L63:
	;
	if v354 <= v119 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	if v108 == v97 {
		v409 = v100
		v410 = v97
		v411 = v119
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v409 = int32(0)
	v410 = v108 + int32(1)
	v411 = v354
	goto L61
L66:
	;
	v417 = int32(8)
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v420 = v396 << (uint(int32(2)) % 32)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+int32(16037152))), 0, 4)))
	v424 = base.I32_rem_s(v418, v423)
	v425 = v351 ^ v424
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+int32(16037232))), 0, 4)))
	switch v428 - int32(1) {
	case 0:
		v448 = v425
		goto L70
	case 1:
		v441 = v417
		v442 = v425
		goto L71
	case 2:
		v436 = v417
		v437 = int32(16)
		v438 = v425
		goto L72
	case 3:
		goto L73
	default:
		goto L69
	}
L67:
	;
	v462 = v395
	v464 = v399
	goto L68
L68:
	;
	v469 = v397 + v413
	if v469 <= int32(0) {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	v462 = v395 + int32(4)
	v464 = v399 + v428
	goto L68
L70:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 1))) = uint8(v448)
	goto L69
L71:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 1, 1))) = uint8(v442)
	v448 = int32(base.Ui32(v425) >> (uint(v441) % 32))
	goto L70
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 2, 1))) = uint8(v438)
	v441 = v437
	v442 = int32(base.Ui32(v425) >> (uint(v436) % 32))
	goto L71
L73:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 3, 1))) = uint8(v425)
	v436 = int32(16)
	v437 = int32(24)
	v438 = int32(base.Ui32(v425) >> (uint(int32(8)) % 32))
	goto L72
L74:
	;
	if v412 != 0 {
		goto L93
	} else {
		goto L94
	}
L75:
	;
	v675 = v462
	v678 = v464
	goto L74
L76:
	;
	goto L77
L77:
	;
	v476 = v462 + v469<<(uint(int32(2))%32)
	v478 = v462 + int32(4)
	if base.Ui32(v478) < base.Ui32(v476) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v626 = v596
	v629 = v599
	goto L90
L79:
	;
	v596 = v462
	v599 = v464
	goto L78
L80:
	;
	v480 = v476
	goto L82
L81:
	;
	v480 = v478
	goto L82
L82:
	;
	v481 = v462 ^ int32(-1) + v480
	if base.Ui32(v481) < base.Ui32(int32(60)) {
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v490 = v481&int32(-4) + int32(4)
	v491 = v464 + v490
	if base.B2i32(base.Ui32(v464) < base.Ui32(v90+int32(16)))&base.B2i32(base.Ui32(v90+int32(12)) < base.Ui32(v491)) != 0 {
		goto L79
	} else {
		goto L84
	}
L84:
	;
	if base.B2i32(base.Ui32(v462) < base.Ui32(v491))&base.B2i32(base.Ui32(v464) < base.Ui32(v490+v462)) != 0 {
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v500 = int32(2)
	v503 = int32(base.Ui32(v481)>>(uint(v500)%32)) + int32(1)
	v505 = v503 & int32(2147483644)
	v507 = v505 << (uint(v500) % 32)
	v508 = v462 + v507
	v509 = v507 + v464
	v511, v511__h = base.Simd_p_v128_load32_splat(m, v90, int32(12))
	v514 = v462
	v516 = v464
	v519 = v505
	goto L86
L86:
	;
	v542 = int32(0)
	v547 = int32(16)
	v544, v544__h, v552, v552__h = base.Simd_p_fx110(m, v514, v511, v511__h)
	v555 = int32(2)
	v559 = int32(3)
	v561 = int32(1)
	__sv8, __sv8__h = base.Simd_p_fx111(m, v544, v544__h)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v555, base.Simd_p_i32x4_extract_lane(v552, v552__h, v542))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v559, base.Simd_p_i32x4_extract_lane(v544, v544__h, v542))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(6), base.Simd_p_i32x4_extract_lane(v552, v552__h, v561))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(7), base.Simd_p_i32x4_extract_lane(v544, v544__h, v561))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(10), base.Simd_p_i32x4_extract_lane(v552, v552__h, v555))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(11), base.Simd_p_i32x4_extract_lane(v544, v544__h, v555))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), base.Simd_p_i32x4_extract_lane(v552, v552__h, v559))
	v584, v584__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), base.Simd_p_i32x4_extract_lane(v544, v544__h, v559))
	base.Simd_p_v128_store(m, v516, v542, v584, v584__h)
	v592 = v519 - int32(4)
	if v592 != 0 {
		v514 = v514 + v547
		v516 = v516 + v547
		v519 = v592
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v505 == v503 {
		v675 = v508
		v678 = v509
		goto L74
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v596 = v508
	v599 = v509
	goto L78
L90:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	v658 = v656 ^ v657
	v664 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 4))) = int32(base.Ui32((v658^base.I32_rotr(v658, int32(16)))&int32(-16711936))>>(uint(v664)%32)) ^ base.I32_rotr(v658, v664)
	v670 = int32(4)
	v671 = v629 + v670
	v673 = v626 + v670
	if base.Ui32(v673) < base.Ui32(v476) {
		v626 = v673
		v629 = v671
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v675 = v673
	v678 = v671
	goto L74
L92:
	;
	goto L91
L93:
	;
	v708 = v412<<(uint(int32(2))%32) + int32(16037232)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v413 < v97 {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v827 = v678
	goto L95
L95:
	;
	if v414 <= v119 {
		goto L110
	} else {
		goto L111
	}
L96:
	;
	v782 = int32(8)
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v757)<<(uint(int32(2))%32)+int32(16037188))), 0, 4)))
	v792 = base.I32_div_s(v784, v791)
	v793 = v783 ^ v792
	switch v709 - int32(1) {
	case 0:
		v812 = v793
		goto L106
	case 1:
		v806 = v782
		v807 = v793
		goto L107
	case 2:
		v801 = v782
		v802 = v793
		v803 = int32(16)
		goto L108
	case 3:
		goto L109
	default:
		goto L105
	}
L97:
	;
	v712 = int32(9)
	goto L99
L98:
	;
	v712 = v100
	goto L99
L99:
	;
	if v712 <= v412 {
		v757 = v412
		goto L96
	} else {
		goto L100
	}
L100:
	;
	v716 = v708
	v720 = v412
	goto L101
L101:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 4)))
	if v744 != v709 {
		v757 = v720
		goto L96
	} else {
		goto L103
	}
L102:
	;
	v757 = v712
	goto L96
L103:
	;
	v749 = v720 + int32(1)
	if v712 != v749 {
		v716 = v716 + int32(4)
		v720 = v749
		goto L101
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	v827 = v678 + v709
	goto L95
L106:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 1))) = uint8(v812)
	goto L105
L107:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 1, 1))) = uint8(v807)
	v812 = int32(base.Ui32(v793) >> (uint(v806) % 32))
	goto L106
L108:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 2, 1))) = uint8(v802)
	v806 = v803
	v807 = int32(base.Ui32(v793) >> (uint(v801) % 32))
	goto L107
L109:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 3, 1))) = uint8(v793)
	v801 = int32(16)
	v802 = int32(base.Ui32(v793) >> (uint(int32(8)) % 32))
	v803 = int32(24)
	goto L108
L110:
	;
	v1028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v1030 = v1028 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v1030)
	goto L12
L111:
	;
	v856 = v57 + v354 + v357
	if base.Ui32(v856) <= base.Ui32(v827) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v862 = int32(-1)
	v864 = v105 + v130 + v57 + v356 + v353 + (v827 ^ v862)
	v868 = v414 + (v116 ^ v862) - v118
	if base.Ui32(v864) < base.Ui32(v868) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v960 = v928
	v963 = v944 - int32(1)
	goto L127
L114:
	;
	v870 = v864
	goto L116
L115:
	;
	v870 = v868
	goto L116
L116:
	;
	v872 = v870 + int32(1)
	if base.Ui32(v872) < base.Ui32(int32(20)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v928 = v827
	v944 = v414
	goto L113
L118:
	;
	goto L119
L119:
	;
	if base.Ui32(v90+int32(16)) <= base.Ui32(v827) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v885 = v872 & int32(-4)
	v889, v889__h = base.Simd_p_v128_load8_splat(m, v90, int32(12))
	v893 = v827
	v894 = v885
	goto L123
L121:
	;
	if base.Ui32(v870+v827+int32(1)) <= base.Ui32(v90+int32(12)) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v928 = v827
	v944 = v414
	goto L113
L123:
	;
	v920 = int32(0)
	base.Simd_p_v128_store32_lane(m, v893, v920, v920, v889, v889__h)
	v923 = int32(4)
	v926 = v894 - v923
	if v926 != 0 {
		v893 = v893 + v923
		v894 = v926
		goto L123
	} else {
		goto L125
	}
L124:
	;
	if v872 == v885 {
		goto L110
	} else {
		goto L126
	}
L125:
	;
	goto L124
L126:
	;
	v928 = v827 + v885
	v944 = v414 - v885
	goto L113
L127:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 0, 1))) = uint8(v990)
	if v963 <= v119 {
		goto L110
	} else {
		goto L129
	}
L128:
	;
	goto L110
L129:
	;
	v993 = int32(1)
	v996 = v960 + v993
	if base.Ui32(v996) < base.Ui32(v856) {
		v960 = v996
		v963 = v963 - v993
		goto L127
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v1045 + (v1037+v1047)<<(uint(v1040)%32) + v1059 + int32(2)
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v1069 = v1064
	v1071 = v15 + int32(16)
	goto L7
L132:
	;
	v1099 = v1087
	goto L134
L133:
	;
	v1099 = int32(0)
	goto L134
L134:
	;
	v1103 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v1089+(v1081+v1085)+v1082+v1084+v1099+int32(4))
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	return int32(0)
L136:
	;
	if v1103 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v1256 = int32(1)
	goto L1
L138:
	;
	goto L139
L139:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v1108 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1113 = F_crc32_z(m, v1109, v15+int32(108), int32(4))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v1113
	goto L142
L141:
	;
	goto L142
L142:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1117 = int32(1)
	v1119 = l1 + v1116>>(uint(v1117)%32)
	if v1116&v1117 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125+v1115)), 0, 4)))
	v1128 = v1127
	goto L145
L144:
	;
	v1128 = v1115
	goto L145
L145:
	;
	v1129 = m.T0[v1128].(func(*base.Module, int32, int32, int32) int32)(m, v1119, v15+int32(108), int32(4))
	mBase = m.M
	v1130 = m.ExcPending
	if v1130 != 0 {
		goto L135
	} else {
		goto L146
	}
L146:
	;
	if v1129 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v1256 = int32(1)
	goto L1
L148:
	;
	goto L149
L149:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v1132 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v1160 != 0 {
		goto L160
	} else {
		goto L161
	}
L151:
	;
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v1136 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1138 = F_crc32_z(m, v1137, v1135, v1132)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v1138
	goto L154
L153:
	;
	goto L154
L154:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1142 = int32(1)
	v1144 = l1 + v1141>>(uint(v1142)%32)
	if v1141&v1142 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 0, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147+v1140)), 0, 4)))
	v1150 = v1149
	goto L157
L156:
	;
	v1150 = v1140
	goto L157
L157:
	;
	v1151 = m.T0[v1150].(func(*base.Module, int32, int32, int32) int32)(m, v1144, v1135, v1132)
	mBase = m.M
	v1152 = m.ExcPending
	if v1152 != 0 {
		goto L135
	} else {
		goto L158
	}
L158:
	;
	if v1151 == int32(0) {
		goto L150
	} else {
		goto L159
	}
L159:
	;
	v1256 = int32(1)
	goto L1
L160:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1164 = F_crc32_z(m, v1161, v15+int32(98), v1081)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v1164
	goto L162
L161:
	;
	goto L162
L162:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1168 = int32(1)
	v1170 = l1 + v1167>>(uint(v1168)%32)
	if v1167&v1168 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 4)))
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175+v1166)), 0, 4)))
	v1178 = v1177
	goto L165
L164:
	;
	v1178 = v1166
	goto L165
L165:
	;
	v1179 = m.T0[v1178].(func(*base.Module, int32, int32, int32) int32)(m, v1170, v15+int32(98), v1081)
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L135
	} else {
		goto L166
	}
L166:
	;
	if v1179 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v1256 = int32(1)
	goto L1
L168:
	;
	goto L169
L169:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1182 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	if v1085 != 0 {
		goto L180
	} else {
		goto L181
	}
L171:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v1185 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1187 = F_crc32_z(m, v1186, v1086, v1182)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v1187
	goto L174
L173:
	;
	goto L174
L174:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1191 = int32(1)
	v1193 = l1 + v1190>>(uint(v1191)%32)
	if v1190&v1191 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 4)))
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196+v1189)), 0, 4)))
	v1199 = v1198
	goto L177
L176:
	;
	v1199 = v1189
	goto L177
L177:
	;
	v1200 = m.T0[v1199].(func(*base.Module, int32, int32, int32) int32)(m, v1193, v1086, v1182)
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L135
	} else {
		goto L178
	}
L178:
	;
	if v1200 == int32(0) {
		goto L170
	} else {
		goto L179
	}
L179:
	;
	v1256 = int32(1)
	goto L1
L180:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v1208 != 0 {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	goto L182
L182:
	;
	v1238 = base.B2i32(v1089 != int32(0))
	v1239 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v15+int32(15), v1238)
	mBase = m.M
	v1240 = m.ExcPending
	if v1240 != 0 {
		goto L135
	} else {
		goto L191
	}
L183:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1213 = F_crc32_z(m, v1209, v15+int32(14), int32(1))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v1213
	goto L185
L184:
	;
	goto L185
L185:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1216 = int32(1)
	v1218 = l1 + v1215>>(uint(v1216)%32)
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1215&v1216 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 4)))
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222+v1219)), 0, 4)))
	v1225 = v1224
	goto L188
L187:
	;
	v1225 = v1219
	goto L188
L188:
	;
	v1226 = int32(1)
	v1230 = m.T0[v1225].(func(*base.Module, int32, int32, int32) int32)(m, v1218, v15+int32(14), v1226)
	mBase = m.M
	v1231 = m.ExcPending
	if v1231 != 0 {
		goto L135
	} else {
		goto L189
	}
L189:
	;
	if v1230 != 0 {
		v1256 = v1226
		goto L1
	} else {
		goto L190
	}
L190:
	;
	goto L182
L191:
	;
	if v1239 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1256 = int32(1)
	goto L1
L193:
	;
	goto L194
L194:
	;
	v1244 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v15+int32(13), v1238)
	mBase = m.M
	v1245 = m.ExcPending
	if v1245 != 0 {
		goto L135
	} else {
		goto L195
	}
L195:
	;
	if v1244 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v1256 = int32(1)
	goto L1
L197:
	;
	goto L198
L198:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1250 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v1248, v1249)
	mBase = m.M
	v1251 = m.ExcPending
	if v1251 != 0 {
		goto L135
	} else {
		goto L199
	}
L199:
	;
	if v1250 != 0 {
		v1256 = int32(1)
		goto L1
	} else {
		goto L200
	}
L200:
	;
	v1252 = F__ZN16Log_event_writer12write_footerEv(m, l1)
	mBase = m.M
	v1253 = m.ExcPending
	if v1253 != 0 {
		goto L135
	} else {
		goto L201
	}
L201:
	;
	v1256 = base.B2i32(v1252 != int32(0))
	goto L1
}
func F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 == v4 {
		v88 = v4
		m.G0 = v9 + int32(32)
		return v88
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v21 = l0 + int32(4)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			if v16 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 204, 4)))
				m.T0[v28].(func(*base.Module, int32, int32))(m, v9+int32(24), v22)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8777529)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v33
					F_my_error(m, int32(4079), int32(0), v9)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v88 = int32(1)
						m.G0 = v9 + int32(32)
						return v88
					}
				}
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 1))))
				if v39&int32(64) != 0 {
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
					v44 = v42 | int32(4)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))) = uint8(v44)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v47 = v46
				} else {
					v47 = v22
				}
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 1))))
				if v48&int32(4) == int32(0) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
					v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, v47, l1, v21)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						if v56 != 0 {
							v88 = int32(1)
							m.G0 = v9 + int32(32)
							return v88
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v59 = v58
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 672, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v59)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 4)))
								v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v64)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 756, 4)))
									v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v68)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										if v72 != 0 {
											v88 = int32(0)
											m.G0 = v9 + int32(32)
											return v88
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8777529)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v74
											F_my_error(m, int32(4079), int32(0), v9+int32(16))
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												v88 = int32(1)
												m.G0 = v9 + int32(32)
												return v88
											}
										}
									}
								}
							}
						}
					}
				} else {
					v59 = v47
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 672, 4)))
					v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v59)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 4)))
						v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v64)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 756, 4)))
							v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v68)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								if v72 != 0 {
									v88 = int32(0)
									m.G0 = v9 + int32(32)
									return v88
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8777529)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v74
									F_my_error(m, int32(4079), int32(0), v9+int32(16))
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										v88 = int32(1)
										m.G0 = v9 + int32(32)
										return v88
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
func F__ZN18cmp_item_timestamp9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(40))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16242816)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(34359738368)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v6 + int32(30)
		} else {
		}
		return v6
	}
}
func F__ZN19Gtid_list_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v3 = int32(4)
	if v2 != 0 {
		v8 = v2<<(uint(v3)%32) | v3
	} else {
		v8 = int32(6)
	}
	return v8
}
func F__ZN19Materialized_cursor5fetchEP13select_resultm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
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
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4)))
	v13 = v12 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4)))
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	return
L4:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 40, 4)))
	m.T0[v72].(func(*base.Module, int32, int32, int32))(m, v69, v27, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L21
	}
L5:
	;
	goto L8
L6:
	;
	goto L7
L7:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10340, 4))) = v60 | int32(64)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L20
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1544, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	v27 = F__ZN7handler11ha_rnd_nextEPh(m, v25, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v27 != int32(137) {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, l1, l0+int32(1548))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L17
	}
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10340, 4))) = v31 | int32(128)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	m.T0[v40].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	return
L17:
	;
	if int32(0) < v45 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4)))
	v51 = v49 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4)))
	if base.Ui32(v51) < base.Ui32(v53) {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	goto L9
L20:
	;
	return
L21:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
	m.T0[v76].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L3
}
func F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	v12 = int32(1)
	v14 = l0 + int32(8)
	v17 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v14, l1, l2, l3, int32(11), v12)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v197
L2:
	;
	return int32(0)
L3:
	;
	if v17 != 0 {
		v197 = v12
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v14, l1, l2, l3, int32(1), int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v23 != 0 {
		v197 = v12
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v25 == int32(18521900) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v190)
	v197 = int32(0)
	goto L1
L8:
	;
	v190 = int32(0)
	goto L7
L9:
	;
	v162 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v162)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
	v190 = int32(39)
	goto L7
L10:
	;
	v158 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v158
	goto L8
L11:
	;
	v154 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v154)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v144
	if v144 != 0 {
		v190 = int32(39)
		goto L7
	} else {
		goto L45
	}
L12:
	;
	if l3 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if l3 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	v32 = int32(0)
	v33 = l2
	v34 = l3
	goto L16
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L18
	}
L17:
	;
	v144 = v53
	goto L11
L18:
	;
	if base.Ui32(v32) < base.Ui32(v45) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	v53 = v32
	goto L21
L21:
	;
	v58 = v34 - int32(1)
	if v58 != 0 {
		v32 = v53
		v33 = v33 + int32(4)
		v34 = v58
		goto L16
	} else {
		goto L23
	}
L22:
	;
	v53 = v51
	goto L21
L23:
	;
	goto L17
L24:
	;
	v136 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4))))
	v138 = v136 * base.I64_extend_i32_u(v129)
	if base.I32_wrap_i64(int64(base.Ui64(v138)>>(uint(int64(32))%64))) != 0 {
		goto L9
	} else {
		goto L44
	}
L25:
	;
	v129 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v62 = int32(0)
	if l3 != int32(1) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v71 = v62
	v73 = l2
	v74 = v62
	goto L31
L29:
	;
	v105 = v62
	v108 = v62
	goto L30
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v105<<(uint(int32(2))%32))), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 88, 4)))
	v122 = base.I32_div_u_s(v119, v121)
	if base.Ui32(v122) < base.Ui32(v108) {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4)))
	v85 = base.I32_div_u_s(v82, v84)
	if base.Ui32(v85) < base.Ui32(v74) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if l3&int32(1) == int32(0) {
		v129 = v96
		goto L24
	} else {
		goto L40
	}
L33:
	;
	v87 = v74
	goto L35
L34:
	;
	v87 = v85
	goto L35
L35:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(4))), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 88, 4)))
	v94 = base.I32_div_u_s(v91, v93)
	if base.Ui32(v94) < base.Ui32(v87) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v96 = v87
	goto L38
L37:
	;
	v96 = v94
	goto L38
L38:
	;
	v100 = v71 + int32(2)
	if l3&int32(-2) != v100 {
		v71 = v100
		v73 = v73 + int32(8)
		v74 = v96
		goto L31
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	v105 = v100
	v108 = v96
	goto L30
L41:
	;
	v124 = v108
	goto L43
L42:
	;
	v124 = v122
	goto L43
L43:
	;
	v129 = v124
	goto L24
L44:
	;
	v144 = base.I32_wrap_i64(v138)
	goto L11
L45:
	;
	goto L8
}
func F__ZN19sequence_definition5writeEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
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
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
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
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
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
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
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
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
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
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	if l2 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = l1 + int32(264)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
		v20 = int32(base.Ui32(v14+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
		if v20 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
			base.MemoryFill(m, v21, int32(0), v20)
		} else {
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = v26 | int64(1)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32 | int64(128)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v41 = v36
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = v37 + int32(312)
		v41 = v37
	}
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	v44 = v41 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v44
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 120, 4)))
	m.T0[v51].(func(*base.Module, int32, int32))(m, v48, int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		return int32(0)
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 576, 4)))
		if v57 != 0 {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 288, 4)))
			base.MemoryCopy(m, v58, v59, v57)
		} else {
		}
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 72, 4)))
		v67 = m.T0[v66].(func(*base.Module, int32, int64, int32) int32)(m, v62, v63, v64)
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return int32(0)
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
			v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4)))
			v75 = m.T0[v74].(func(*base.Module, int32, int64, int32) int32)(m, v70, v71, v72)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				return int32(0)
			} else {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
				v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 72, 4)))
				v83 = m.T0[v82].(func(*base.Module, int32, int64, int32) int32)(m, v78, v79, v80)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
					v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
					v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 72, 4)))
					v91 = m.T0[v90].(func(*base.Module, int32, int64, int32) int32)(m, v86, v87, v88)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
						v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 4)))
						v99 = m.T0[v98].(func(*base.Module, int32, int64, int32) int32)(m, v94, v95, int32(0))
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							return int32(0)
						} else {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
							v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 72, 4)))
							v107 = m.T0[v106].(func(*base.Module, int32, int64, int32) int32)(m, v102, v103, int32(0))
							mBase = m.M
							v108 = m.ExcPending
							if v108 != 0 {
								return int32(0)
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 4)))
								v111 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 72, 4)))
								v115 = m.T0[v114].(func(*base.Module, int32, int64, int32) int32)(m, v110, v111, int32(0))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
									v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 72, 4)))
									v123 = m.T0[v122].(func(*base.Module, int32, int64, int32) int32)(m, v118, v119, int32(1))
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return int32(0)
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
										v127 = F__ZN7handler12ha_write_rowEPKh(m, v125, v126)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											if v127 != 0 {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
												m.T0[v132].(func(*base.Module, int32, int32, int32))(m, v129, v127, int32(0))
												mBase = m.M
												v134 = m.ExcPending
												if v134 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v46
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = v8
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 120, 4)))
													m.T0[v142].(func(*base.Module, int32, int32))(m, v139, int32(0))
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														return int32(0)
													} else {
														return v127
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v42
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v46
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = v8
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 120, 4)))
												m.T0[v142].(func(*base.Module, int32, int32))(m, v139, int32(0))
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													return int32(0)
												} else {
													return v127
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
