package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30create_json_schema_multiple_ofP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v24 int32
	_ = v24
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(40))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = int64(0)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16747244)
		} else {
		}
		return v7
	}
}
func F__ZL30get_next_field_for_derived_keyPh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	if v13 != int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8-int32(36))), 0, 4)))
	v21 = v18 + int32(1)
	goto L6
L5:
	;
	v21 = v2
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v26 = v8
	goto L7
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16))), 0, 4)))
	if v34 != v23 {
		v45 = v26
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v48 == v23 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	goto L8
L10:
	;
	v37 = v26 + int32(20)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v38 != v22 {
		v45 = v26
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v21
	v42 = v26 + int32(56)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v43 == v24 {
		v26 = v42
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v45 = v42
	goto L9
L13:
	;
	v50 = v45
	goto L15
L14:
	;
	v50 = int32(0)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
	return v22
}
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	v7 = m.G0
	v9 = v7 - int32(176)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = l0
	v14 = F__Z22os_file_get_last_errorbb(m, int32(0), l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v14
	v19 = int32(1)
	goto L7
L3:
	;
	m.G0 = v9 + int32(176)
	return v250
L4:
	;
	v245 = int32(0)
	if l2 == v245 {
		v250 = v245
		goto L3
	} else {
		goto L70
	}
L5:
	;
	F__ZN2ib5errorD2Ev(m, v183)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L1
	} else {
		goto L69
	}
L6:
	;
	v250 = int32(0)
	goto L3
L7:
	;
	switch v14 - int32(71) {
	case 0:
		goto L13
	case 1:
		goto L14
	case 2, 3, 10:
		goto L6
	case 4, 8:
		v250 = v19
		goto L3
	case 5:
		goto L12
	default:
		goto L10
	case 7, 9:
		goto L11
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L1
	} else {
		goto L68
	}
L10:
	;
	if l2 != 0 {
		goto L49
	} else {
		goto L50
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(100000000)
	v129 = int32(16)
	v135 = m.G0
	v137 = v135 - v129
	m.G0 = v137
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v129)), 0, 8)))
	if v139 <= int64(0) {
		goto L40
	} else {
		goto L41
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(10000000000)
	v82 = int32(16)
	v88 = m.G0
	v90 = v88 - v82
	m.G0 = v90
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v82)), 0, 8)))
	if v92 <= int64(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	if l3 != 0 {
		goto L6
	} else {
		goto L27
	}
L14:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616700, 0, 1))))
	if v24 != 0 {
		v250 = int32(0)
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if l0 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v26 = v9 + int32(16)
	base.MemoryFill(m, v26, int32(0), int32(140))
	v32 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v26)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v55 = v9 + int32(16)
	base.MemoryFill(m, v55, int32(0), int32(140))
	v61 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v55)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L24
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8910422)
	v38 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v32, v9+int32(172))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v42 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v38, v9+int32(168))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8911146)
	v48 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v42, v9+int32(172))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	F__ZN2ib5errorD2Ev(m, v32)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8850924)
	v67 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v61, v9+int32(172))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L25
	}
L25:
	;
	F__ZN2ib5errorD2Ev(m, v61)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v73 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616700, 0, 1))) = uint8(v73)
	v250 = int32(0)
	goto L3
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8662521), v9)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v250 = int32(0)
	goto L3
L29:
	;
	v250 = v19
	goto L3
L30:
	;
	m.G0 = v90 + int32(16)
	goto L29
L31:
	;
	v96 = base.I64_div_u_s(v92, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v96
	v100 = v96*int64(3294967296) + v92
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = uint32(v100)
	v102 = m.G1
	goto L32
L32:
	;
	v108 = F_clock_nanosleep(m, v90)
	mBase = m.M
	if v108 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L30
L34:
	;
	v109 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v108
	v113 = int32(-1)
	goto L36
L35:
	;
	v113 = int32(0)
	goto L36
L36:
	;
	if v113 != int32(-1) {
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v116 == int32(27) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	v250 = v19
	goto L3
L40:
	;
	m.G0 = v137 + int32(16)
	goto L39
L41:
	;
	v143 = base.I64_div_u_s(v139, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v143
	v147 = v143*int64(3294967296) + v139
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4))) = uint32(v147)
	v149 = m.G1
	goto L42
L42:
	;
	v155 = F_clock_nanosleep(m, v137)
	mBase = m.M
	if v155 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L40
L44:
	;
	v156 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v155
	v160 = int32(-1)
	goto L46
L45:
	;
	v160 = int32(0)
	goto L46
L46:
	;
	if v160 != int32(-1) {
		goto L40
	} else {
		goto L47
	}
L47:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v163 == int32(27) {
		goto L42
	} else {
		goto L48
	}
L48:
	;
	goto L43
L49:
	;
	v175 = int32(0)
	goto L51
L50:
	;
	v175 = l3
	goto L51
L51:
	;
	if v175 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	v177 = v9 + int32(16)
	base.MemoryFill(m, v177, int32(0), int32(140))
	v183 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v177)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L9
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8921943)
	v189 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v183, v9+int32(172))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L54
	}
L54:
	;
	if l0 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v192 = l0
	goto L57
L56:
	;
	v192 = int32(8874081)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v192
	v196 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v189, v9+int32(12))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L9
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8911144)
	v202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v196, v9+int32(172))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L9
	} else {
		goto L59
	}
L59:
	;
	v206 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v202, v9+int32(164))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L9
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8917978)
	v212 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v206, v9+int32(172))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L9
	} else {
		goto L61
	}
L61:
	;
	v216 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v212, v9+int32(160))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L9
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8861934)
	v222 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v216, v9+int32(172))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L9
	} else {
		goto L63
	}
L63:
	;
	if l2 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v226 = int32(8555909)
	goto L66
L65:
	;
	v226 = int32(8951523)
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v226
	v230 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v222, v9+int32(172))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	goto L5
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	goto L4
L70:
	;
	F_abort(m)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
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
	var v41 int64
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
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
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
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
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
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int64
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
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
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int64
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
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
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
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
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
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 324, 4)))
	m.T0[v20].(func(*base.Module, int32, int32, int32))(m, l3, v13+int32(48), l4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, int32(8609833), int32(3), v16)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 8)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int64, int32) int32)(m, v32, v33, int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4)))
	v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int64, int32) int32)(m, v40, v41, int32(1))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int64, int32) int32)(m, v48, v49, int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8)))
	if v56 == int64(0) {
		v77 = v55
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 64, 4)))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int64, int32) int32)(m, v80, v81, int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L11
	}
L8:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int64, int32) int32)(m, v59, v56, int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	if v67 == int32(0) {
		v77 = v65
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 102, 1))))
	v74 = v70 & (v71 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v77 = v76
	goto L7
L11:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 68, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 8)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 72, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int64, int32) int32)(m, v88, v89, int32(1))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8)))
	if v95 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	if v128 == int64(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	m.T0[v103].(func(*base.Module, int32, int32, int32))(m, v98, v13+int32(12), base.I32_wrap_i64(v95))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 72, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32, int32) int32)(m, v107, v13+int32(12), int32(6))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 72, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
	if v117 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 102, 1))))
	v124 = v120 & (v121 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v124)
	goto L13
L18:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 8)))
	if v161 == int64(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	m.T0[v136].(func(*base.Module, int32, int32, int32))(m, v131, v13+int32(12), base.I32_wrap_i64(v128))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 76, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 80, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32) int32)(m, v140, v13+int32(12), int32(6))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 76, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	if v150 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 102, 1))))
	v157 = v153 & (v154 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v157)
	goto L18
L23:
	;
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 19, 2))))
	if v194&int32(16385) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	m.T0[v169].(func(*base.Module, int32, int32, int32))(m, v164, v13+int32(12), base.I32_wrap_i64(v161))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 80, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 80, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32) int32)(m, v173, v13+int32(12), int32(6))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	if v183 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 102, 1))))
	v190 = v186 & (v187 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v190)
	goto L23
L28:
	;
	if l2 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 84, 4)))
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 72, 4)))
	v205 = m.T0[v204].(func(*base.Module, int32, int64, int32) int32)(m, v200, v201, int32(1))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 84, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4)))
	if v209 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 102, 1))))
	v216 = v212 & (v213 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v216)
	goto L28
L32:
	;
	m.G0 = v13 + int32(144)
	return
L33:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 88, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	if v224 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 92, 4)))
	v238 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 2))))
	if v238 != int64(65535) {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v225 = F_strlen(m, v224)
	mBase = m.M
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 48, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32, int32, int32, int32) int32)(m, v223, v224, v225, v16)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 48, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int32, int32, int32) int32)(m, v223, int32(8951523), int32(0), v16)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L1
	} else {
		goto L39
	}
L38:
	;
	goto L34
L39:
	;
	goto L34
L40:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 96, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	if v254 == int32(0) {
		goto L32
	} else {
		goto L46
	}
L41:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 4)))
	v244 = m.T0[v243].(func(*base.Module, int32, int64, int32) int32)(m, v237, v238, int32(1))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 48, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32, int32, int32, int32) int32)(m, v237, int32(8449316), int32(7), v16)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L1
	} else {
		goto L45
	}
L44:
	;
	goto L40
L45:
	;
	goto L40
L46:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 102, 1))))
	v261 = v257 & (v258 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v261)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 96, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 4)))
	if v265 == int32(0) {
		goto L32
	} else {
		goto L47
	}
L47:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 102, 1))))
	v270 = v268 | v269
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))) = uint8(v270)
	goto L32
}
func F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v257 int64
	_ = v257
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v525 int64
	_ = v525
	var v527 int64
	_ = v527
	var v530 int64
	_ = v530
	var v540 int32
	_ = v540
	var v553 int32
	_ = v553
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v622 int32
	_ = v622
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v653 int32
	_ = v653
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v724 int32
	_ = v724
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v750 int64
	_ = v750
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v831 int32
	_ = v831
	var v844 int32
	_ = v844
	var v857 int32
	_ = v857
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v913 int32
	_ = v913
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v975 int32
	_ = v975
	var v976 int64
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1060 int32
	_ = v1060
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1105 int32
	_ = v1105
	var v1107 int64
	_ = v1107
	var v1109 int64
	_ = v1109
	var v1112 int64
	_ = v1112
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1198 int32
	_ = v1198
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	v4 = int32(0)
	v24 = m.G0
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
	if v26 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l1 == v26 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = l0
	v31 = l1
	v32 = l2
	v40 = v24
	v42 = v4
	v44 = v4
	v45 = v4
	goto L4
L4:
	;
	goto L6
L5:
	;
	goto L296
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(66))), 0, 8)))
	v57 = int64(56)
	v59 = int64(65280)
	v61 = int64(40)
	v64 = int64(16711680)
	v66 = int64(24)
	v68 = int64(4278190080)
	v70 = int64(8)
	v91 = v56<<(uint(v57)%64) | v56&v59<<(uint(v61)%64) | (v56&v64<<(uint(v66)%64) | v56&v68<<(uint(v70)%64)) | (int64(base.Ui64(v56)>>(uint(v70)%64))&v68 | int64(base.Ui64(v56)>>(uint(v66)%64))&v64 | (int64(base.Ui64(v56)>>(uint(v61)%64))&v59 | int64(base.Ui64(v56)>>(uint(v57)%64))))
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4))))
	v94 = base.I64_rem_u_s(v91, v93)
	v99 = base.I32_wrap_i64(v94)<<(uint(int32(7))%32) + int32(18671552)
	goto L12
L7:
	;
	if v120 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	goto L7
L10:
	;
	v120 = v118
	goto L9
L11:
	;
	v118 = int32(10)
	goto L10
L12:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	switch v106&int32(2147483647) - int32(2147483646) {
	case 0:
		v118 = int32(6)
		goto L10
	case 1:
		goto L11
	default:
		goto L14
	}
L13:
	;
	v120 = int32(0)
	goto L9
L14:
	;
	v114 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v106, v106+int32(1))
	if v114 != v106 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v99)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v127 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(216), 4)))))
	if v127 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	return
L20:
	;
	goto L18
L21:
	;
	goto L5
L22:
	;
	goto L27
L23:
	;
	v1198 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1174, int32(216), 4)))))
	if v1198 == int32(0) {
		goto L1
	} else {
		goto L294
	}
L24:
	;
	goto L278
L25:
	;
	v1095 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(216), 4))), uint32(v1095))
	v1100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v1100&int32(32) == v1095 {
		goto L24
	} else {
		goto L276
	}
L26:
	;
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
	if v1090 != int32(1) {
		goto L25
	} else {
		goto L274
	}
L27:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
	if v130 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		goto L19
	} else {
		goto L273
	}
L30:
	;
	v272 = v268 & int32(2147483647)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v274 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 42, 1))))
	if v274 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L31:
	;
	v266 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(208), 4)))))
	v268 = v266
	goto L30
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667409), int32(8706280), int32(1339))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L29
	} else {
		goto L102
	}
L33:
	;
	goto L71
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	if v31 != 0 {
		goto L21
	} else {
		goto L53
	}
L37:
	;
	goto L41
L40:
	;
	goto L33
L41:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v144 = int32(1)
	v148 = v143 & int32(2147483647)
	if v148 != v144 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v155 != 0 {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	v151 = v143 - v144
	goto L45
L44:
	;
	v151 = int32(0)
	goto L45
L45:
	;
	if v148 != int32(2147483647) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v155 = v151
	goto L48
L47:
	;
	v155 = int32(0)
	goto L48
L48:
	;
	v157 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v143, v155)
	if v157 != v143 {
		goto L41
	} else {
		goto L49
	}
L49:
	;
	goto L42
L50:
	;
	goto L40
L51:
	;
	v159 = int32(0)
	if base.B2i32(v142 == v159)&base.B2i32(v159 <= v143) != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v148)
	mBase = m.M
	goto L50
L53:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	if v91 != v168 {
		goto L32
	} else {
		goto L54
	}
L54:
	;
	v171 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(208), 4)))))
	goto L55
L55:
	;
	goto L59
L58:
	;
	v268 = v171
	goto L30
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v183 = int32(1)
	v187 = v182 & int32(2147483647)
	if v187 != v183 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v194 != 0 {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	v190 = v182 - v183
	goto L63
L62:
	;
	v190 = int32(0)
	goto L63
L63:
	;
	if v187 != int32(2147483647) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v194 = v190
	goto L66
L65:
	;
	v194 = int32(0)
	goto L66
L66:
	;
	v196 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v182, v194)
	if v196 != v182 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	goto L60
L68:
	;
	goto L58
L69:
	;
	v198 = int32(0)
	if base.B2i32(v181 == v198)&base.B2i32(v198 <= v182) != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v187)
	mBase = m.M
	goto L68
L71:
	;
	v208 = int32(0)
	v212 = base.AtomicRmwCmpxchg32(m, v99, v208, v208, int32(2147483647))
	goto L75
L72:
	;
	if v212 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	goto L72
L75:
	;
	goto L77
L77:
	;
	goto L74
L78:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v99)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L29
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v220 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(216), 4)))))
	if v220 != v127 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L80
L82:
	;
	goto L85
L83:
	;
	goto L84
L84:
	;
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	if v91 == v257 {
		goto L31
	} else {
		goto L101
	}
L85:
	;
	goto L89
L88:
	;
	v1174 = v30
	v1175 = v31
	v1176 = v32
	v1184 = v40
	v1186 = v42
	v1188 = v44
	v1189 = v45
	goto L23
L89:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v233 = int32(1)
	v237 = v232 & int32(2147483647)
	if v237 != v233 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v244 != 0 {
		goto L98
	} else {
		goto L99
	}
L91:
	;
	v240 = v232 - v233
	goto L93
L92:
	;
	v240 = int32(0)
	goto L93
L93:
	;
	if v237 != int32(2147483647) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v244 = v240
	goto L96
L95:
	;
	v244 = int32(0)
	goto L96
L96:
	;
	v246 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v232, v244)
	if v246 != v232 {
		goto L89
	} else {
		goto L97
	}
L97:
	;
	goto L90
L98:
	;
	goto L88
L99:
	;
	v248 = int32(0)
	if base.B2i32(v231 == v248)&base.B2i32(v248 <= v232) != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v237)
	mBase = m.M
	goto L98
L101:
	;
	goto L32
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v421 = v417
	v423 = v412
	v425 = base.B2i32(v130 == int32(1))
	v430 = v414
	v432 = v415
	v433 = v416
	goto L134
L104:
	;
	v412 = v406
	v414 = v408
	v415 = v44
	v416 = v45
	v417 = int32(2)
	goto L103
L105:
	;
	v402 = int32(0)
	v406 = v402
	v408 = v402
	goto L104
L106:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 97, 2))))
	if v277 == int32(0) {
		goto L105
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 99, 2))))
	v343 = int32(8)
	v349 = (v342<<(uint(v343)%32) | int32(base.Ui32(v342)>>(uint(v343)%32))) & int32(65535)
	if base.Ui32(v349) < base.Ui32(int32(116)) {
		goto L121
	} else {
		goto L122
	}
