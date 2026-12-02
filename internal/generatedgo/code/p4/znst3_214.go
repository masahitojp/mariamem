package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__num_put_base12__format_intEPcPKcbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	if l3&int32(2048) == int32(0) {
		v22 = l0
	} else {
		if l2 == int32(0) {
			v22 = l0
		} else {
			v13 = l3 & int32(74)
			if v13 == int32(8) {
				v22 = l0
			} else {
				if v13 == int32(64) {
					v22 = l0
				} else {
					v18 = int32(43)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v18)
					v22 = l0 + int32(1)
				}
			}
		}
	}
	if l3&int32(512) != 0 {
		v26 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
		v30 = v22 + int32(1)
	} else {
		v30 = v22
	}
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v31 != 0 {
		v34 = v30
		v35 = l1 + int32(1)
		v38 = v31
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v38)
			v40 = int32(1)
			v41 = v34 + v40
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
			if v42 != 0 {
				v34 = v41
				v35 = v35 + v40
				v38 = v42
				continue
			} else {
				break
			}
			break
		}
		v45 = v41
	} else {
		v45 = v30
	}
	v51 = l3 & int32(74)
	if v51 == int32(64) {
		v54 = int32(111)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v54)
		return
	} else {
		if v51 == int32(8) {
			if l3&int32(16384) != 0 {
				v62 = int32(88)
			} else {
				v62 = int32(120)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v62)
			return
		} else {
			if l2 != 0 {
				v66 = int32(100)
			} else {
				v66 = int32(117)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v66)
			return
		}
	}
}
func F__ZNSt3__214__scan_keywordB8ne200100IPcPNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SC_SB_SB_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v344 int32
	_ = v344
	var v353 int32
	_ = v353
	var v354 int64
	_ = v354
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	v7 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(112)
	m.G0 = v22
	goto L1
L1:
	;
	v26 = base.I32_div_s(l3-l2, int32(12))
	if base.Ui32(v26) < base.Ui32(int32(101)) {
		v34 = v22
		v35 = v7
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v353 = int32(m.ExcTag)
	v354 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	if v344 != 0 {
		goto L79
	} else {
		goto L80
	}
L4:
	;
	v36 = base.B2i32(l2 == l3)
	if v36 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v29 = F___wrap_malloc(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v344 = v7
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v29 != 0 {
		v34 = v29
		v35 = v29
		goto L4
	} else {
		goto L7
	}
L7:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v344 = int32(0)
		goto L3
	} else {
		goto L8
	}
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v45 = l2
	v46 = v34
	v50 = v26
	v51 = v7
	goto L12
L10:
	;
	v91 = v7
	v92 = v7
	goto L11
L11:
	;
	v110 = v91
	v111 = v92
	v115 = v7
	goto L21
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(4))), 0, 4)))
	v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(11))), 0, 1))))
	if v65 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v91 = v74
	v92 = v73
	goto L11
L14:
	;
	v68 = v62
	goto L16
L15:
	;
	v68 = v65
	goto L16
L16:
	;
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v69 = int32(1)
	goto L19
L18:
	;
	v69 = int32(2)
	goto L19
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v69)
	v72 = base.B2i32(v68 == int32(0))
	v73 = v51 + v72
	v74 = v50 - v72
	v78 = v45 + int32(12)
	if v78 != l3 {
		v45 = v78
		v46 = v46 + int32(1)
		v50 = v74
		v51 = v73
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v119 = base.B2i32(v118 == l1)
	if v110 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v121 = v119
	goto L25
L24:
	;
	v121 = int32(1)
	goto L25
L25:
	;
	if v121 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v118 == l1 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int32) int32)(m, l4, v213)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		v344 = v35
		goto L3
	} else {
		goto L47
	}
L29:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v122 | int32(2)
	goto L31
L30:
	;
	goto L31
L31:
	;
	if v36 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v35 != 0 {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	v130 = l2
	v137 = v34
	goto L36
L34:
	;
	v157 = l2
	goto L35
L35:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v174 | int32(4)
	v180 = v157
	goto L32
L36:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v147 == int32(2) {
		v180 = v130
		goto L32
	} else {
		goto L38
	}
L37:
	;
	v157 = v153
	goto L35
L38:
	;
	v153 = v130 + int32(12)
	if v153 != l3 {
		v130 = v153
		v137 = v137 + int32(1)
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	if v35 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	m.G0 = v22 + int32(112)
	return v180
L43:
	;
	goto L42
L44:
	;
	F_dlfree(m, v35)
	mBase = m.M
	goto L43
L45:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v200 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v204 = F_malloc_usable_size(m, v35)
	mBase = m.M
	v207 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v204))
	goto L44
L47:
	;
	v219 = v115 + int32(1)
	v227 = l2
	v228 = v34
	v232 = v110
	v233 = v111
	v238 = int32(0)
	goto L48
L48:
	;
	if l3 == v227 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v238 == int32(0) {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v293 != int32(1) {
		v327 = v232
		v328 = v233
		v329 = v238
		goto L65
	} else {
		goto L66
	}
L53:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v243 + int32(1)
	if base.Ui32(v232+v233) < base.Ui32(int32(2)) {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L54
	}
L54:
	;
	if l2 == l3 {
		v110 = v232
		v111 = v233
		v115 = v219
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v256 = v34
	v257 = l2
	v262 = v233
	goto L56
L56:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	if v269 != int32(2) {
		v287 = v262
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v110 = v232
	v111 = v287
	v115 = v219
	goto L21
L58:
	;
	v291 = v257 + int32(12)
	if v291 != l3 {
		v256 = v256 + int32(1)
		v257 = v291
		v262 = v287
		goto L56
	} else {
		goto L64
	}
L59:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(4))), 0, 4)))
	v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(11))), 0, 1))))
	if v277 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v280 = v274
	goto L62
L61:
	;
	v280 = v277
	goto L62
L62:
	;
	if v280 == v219 {
		v287 = v262
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v282)
	v287 = v262 - int32(1)
	goto L58
L64:
	;
	goto L57
L65:
	;
	v227 = v227 + int32(12)
	v228 = v228 + int32(1)
	v232 = v327
	v233 = v328
	v238 = v329
	goto L48
L66:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v297 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v327 = v232 - int32(1)
	v328 = v322
	v329 = v323
	goto L65
L68:
	;
	v300 = v296
	goto L70
L69:
	;
	v300 = v227
	goto L70
L70:
	;
	v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+v115)), 0, 1))))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 12, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32, int32) int32)(m, l4, v302)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		v344 = v35
		goto L3
	} else {
		goto L71
	}
L71:
	;
	if v305 == v216 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v308 = int32(1)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v310 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 11, 1))))
	if v310 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v319)
	v322 = v233
	v323 = v238
	goto L67
L75:
	;
	v313 = v309
	goto L77
L76:
	;
	v313 = v310
	goto L77
L77:
	;
	if v313 != v219 {
		v327 = v232
		v328 = v233
		v329 = v308
		goto L65
	} else {
		goto L78
	}
L78:
	;
	v315 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v315)
	v322 = v233 + int32(1)
	v323 = v308
	goto L67
L79:
	;
	if v344 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	goto L81
L81:
	;
	{
		m.ExcTag = uint32(v353)
		m.ExcVals[0] = uint64(v354)
		m.ExcPending = 1
	}
	goto L86
L82:
	;
	goto L81
L83:
	;
	F_dlfree(m, v344)
	mBase = m.M
	goto L82
L84:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v360 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v364 = F_malloc_usable_size(m, v344)
	mBase = m.M
	v367 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v364))
	goto L83
L86:
	;
	return int32(0)
}