L109:
	;
	v280 = int32(0)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v285 = v283 - int32(1)
	v286 = int32(8)
	v296 = v285 & (v273 + (v277<<(uint(v286)%32)|int32(base.Ui32(v277)>>(uint(v286)%32)))&int32(65535) + int32(99))
	if base.Ui32(v296) < base.Ui32(int32(112)) {
		v406 = v280
		v408 = v280
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(40))), 0, 2))))
	v302 = int32(8)
	v308 = (v301<<(uint(v302)%32) | int32(base.Ui32(v301)>>(uint(v302)%32))) & int32(65535)
	if base.Ui32(v308) < base.Ui32(v296) {
		goto L105
	} else {
		goto L111
	}
L111:
	;
	v310 = v296 + v273
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310-int32(5))), 0, 1))))
	if v313&int32(16) != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310-int32(2))), 0, 2))))
	if v318 == int32(0) {
		goto L105
	} else {
		goto L115
	}
L113:
	;
	v339 = v310
	v340 = int32(0)
	goto L114
L114:
	;
	v412 = v339
	v414 = v42
	v415 = v44
	v416 = v340
	v417 = int32(0)
	goto L103
L115:
	;
	v321 = int32(8)
	v329 = v285 & (v310 + (v318<<(uint(v321)%32)|int32(base.Ui32(v318)>>(uint(v321)%32)))&int32(65535))
	if base.Ui32(v329) < base.Ui32(int32(112)) {
		goto L105
	} else {
		goto L116
	}
L116:
	;
	if base.Ui32(v329) <= base.Ui32(v308) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v335 = v329 + v273
	goto L119
L118:
	;
	v335 = int32(0)
	goto L119
L119:
	;
	v339 = v335
	v340 = int32(0)
	goto L114
L120:
	;
	v412 = v395
	v414 = v42
	v415 = v396
	v416 = v45
	v417 = int32(1)
	goto L103
L121:
	;
	v352 = int32(0)
	v395 = v352
	v396 = v352
	goto L120
L122:
	;
	goto L123
L123:
	;
	v354 = int32(0)
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(40))), 0, 2))))
	v358 = int32(8)
	v364 = (v357<<(uint(v358)%32) | int32(base.Ui32(v357)>>(uint(v358)%32))) & int32(65535)
	if base.Ui32(v364) < base.Ui32(v349) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v395 = int32(0)
	v396 = v354
	goto L120
L125:
	;
	goto L126
L126:
	;
	v367 = v349 + v273
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(6))), 0, 1))))
	if v370&int32(16) == int32(0) {
		v395 = v367
		v396 = v354
		goto L120
	} else {
		goto L127
	}
L127:
	;
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(2))), 0, 2))))
	v378 = int32(8)
	v384 = (v377<<(uint(v378)%32) | int32(base.Ui32(v377)>>(uint(v378)%32))) & int32(65535)
	if base.Ui32(v384) <= base.Ui32(v364) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v388 = v273 + v384
	goto L130
L129:
	;
	v388 = int32(0)
	goto L130
L130:
	;
	if base.Ui32(int32(116)) <= base.Ui32(v384) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v392 = v388
	goto L133
L132:
	;
	v392 = int32(0)
	goto L133
L133:
	;
	v395 = v392
	v396 = v354
	goto L120
L134:
	;
	switch v421 {
	case 0:
		goto L145
	case 1:
		goto L144
	default:
		goto L143
	}
L135:
	;
	v1055 = base.AtomicRmwSub32(m, v127, int32(76), int32(1))
	switch v1055 {
	case 0:
		goto L271
	case 1:
		goto L26
	default:
		goto L25
	}
L136:
	;
	goto L135
L137:
	;
	v421 = int32(1)
	v423 = v1008
	v425 = v957
	v430 = v1048
	v432 = v1049
	goto L134
L138:
	;
	v421 = int32(0)
	v423 = v932
	v425 = v872
	v430 = v1045
	v433 = v1046
	goto L134
L139:
	;
	v421 = int32(2)
	v423 = v1026
	v425 = v1028
	v430 = v1033
	v432 = v1035
	v433 = v1036
	goto L134
L140:
	;
	v975 = v32 + v964<<(uint(int32(2))%32)
	v976 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	v977 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v423, v976, v272)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L29
	} else {
		goto L259
	}
L141:
	;
	if v423 == v273+int32(116) {
		goto L136
	} else {
		goto L258
	}
L142:
	;
	v890 = v32 + v880<<(uint(int32(2))%32)
	v891 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v423, v127, v272)
	mBase = m.M
	v892 = m.ExcPending
	if v892 != 0 {
		goto L29
	} else {
		goto L244
	}
L143:
	;
	if v425&int32(1) != 0 {
		goto L154
	} else {
		goto L155
	}
L144:
	;
	if v423 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L145:
	;
	if v423 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v1026 = v423
	v1028 = v425
	v1033 = v433
	v1035 = v432
	v1036 = v433
	goto L139
L147:
	;
	goto L148
L148:
	;
	if v423 == v273+int32(112) {
		v1026 = v423
		v1028 = v425
		v1033 = v433
		v1035 = v432
		v1036 = v433
		goto L139
	} else {
		goto L149
	}
L149:
	;
	v872 = v425
	v877 = v433
	v880 = v433
	goto L142
L150:
	;
	v1026 = v423
	v1028 = v425
	v1033 = v432
	v1035 = v432
	v1036 = v433
	goto L139
L151:
	;
	goto L152
L152:
	;
	if v423 == v273+int32(116) {
		v1026 = v423
		v1028 = v425
		v1033 = v432
		v1035 = v432
		v1036 = v433
		goto L139
	} else {
		goto L153
	}
L153:
	;
	v957 = v425
	v962 = v432
	v964 = v432
	goto L140
L154:
	;
	v517 = int32(0)
	v518 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v518&int32(128) == v517 {
		goto L189
	} else {
		goto L190
	}
L155:
	;
	goto L156
L156:
	;
	v454 = int32(0)
	v458 = base.AtomicRmwCmpxchg32(m, v99, v454, v454, int32(2147483647))
	goto L160
L157:
	;
	if v458 != 0 {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	goto L157
L160:
	;
	goto L162
L162:
	;
	goto L159
L163:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v99)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L29
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v466 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(216), 4)))))
	if v466 == int32(0) {
		goto L24
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	v470 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(216), 4)))))
	if v127 != v470 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8421108), int32(8706280), int32(1407))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L29
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v478 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(208), 4)))))
	if v478 == v268 {
		goto L154
	} else {
		goto L172
	}
L171:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L172:
	;
	goto L173
L173:
	;
	goto L177
L176:
	;
	v1174 = v30
	v1175 = v31
	v1176 = v32
	v1184 = v40
	v1186 = v430
	v1188 = v432
	v1189 = v433
	goto L23
L177:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v491 = int32(1)
	v495 = v490 & int32(2147483647)
	if v495 != v491 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	if v502 != 0 {
		goto L186
	} else {
		goto L187
	}
L179:
	;
	v498 = v490 - v491
	goto L181
L180:
	;
	v498 = int32(0)
	goto L181
L181:
	;
	if v495 != int32(2147483647) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v502 = v498
	goto L184
L183:
	;
	v502 = int32(0)
	goto L184
L184:
	;
	v504 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v490, v502)
	if v504 != v490 {
		goto L177
	} else {
		goto L185
	}
L185:
	;
	goto L178
L186:
	;
	goto L176
L187:
	;
	v506 = int32(0)
	if base.B2i32(v489 == v506)&base.B2i32(v506 <= v490) != 0 {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v495)
	mBase = m.M
	goto L186
L189:
	;
	if v430 == int32(0) {
		v844 = v430
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v523 = int32(27564520)
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564520, 0, 8)))
	v527 = v525 + base.I64_extend_i32_u(v430)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564520, 0, 8))) = v527
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564528, 0, 8)))
	if v527 <= v530 {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564528, 0, 8))) = v527
	goto L189
L192:
	;
	if v423 == int32(0) {
		goto L136
	} else {
		goto L241
	}
L193:
	;
	v540 = v99 + int32(40)
	v553 = v430
	goto L194
L194:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v566 = v553 - int32(1)
	v567 = int32(2)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v566<<(uint(v567)%32))), 0, 4)))
	v572 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v99, int32(32), 4)))))
	v573 = base.I32_rem_u_s(v570, v572)
	v578 = base.I32_div_u_s(v573, int32(15))
	v583 = v564 + v573<<(uint(v567)%32) + v578<<(uint(v567)%32) + int32(4)
	goto L196
L196:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	if v607 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 72, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 168, 4)))
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 10, 2))))
	v704 = v700 + v701 - int32(12)
	if v704 != v653 {
		goto L212
	} else {
		goto L213
	}
L199:
	;
	if v566 != 0 {
		v553 = v566
		goto L194
	} else {
		goto L211
	}
L200:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	if base.Ui32(v612^v273) < base.Ui32(v611) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v653 = v607
	v669 = v583
	goto L203
L202:
	;
	v622 = v607
	goto L204
L203:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v670
	goto L208
L204:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 4, 4)))
	if v638 == int32(0) {
		goto L199
	} else {
		goto L206
	}
L205:
	;
	v653 = v638
	v669 = v622 + int32(4)
	goto L203
L206:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 8, 4)))
	if base.Ui32(v611) <= base.Ui32(v641^v273) {
		v622 = v638
		goto L204
	} else {
		goto L207
	}
L207:
	;
	goto L205
L208:
	;
	v672 = F___pthread_mutex_lock(m, v540)
	mBase = m.M
	goto L198
L211:
	;
	v844 = v566
	goto L192
L212:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	v709 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v99, int32(32), 4)))))
	v710 = base.I32_rem_u_s(v707, v709)
	v711 = int32(2)
	v715 = base.I32_div_u_s(v710, int32(15))
	v724 = v706 + v710<<(uint(v711)%32) + v715<<(uint(v711)%32) + int32(4)
	goto L215
L213:
	;
	v758 = v699
	v759 = v701
	goto L214
L214:
	;
	v779 = v759 - int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 10, 2))) = uint16(v779)
	v781 = int32(0)
	if v779&int32(65535) == v781 {
		goto L218
	} else {
		goto L219
	}
L215:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	if v744 != v704 {
		v724 = v744 + int32(4)
		goto L215
	} else {
		goto L217
	}
L216:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 8, 4))) = v748
	v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 8))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v653
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 72, 4)))
	v754 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 10, 2))))
	v758 = v753
	v759 = v754
	goto L214
L217:
	;
	goto L216
L218:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 4)))
	if v786 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	v821 = v781
	goto L220
L220:
	;
	goto L236
L221:
	;
	goto L224
L222:
	;
	goto L223
L223:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 76, 4)))
	v801 = v758 + v800
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 4)))
	if v802 != 0 {
		goto L230
	} else {
		goto L231
	}
L224:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	m.ExcPending = 0
	m.G0 = v40
	F__ZSt9terminatev(m)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L29
	} else {
		goto L228
	}
L227:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L228:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L229:
	;
	if v808 != 0 {
		goto L233
	} else {
		goto L234
	}
L230:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+v800)), 0, 4))) = v804
	v808 = v804
	goto L229
L231:
	;
	goto L232
L232:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 72, 4))) = v806
	v808 = v806
	goto L229
L233:
	;
	v810 = v808 + v800
	goto L235
L234:
	;
	v810 = v99 - int32(-64)
	goto L235
L235:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 4, 4))) = v811
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 8))) = int64(0)
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 4))) = v815 - int32(1)
	v820 = base.AtomicRmwXchg32(m, v99, int32(80), v758)
	v821 = v820
	goto L220
L236:
	;
	v824 = F___pthread_mutex_unlock(m, v540)
	mBase = m.M
	goto L237
L237:
	;
	if v821 == int32(0) {
		goto L196
	} else {
		goto L239
	}
L239:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v821)
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L29
	} else {
		goto L240
	}
L240:
	;
	goto L196
L241:
	;
	v857 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 42, 1))))
	if int32(0) <= v857 {
		goto L141
	} else {
		goto L242
	}
L242:
	;
	if v423 == v273+int32(112) {
		goto L136
	} else {
		goto L243
	}
L243:
	;
	v872 = int32(1)
	v877 = v844
	v880 = int32(0)
	goto L142
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4))) = v891
	v894 = int32(0)
	v897 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423-int32(2))), 0, 2))))
	if v897 == v894 {
		v932 = v894
		goto L245
	} else {
		goto L246
	}
L245:
	;
	if v880 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L246:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v905 = int32(8)
	v913 = (v902 - int32(1)) & (v423 + (v897<<(uint(v905)%32)|int32(base.Ui32(v897)>>(uint(v905)%32)))&int32(65535))
	if base.Ui32(v913) < base.Ui32(int32(112)) {
		v932 = int32(0)
		goto L245
	} else {
		goto L247
	}
L247:
	;
	v920 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(40))), 0, 2))))
	v921 = int32(8)
	if base.Ui32(v913) <= base.Ui32((v920<<(uint(v921)%32)|int32(base.Ui32(v920)>>(uint(v921)%32)))&int32(65535)) {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v929 = v913 + v273
	goto L250
L249:
	;
	v929 = int32(0)
	goto L250
L250:
	;
	v932 = v929
	goto L245
L251:
	;
	v1045 = v877
	v1046 = int32(1)
	goto L138
L252:
	;
	goto L253
L253:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890-int32(4))), 0, 4)))
	if v938 == v891 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v1045 = v877
	v1046 = v880
	goto L138
L255:
	;
	goto L256
L256:
	;
	v940 = int32(128)
	v942 = v880 + int32(1)
	if v942 != v940 {
		v1045 = v940
		v1046 = v942
		goto L138
	} else {
		goto L257
	}
L257:
	;
	v1026 = v932
	v1028 = v872
	v1033 = v940
	v1035 = v432
	v1036 = v942
	goto L139
L258:
	;
	v957 = int32(1)
	v962 = v844
	v964 = int32(0)
	goto L140
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 4))) = v977
	v983 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423-int32(2))), 0, 2))))
	v984 = int32(8)
	v990 = (v983<<(uint(v984)%32) | int32(base.Ui32(v983)>>(uint(v984)%32))) & int32(65535)
	if base.Ui32(int32(116)) <= base.Ui32(v990) {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v997 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(40))), 0, 2))))
	v998 = int32(8)
	if base.Ui32(v990) <= base.Ui32((v997<<(uint(v998)%32)|int32(base.Ui32(v997)>>(uint(v998)%32)))&int32(65535)) {
		goto L263
	} else {
		goto L264
	}
L261:
	;
	v1008 = int32(0)
	goto L262
L262:
	;
	if v964 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L263:
	;
	v1006 = v990 + v273
	goto L265
L264:
	;
	v1006 = int32(0)
	goto L265
L265:
	;
	v1008 = v1006
	goto L262
L266:
	;
	v1048 = v962
	v1049 = int32(1)
	goto L137
L267:
	;
	goto L268
L268:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975-int32(4))), 0, 4)))
	if v977 == v1014 {
		v1048 = v962
		v1049 = v964
		goto L137
	} else {
		goto L269
	}
L269:
	;
	v1016 = int32(128)
	v1018 = v964 + int32(1)
	if v1018 != v1016 {
		v1048 = v1016
		v1049 = v1018
		goto L137
	} else {
		goto L270
	}
L270:
	;
	v1026 = v1008
	v1028 = v957
	v1033 = v1016
	v1035 = v1018
	v1036 = v433
	goto L139
L271:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706280), int32(1469))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L29
	} else {
		goto L272
	}
L272:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L273:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L274:
	;
	F__Z20btr_search_lazy_freeP12dict_index_t(m, v127)
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L19
	} else {
		goto L275
	}
L275:
	;
	goto L25
L276:
	;
	v1105 = int32(27564328)
	v1107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564328, 0, 8)))
	v1109 = v1107 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564328, 0, 8))) = v1109
	v1112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564336, 0, 8)))
	if v1107 < v1112 {
		goto L24
	} else {
		goto L277
	}
L277:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564336, 0, 8))) = v1109
	goto L24
L278:
	;
	goto L282
L281:
	;
	goto L1
L282:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v1150 = int32(1)
	v1154 = v1149 & int32(2147483647)
	if v1154 != v1150 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if v1161 != 0 {
		goto L291
	} else {
		goto L292
	}
L284:
	;
	v1157 = v1149 - v1150
	goto L286
L285:
	;
	v1157 = int32(0)
	goto L286
L286:
	;
	if v1154 != int32(2147483647) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1161 = v1157
	goto L289
L288:
	;
	v1161 = int32(0)
	goto L289
L289:
	;
	v1163 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v1149, v1161)
	if v1163 != v1149 {
		goto L282
	} else {
		goto L290
	}
L290:
	;
	goto L283
L291:
	;
	goto L281
L292:
	;
	v1165 = int32(0)
	if base.B2i32(v1148 == v1165)&base.B2i32(v1165 <= v1149) != 0 {
		goto L291
	} else {
		goto L293
	}
L293:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v1154)
	mBase = m.M
	goto L291
L294:
	;
	if v1175 != v1198 {
		v30 = v1174
		v31 = v1175
		v32 = v1176
		v40 = v1184
		v42 = v1186
		v44 = v1188
		v45 = v1189
		goto L4
	} else {
		goto L295
	}
L295:
	;
	goto L1
L296:
	;
	goto L300
L297:
	;
	goto L1
L299:
	;
	goto L297
L300:
	;
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v1214 = int32(1)
	v1218 = v1213 & int32(2147483647)
	if v1218 != v1214 {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	if v1225 != 0 {
		goto L309
	} else {
		goto L310
	}
L302:
	;
	v1221 = v1213 - v1214
	goto L304
L303:
	;
	v1221 = int32(0)
	goto L304
L304:
	;
	if v1218 != int32(2147483647) {
		goto L305
	} else {
		goto L306
	}
L305:
	;
	v1225 = v1221
	goto L307
L306:
	;
	v1225 = int32(0)
	goto L307
L307:
	;
	v1227 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v1213, v1225)
	if v1227 != v1213 {
		goto L300
	} else {
		goto L308
	}
L308:
	;
	goto L301
L309:
	;
	goto L299
L310:
	;
	v1229 = int32(0)
	if base.B2i32(v1212 == v1229)&base.B2i32(v1229 <= v1213) != 0 {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v1218)
	mBase = m.M
	goto L309
}
func F__ZL31do_copy_nullable_row_to_notnullPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v7 == int32(0) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			m.T0[v26].(func(*base.Module, int32))(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				return
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
			if v10&v11 == int32(0) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				m.T0[v26].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					return
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v16, int32(1265), int32(0))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v16, int32(1265), int32(0))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZL31get_partition_id_linear_key_subP14partition_infoPj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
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
	var v23 int32
	_ = v23
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v8 = F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 2))))
		v13 = base.I32_wrap_i64(v8)
		v14 = v12 & v13
		v15 = int32(1)
		if base.Ui32(v14) < base.Ui32(v6) {
			v23 = v14
		} else {
			v23 = (int32(base.Ui32(v12+v15)>>(uint(v15)%32)) - v15) & v13
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
		return int32(0)
	}
}
func F__ZL31i_s_sys_foreign_cols_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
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
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int64
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v640 int64
	_ = v640
	var v643 int32
	_ = v643
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v762 int32
	_ = v762
	var v763 int64
	_ = v763
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	v4 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(864)
	m.G0 = v24
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v27 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(864)
	return v774
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v30
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v24+int32(16))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739716, 0, 4)))
	if v42 == int32(0) {
		v774 = v4
		goto L1
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v774 = v4
	goto L1
L7:
	;
	v45 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 792, 8))) = v45
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(776), v47, v47__h)
	base.Simd_p_v128_store(m, v24, int32(760), v47, v47__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 808, 8))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 800, 8))) = int64(34359738368)
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 816, 4))) = v57
	base.Simd_p_v128_store(m, v24, int32(824), v47, v47__h)
	base.Simd_p_v128_store(m, v24, int32(840), v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 856, 4))) = v57
	v68 = v24 + int32(40)
	v69 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 688, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 160, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v69
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v24 + int32(72)
	v85 = v24 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 176, 4))) = v85
	v88 = v24 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 168, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 164, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 172, 4))) = v85
	goto L9
L9:
	;
	goto L11
L10:
	;
	v774 = v570
	goto L1
L11:
	;
	v92 = int32(0)
	v95 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v92, int32(1000), v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v762 = int32(m.ExcTag)
	v763 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN5mtr_tD2Ev(m, v68)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L5
	} else {
		goto L191
	}
L14:
	;
	if v95 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v95
	goto L17
L16:
	;
	goto L17
L17:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 688, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 160, 4))) = v105
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 2))) = uint16(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v105
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 712, 4))) = v105
	v122 = v24 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 176, 4))) = v122
	v125 = v24 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 168, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 164, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 172, 4))) = v122
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 1))))
	v131 = v129 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 1))) = uint8(v131)
	goto L18
L18:
	;
	goto L19
L19:
	;
	v135 = int32(0)
	v139 = base.AtomicRmwCmpxchg32(m, int32(18739648), v135, v135, int32(2147483647))
	goto L23
L20:
	;
	if v139 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	goto L20
L23:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L13
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739716, 0, 4)))
	v150 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v24+int32(760), v68, v149)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v156 = v150
	goto L31
L31:
	;
	if v156 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	if v670 == v95 {
		goto L174
	} else {
		goto L175
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v531
	v670 = int32(0)
	v673 = v531
	goto L33
L35:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v583 != 0 {
		goto L162
	} else {
		goto L163
	}
L36:
	;
	if v320 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L37:
	;
	v177 = int32(32)
	v183 = m.G0
	v185 = v183 - int32(16)
	m.G0 = v185
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(6))), 0, 1))))
	if v189&v177 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	F__ZN5mtr_t6commitEv(m, v68)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L13
	} else {
		goto L87
	}
L40:
	;
	m.G0 = v185 + int32(16)
	F__ZN5mtr_t6commitEv(m, v68)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L13
	} else {
		goto L70
	}
L41:
	;
	v320 = int32(8735295)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(4))), 0, 2))))
	if v195&int32(65031) != int32(3072) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v320 = int32(8661412)
	goto L40
L45:
	;
	goto L46
L46:
	;
	v204 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(0), v185+int32(12))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	v206 = int32(8735251)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	v209 = v207 + int32(1)
	if base.Ui32(v209) < base.Ui32(int32(2)) {
		v320 = v206
		goto L40
	} else {
		goto L48
	}
L48:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(24))), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(36))), 0, 4)))
	v222 = v207&int32(-8) + int32(8)
	v223 = v218 + v222
	if base.Ui32(v215) < base.Ui32(v223) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v207)), 0, 1))) = uint8(v246)
	if v207 != 0 {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v226 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v95, v209)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L13
	} else {
		goto L53
	}
L51:
	;
	v234 = v212
	v235 = v223
	v236 = v218
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(36))), 0, 4))) = v235
	v244 = v234 + v236
	goto L49
L53:
	;
	if v226 == int32(0) {
		v244 = int32(0)
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(36))), 0, 4)))
	v234 = v226
	v235 = v232 + v222
	v236 = v232
	goto L52
L55:
	;
	base.MemoryCopy(m, v244, v156+v204, v207)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4))) = v244
	v254 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(1), v185+int32(12))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L13
	} else {
		goto L58
	}
L58:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	if v256 != int32(4) {
		v320 = v206
		goto L40
	} else {
		goto L59
	}
L59:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v254)), 0, 4)))
	v266 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4))) = int32(base.Ui32((v260^base.I32_rotr(v260, int32(16)))&int32(-16711936))>>(uint(v266)%32)) ^ base.I32_rotr(v260, v266)
	v275 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(2), v185+int32(12))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L13
	} else {
		goto L60
	}
L60:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	switch v277 + int32(1) {
	case 0, 7:
		goto L61
	default:
		v320 = v206
		goto L40
	}
L61:
	;
	v283 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(3), v185+int32(12))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L13
	} else {
		goto L62
	}
L62:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	switch v285 + int32(1) {
	case 0, 8:
		goto L63
	default:
		v320 = v206
		goto L40
	}
L63:
	;
	v291 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(4), v185+int32(12))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L13
	} else {
		goto L64
	}
L64:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	if base.Ui32(v293+int32(1)) < base.Ui32(int32(2)) {
		v320 = v206
		goto L40
	} else {
		goto L65
	}
L65:
	;
	v299 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v95, v156+v291, v293)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L13
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v177)), 0, 4))) = v299
	v305 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v156, int32(5), v185+int32(12))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L13
	} else {
		goto L67
	}
L67:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	if base.Ui32(v307+int32(1)) < base.Ui32(int32(2)) {
		v320 = v206
		goto L40
	} else {
		goto L68
	}
L68:
	;
	v313 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v95, v156+v305, v307)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L13
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(28))), 0, 4))) = v313
	v320 = int32(0)
	goto L40
L70:
	;
	goto L71
L71:
	;
	v332 = int32(18739648)
	goto L75
L74:
	;
	goto L36
L75:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v344 = int32(1)
	v348 = v343 & int32(2147483647)
	if v348 != v344 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v355 != 0 {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	v351 = v343 - v344
	goto L79
L78:
	;
	v351 = int32(0)
	goto L79
L79:
	;
	if v348 != int32(2147483647) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v355 = v351
	goto L82
L81:
	;
	v355 = int32(0)
	goto L82
L82:
	;
	v357 = base.AtomicRmwCmpxchg32(m, v332, int32(0), v343, v355)
	if v357 != v343 {
		goto L75
	} else {
		goto L83
	}
L83:
	;
	goto L76
L84:
	;
	goto L74
L85:
	;
	v359 = int32(0)
	if base.B2i32(v342 == v359)&base.B2i32(v359 <= v343) != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	F___wasilibc_futex_wake_wasix(m, v332, v348)
	mBase = m.M
	goto L84
L87:
	;
	goto L88
L88:
	;
	v371 = int32(18739648)
	goto L92
L91:
	;
	v570 = int32(0)
	goto L35
L92:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v383 = int32(1)
	v387 = v382 & int32(2147483647)
	if v387 != v383 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v394 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v390 = v382 - v383
	goto L96
L95:
	;
	v390 = int32(0)
	goto L96
L96:
	;
	if v387 != int32(2147483647) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v394 = v390
	goto L99
L98:
	;
	v394 = int32(0)
	goto L99
L99:
	;
	v396 = base.AtomicRmwCmpxchg32(m, v371, int32(0), v382, v394)
	if v396 != v382 {
		goto L92
	} else {
		goto L100
	}
L100:
	;
	goto L93
L101:
	;
	goto L91
L102:
	;
	v398 = int32(0)
	if base.B2i32(v381 == v398)&base.B2i32(v398 <= v382) != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	F___wasilibc_futex_wake_wasix(m, v371, v387)
	mBase = m.M
	goto L101
L104:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(40))), 0, 4)))
	v531 = v95 + v530
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v532 == int32(0) {
		goto L34
	} else {
		goto L154
	}
L105:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 116, 4)))
	v411 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	v416 = F___strchrnul(m, v414, int32(-1))
	mBase = m.M
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	if v418 == int32(255) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v320
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8519065), v24)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L13
	} else {
		goto L153
	}
L108:
	;
	if v422 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v422 = v416
	goto L111
L110:
	;
	v422 = int32(0)
	goto L111
L111:
	;
	goto L108
L112:
	;
	v425 = int32(47)
	v426 = F___strchrnul(m, v414, v425)
	mBase = m.M
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))))
	if v428 == v425 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	v433 = v422
	goto L114
L114:
	;
	if v433 != 0 {
		goto L119
	} else {
		goto L120
	}
L115:
	;
	v433 = v432
	goto L114
L116:
	;
	v432 = v426
	goto L118
L117:
	;
	v432 = int32(0)
	goto L118
L118:
	;
	goto L115
L119:
	;
	v436 = v433 + int32(1)
	goto L121
L120:
	;
	v436 = v414
	goto L121
L121:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 4)))
	if v438 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 1))))
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 102, 1))))
	v443 = v439 & (v440 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 1))) = uint8(v443)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v445 = F_strlen(m, v436)
	mBase = m.M
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 48, 4)))
	v450 = m.T0[v449].(func(*base.Module, int32, int32, int32, int32) int32)(m, v437, v436, v445, v447)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L13
	} else {
		goto L126
	}
L125:
	;
	v512 = F_thd_kill_level(m, l0)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L13
	} else {
		goto L152
	}
L126:
	;
	if v450 != 0 {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 8, 4)))
	if v413 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4)))
	if v412 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L129:
	;
	if v453 == int32(0) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	if v453 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 102, 1))))
	v460 = v458 | v459
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v460)
	goto L128
L133:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 102, 1))))
	v466 = v462 & (v463 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v466)
	goto L135
L134:
	;
	goto L135
L135:
	;
	v468 = F_strlen(m, v413)
	mBase = m.M
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 48, 4)))
	v473 = m.T0[v472].(func(*base.Module, int32, int32, int32, int32) int32)(m, v452, v413, v468, v470)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L13
	} else {
		goto L136
	}
L136:
	;
	if v473 != 0 {
		goto L125
	} else {
		goto L137
	}
L137:
	;
	goto L128
L138:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 72, 4)))
	v502 = m.T0[v501].(func(*base.Module, int32, int64, int32) int32)(m, v498, v411, int32(1))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L13
	} else {
		goto L148
	}
L139:
	;
	if v476 == int32(0) {
		goto L138
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	if v476 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 102, 1))))
	v483 = v481 | v482
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))) = uint8(v483)
	goto L138
L143:
	;
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 102, 1))))
	v489 = v485 & (v486 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))) = uint8(v489)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v491 = F_strlen(m, v412)
	mBase = m.M
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 48, 4)))
	v496 = m.T0[v495].(func(*base.Module, int32, int32, int32, int32) int32)(m, v475, v412, v491, v493)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L13
	} else {
		goto L146
	}
L146:
	;
	if v496 != 0 {
		goto L125
	} else {
		goto L147
	}
L147:
	;
	goto L138
L148:
	;
	if v502 != 0 {
		goto L125
	} else {
		goto L149
	}
L149:
	;
	v504 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v409)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L13
	} else {
		goto L150
	}
L150:
	;
	if v504 == int32(0) {
		goto L104
	} else {
		goto L151
	}
L151:
	;
	goto L125
L152:
	;
	v570 = base.B2i32(v512 == int32(0))
	goto L35
L153:
	;
	goto L104
L154:
	;
	v537 = v532
	goto L155
L155:
	;
	if base.Ui32(v531) < base.Ui32(v537) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L34
L157:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v95, v537)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L13
	} else {
		goto L160
	}
L158:
	;
	v558 = v537 + int32(36)
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	if base.Ui32(v537+v559) < base.Ui32(v531) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v562 = v531 - v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4))) = v562
	v670 = v537
	v673 = v562
	goto L33
L160:
	;
	if v565 != 0 {
		v537 = v565
		goto L155
	} else {
		goto L161
	}
L161:
	;
	goto L156
L162:
	;
	v586 = v583
	goto L165
L163:
	;
	goto L164
L164:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 852, 4)))
	if v629 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L165:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v95, v586)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L13
	} else {
		goto L167
	}
L166:
	;
	goto L164
L167:
	;
	if v605 != 0 {
		v586 = v605
		goto L165
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	F__ZN5mtr_tD2Ev(m, v68)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L13
	} else {
		goto L173
	}
L170:
	;
	F_dlfree(m, v629)
	mBase = m.M
	goto L169
L171:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v633 == int32(0) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v637 = F_malloc_usable_size(m, v629)
	mBase = m.M
	v640 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v637))
	goto L170
L173:
	;
	goto L10
L174:
	;
	v696 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 688, 4))) = v696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 160, 4))) = v696
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 2))) = uint16(v696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v696
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 712, 4))) = v696
	v713 = v24 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 176, 4))) = v713
	v716 = v24 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 168, 4))) = v716
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 164, 4))) = v716
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 172, 4))) = v713
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 1))))
	v722 = v720 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 1))) = uint8(v722)
	goto L178
L175:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670+int32(40))), 0, 4)))
	if v673 != v692 {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v95, v670)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L13
	} else {
		goto L177
	}
L177:
	;
	goto L174
L178:
	;
	goto L179
L179:
	;
	v726 = int32(0)
	v730 = base.AtomicRmwCmpxchg32(m, int32(18739648), v726, v726, int32(2147483647))
	goto L183
L180:
	;
	if v730 != 0 {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	goto L180
L183:
	;
	goto L185
L185:
	;
	goto L182
L186:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L13
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v739 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v24+int32(760), v68)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L13
	} else {
		goto L190
	}
L189:
	;
	goto L188
L190:
	;
	v156 = v739
	goto L31
L191:
	;
	{
		m.ExcTag = uint32(v762)
		m.ExcVals[0] = uint64(v763)
		m.ExcPending = 1
	}
	goto L5
}
func F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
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
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int64
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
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
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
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
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v390 int32
	_ = v390
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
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
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	v4 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(288)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 336, 4)))
	v30 = F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m, l1, l2+int32(360), v19+int32(68), int32(1), v19-int32(-64), v4)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(288)
	return v469
L2:
	;
	return int32(0)
L3:
	;
	if v30 == int32(0) {
		v469 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	if v36 == int32(4) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 147, 1))) = uint8(v39)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 497, 1))))
	if v41&int32(1) == int32(0) {
		v407 = v4
		v409 = v4
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 1))))
	if v419&int32(32) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L9:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 1))))
	if v46&int32(8) != 0 {
		v390 = v4
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v407 = v390
	v409 = int32(0)
	goto L8
L11:
	;
	if v21 == int32(0) {
		v407 = v4
		v409 = v4
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 276, 4))) = v51
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 1))) = uint8(v51)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 112, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v390 = int32(0)
	goto L10
L14:
	;
	if v57 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 112, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if v69 == int32(0) {
		v95 = v69
		goto L20
	} else {
		goto L21
	}
L18:
	;
	if v61 != int32(12) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v101 = v21
	v107 = v4
	v110 = v4
	goto L24
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v73 == int32(0) {
		v95 = v69
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v69, v77, v19+int32(72), int32(201))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 276, 4))) = v84
	v88 = v19 + int32(72)
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v88)), 0, 1))) = uint8(v90)
	v95 = v88
	goto L20
L24:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 52, 4)))
	if v114 == int32(0) {
		v139 = v113
		goto L28
	} else {
		goto L29
	}
L25:
	;
	if v294 == int32(0) {
		goto L13
	} else {
		goto L93
	}
L26:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v296 != 0 {
		v101 = v296
		v107 = v294
		v110 = v295
		goto L24
	} else {
		goto L92
	}
L27:
	;
	if v110 < v222 {
		goto L59
	} else {
		goto L60
	}
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L2
	} else {
		goto L36
	}
L29:
	;
	if v68 != 0 {
		v139 = v113
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 1))))
	if v117&int32(8) == int32(0) {
		v139 = v113
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 52, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v66, v65, base.I32_wrap_i64(v123), base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L2
	} else {
		goto L32
	}
L32:
	;
	if v132 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v222 = int32(1)
	goto L27
L34:
	;
	goto L35
L35:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v139 = v138
	goto L28
L36:
	;
	if v143 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 112, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, v146)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L2
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 128, 8)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v66, v65, base.I32_wrap_i64(v157), base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L2
	} else {
		goto L42
	}
L40:
	;
	if v149 != int32(12) {
		v294 = v107
		v295 = v110
		goto L26
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	if v166 != 0 {
		v294 = v107
		v295 = v110
		goto L26
	} else {
		goto L43
	}
L43:
	;
	v168 = int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 120, 4)))
	if v169 == int32(0) {
		v222 = v168
		goto L27
	} else {
		goto L44
	}
L44:
	;
	if v68 == int32(0) {
		v222 = v168
		goto L27
	} else {
		goto L45
	}
L45:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 120, 8)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 108, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v175, base.I32_wrap_i64(v176), base.I32_wrap_i64(int64(base.Ui64(v176)>>(uint(int64(32))%64))), v68, v67, int32(0))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L2
	} else {
		goto L46
	}
L46:
	;
	if v184 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	v186 = int32(2)
	if v95 == int32(0) {
		v222 = v186
		goto L27
	} else {
		goto L48
	}
L48:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 112, 4)))
	if v189 == int32(0) {
		v222 = v186
		goto L27
	} else {
		goto L49
	}
L49:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if v195 == int32(0) {
		v218 = v194
		v219 = v195
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v219-v218 != 0 {
		goto L13
	} else {
		goto L58
	}
L51:
	;
	goto L50
L52:
	;
	if v194 != v195 {
		v218 = v194
		v219 = v195
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v199 = int32(1)
	v203 = v189 + v199
	v204 = v95 + v199
	goto L54
L54:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v208 == int32(0) {
		v218 = v207
		v219 = v208
		goto L51
	} else {
		goto L56
	}
L55:
	;
	v218 = v207
	v219 = v208
	goto L51
L56:
	;
	v211 = int32(1)
	if v207 == v208 {
		v203 = v203 + v211
		v204 = v204 + v211
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v222 = int32(3)
	goto L27
L59:
	;
	v294 = v101
	v295 = v222
	goto L26
L60:
	;
	goto L61
L61:
	;
	if v107 == int32(0) {
		v294 = v107
		v295 = v110
		goto L26
	} else {
		goto L62
	}
L62:
	;
	if v222 != v110 {
		v294 = v107
		v295 = v110
		goto L26
	} else {
		goto L63
	}
L63:
	;
	v229 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 282, 1))) = uint8(v229)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 280, 2))) = uint16(v229)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32, int32) int32)(m, v234, v236, v19+int32(280))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L2
	} else {
		goto L64
	}
L64:
	;
	if v241 != 0 {
		v294 = v107
		v295 = v110
		goto L26
	} else {
		goto L65
	}
L65:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 204, 4)))
	m.T0[v246].(func(*base.Module, int32, int32))(m, v19+int32(280), l1)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L2
	} else {
		goto L66
	}
L66:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 280, 4)))
	v250 = m.G1
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(372))), 0, 4)))
	goto L67
L67:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 7180, 4)))
	switch v256 - int32(1) {
	case 0, 1:
		v280 = int32(8718414)
		goto L69
	case 2:
		goto L90
	case 3, 4:
		goto L88
	case 5:
		goto L87
	case 6:
		goto L89
	case 7:
		goto L86
	case 8:
		goto L85
	case 9:
		goto L84
	case 10:
		goto L83
	case 11:
		goto L80
	case 12:
		goto L81
	case 13:
		goto L82
	case 14:
		goto L79
	case 15:
		goto L78
	case 16:
		goto L77
	case 17:
		goto L76
	case 18:
		goto L75
	case 19:
		goto L74
	case 20:
		goto L73
	case 21:
		goto L72
	case 22:
		goto L71
	default:
		goto L70
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v249
	F_my_error(m, int32(1052), int32(0), v19+int32(48))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L2
	} else {
		goto L91
	}
L69:
	;
	v282 = v280
	goto L68
L70:
	;
	v280 = int32(8749509)
	goto L69
L71:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 7176, 4)))
	v282 = v278
	goto L68
L72:
	;
	v282 = int32(8794751)
	goto L68
L73:
	;
	v282 = int32(8749295)
	goto L68
L74:
	;
	v282 = int32(8750676)
	goto L68
L75:
	;
	v282 = int32(8775327)
	goto L68
L76:
	;
	v282 = int32(8719622)
	goto L68
L77:
	;
	v282 = int32(8767042)
	goto L68
L78:
	;
	v282 = int32(8719562)
	goto L68
L79:
	;
	v282 = int32(8777234)
	goto L68
L80:
	;
	v282 = int32(8736482)
	goto L68
L81:
	;
	v282 = int32(8774241)
	goto L68
L82:
	;
	v282 = int32(8767672)
	goto L68
L83:
	;
	v282 = int32(8747878)
	goto L68
L84:
	;
	v282 = int32(8729411)
	goto L68
L85:
	;
	v282 = int32(8775650)
	goto L68
L86:
	;
	v282 = int32(8754702)
	goto L68
L87:
	;
	v282 = int32(8757505)
	goto L68
L88:
	;
	v282 = int32(8719631)
	goto L68
L89:
	;
	v282 = int32(8730367)
	goto L68
L90:
	;
	v282 = int32(8780549)
	goto L68
L91:
	;
	goto L13
L92:
	;
	goto L25
L93:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
	if v299 == int32(0) {
		v390 = v299
		goto L10
	} else {
		goto L94
	}
L94:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	if v30 == v303 {
		v390 = v299
		goto L10
	} else {
		goto L95
	}
L95:
	;
	v305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))) = uint8(v305)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 2))) = uint16(v305)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 88, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int32, int32) int32)(m, v310, v311, v19+int32(72))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	if v316 != 0 {
		v390 = v299
		goto L10
	} else {
		goto L97
	}
L97:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 496, 4)))
	if v318&int32(512) != 0 {
		v407 = v299
		v409 = v305
		goto L8
	} else {
		goto L98
	}
L98:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 208, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 204, 4)))
	m.T0[v327].(func(*base.Module, int32, int32))(m, v19+int32(72), l1)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L2
	} else {
		goto L99
	}
L99:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4)))
	switch v333 - int32(1) {
	case 0, 1:
		v357 = int32(8718414)
		goto L101
	case 2:
		goto L122
	case 3, 4:
		goto L120
	case 5:
		goto L119
	case 6:
		goto L121
	case 7:
		goto L118
	case 8:
		goto L117
	case 9:
		goto L116
	case 10:
		goto L115
	case 11:
		goto L112
	case 12:
		goto L113
	case 13:
		goto L114
	case 14:
		goto L111
	case 15:
		goto L110
	case 16:
		goto L109
	case 17:
		goto L108
	case 18:
		goto L107
	case 19:
		goto L106
	case 20:
		goto L105
	case 21:
		goto L104
	case 22:
		goto L103
	default:
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v330
	v362 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v362, int32(1052), v323, v19+int32(32))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L2
	} else {
		goto L123
	}
L101:
	;
	v359 = v357
	goto L100
L102:
	;
	v357 = int32(8749509)
	goto L101
L103:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7176, 4)))
	v359 = v355
	goto L100
L104:
	;
	v359 = int32(8794751)
	goto L100
L105:
	;
	v359 = int32(8749295)
	goto L100
L106:
	;
	v359 = int32(8750676)
	goto L100
L107:
	;
	v359 = int32(8775327)
	goto L100
L108:
	;
	v359 = int32(8719622)
	goto L100
L109:
	;
	v359 = int32(8767042)
	goto L100
L110:
	;
	v359 = int32(8719562)
	goto L100
L111:
	;
	v359 = int32(8777234)
	goto L100
L112:
	;
	v359 = int32(8736482)
	goto L100
L113:
	;
	v359 = int32(8774241)
	goto L100
L114:
	;
	v359 = int32(8767672)
	goto L100
L115:
	;
	v359 = int32(8747878)
	goto L100
L116:
	;
	v359 = int32(8729411)
	goto L100
L117:
	;
	v359 = int32(8775650)
	goto L100
L118:
	;
	v359 = int32(8754702)
	goto L100
L119:
	;
	v359 = int32(8757505)
	goto L100
L120:
	;
	v359 = int32(8719631)
	goto L100
L121:
	;
	v359 = int32(8730367)
	goto L100
L122:
	;
	v359 = int32(8780549)
	goto L100
L123:
	;
	v407 = v299
	v409 = v362
	goto L8
L124:
	;
	if v407 != 0 {
		goto L133
	} else {
		goto L134
	}
L125:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	v446 = v425
	goto L124
L126:
	;
	goto L127
L127:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 497, 1))))
	if v428&int32(1) == int32(0) {
		v446 = v427
		goto L124
	} else {
		goto L128
	}
L128:
	;
	if v407 != 0 {
		v446 = v427
		goto L124
	} else {
		goto L129
	}
L129:
	;
	if v427 == v30 {
		v446 = v427
		goto L124
	} else {
		goto L130
	}
L130:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 147, 1))))
	if v434 != 0 {
		v446 = v427
		goto L124
	} else {
		goto L131
	}
L131:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(8767042)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v435
	v439 = int32(0)
	F_my_error(m, int32(1463), v439, v19+int32(16))
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L2
	} else {
		goto L132
	}
L132:
	;
	v469 = v439
	goto L1
L133:
	;
	if v409|base.B2i32(v446 == v30) != 0 {
		v469 = v407
		goto L1
	} else {
		goto L136
	}
L134:
	;
	if v446 != v30 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v469 = v446
	goto L1
L136:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 500, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4)))
	v454 = v450 + v451<<(uint(int32(2))%32)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v455 != 0 {
		v469 = v454
		goto L1
	} else {
		goto L137
	}
L137:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = int32(8437730)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v456
	v460 = int32(0)
	F_my_error(m, int32(1247), v460, v19)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L2
	} else {
		goto L138
	}
L138:
	;
	v469 = v460
	goto L1
}
func F__ZL31trx_undo_page_report_modify_extPhS_mmPPKhPm16spatial_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	if l6&int32(-2) == int32(2) {
		v18 = int32(32)
	} else {
		v18 = int32(0)
	}
	v19 = l6<<(uint(int32(12))%32) | v18
	if l6 == int32(3) {
		v22 = int32(240)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v22)
		v25 = v19 - int32(16385)
		v31 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4))) = int32(base.Ui32((v25^base.I32_rotr(v25, int32(16)))&int32(2130738944))>>(uint(v31)%32)) ^ base.I32_rotr(v25, v31)
		return l0 + int32(5)
	} else {
		if l1 != 0 {
			if l2 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822640), int32(8705921), int32(718))
				mBase = m.M
				v294 = m.ExcPending
				if v294 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4))) = int32(-4194305)
				v44 = int32(240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v44)
				v47 = l0 + int32(5)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				if base.Ui32(v48) <= base.Ui32(int32(127)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
					v113 = int32(1)
				} else {
					if base.Ui32(v48) <= base.Ui32(int32(16383)) {
						v55 = int32(8)
						v63 = v48<<(uint(v55)%32) | int32(base.Ui32((v48|int32(32768))&int32(65280))>>(uint(v55)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v63)
						v113 = int32(2)
					} else {
						if base.Ui32(v48) <= base.Ui32(int32(2097151)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v48)
							v69 = int32(65280)
							v71 = int32(8)
							v79 = v48&v69 | int32(base.Ui32((int32(base.Ui32(v48)>>(uint(v71)%32))|int32(49152))&v69)>>(uint(v71)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 2))) = uint16(v79)
							v113 = int32(3)
						} else {
							if base.Ui32(v48) <= base.Ui32(int32(268435455)) {
								v85 = v48 | int32(-536870912)
								v91 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(base.Ui32((v85^base.I32_rotr(v85, int32(16)))&int32(-16711936))>>(uint(v91)%32)) ^ base.I32_rotr(v85, v91)
								v113 = int32(4)
							} else {
								v98 = int32(240)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v98)
								v105 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 4))) = int32(base.Ui32((v48^base.I32_rotr(v48, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v48, v105)
								v113 = int32(5)
							}
						}
					}
				}
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				v116 = F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m, l1, l2, l3, v114, v115)
				mBase = m.M
				v119 = m.ExcPending
				if v119 != 0 {
					return int32(0)
				} else {
					if v116 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568265), int32(8705921), int32(658))
						mBase = m.M
						v299 = m.ExcPending
						if v299 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v122 = v113 + v47
						v123 = l1 + v116
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v126 = int32(20)
						v127 = v114 + v124 - v126
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4))) = v128
						v130 = int32(0)
						base.Simd_p_fx0(m, v127, v123)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v116 + v126
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v139 = v138 + v19
						if base.Ui32(v139) <= base.Ui32(int32(127)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v139)
							return v122 + int32(1)
						} else {
							if base.Ui32(v139) <= base.Ui32(int32(16383)) {
								v148 = int32(8)
								v156 = v139<<(uint(v148)%32) | int32(base.Ui32((v139|int32(32768))&int32(65280))>>(uint(v148)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))) = uint16(v156)
								return v122 + int32(2)
							} else {
								if base.Ui32(v139) <= base.Ui32(int32(2097151)) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 1))) = uint8(v139)
									v164 = int32(65280)
									v166 = int32(8)
									v174 = v139&v164 | int32(base.Ui32((int32(base.Ui32(v139)>>(uint(v166)%32))|int32(49152))&v164)>>(uint(v166)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))) = uint16(v174)
									return v122 + int32(3)
								} else {
									if base.Ui32(v139) <= base.Ui32(int32(268435455)) {
										v182 = v139 | int32(-536870912)
										v188 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(base.Ui32((v182^base.I32_rotr(v182, int32(16)))&int32(-16711936))>>(uint(v188)%32)) ^ base.I32_rotr(v182, v188)
										return v122 + int32(4)
									} else {
										v197 = int32(240)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v197)
										v204 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 4))) = int32(base.Ui32((v139^base.I32_rotr(v139, int32(16)))&int32(-16711936))>>(uint(v204)%32)) ^ base.I32_rotr(v139, v204)
										return v122 + int32(5)
									}
								}
							}
						}
					}
				}
			}
		} else {
			v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
			v216 = v19 + v213 - int32(16385)
			if base.Ui32(v216) <= base.Ui32(int32(127)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v216)
				return l0 + int32(1)
			} else {
				if base.Ui32(v216) <= base.Ui32(int32(16383)) {
					v225 = int32(8)
					v233 = v216<<(uint(v225)%32) | int32(base.Ui32((v216|int32(32768))&int32(65280))>>(uint(v225)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v233)
					return l0 + int32(2)
				} else {
					if base.Ui32(v216) <= base.Ui32(int32(2097151)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v216)
						v241 = int32(65280)
						v243 = int32(8)
						v251 = v216&v241 | int32(base.Ui32((int32(base.Ui32(v216)>>(uint(v243)%32))|int32(49152))&v241)>>(uint(v243)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v251)
						return l0 + int32(3)
					} else {
						if base.Ui32(v216) <= base.Ui32(int32(268435455)) {
							v259 = v216 | int32(-536870912)
							v265 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v259^base.I32_rotr(v259, int32(16)))&int32(-16711936))>>(uint(v265)%32)) ^ base.I32_rotr(v259, v265)
							return l0 + int32(4)
						} else {
							v274 = int32(240)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v274)
							v281 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4))) = int32(base.Ui32((v216^base.I32_rotr(v216, int32(16)))&int32(-16711936))>>(uint(v281)%32)) ^ base.I32_rotr(v216, v281)
							return l0 + int32(5)
						}
					}
				}
			}
		}
	}
}
func F__ZL32get_partition_id_linear_hash_subP14partition_infoPj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v12 = F__ZL23get_part_id_linear_hashP14partition_infojP4ItemPjPx(m, l0, v8, v9, l1, v6+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v12
	}
}
func F__ZL32item_sum_distinct_walk_for_countPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 184, 8))) = v5 + int64(1)
	return int32(0)
}
func F__ZL32myisammrg_update_optimizer_costsP15OPTIMIZER_COSTS(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(4562322844880790397)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(4544316775076257693)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(4546312417637127887)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(4558213387610670816)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(4535250620027457125)
	return
}
func F__ZL32mysql_sql_stmt_execute_immediateP3THDbP13select_resultPP18Server_side_cursorRK10InstrSlice(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v260 int64
	_ = v260
	var v262 int64
	_ = v262
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	v16 = m.G0
	v18 = v16 - int32(320)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 312, 4))) = v21
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 304, 8))) = v23
	v26 = l0 - int32(-64)
	goto L3
L1:
	;
	m.G0 = v18 + int32(320)
	return v375
L2:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	if v357 != int32(1) {
		v375 = v351
		goto L1
	} else {
		goto L125
	}
L3:
	;
	v38 = v20 + int32(4380)
	goto L6
L4:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	m.T0[v328].(func(*base.Module, int32))(m, v98)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L111
	} else {
		goto L113
	}
L5:
	;
	v306 = int32(m.ExcTag)
	v307 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	if v310 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L6:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	if v79 == int32(0) {
		v351 = v76
		goto L2
	} else {
		goto L31
	}
L8:
	;
	goto L7
L9:
	;
	goto L26
L10:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 1))))
	if v48&int32(4) != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 2))) = uint16(v59)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v18 + int32(38)
	v74 = F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String(m, v20+int32(4368), l0, v18+int32(296), v18+int32(16))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L19
	}
L13:
	;
	goto L14
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v47, l0, int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v54 == int32(0) {
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L5
L17:
	;
	goto L15
L18:
	;
	v375 = int32(1)
	goto L1
L19:
	;
	v76 = int32(1)
	if v74 != 0 {
		v351 = v76
		goto L2
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v79 = F_my_malloc(m, int32(896), int32(4120))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L25
	}
L24:
	;
	goto L8
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 696, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, v47, int32(1))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v92 == int32(0) {
		v38 = v46
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L5
L29:
	;
	goto L27
L30:
	;
	v375 = int32(1)
	goto L1
L31:
	;
	goto L32
L32:
	;
	v98 = F__ZN18Prepared_statementC2EP3THD(m, v79, l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
	v117 = l0 + int32(184)
	if l0 != 0 {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	v100 = int32(m.ExcTag)
	v101 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	goto L36
L35:
	;
	goto L33
L36:
	;
	F_my_free(m, v79)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	{
		m.ExcTag = uint32(v100)
		m.ExcVals[0] = uint64(v101)
		m.ExcPending = 1
	}
	goto L5
L38:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v119 = v117
	goto L43
L42:
	;
	v119 = v114
	goto L43
L43:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v119 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(16008128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v121
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4))) = v119
	goto L44
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 296, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 300, 4)))
	if l2 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L4
L46:
	;
	v275 = int32(m.ExcTag)
	v276 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v280 != 0 {
		goto L93
	} else {
		goto L94
	}
L47:
	;
	v134 = l2
	goto L49
L48:
	;
	v134 = v98 + int32(192)
	goto L49
L49:
	;
	if l3 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v137 = l3
	goto L52
L51:
	;
	v137 = v98 + int32(268)
	goto L52
L52:
	;
	v138 = m.G0
	v140 = v138 - int32(32)
	m.G0 = v140
	v142 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 184, 4))) = v142
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16826568, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 40, 8))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 288, 4))) = v147 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = int32(18519724)
	v153, v153__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v140, int32(12), v153, v153__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 2))) = uint16(v142)
	goto L54
L53:
	;
	m.G0 = v140 + int32(32)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v241 = l0 + int32(188)
	if v239 == v241 {
		goto L85
	} else {
		goto L86
	}
L54:
	;
	v158 = F__ZN18Prepared_statement7prepareEPKcj(m, v98, v130, v131)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 1))))
	if v218 != int32(1) {
		v232 = v187
		goto L53
	} else {
		goto L78
	}
L56:
	;
	v199 = int32(m.ExcTag)
	v200 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v140
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 1))))
	if v203 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L57:
	;
	if v158 != 0 {
		v232 = int32(1)
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 280, 4)))
	if l1 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v185 = int32(0)
	v187 = F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m, v98, v140+int32(8), l1, v134, v137, l4, v185, v185)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L56
	} else {
		goto L68
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(8772917)
	F_my_error(m, int32(1210), int32(0), v140)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L56
	} else {
		goto L66
	}
L61:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v161 != v162 {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 180, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 48, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4388, 4)))
	if v161 == v166 {
		goto L59
	} else {
		goto L65
	}
L64:
	;
	goto L59
L65:
	;
	goto L60
L66:
	;
	v174 = int32(1)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 180, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 3476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 3476, 4))) = v176 + v174
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	F__Z7lex_endP3LEX(m, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L56
	} else {
		goto L67
	}
L67:
	;
	v232 = v174
	goto L53
L68:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 180, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 3476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 3476, 4))) = v190 + int32(1)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	F__Z7lex_endP3LEX(m, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L56
	} else {
		goto L69
	}
L69:
	;
	goto L55
L70:
	;
	v206 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 1))) = uint8(v206)
	goto L73
L71:
	;
	goto L72
L72:
	;
	{
		m.ExcTag = uint32(v199)
		m.ExcVals[0] = uint64(v200)
		m.ExcPending = 1
	}
	goto L46
L73:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4)))
	F_my_free(m, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L72
L75:
	;
	m.ExcPending = 0
	m.G0 = v140
	F__ZSt9terminatev(m)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L46
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 1))) = uint8(v221)
	goto L79
L79:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4)))
	F_my_free(m, v223)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v232 = v187
	goto L53
L81:
	;
	m.ExcPending = 0
	m.G0 = v140
	F__ZSt9terminatev(m)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L46
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v258
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 8))) = v260
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 304, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v262
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v18 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	v271 = F__ZN3LEX25restore_set_statement_varEv(m, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L46
	} else {
		goto L92
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v117
	goto L84
L86:
	;
	if v239 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v246 = v239
	goto L88
L88:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 12, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4)))
	if v251 == v241 {
		goto L85
	} else {
		goto L90
	}
L89:
	;
	goto L85
L90:
	;
	if v251 != 0 {
		v246 = v251
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	goto L45
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v279
	goto L95
L94:
	;
	goto L95
L95:
	;
	if v279 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4))) = v282
	goto L98
L97:
	;
	goto L98
L98:
	;
	goto L99
L99:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
	{
		m.ExcTag = uint32(v275)
		m.ExcVals[0] = uint64(v276)
		m.ExcPending = 1
	}
	goto L5
L101:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L5
	} else {
		goto L103
	}
L102:
	;
	goto L100
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L104:
	;
	v313 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))) = uint8(v313)
	goto L107
L105:
	;
	goto L106
L106:
	;
	{
		m.ExcTag = uint32(v306)
		m.ExcVals[0] = uint64(v307)
		m.ExcPending = 1
	}
	goto L111
L107:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	F_my_free(m, v315)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L106
L109:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L108
L111:
	;
	return int32(0)
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v332 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4))) = v331
	goto L116
L115:
	;
	goto L116
L116:
	;
	if v331 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = v334
	goto L119
L118:
	;
	goto L119
L119:
	;
	goto L120
L120:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
	v351 = v232
	goto L2
L122:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L111
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v360 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))) = uint8(v360)
	goto L126
L126:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	F_my_free(m, v362)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v375 = v351
	goto L1
L128:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L111
	} else {
		goto L130
	}
L129:
	;
	goto L127
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL32row_log_table_apply_convert_mrecPKhP12dict_index_tPKtP9row_log_tP16mem_block_info_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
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
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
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
	var v123 int32
	_ = v123
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v200 int32
	_ = v200
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290, v290__h uint64
	_, _ = v290, v290__h
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v448 int32
	_ = v448
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v615 int32
	_ = v615
	var v637 int32
	_ = v637
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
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
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v792 int32
	_ = v792
	var v798 int32
	_ = v798
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943, v943__h uint64
	_, _ = v943, v943__h
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v956 int32
	_ = v956
	var v968 int32
	_ = v968
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v995 int32
	_ = v995
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131248, 8))) = v26 + int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if v32 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v648 == int32(0) {
		v995 = v637
		goto L55
	} else {
		goto L56
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(24))), 0, 4)))
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 2))))
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 2))))
	v40 = int32(20)
	v41 = (v37 + v38) * v40
	v45 = (v41 + v40) & int32(8388600)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4)))
	v49 = v45 + v48
	if base.Ui32(v36) < base.Ui32(v49) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+int32(24))), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+int32(40))), 0, 4)))
	v410 = int32(base.Ui32(v406)>>(uint(int32(10))%32)) & int32(1023)
	v411 = int32(20)
	v412 = v410 * v411
	v416 = (v412 + v411) & int32(65528)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+int32(36))), 0, 4)))
	v420 = v416 + v419
	if base.Ui32(v402) < base.Ui32(v420) {
		goto L35
	} else {
		goto L36
	}
L5:
	;
	v53 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v41+int32(16))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v61 = v48
	v62 = v33
	v63 = v49
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(36))), 0, 4))) = v63
	v67 = v61 + v62
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 6, 2))) = uint16(v37)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2, 2))) = uint16(v38)
	v70 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v70)
	v74 = v67 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v74
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 2))) = uint16(v38)
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(36))), 0, 4)))
	v61 = v59
	v62 = v53
	v63 = v59 + v45
	goto L7
L10:
	;
	v81 = v74 + v38*int32(20)
	goto L12
L11:
	;
	v81 = v70
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = v81
	if v38 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v37 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	if v38 != int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v98 = int32(20)
	v101 = v70
	goto L18
L16:
	;
	v153 = v70
	goto L17
L17:
	;
	v166 = v153 * int32(20)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v168 = v166 + v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v170 = v169 + v166
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v171
	v173 = int32(0)
	base.Simd_p_fx0(m, v170, v168)
	goto L13
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v115 = int32(20)
	v116 = v113 + v98 - v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v120 = v117 + v98 - v115
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
	v123 = int32(0)
	base.Simd_p_fx0(m, v120, v116)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v128 = v127 + v98
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v130 = v129 + v98
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = v131
	base.Simd_p_fx0(m, v130, v128)
	v140 = v101 + int32(2)
	if v38&int32(65534) != v140 {
		v98 = v98 + int32(40)
		v101 = v140
		goto L18
	} else {
		goto L20
	}
L19:
	;
	if v38&int32(1) == int32(0) {
		goto L13
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v153 = v140
	goto L17
L22:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+int32(41))), 0, 2))))
	if v317&int32(4092) == int32(0) {
		v637 = v67
		goto L1
	} else {
		goto L31
	}
L23:
	;
	v200 = int32(0)
	if v37 != int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v214 = int32(20)
	v217 = v200
	goto L27
L25:
	;
	v269 = v200
	goto L26
L26:
	;
	v282 = v269 * int32(20)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v284 = v282 + v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v286 = v285 + v282
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 16, 4))) = v287
	v289 = int32(0)
	base.Simd_p_fx0(m, v286, v284)
	goto L22
L27:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v231 = int32(20)
	v232 = v229 + v214 - v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v236 = v233 + v214 - v231
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v237
	v239 = int32(0)
	base.Simd_p_fx0(m, v236, v232)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v244 = v243 + v214
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v246 = v245 + v214
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4))) = v247
	base.Simd_p_fx0(m, v246, v244)
	v256 = v217 + int32(2)
	if v37&int32(65534) != v256 {
		v214 = v214 + int32(40)
		v217 = v256
		goto L27
	} else {
		goto L29
	}
L28:
	;
	if v37&int32(1) == int32(0) {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v269 = v256
	goto L26
L31:
	;
	v322 = int32(0)
	v332 = v322
	v333 = v314
	v337 = v322
	goto L32
L32:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v346 = v345 + v337
	v348 = v346 + int32(16)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 52, 4)))
	v350 = v349 + v337
	v352 = v350 + int32(4)
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v357 = v353 | v354&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v357
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(12))), 0, 4))) = v361
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(5))), 0, 2))))
	v370 = v357&int32(-16776961) | v367<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v370
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v377 = v370&int32(-117440513) | v374&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v377
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v377&int32(-939524097) | v381&int32(939524096)
	v389 = v332 + int32(1)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(40))), 0, 4)))
	if base.Ui32(v389) < base.Ui32(int32(base.Ui32(v393)>>(uint(int32(10))%32))&int32(1023)) {
		v332 = v389
		v333 = v390
		v337 = v337 + int32(20)
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v637 = v67
	goto L1
L34:
	;
	goto L33
L35:
	;
	v424 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v412+int32(16))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L8
	} else {
		goto L38
	}
L36:
	;
	v430 = v399
	v431 = v420
	v432 = v419
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+int32(36))), 0, 4))) = v431
	v436 = v430 + v432
	v437 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 6, 2))) = uint16(v437)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 2, 2))) = uint16(v410)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v437)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v437
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4))) = v436 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 2))) = uint16(v410)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 2, 2))))
	if v457 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(36))), 0, 4)))
	v430 = v424
	v431 = v428 + v416
	v432 = v428
	goto L37
L39:
	;
	v637 = v436
	goto L1
L40:
	;
	v462 = v437
	v464 = v437
	goto L43
L41:
	;
	goto L42
L42:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 44, 4)))
	v541 = int32(base.Ui32(v537)>>(uint(int32(10))%32)) & int32(1023)
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 6, 2))))
	if base.Ui32(v541) < base.Ui32(v542) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4)))
	v469 = v468 + v462
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4))) = int32(0)
	v472 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+v472)), 0, 4))) = int32(-1)
	v476 = int32(4)
	v477 = v469 + v476
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))))
	v480 = v478 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))) = uint8(v480)
	v483 = v469 + int32(16)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 52, 4)))
	v485 = v484 + v462
	v487 = v485 + v476
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v492 = v488 | v489&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = v492
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+int32(12))), 0, 4))) = v496
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+int32(5))), 0, 2))))
	v505 = v492&int32(-16776961) | v502<<(uint(v472)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = v505
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	v512 = v505&int32(-117440513) | v509&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = v512
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = v512&int32(-939524097) | v516&int32(939524096)
	v524 = v464 + int32(1)
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 2, 2))))
	if base.Ui32(v524) < base.Ui32(v525) {
		v462 = v462 + int32(20)
		v464 = v524
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	goto L44
L46:
	;
	v544 = v541
	goto L48
L47:
	;
	v544 = v542
	goto L48
L48:
	;
	if v544 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v547 = int32(0)
	v553 = v547
	v554 = v547
	goto L52
L50:
	;
	goto L51
L51:
	;
	goto L39
L52:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4)))
	v560 = v559 + v554
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 4))) = int32(0)
	v563 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+v563)), 0, 4))) = int32(-1)
	v567 = int32(4)
	v568 = v560 + v567
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
	v571 = v569 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))) = uint8(v571)
	v574 = v560 + int32(16)
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 56, 4)))
	v576 = v575 + v553
	v578 = v576 + v567
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 1))))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	v583 = v579 | v580&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = v583
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(12))), 0, 4))) = v587
	v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+int32(5))), 0, 2))))
	v596 = v583&int32(-16776961) | v593<<(uint(v563)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = v596
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v603 = v596&int32(-117440513) | v600&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = v603
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = v603&int32(-939524097) | v607&int32(939524096)
	v615 = v554 + int32(20)
	if v544*int32(20) != v615 {
		v553 = v553 + int32(32)
		v554 = v615
		goto L52
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	goto L53
L55:
	;
	m.G0 = v24 + int32(16)
	return v995
L56:
	;
	v652 = l1 + int32(160)
	v655 = int32(0)
	v664 = v655
	v667 = v655
	v669 = v655
	v671 = l2 + int32(4)
	v672 = v648
	goto L58
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v977
	v995 = int32(0)
	goto L55
L58:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v680 = v679 + v664
	v683 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680+int32(8))), 0, 2))))
	if v683&int32(4095) != 0 {
		v956 = v672
		goto L61
	} else {
		goto L62
	}
L59:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8710552), int32(8704478), int32(1462))
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L8
	} else {
		goto L136
	}
L60:
	;
	goto L59
L61:
	;
	v968 = v667 + int32(1)
	if base.Ui32(v968) < base.Ui32(v956&int32(65535)) {
		v664 = v664 + int32(12)
		v667 = v968
		v669 = v669 + int32(8)
		v671 = v671 + int32(2)
		v672 = v956
		goto L58
	} else {
		goto L135
	}
L62:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	v688 = int32(1023)
	v689 = v687 & v688
	if v689 == v688 {
		v956 = v672
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v689<<(uint(int32(2))%32))), 0, 4)))
	if v696 == int32(-1) {
		v956 = v672
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v700 = v696 * int32(20)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 8, 4)))
	v702 = v700 + v701
	v705 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671+int32(2))), 0, 2))))
	v707 = v705 & int32(49152)
	if v707 == int32(16384) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	if v829 == int32(-1) {
		goto L105
	} else {
		goto L106
	}
L66:
	;
	v710 = m.G1
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+int32(4))), 0, 4)))
	goto L70
L67:
	;
	goto L68
L68:
	;
	if v667 != 0 {
		goto L93
	} else {
		goto L94
	}
L69:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 28, 4)))
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 192, 4)))
	if v740&int32(16) != 0 {
		goto L82
	} else {
		goto L83
	}
L70:
	;
	v715 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v713 == v715 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v717 + int32(1)
	goto L69
L72:
	;
	goto L73
L73:
	;
	v721 = int32(0)
	v724 = base.AtomicRmwCmpxchg32(m, v652, v721, v721, int32(3))
	if v724 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v652)
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L8
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v729 = base.AtomicRmwOr32(m, l1, int32(284), int32(-2147483648))
	if v729 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L76
L78:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v652, v729)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L8
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v713))
	goto L69
L81:
	;
	goto L80
L82:
	;
	v752 = int32(0)
	goto L84
L83:
	;
	v747 = int32(base.Ui32(v740)>>(uint(int32(1))%32)) & int32(7)
	if v747 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v755 = F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m, l0, l2, v752, v667, v24+int32(12), l4)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L8
	} else {
		goto L88
	}
L85:
	;
	v750 = int32(512) << (uint(v747) % 32)
	goto L87
L86:
	;
	v750 = int32(0)
	goto L87
L87:
	;
	v752 = v750
	goto L84
L88:
	;
	if v755 == int32(0) {
		goto L60
	} else {
		goto L89
	}
L89:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v755
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4))) = v759
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))))
	v764 = v762 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))) = uint8(v764)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	v768 = v766 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v768
	if v768 != 0 {
		goto L65
	} else {
		goto L90
	}
L90:
	;
	v770 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v770))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(284), 4))), uint32(v770))
	v776 = int32(3)
	v778 = base.AtomicRmwSub32(m, l1, int32(160), v776)
	if v778 == v776 {
		goto L65
	} else {
		goto L91
	}
L91:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v652)
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L8
	} else {
		goto L92
	}
L92:
	;
	goto L65
L93:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 2))))
	v787 = v783 & int32(16383)
	goto L95
L94:
	;
	v787 = int32(0)
	goto L95
L95:
	;
	if v707 != int32(49152) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4))) = v817
	v822 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))))
	v824 = v822 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))) = uint8(v824)
	goto L65
L97:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131232, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131228, 4)))
	v811 = v806 - v807<<(uint(int32(3))%32) + v669
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v814
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	v817 = v814
	v819 = v816
	goto L96
L98:
	;
	if v707 == int32(32768) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(-2)
	goto L97
L101:
	;
	v792 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v792
	v817 = v792
	v819 = l0 + v787
	goto L96
L102:
	;
	goto L103
L103:
	;
	v798 = v705&int32(16383) - v787
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v798
	if v798 == int32(-2) {
		goto L97
	} else {
		goto L104
	}
L104:
	;
	v817 = v798
	v819 = l0 + v787
	goto L96
L105:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 52, 4)))
	v909 = v908 + v700
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4)))
	if v910 != v911 {
		goto L125
	} else {
		goto L126
	}
L106:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 4, 4)))
	if v832&int32(255) != int32(13) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v840 = int32(base.Ui32(v832)>>(uint(int32(8))%32)) & int32(65535)
	if v840 == v829 {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 36, 4)))
	if v843&int32(1) != 0 {
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 36, 4)))
	if v847&int32(1) == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v977 = int32(37)
	goto L57
L111:
	;
	goto L112
L112:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853+int32(24))), 0, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853+int32(36))), 0, 4)))
	v863 = (v840 + int32(7)) & int32(131064)
	v864 = v859 + v863
	if base.Ui32(v856) < base.Ui32(v864) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	if v886 != 0 {
		goto L119
	} else {
		goto L120
	}
L114:
	;
	v867 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v840)
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L8
	} else {
		goto L117
	}
L115:
	;
	v875 = v853
	v876 = v859
	v877 = v864
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875+int32(36))), 0, 4))) = v877
	v885 = v875 + v876
	goto L113
L117:
	;
	if v867 == int32(0) {
		v885 = int32(0)
		goto L113
	} else {
		goto L118
	}
L118:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867+int32(36))), 0, 4)))
	v875 = v867
	v876 = v873
	v877 = v873 + v863
	goto L116
L119:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4)))
	base.MemoryCopy(m, v885, v887, v886)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v889 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 5, 2))))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v891 = v889 - v890
	if v891 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryFill(m, v885+v890, int32(32), v891)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v895 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 5, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4))) = v885
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4))) = v895
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))))
	v900 = v898 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 4, 1))) = uint8(v900)
	goto L105
L125:
	;
	if v910&int32(256) == int32(0) {
		v947 = v910
		goto L128
	} else {
		goto L129
	}
L126:
	;
	goto L127
L127:
	;
	v952 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v956 = v952
	goto L61
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 12, 4))) = v947
	goto L127
L129:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4)))
	if v917 != int32(-1) {
		v947 = v910
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131236, 1))))
	if v920 != int32(1) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v977 = int32(46)
	goto L57
L132:
	;
	goto L133
L133:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 8, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131240, 4)))
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 116, 4)))
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927+v928&int32(1023)<<(uint(int32(2))%32))), 0, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 131248, 4)))
	F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v934, int32(1265), v936)
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L8
	} else {
		goto L134
	}
L134:
	;
	v939 = v925 + v700
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 16, 4))) = v940
	v942 = int32(0)
	base.Simd_p_fx0(m, v939, v702)
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	v947 = v946
	goto L128
L135:
	;
	v995 = v637
	goto L55
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL32save_index_subquery_explain_infoP13st_join_tableP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	v5 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v5
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
	v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4))))
	v15 = base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(v11)%64))) & v5
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = int32(3)
	goto L3
L2:
	;
	v16 = v5
	goto L3
L3:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = v16 | int32(4)
	goto L6
L5:
	;
	v19 = v16
	goto L6
L6:
	;
	if v15|l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v19
	goto L9
L8:
	;
	goto L9
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v22 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v27 = v25
	v28 = v22
	goto L12
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v30 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v19 | int32(8)
	goto L10
L14:
	;
	v36 = v28 - int32(1)
	if v36 != 0 {
		v27 = v27 + int32(4)
		v28 = v36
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
	goto L10
}
func F__ZL32update_cached_max_statement_timeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v15 float64
	_ = v15
	if l2 == int32(1) {
		v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2064, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1856, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v6, float64(1e+06)))
		return int32(0)
	} else {
		v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27400944, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27400736, 0, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v15, float64(1e+06)))
		return int32(0)
	}
}
func F__ZL33innodb_max_dirty_pages_pct_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 float64
	_ = v10
	var v12 float64
	_ = v12
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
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
	var v39 int32
	_ = v39
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v12 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8)))
	if base.F64_lt(v10, v12) != 0 {
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8841132), int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v10
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8609327), v8)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8))) = v10
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619160, 0, 8))) = v10
				v31 = F___pthread_mutex_unlock(m, int32(27404240))
				mBase = m.M
				v32 = int32(18740352)
				v33 = F___pthread_mutex_lock(m, v32)
				mBase = m.M
				F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					v37 = F___pthread_mutex_unlock(m, v32)
					mBase = m.M
					v39 = F___pthread_mutex_lock(m, int32(27404240))
					mBase = m.M
					m.G0 = v8 + int32(16)
					return
				}
			}
		}
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619160, 0, 8))) = v10
		v31 = F___pthread_mutex_unlock(m, int32(27404240))
		mBase = m.M
		v32 = int32(18740352)
		v33 = F___pthread_mutex_lock(m, v32)
		mBase = m.M
		F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			v37 = F___pthread_mutex_unlock(m, v32)
			mBase = m.M
			v39 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			m.G0 = v8 + int32(16)
			return
		}
	}
}
func F__ZL34get_schema_key_column_usage_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v91 int64
	_ = v91
	var v96 int32
	_ = v96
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v256 int64
	_ = v256
	var v261 int64
	_ = v261
	var v264 int64
	_ = v264
	var v271 int32
	_ = v271
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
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
	var v286 int64
	_ = v286
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v306 int64
	_ = v306
	var v309 int64
	_ = v309
	var v314 int64
	_ = v314
	var v316 int64
	_ = v316
	var v320 int32
	_ = v320
	var v321 int64
	_ = v321
	var v322 int64
	_ = v322
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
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
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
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
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int64
	_ = v668
	var v670 int64
	_ = v670
	var v672 int32
	_ = v672
	var v673 int64
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int64
	_ = v696
	var v697 int64
	_ = v697
	var v702 int64
	_ = v702
	var v705 int64
	_ = v705
	var v712 int32
	_ = v712
	var v713 int64
	_ = v713
	var v714 int64
	_ = v714
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int64
	_ = v727
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int64
	_ = v741
	var v742 int64
	_ = v742
	var v747 int64
	_ = v747
	var v750 int64
	_ = v750
	var v755 int64
	_ = v755
	var v757 int64
	_ = v757
	var v761 int32
	_ = v761
	var v762 int64
	_ = v762
	var v763 int64
	_ = v763
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v835 int32
	_ = v835
	var v860 int32
	_ = v860
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v25 != 0 {
		v860 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v860
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v23 + int32(4)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 260, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 684, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 320, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v37, int32(22))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 644, 4)))
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v860 = int32(1)
	goto L1
L6:
	;
	v835 = F___pthread_mutex_unlock(m, v817)
	mBase = m.M
	goto L5
L7:
	;
	v48 = v45
	v55 = v35
	v66 = int32(0)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 420, 4)))
	v408 = m.T0[v407].(func(*base.Module, int32, int32, int32) int32)(m, v403, l0, v23+int32(4))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L3
	} else {
		goto L91
	}
L10:
	;
	if v36 != v66 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L9
L12:
	;
	v380 = v66 + int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 644, 4)))
	if base.Ui32(v380) < base.Ui32(v381) {
		v48 = v358
		v55 = v55 + int32(120)
		v66 = v380
		goto L10
	} else {
		goto L90
	}
L13:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v68&int32(1) == int32(0) {
		v358 = v48
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v73 == int32(0) {
		v358 = v48
		goto L12
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 72, 4)))
	v86 = int32(0)
	v91 = int64(1)
	v96 = v76
	goto L18
L18:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 424, 4)))
	if v100 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v358 = v356
	goto L12
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 288, 4)))
	base.MemoryCopy(m, v101, v102, v100)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 24, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 48, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32, int32, int32) int32)(m, v110, int32(8609833), int32(3), v114)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 48, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32, int32) int32)(m, v120, v121, v122, v114)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32) int32)(m, v128, v108, v107, v114)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 48, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int32) int32)(m, v134, int32(8609833), int32(3), v114)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v142, v143, v144, v114)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 20, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 48, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32, int32) int32)(m, v150, v151, v152, v114)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 24, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32, int32, int32, int32) int32)(m, v158, v106, v105, v114)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 72, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int64, int32) int32)(m, v164, v91, int32(1))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v170 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v172 = l0 + int32(5244)
	v173 = F___pthread_mutex_lock(m, v172)
	mBase = m.M
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v175 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	goto L33
L33:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 32, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3568, 4))) = v221 + int32(1)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 32, 4)))
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 10112, 8)))
	v229 = v227 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 10112, 8))) = v229
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 48, 4)))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4544, 8)))
	if base.Ui64(v232) < base.Ui64(v229) {
		goto L54
	} else {
		goto L55
	}
L34:
	;
	if v192 == int32(0) {
		v817 = v172
		goto L6
	} else {
		goto L48
	}
L35:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v192 = v176
	goto L34
L36:
	;
	goto L37
L37:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v178 - int32(4) {
	case 0, 1:
		goto L44
	default:
		goto L39
	case 4, 5:
		goto L43
	case 6:
		goto L41
	case 8, 9, 10, 11:
		v190 = int32(1927)
		goto L38
	case 12, 13:
		goto L42
	case 14, 15:
		goto L40
	}
L38:
	;
	v192 = v190
	goto L34
L39:
	;
	v190 = int32(0)
	goto L38
L40:
	;
	v192 = int32(1159)
	goto L34
L41:
	;
	v192 = int32(4052)
	goto L34
L42:
	;
	v192 = int32(1053)
	goto L34
L43:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v184 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v192 = int32(1317)
	goto L34
L45:
	;
	v185 = int32(4192)
	goto L47
L46:
	;
	v185 = int32(1969)
	goto L47
L47:
	;
	v192 = v185
	goto L34
L48:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v195 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	F_my_message(m, v192, v213, int32(0))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L3
	} else {
		goto L53
	}
L50:
	;
	v213 = v195 + int32(4)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v199 = int32(1000)
	v202 = base.I32_div_s(v192-v199, v199)
	v203 = int32(2)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v202<<(uint(v203)%32))), 0, 4)))
	v208 = base.I32_rem_s(v192, v199)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v208<<(uint(v203)%32))), 0, 4)))
	v213 = v212
	goto L49
L53:
	;
	v817 = v172
	goto L6
L54:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v226)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L3
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1064, 4)))
	if v236 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L56
L58:
	;
	if v334 != 0 {
		goto L84
	} else {
		goto L85
	}
L59:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 648, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32) int32)(m, v218, v217)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L3
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 32, 4)))
	v247 = m.G0
	v249 = v247 - int32(16)
	m.G0 = v249
	v252 = F_gettimeofday(m, v249)
	mBase = m.M
	if v252 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v334 = v241
	goto L58
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 8))) = v264
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 10640, 4)))
	if v271 != 0 {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v264
	m.G0 = v249 + int32(16)
	goto L63
L65:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 8)))
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v264 = v255 + v256*int64(1000000)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v264 = v261 + int64(1)
	goto L64
L68:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 648, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32, int32) int32)(m, v218, v217)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L3
	} else {
		goto L72
	}
L69:
	;
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8))) = v272 + (v264 - v273)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 10640, 4))) = int32(0)
	goto L71
L70:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 32, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1064, 4)))
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 8))) = v286 + int64(1)
	v292 = m.G0
	v294 = v292 - int32(16)
	m.G0 = v294
	v297 = F_gettimeofday(m, v294)
	mBase = m.M
	if v297 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 16, 8)))
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 8))) = v309 - v314 + v316
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10640, 4)))
	if v320 != 0 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v309
	m.G0 = v294 + int32(16)
	goto L73
L75:
	;
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 8, 8)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
	v309 = v300 + v301*int64(1000000)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v309 = v306 + int64(1)
	goto L74
L78:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 24, 4)))
	if v328 == int32(0) {
		v334 = v281
		goto L58
	} else {
		goto L82
	}
L79:
	;
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v321 + (v309 - v322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10640, 4))) = int32(0)
	goto L81
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10648, 8))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 10640, 4))) = v328
	goto L83
L83:
	;
	v334 = v281
	goto L58
L84:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 236, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 40, 4)))
	v343 = int32(0)
	v345 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l0, l2, v340, v339+int32(36), v334, v343, v343)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L3
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v353 = v86 + int32(1)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if base.Ui32(v353) < base.Ui32(v354) {
		v86 = v353
		v91 = v91 + int64(1)
		v96 = v96 + int32(28)
		goto L18
	} else {
		goto L89
	}
L87:
	;
	if v345 != 0 {
		goto L5
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	goto L19
L90:
	;
	goto L11
L91:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	if v411 == int32(0) {
		v860 = l3
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v422 = v411
	v429 = v410
	goto L93
L93:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 32, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4)))
	if v435 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v860 = l3
	goto L1
L95:
	;
	v440 = v435
	v449 = v422 + int32(44)
	v452 = v434
	v456 = int32(1)
	goto L98
L96:
	;
	goto L97
L97:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 4, 4)))
	if v814 != 0 {
		v422 = v814
		v429 = v813
		goto L93
	} else {
		goto L186
	}
L98:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 424, 4)))
	if v462 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 288, 4)))
	base.MemoryCopy(m, v463, v464, v462)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 48, 4)))
	v479 = m.T0[v478].(func(*base.Module, int32, int32, int32, int32) int32)(m, v472, int32(8609833), int32(3), v476)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L3
	} else {
		goto L103
	}
L103:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 48, 4)))
	v487 = m.T0[v486].(func(*base.Module, int32, int32, int32, int32) int32)(m, v482, v483, v484, v476)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L3
	} else {
		goto L104
	}
L104:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 8, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 48, 4)))
	v493 = m.T0[v492].(func(*base.Module, int32, int32, int32, int32) int32)(m, v490, v470, v469, v476)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L3
	} else {
		goto L105
	}
L105:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 12, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 48, 4)))
	v501 = m.T0[v500].(func(*base.Module, int32, int32, int32, int32) int32)(m, v496, int32(8609833), int32(3), v476)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L3
	} else {
		goto L106
	}
L106:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 16, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 48, 4)))
	v509 = m.T0[v508].(func(*base.Module, int32, int32, int32, int32) int32)(m, v504, v505, v506, v476)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L3
	} else {
		goto L107
	}
L107:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 20, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 48, 4)))
	v517 = m.T0[v516].(func(*base.Module, int32, int32, int32, int32) int32)(m, v512, v513, v514, v476)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L3
	} else {
		goto L108
	}
L108:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 24, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 48, 4)))
	v523 = m.T0[v522].(func(*base.Module, int32, int32, int32, int32) int32)(m, v520, v467, v466, v476)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 28, 4)))
	v527 = base.I64_extend_i32_u(v456)
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 72, 4)))
	v531 = m.T0[v530].(func(*base.Module, int32, int64, int32) int32)(m, v526, v527, int32(1))
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L3
	} else {
		goto L110
	}
L110:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 32, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 72, 4)))
	v538 = m.T0[v537].(func(*base.Module, int32, int64, int32) int32)(m, v534, v527, int32(1))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L3
	} else {
		goto L111
	}
L111:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 32, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 8, 4)))
	if v542 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))))
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 102, 1))))
	v547 = v543 & (v544 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v547)
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v550 = v549
	goto L114
L113:
	;
	v550 = v540
	goto L114
L114:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 36, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 12, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 4, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 48, 4)))
	v559 = m.T0[v558].(func(*base.Module, int32, int32, int32, int32) int32)(m, v551, v553, v554, v556)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L3
	} else {
		goto L115
	}
L115:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 36, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 4)))
	if v563 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))))
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 102, 1))))
	v568 = v564 & (v565 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))) = uint8(v568)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v571 = v570
	goto L118
L117:
	;
	v571 = v561
	goto L118
L118:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 40, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 4, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 48, 4)))
	v580 = m.T0[v579].(func(*base.Module, int32, int32, int32, int32) int32)(m, v572, v574, v575, v577)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L3
	} else {
		goto L119
	}
L119:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 40, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 8, 4)))
	if v584 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))))
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 102, 1))))
	v589 = v585 & (v586 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))) = uint8(v589)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v592 = v591
	goto L122
L121:
	;
	v592 = v582
	goto L122
L122:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 44, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 4, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 48, 4)))
	v600 = m.T0[v599].(func(*base.Module, int32, int32, int32, int32) int32)(m, v593, v594, v595, v597)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L3
	} else {
		goto L123
	}
L123:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 44, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 8, 4)))
	if v604 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))))
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 102, 1))))
	v609 = v605 & (v606 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))) = uint8(v609)
	goto L126
L125:
	;
	goto L126
L126:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v611 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v613 = l0 + int32(5244)
	v614 = F___pthread_mutex_lock(m, v613)
	mBase = m.M
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v616 != 0 {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 8, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 32, 4)))
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 3568, 4))) = v662 + int32(1)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 8, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 32, 4)))
	v668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 10112, 8)))
	v670 = v668 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 10112, 8))) = v670
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 48, 4)))
	v673 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 4544, 8)))
	if base.Ui64(v673) < base.Ui64(v670) {
		goto L150
	} else {
		goto L151
	}
L130:
	;
	if v633 == int32(0) {
		v817 = v613
		goto L6
	} else {
		goto L144
	}
L131:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	v633 = v617
	goto L130
L132:
	;
	goto L133
L133:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v619 - int32(4) {
	case 0, 1:
		goto L140
	default:
		goto L135
	case 4, 5:
		goto L139
	case 6:
		goto L137
	case 8, 9, 10, 11:
		v631 = int32(1927)
		goto L134
	case 12, 13:
		goto L138
	case 14, 15:
		goto L136
	}
L134:
	;
	v633 = v631
	goto L130
L135:
	;
	v631 = int32(0)
	goto L134
L136:
	;
	v633 = int32(1159)
	goto L130
L137:
	;
	v633 = int32(4052)
	goto L130
L138:
	;
	v633 = int32(1053)
	goto L130
L139:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v625 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v633 = int32(1317)
	goto L130
L141:
	;
	v626 = int32(4192)
	goto L143
L142:
	;
	v626 = int32(1969)
	goto L143
L143:
	;
	v633 = v626
	goto L130
L144:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v636 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	F_my_message(m, v633, v654, int32(0))
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L3
	} else {
		goto L149
	}
L146:
	;
	v654 = v636 + int32(4)
	goto L145
L147:
	;
	goto L148
L148:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v640 = int32(1000)
	v643 = base.I32_div_s(v633-v640, v640)
	v644 = int32(2)
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639+v643<<(uint(v644)%32))), 0, 4)))
	v649 = base.I32_rem_s(v633, v640)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+v649<<(uint(v644)%32))), 0, 4)))
	v654 = v653
	goto L145
L149:
	;
	v817 = v613
	goto L6
L150:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v667)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L3
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1064, 4)))
	if v677 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L152
L154:
	;
	if v775 != 0 {
		goto L180
	} else {
		goto L181
	}
L155:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 648, 4)))
	v682 = m.T0[v681].(func(*base.Module, int32, int32) int32)(m, v659, v658)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L3
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 8, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 32, 4)))
	v688 = m.G0
	v690 = v688 - int32(16)
	m.G0 = v690
	v693 = F_gettimeofday(m, v690)
	mBase = m.M
	if v693 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	v775 = v682
	goto L154
L159:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 16, 8))) = v705
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 10640, 4)))
	if v712 != 0 {
		goto L165
	} else {
		goto L166
	}
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v705
	m.G0 = v690 + int32(16)
	goto L159
L161:
	;
	v696 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 8, 8)))
	v697 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 8)))
	v705 = v696 + v697*int64(1000000)
	goto L160
L162:
	;
	goto L163
L163:
	;
	v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v705 = v702 + int64(1)
	goto L160
L164:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 648, 4)))
	v722 = m.T0[v721].(func(*base.Module, int32, int32) int32)(m, v659, v658)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L3
	} else {
		goto L168
	}
L165:
	;
	v713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 8)))
	v714 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 8))) = v713 + (v705 - v714)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 10640, 4))) = int32(0)
	goto L167
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 8, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 32, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1064, 4)))
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 8))) = v727 + int64(1)
	v733 = m.G0
	v735 = v733 - int32(16)
	m.G0 = v735
	v738 = F_gettimeofday(m, v735)
	mBase = m.M
	if v738 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	v755 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 16, 8)))
	v757 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 8, 8))) = v750 - v755 + v757
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 10640, 4)))
	if v761 != 0 {
		goto L175
	} else {
		goto L176
	}
L170:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v750
	m.G0 = v735 + int32(16)
	goto L169
L171:
	;
	v741 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 8, 8)))
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 8)))
	v750 = v741 + v742*int64(1000000)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v747 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v750 = v747 + int64(1)
	goto L170
L174:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 24, 4)))
	if v769 == int32(0) {
		v775 = v722
		goto L154
	} else {
		goto L178
	}
L175:
	;
	v762 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 8)))
	v763 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 8))) = v762 + (v750 - v763)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 10640, 4))) = int32(0)
	goto L177
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 10648, 8))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 10640, 4))) = v769
	goto L179
L179:
	;
	v775 = v722
	goto L154
L180:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 236, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 40, 4)))
	v784 = int32(0)
	v786 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l0, l2, v781, v780+int32(36), v775, v784, v784)
	mBase = m.M
	v787 = m.ExcPending
	if v787 != 0 {
		goto L3
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 4, 4)))
	if v792 != 0 {
		v440 = v792
		v449 = v459
		v452 = v791
		v456 = v456 + int32(1)
		goto L98
	} else {
		goto L185
	}
L183:
	;
	if v786 != 0 {
		goto L5
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	goto L99
L186:
	;
	goto L94
}
func F__ZL34update_global_user_stats_with_userP3THDP13st_user_statsx(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int64
	_ = v5
	var v9 float64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v16 float64
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 792, 8)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10496, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 792, 8))) = v4 + (l2 - v5)
	v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 984, 8)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3864, 8)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5024, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 984, 8))) = base.F64_add(v9, base.F64_convert_i64_u(v10-v11))
	v16 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 992, 8)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3856, 8)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5016, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 992, 8))) = base.F64_add(v16, base.F64_convert_i64_u(v17-v18))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 880, 8)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4944, 8)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10528, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 880, 8))) = v23 + (v24 - v25)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 888, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3792, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 888, 8))) = v29 + (v30 - v31)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 896, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4984, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 896, 8))) = v35 + (v36 - v37)
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 872, 8)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3808, 8)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4968, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 872, 8))) = v41 + (v42 - v43)
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 816, 8)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3800, 8)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4960, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 816, 8))) = v47 + (v48 - v49)
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 840, 8)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4720, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 840, 8))) = v53 + base.I64_extend_i32_u(v54-v55)
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 848, 8)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3496, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4656, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 848, 8))) = v60 + base.I64_extend_i32_u(v61-v62)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 832, 8)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3556, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4716, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 832, 8))) = v67 + base.I64_extend_i32_u(v68-v69)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 800, 8)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4672, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3508, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4668, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3512, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 800, 8))) = v74 + base.I64_extend_i32_u(v75+(v76-(v77+v78)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 8)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3512, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4672, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 808, 8))) = v85 + base.I64_extend_i32_u(v86-v87)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 8)))
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10504, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 8))) = v92 + v93
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 912, 8)))
	v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10508, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 912, 8))) = v96 + v97
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 920, 8)))
	v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10512, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 920, 8))) = v100 + v101
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 928, 8)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3492, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4652, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 928, 8))) = v104 + base.I64_extend_i32_u(v105-v106)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 8)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3596, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3552, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4712, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4756, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 8))) = v111 + base.I64_extend_i32_u(v112+v113-(v115+v116))
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 968, 8)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4924, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 968, 8))) = v122 + base.I64_extend_i32_u(v123-v124)
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 976, 8)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3760, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4920, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 976, 8))) = v129 + base.I64_extend_i32_u(v130-v131)
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 944, 8)))
	v137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3764, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 944, 8))) = v136 + v137
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 952, 8)))
	v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3768, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 952, 8))) = v140 + v141
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 960, 8)))
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3772, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 960, 8))) = v144 + v145
	return
}
func F__ZL36check_auto_increment_lower_than_nextP3THDPK14HA_CREATE_INFOP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v12&int32(1) == int32(0) {
		m.G0 = v10 + int32(80)
		return
	} else {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
		if v17 == int64(0) {
			m.G0 = v10 + int32(80)
			return
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
			if v20 == int32(0) {
				m.G0 = v10 + int32(80)
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 320, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v23, int32(64))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 184, 8)))
					v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
					if base.Ui64(v30) <= base.Ui64(v31) {
						m.G0 = v10 + int32(80)
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 760, 4)))
						v37 = v10 + int32(48)
						v39 = F_longlong10_to_str(m, v31, v37, int32(-10))
						mBase = m.M
						v41 = v10 + int32(16)
						v43 = F_longlong10_to_str(m, v30, v41, int32(-10))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8727563)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8781664)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(4190), v35, v10)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							m.G0 = v10 + int32(80)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZL36create_json_schema_unevaluated_itemsP3THD(m *base.Module, l0 int32) int32 {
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
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(18584248)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16745960)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
		} else {
		}
		return v6
	}
}
func F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v66 int32
	_ = v66
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int64
	_ = v111
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 float64
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v178 float64
	_ = v178
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v292 int64
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v315 int64
	_ = v315
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v323 int64
	_ = v323
	var v333 int64
	_ = v333
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v435 int64
	_ = v435
	var v438 int64
	_ = v438
	v3 = int32(0)
	v15 = l1 + int32(48)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v19 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v28 = int32(base.Ui32(v22+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v16 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	base.MemoryFill(m, v29, int32(0), v28)
	goto L6
L5:
	;
	goto L6
L6:
	;
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v37 = v18
	goto L10
L8:
	;
	goto L9
L9:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	return v81
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(22))), 0, 2))))
	v53 = v51 - int32(1)
	v58 = v48 + int32(base.Ui32(v53)>>(uint(int32(3))%32))&int32(536870904)
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v59 | int64(1)<<(uint(base.I64_extend_i32_u(v53))%64)
	v66 = v37 + int32(28)
	if base.Ui32(v66) < base.Ui32(v18+v16*int32(28)) {
		v37 = v66
		goto L10
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	goto L11
L13:
	;
	return v83 + int64(1)
L14:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v92 = v18 + int32(22)
	v93 = v3
	goto L17
L15:
	;
	if base.Ui64(v184) <= base.Ui64(v186) {
		goto L13
	} else {
		goto L36
	}
L16:
	;
	if v93 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L17:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	v104 = int32(1)
	v105 = v103 - v104
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(base.Ui32(v105)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v111)>>(uint(base.I64_extend_i32_u(v105))%64)))&v104 != 0 {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 8)))
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v184 = v123
	v186 = v124
	goto L15
L19:
	;
	v120 = v93 + int32(1)
	if v16 != v120 {
		v92 = v92 + int32(28)
		v93 = v120
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 8)))
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v130 = int32(1)
	v131 = v93 - v130
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v132 == v130 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v156 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v131<<(uint(int32(3))%32))), 0, 8)))
	v154 = base.F64_div(base.F64_convert_i64_u(v140), float64(100000))
	goto L22
L24:
	;
	goto L25
L25:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
	if v144 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v154 = float64(0)
	goto L22
L27:
	;
	goto L28
L28:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v131<<(uint(int32(2))%32))), 0, 4)))
	v154 = base.F64_convert_i32_u(v151)
	goto L22
L29:
	;
	v184 = v128
	v186 = base.I64_trunc_sat_f64_u(base.F64_mul(v154, base.F64_div(base.F64_convert_i64_u(v129), v178)))
	goto L15
L30:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v93<<(uint(int32(3))%32))), 0, 8)))
	v178 = base.F64_div(base.F64_convert_i64_u(v164), float64(100000))
	goto L29
L31:
	;
	goto L32
L32:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
	if v168 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v178 = float64(0)
	goto L29
L34:
	;
	goto L35
L35:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v93<<(uint(int32(2))%32))), 0, 4)))
	v178 = base.F64_convert_i32_u(v175)
	goto L29
L36:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v202 = int32(63)
	v204 = int32(6)
	v205 = int32(base.Ui32(v201+v202) >> (uint(v204) % 32))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
	v210 = int32(base.Ui32(v206+v202) >> (uint(v204) % 32))
	v212 = v210 - int32(1)
	if base.Ui32(v205) < base.Ui32(v212) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v333 = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i64_u(v83), base.F64_convert_i64_u(v184)), base.F64_convert_i64_u(v186)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
	if v16 != int32(1) {
		goto L63
	} else {
		goto L64
	}
L38:
	;
	if base.Ui32(v210) <= base.Ui32(v205) {
		goto L59
	} else {
		goto L60
	}
L39:
	;
	v214 = v205
	goto L41
L40:
	;
	v214 = v212
	goto L41
L41:
	;
	if v214 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v301 = v199
	v304 = v200
	goto L38
L43:
	;
	goto L44
L44:
	;
	v221 = v199 + v214<<(uint(int32(3))%32)
	v223 = v199 + int32(8)
	if base.Ui32(v223) < base.Ui32(v221) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v281 = v268
	v284 = v271
	goto L56
L46:
	;
	v268 = v199
	v271 = v200
	goto L45
L47:
	;
	v225 = v221
	goto L49
L48:
	;
	v225 = v223
	goto L49
L49:
	;
	v226 = v199 ^ int32(-1) + v225
	if base.Ui32(v226) < base.Ui32(int32(40)) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v200-v199) {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v232 = int32(3)
	v235 = int32(base.Ui32(v226)>>(uint(v232)%32)) + int32(1)
	v237 = v235 & int32(1073741822)
	v239 = v237 << (uint(v232) % 32)
	v240 = v200 + v239
	v241 = v239 + v199
	v245 = v199
	v246 = v200
	v251 = v237
	goto L52
L52:
	;
	v255 = int32(0)
	base.Simd_p_fx0(m, v246, v245)
	v259 = int32(16)
	v264 = v251 - int32(2)
	if v264 != 0 {
		v245 = v245 + v259
		v246 = v246 + v259
		v251 = v264
		goto L52
	} else {
		goto L54
	}
L53:
	;
	if v237 == v235 {
		v301 = v241
		v304 = v240
		goto L38
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	v268 = v241
	v271 = v240
	goto L45
L56:
	;
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8))) = v292
	v294 = int32(8)
	v295 = v284 + v294
	v297 = v281 + v294
	if base.Ui32(v297) < base.Ui32(v221) {
		v281 = v297
		v284 = v295
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v301 = v297
	v304 = v295
	goto L38
L58:
	;
	goto L57
L59:
	;
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8)))
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8)))
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8))) = v313&(v314^v315) ^ v314
	goto L61
L60:
	;
	goto L61
L61:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8)))
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8))) = v322 & (v323 ^ int64(-1))
	goto L37
L62:
	;
	v435 = int64(1)
	if base.Ui64(v333) <= base.Ui64(v435) {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v343 = v334
	v344 = v16 & int32(-2)
	goto L66
L64:
	;
	v396 = v334
	goto L65
L65:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 22, 2))))
	v410 = v408 - int32(1)
	v415 = v407 + int32(base.Ui32(v410)>>(uint(int32(3))%32))&int32(536870904)
	v416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 8))) = v416 | int64(1)<<(uint(base.I64_extend_i32_u(v410))%64)
	goto L62
L66:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(22))), 0, 2))))
	v358 = int32(1)
	v359 = v357 - v358
	v360 = int32(3)
	v362 = int32(536870904)
	v364 = v354 + int32(base.Ui32(v359)>>(uint(v360)%32))&v362
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 8)))
	v366 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 8))) = v365 | v366<<(uint(base.I64_extend_i32_u(v359))%64)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(50))), 0, 2))))
	v376 = v374 - v358
	v381 = v371 + int32(base.Ui32(v376)>>(uint(v360)%32))&v362
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 8))) = v382 | v366<<(uint(base.I64_extend_i32_u(v376))%64)
	v389 = v343 + int32(56)
	v391 = v344 - int32(2)
	if v391 != 0 {
		v343 = v389
		v344 = v391
		goto L66
	} else {
		goto L68
	}
L67:
	;
	if v16&int32(1) == int32(0) {
		goto L62
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v396 = v389
	goto L65
L70:
	;
	v438 = v435
	goto L72
L71:
	;
	v438 = v333
	goto L72
L72:
	;
	return v438
}
func F__ZL36row_sel_dequeue_cached_row_for_mysqlPhP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v16<<(uint(int32(2))%32))), 136, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 1))))
	if v21 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	v219 = int32(1)
	v220 = v218 - v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v220
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v220 != 0 {
		goto L48
	} else {
		goto L49
	}
L2:
	;
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v28&int32(130944) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v121) {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v39 = int32(68)
	v41 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	m.G0 = v26 + int32(16)
	goto L1
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v44 = v43 + v39
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v100 = v41 + int32(1)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v100) < base.Ui32(int32(base.Ui32(v101)>>(uint(int32(7))%32))&int32(1023)) {
		v39 = v39 + int32(72)
		v41 = v100
		goto L8
	} else {
		goto L22
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(44))), 0, 4)))
	v49 = v20 + v48
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(24))), 0, 4)))
	if v52 != int32(15) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v74 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(40))), 0, 4)))
	v74 = v72
	goto L12
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(28))), 0, 4)))
	if v57 == int32(6) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v63 = v44 - int32(20)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = F__Z27row_mysql_read_true_varcharPmPKhm(m, v26+int32(12), v49, v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v74 = v67 + v68
	goto L12
L18:
	;
	base.MemoryCopy(m, l0+v48, v49, v74)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(32))), 0, 4)))
	if v79 == int32(0) {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(36))), 0, 4)))
	v85 = l0 + v84
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v20)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v91 = (v87^v88)&v79 ^ v88
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v91)
	goto L10
L22:
	;
	goto L9
L23:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v128 = int32(base.Ui32(v124)>>(uint(int32(17))%32)) & int32(1023)
	if v128 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	if v121 == int32(0) {
		goto L1
	} else {
		goto L47
	}
L26:
	;
	base.MemoryCopy(m, l0, v20, v128)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v130&int32(130944) == int32(0) {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v139 = v130
	v140 = int32(68)
	v142 = v3
	goto L30
L30:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v148 = v147 + v140
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v149 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L1
L32:
	;
	v198 = v142 + int32(1)
	if base.Ui32(v198) < base.Ui32(int32(base.Ui32(v193)>>(uint(int32(7))%32))&int32(1023)) {
		v139 = v193
		v140 = v140 + int32(72)
		v142 = v198
		goto L30
	} else {
		goto L46
	}
L33:
	;
	if v139&int32(8) == int32(0) {
		v193 = v139
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(44))), 0, 4)))
	v163 = v20 + v162
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(24))), 0, 4)))
	if v166 != int32(15) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	if v155&int32(8192) == int32(0) {
		v193 = v139
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if v188 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(40))), 0, 4)))
	v188 = v186
	goto L38
L40:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(28))), 0, 4)))
	if v171 == int32(6) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v177 = v148 - int32(20)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v179 = F__Z27row_mysql_read_true_varcharPmPKhm(m, v14+int32(12), v163, v178)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L16
	} else {
		goto L42
	}
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v188 = v181 + v182
	goto L38
L43:
	;
	base.MemoryCopy(m, l0+v162, v163, v188)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v193 = v191
	goto L32
L46:
	;
	goto L31
L47:
	;
	base.MemoryCopy(m, l0, v20, v121)
	goto L1
L48:
	;
	v226 = v222 + v219
	goto L50
L49:
	;
	v226 = int32(0)
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v226
	m.G0 = v14 + int32(16)
	return
}
func F__ZL37get_next_field_for_derived_key_simplePh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v15 = v6
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(16))), 0, 4)))
	if v21 != v12 {
		v31 = v15
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v33 == v12 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L5
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(20))), 0, 4)))
	if v25 != v11 {
		v31 = v15
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v28 = v15 + int32(56)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v29 == v13 {
		v15 = v28
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v31 = v28
	goto L6
L10:
	;
	v35 = v31
	goto L12
L11:
	;
	v35 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
	return v11
}
func F__ZL37i_s_tablespaces_encryption_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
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
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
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
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int64
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int64
	_ = v375
	var v376 int32
	_ = v376
	var v377 int64
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int64
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v498 int32
	_ = v498
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(80)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v17 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(80)
	return v539
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v20
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v14+int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v32 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v33 = int32(18739476)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739476, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739476, 0, 4))) = v35 + int32(1)
	v40 = int32(18739480)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739480, 0, 4)))
	if v41 != v40 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v539 = v4
	goto L1
L7:
	;
	v51 = v41
	goto L11
L8:
	;
	v524 = v4
	v526 = v35
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739476, 0, 4))) = v526
	v529 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v539 = v524
	goto L1
L10:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739476, 0, 4)))
	v524 = v510
	v526 = v512 - int32(1)
	goto L9
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	if v55 == int32(-2) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v510 = int32(0)
	goto L10
L13:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v498 != int32(18739480) {
		v51 = v498
		goto L11
	} else {
		goto L145
	}
L14:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 122, 1))))
	if v58 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v51, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v60) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v65 = base.AtomicRmwAdd32(m, v51, int32(76), int32(1))
	v67 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L17
L17:
	;
	v69 = v51 + int32(80)
	v72 = F___pthread_rwlock_tryrdlock(m, v69)
	mBase = m.M
	if v72 != int32(10) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 116, 4)))
	v146 = v14 + int32(44)
	v147 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 32, 4))) = v147
	v149, v149__h = 0x0, 0x0
	v150 = int32(16)
	base.Simd_p_v128_store(m, v146, v150, v149, v149__h)
	base.Simd_p_v128_store(m, v146, v147, v149, v149__h)
	v156 = v51 - v150
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 132, 4)))
	if v157 == v147 {
		goto L45
	} else {
		goto L46
	}
L20:
	;
	goto L18
L21:
	;
	goto L20
L22:
	;
	v77 = int32(-100)
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v79 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v92 = F___pthread_rwlock_tryrdlock(m, v69)
	mBase = m.M
	if v92 != int32(10) {
		goto L21
	} else {
		goto L31
	}
L25:
	;
	goto L24
L26:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v82 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v83 = base.AtomicFence(m)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v84 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v87 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v88 = base.AtomicFence(m)
	v90 = v77 + int32(2)
	if v90 != 0 {
		v77 = v90
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	goto L32
L32:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v99 = int32(2147483647)
	if v98&v99 != v99 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L21
L34:
	;
	v134 = F___pthread_rwlock_tryrdlock(m, v69)
	mBase = m.M
	if v134 == int32(10) {
		goto L32
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v110 = base.AtomicRmwCmpxchg32(m, v69, int32(4), v106, v106+int32(1))
	if v106 != v110 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v112 = int32(-1)
	v114 = base.AtomicRmwCmpxchg32(m, v69, int32(0), v98, v112)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	v117 = F___timedwait(m, v69, v112)
	mBase = m.M
	goto L39
L38:
	;
	goto L37
L39:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v125 = base.AtomicRmwCmpxchg32(m, v69, int32(4), v121, v121-int32(1))
	if v121 != v125 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v117 == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v117 != int32(27) {
		goto L21
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	goto L33
L45:
	;
	F__ZL25fil_crypt_read_crypt_dataP11fil_space_t(m, v156)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(-1)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 132, 4)))
	if v164 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L47
L49:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 4)))
	if v206 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v167
	v170 = v164 + int32(100)
	v171 = F___pthread_mutex_lock(m, v170)
	mBase = m.M
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v172
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 20, 4))) = v178
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 144, 4)))
	if v180 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v194 = F___pthread_mutex_unlock(m, v170)
	mBase = m.M
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if v196 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 161, 1))))
	if v183 != int32(1) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 24, 1))) = uint8(v186)
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 161, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 25, 1))) = uint8(v188)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 28, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 32, 4))) = v192
	goto L51
L55:
	;
	goto L54
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 92, 4)))
	if v199 == int32(0) {
		goto L49
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v202 = F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m, v164)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L5
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 12, 4))) = v202
	goto L49
L61:
	;
	goto L128
L62:
	;
	v446 = int32(1)
	goto L61
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	if v209 != v210 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v212 = int32(0)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 72, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int64, int32) int32)(m, v213, base.I64_extend_i32_u(v209), int32(1))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	if v218 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L66
	}
L66:
	;
	v221 = v14 + int32(36)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 32, 4)))
	switch v228 + int32(2) {
	case 0:
		goto L70
	default:
		goto L69
	case 2:
		v264 = int32(13)
		v265 = int32(8571903)
		goto L68
	}
L67:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v270 != 0 {
		goto L79
	} else {
		goto L80
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v265
	goto L67
L69:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v235-int32(1)) < base.Ui32(v228) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v264 = int32(16)
	v265 = int32(8412101)
	goto L68
L71:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v228) < base.Ui32(v241+v235) {
		v264 = int32(0)
		v265 = int32(0)
		goto L68
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 52, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v248 = F_strchr(m, v246, int32(47))
	mBase = m.M
	v250 = v248
	v251 = v246
	goto L75
L74:
	;
	goto L73
L75:
	;
	v256 = v250 + int32(1)
	v258 = F_strchr(m, v256, int32(47))
	mBase = m.M
	if v258 != 0 {
		v250 = v258
		v251 = v256
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v259 = F_strlen(m, v251)
	mBase = m.M
	v264 = v259 - int32(4)
	v265 = v251
	goto L68
L77:
	;
	goto L76
L78:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v339 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 72, 4)))
	v343 = m.T0[v342].(func(*base.Module, int32, int64, int32) int32)(m, v338, v339, int32(1))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L5
	} else {
		goto L93
	}
L79:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 48, 4)))
	v277 = m.T0[v276].(func(*base.Module, int32, int32, int32, int32) int32)(m, v271, v270, v272, v274)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L5
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v289) <= base.Ui32(v291-int32(1)) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	if v277 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L83
	}
L83:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4)))
	if v280 == int32(0) {
		goto L78
	} else {
		goto L84
	}
L84:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 102, 1))))
	v287 = v283 & (v284 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))) = uint8(v287)
	goto L78
L85:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	if v329 == int32(0) {
		goto L78
	} else {
		goto L92
	}
L86:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v296+v291) <= base.Ui32(v289) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v289
	v304 = F_snprintf(m, v14+int32(21), int32(15), int32(8428581), v14)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L5
	} else {
		goto L88
	}
L88:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v308 = v14 + int32(21)
	v311 = F_strlen(m, v308)
	mBase = m.M
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 48, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int32, int32, int32) int32)(m, v306, v308, v311, v313)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L5
	} else {
		goto L89
	}
L89:
	;
	if v316 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L90
	}
L90:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	if v319 == int32(0) {
		goto L78
	} else {
		goto L91
	}
L91:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 102, 1))))
	v326 = v322 & (v323 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v326)
	goto L78
L92:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 102, 1))))
	v334 = v332 | v333
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))) = uint8(v334)
	goto L78
L93:
	;
	if v343 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L94
	}
L94:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 72, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32, int64, int32) int32)(m, v345, v346, int32(1))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L5
	} else {
		goto L95
	}
L95:
	;
	if v350 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L96
	}
L96:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v353 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 72, 4)))
	v357 = m.T0[v356].(func(*base.Module, int32, int64, int32) int32)(m, v352, v353, int32(1))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L5
	} else {
		goto L97
	}
L97:
	;
	if v357 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L98
	}
L98:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4)))
	v360 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 72, 4)))
	v364 = m.T0[v363].(func(*base.Module, int32, int64, int32) int32)(m, v359, v360, int32(1))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L5
	} else {
		goto L99
	}
L99:
	;
	if v364 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L100
	}
L100:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 32, 4)))
	v367 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 72, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32, int64, int32) int32)(m, v366, v367, int32(1))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L5
	} else {
		goto L101
	}
L101:
	;
	if v371 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L102
	}
L102:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
	v375 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 69, 1))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v376 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v377 = int64(1)
	goto L105
L104:
	;
	v377 = v375
	goto L105
L105:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 72, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32, int64, int32) int32)(m, v373, v377, int32(1))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L5
	} else {
		goto L106
	}
L106:
	;
	if v381 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L107
	}
L107:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4)))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v385 == int32(1) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v435 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v143)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L5
	} else {
		goto L126
	}
L109:
	;
	if v384 != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	if v384 != 0 {
		goto L122
	} else {
		goto L123
	}
L112:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 102, 1))))
	v392 = v388 & (v389 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v392)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4)))
	v395 = v394
	goto L114
L113:
	;
	v395 = v383
	goto L114
L114:
	;
	v396 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 72, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32, int64, int32) int32)(m, v395, v396, int32(1))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L5
	} else {
		goto L115
	}
L115:
	;
	if v400 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L116
	}
L116:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 28, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
	if v403 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 102, 1))))
	v408 = v404 & (v405 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v408)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 28, 4)))
	v411 = v410
	goto L119
L118:
	;
	v411 = v402
	goto L119
L119:
	;
	v412 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 72, 4)))
	v416 = m.T0[v415].(func(*base.Module, int32, int64, int32) int32)(m, v411, v412, int32(1))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L5
	} else {
		goto L120
	}
L120:
	;
	if v416 == int32(0) {
		goto L108
	} else {
		goto L121
	}
L121:
	;
	v446 = v212
	goto L61
L122:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 102, 1))))
	v422 = v420 | v421
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v422)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 28, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 8, 4)))
	if v425 == int32(0) {
		goto L108
	} else {
		goto L125
	}
L125:
	;
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 102, 1))))
	v430 = v428 | v429
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))) = uint8(v430)
	goto L108
L126:
	;
	if v435 != 0 {
		v446 = v212
		goto L61
	} else {
		goto L127
	}
L127:
	;
	goto L62
L128:
	;
	goto L132
L129:
	;
	v484 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v485 = int32(1)
	v487 = base.AtomicRmwSub32(m, v51, int32(76), v485)
	if v446 == int32(0) {
		v510 = v485
		goto L10
	} else {
		goto L144
	}
L131:
	;
	goto L129
L132:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v459 = int32(1)
	v463 = v458 & int32(2147483647)
	if v463 != v459 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v470 != 0 {
		goto L141
	} else {
		goto L142
	}
L134:
	;
	v466 = v458 - v459
	goto L136
L135:
	;
	v466 = int32(0)
	goto L136
L136:
	;
	if v463 != int32(2147483647) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v470 = v466
	goto L139
L138:
	;
	v470 = int32(0)
	goto L139
L139:
	;
	v472 = base.AtomicRmwCmpxchg32(m, v69, int32(0), v458, v470)
	if v472 != v458 {
		goto L132
	} else {
		goto L140
	}
L140:
	;
	goto L133
L141:
	;
	goto L131
L142:
	;
	v474 = int32(0)
	if base.B2i32(v457 == v474)&base.B2i32(v474 <= v458) != 0 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	F___wasilibc_futex_wake_wasix(m, v69, v463)
	mBase = m.M
	goto L141
L144:
	;
	goto L13
L145:
	;
	goto L12
}
func F__ZL38buf_LRU_check_size_of_non_data_objectsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v11 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v11 != 0 {
		m.G0 = v7 + int32(32)
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
		v16 = v13 + v15
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740580, 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739856, 0, 4)))
		v23 = v20 + v22
		v24 = v18 - v23
		v26 = base.I32_div_u_s(v24, int32(20))
		if base.Ui32(v16) < base.Ui32(v26) {
			if v23 == int32(0) {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(base.Ui32(v24) >> (uint(int32(20)-v71) % 32))
				F__Z15sql_print_errorPKcz(m, int32(8533331), v7)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_abort(m)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZN10buf_pool_t8LRU_warnEv(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))))
					v35 = base.I32_div_u_s(v24, int32(3))
					if base.Ui32(v35) <= base.Ui32(v16) {
						if v33&int32(1) == int32(0) {
						} else {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742796, 0, 1))) = uint8(v91)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))) = uint8(v91)
						}
						m.G0 = v7 + int32(32)
						return
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
						if (v33|base.B2i32(v38 == int32(0)))&int32(1) != 0 {
							m.G0 = v7 + int32(32)
							return
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32(v24) >> (uint(int32(20)-v46) % 32))
							F__Z17sql_print_warningPKcz(m, int32(8834718), v7+int32(16))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v56 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742796, 0, 1))) = uint8(v56)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))) = uint8(v56)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								m.T0[v66].(func(*base.Module, int32, int32, int32))(m, v62, int32(0), int32(15000))
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(32)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))))
			v35 = base.I32_div_u_s(v24, int32(3))
			if base.Ui32(v35) <= base.Ui32(v16) {
				if v33&int32(1) == int32(0) {
				} else {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742796, 0, 1))) = uint8(v91)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))) = uint8(v91)
				}
				m.G0 = v7 + int32(32)
				return
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
				if (v33|base.B2i32(v38 == int32(0)))&int32(1) != 0 {
					m.G0 = v7 + int32(32)
					return
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32(v24) >> (uint(int32(20)-v46) % 32))
					F__Z17sql_print_warningPKcz(m, int32(8834718), v7+int32(16))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v56 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742796, 0, 1))) = uint8(v56)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617460, 0, 1))) = uint8(v56)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742912, 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
						m.T0[v66].(func(*base.Module, int32, int32, int32))(m, v62, int32(0), int32(15000))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(32)
							return
						}
					}
				}
			}
		}
	}
}
