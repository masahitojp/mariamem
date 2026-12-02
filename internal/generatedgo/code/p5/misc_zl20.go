package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL20binlog_savepoint_setP3THDPv(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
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
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(1264)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 232, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 8))) = int64(4398046512128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 216, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4))) = v11 + int32(240)
	goto L3
L1:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 1))))
	if v235 == int32(1) {
		goto L89
	} else {
		goto L90
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(16752132)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 72, 4)))
	if v200 != 0 {
		goto L74
	} else {
		goto L75
	}
L3:
	;
	v25 = v11 + int32(220)
	v28 = F__ZN13Binary_string4copyEPKcm(m, v25, int32(8925270), int32(10))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 376, 4)))
	if v143 == int32(2) {
		goto L60
	} else {
		goto L61
	}
L5:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 1))))
	if v122 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L6:
	;
	v30 = int32(1)
	if v28 != 0 {
		v232 = v30
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2404, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(2408))), 0, 4)))
	v38 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v11+int32(216), v34, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v38 != 0 {
		v232 = v30
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	if v82 != 0 {
		goto L37
	} else {
		goto L38
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v61 != 0 {
		goto L22
	} else {
		goto L23
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v41&int32(-2) != int32(2) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v46 = int32(0)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
	if v48 != int32(5) {
		v80 = v46
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v51 == int32(0) {
		v80 = v46
		goto L10
	} else {
		goto L17
	}
L17:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v51, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v59 = int32(0)
	goto L20
L19:
	;
	v59 = v51
	goto L20
L20:
	;
	v80 = v59
	goto L10
L21:
	;
	v80 = v78
	goto L10
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v78 = v62
	goto L21
L23:
	;
	goto L24
L24:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v64 - int32(4) {
	case 0, 1:
		goto L31
	default:
		goto L26
	case 4, 5:
		goto L30
	case 6:
		goto L28
	case 8, 9, 10, 11:
		v76 = int32(1927)
		goto L25
	case 12, 13:
		goto L29
	case 14, 15:
		goto L27
	}
L25:
	;
	v78 = v76
	goto L21
L26:
	;
	v76 = int32(0)
	goto L25
L27:
	;
	v78 = int32(1159)
	goto L21
L28:
	;
	v78 = int32(4052)
	goto L21
L29:
	;
	v78 = int32(1053)
	goto L21
L30:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v70 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v78 = int32(1317)
	goto L21
L32:
	;
	v71 = int32(4192)
	goto L34
L33:
	;
	v71 = int32(1969)
	goto L34
L34:
	;
	v78 = v71
	goto L21
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
	v97 = int32(1)
	v100 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v11, l0, v95, v96, v97, int32(0), v97, v80)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L43
	}
L36:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v90)), 0, 1))) = uint8(v92)
	goto L35
L37:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 228, 4)))
	if base.Ui32(v81) < base.Ui32(v83) {
		v90 = v82
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v87 = F__ZN13Binary_string11realloc_rawEm(m, v25, v81+int32(1))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	if v87 != 0 {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	v90 = v89
	goto L36
L43:
	;
	goto L44
L44:
	;
	v102 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v100)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L4
L46:
	;
	v107 = int32(m.ExcTag)
	v108 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v111 = F__ZN15Query_log_eventD2Ev(m, v100)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L50
	}
L47:
	;
	if v102 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v104 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	{
		m.ExcTag = uint32(v107)
		m.ExcVals[0] = uint64(v108)
		m.ExcPending = 1
	}
	goto L5
L51:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 1))) = uint8(v125)
	goto L54
L52:
	;
	goto L53
L53:
	;
	{
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L58
L54:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	F_my_free(m, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	return int32(0)
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v146 = int32(40)
	goto L62
L61:
	;
	v146 = int32(16)
	goto L62
L62:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(272)+v146)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 300, 4)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 272, 8)))
	v153 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 528, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.I64_extend_i32_s(v148-v149) + (v152 - v153)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v158 == int32(0) {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v162 = v104 + int32(1204)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1204, 4)))
	if v163 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v164 = v163
	v171 = v162
	goto L67
L65:
	;
	v185 = v162
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1208, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	goto L2
L67:
	;
	if v164 != l1 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v185 = v177
	goto L66
L69:
	;
	if v176 != 0 {
		v164 = v176
		v171 = v177
		goto L67
	} else {
		goto L73
	}
L70:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v176 = v173
	v177 = v164
	goto L69
L71:
	;
	goto L72
L72:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v174
	v176 = v174
	v177 = v171
	goto L69
L73:
	;
	goto L68
L74:
	;
	goto L77
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(16749940)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	if v211 == int32(0) {
		v232 = v102
		goto L1
	} else {
		goto L82
	}
L77:
	;
	F_my_free(m, v200)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L58
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 42, 1))))
	if v214&int32(1) == int32(0) {
		v232 = v102
		goto L1
	} else {
		goto L83
	}
L83:
	;
	goto L84
L84:
	;
	F_my_free(m, v211)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v232 = v102
	goto L1
L86:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L58
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 1))) = uint8(v238)
	goto L92
L90:
	;
	goto L91
L91:
	;
	m.G0 = v11 + int32(1264)
	return v232
L92:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	F_my_free(m, v240)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L58
	} else {
		goto L96
	}
L95:
	;
	goto L93
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL20btr_validate_report1P12dict_index_tmPK11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = l1
	v14 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v9+int32(12))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8923967)
		v20 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v14, v9+int32(156))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			v63 = int32(m.ExcTag)
			v64 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN2ib5errorD2Ev(m, v14)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
			} else {
				{
					m.ExcTag = uint32(v63)
					m.ExcVals[0] = uint64(v64)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = uint32(v22)
			v26 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v20, v9+int32(8))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				v63 = int32(m.ExcTag)
				v64 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZN2ib5errorD2Ev(m, v14)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
				} else {
					{
						m.ExcTag = uint32(v63)
						m.ExcVals[0] = uint64(v64)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8915951)
				v32 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v26, v9+int32(156))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					v63 = int32(m.ExcTag)
					v64 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN2ib5errorD2Ev(m, v14)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v63)
							m.ExcVals[0] = uint64(v64)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v36 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v32, l0+int32(12))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						v63 = int32(m.ExcTag)
						v64 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN2ib5errorD2Ev(m, v14)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
						} else {
							{
								m.ExcTag = uint32(v63)
								m.ExcVals[0] = uint64(v64)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8923190)
						v42 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v36, v9+int32(156))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							v63 = int32(m.ExcTag)
							v64 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib5errorD2Ev(m, v14)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
							} else {
								{
									m.ExcTag = uint32(v63)
									m.ExcVals[0] = uint64(v64)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v47 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v42, v44+int32(12))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								v63 = int32(m.ExcTag)
								v64 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN2ib5errorD2Ev(m, v14)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
								} else {
									{
										m.ExcTag = uint32(v63)
										m.ExcVals[0] = uint64(v64)
										m.ExcPending = 1
									}
								}
								return
							} else {
								if l1 == int32(0) {
									F__ZN2ib5errorD2Ev(m, v14)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8920462)
									v55 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v14, v9+int32(156))
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										v63 = int32(m.ExcTag)
										v64 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN2ib5errorD2Ev(m, v14)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
										} else {
											{
												m.ExcTag = uint32(v63)
												m.ExcVals[0] = uint64(v64)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v59 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v55, v9+int32(152))
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											v63 = int32(m.ExcTag)
											v64 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZN2ib5errorD2Ev(m, v14)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
											} else {
												{
													m.ExcTag = uint32(v63)
													m.ExcVals[0] = uint64(v64)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN2ib5errorD2Ev(m, v14)
											mBase = m.M
											v71 = m.ExcPending
											if v71 != 0 {
												return
											} else {
												m.G0 = v9 + int32(160)
												return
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
func F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v80 int64
	_ = v80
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
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 float64
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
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
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v329 int32
	_ = v329
	var v331 int64
	_ = v331
	var v332 int32
	_ = v332
	var v335 int64
	_ = v335
	var v337 int64
	_ = v337
	var v340 int64
	_ = v340
	var v342 float64
	_ = v342
	var v343 float64
	_ = v343
	var v349 int64
	_ = v349
	var v352 int64
	_ = v352
	var v353 int64
	_ = v353
	var v358 int64
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v376 int32
	_ = v376
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v380 float64
	_ = v380
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int64
	_ = v396
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v401 int64
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v406 int32
	_ = v406
	var v407 int64
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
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
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int64
	_ = v506
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v549 int64
	_ = v549
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v645 float64
	_ = v645
	var v646 float64
	_ = v646
	var v648 float64
	_ = v648
	var v650 float64
	_ = v650
	var v652 float64
	_ = v652
	var v654 float64
	_ = v654
	var v656 float64
	_ = v656
	var v658 float64
	_ = v658
	var v660 float64
	_ = v660
	var v661 float64
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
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
	var v756 int32
	_ = v756
	var v757 float64
	_ = v757
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int64
	_ = v768
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v789 int32
	_ = v789
	var v791 int64
	_ = v791
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v809 int32
	_ = v809
	var v820 int32
	_ = v820
	var v824 int64
	_ = v824
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v839 float64
	_ = v839
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v895 int32
	_ = v895
	var v896 int64
	_ = v896
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v909 int32
	_ = v909
	var v913 int64
	_ = v913
	var v914 int32
	_ = v914
	var v917 float64
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v938 float64
	_ = v938
	var v939 int32
	_ = v939
	var v951 int32
	_ = v951
	var v958 int32
	_ = v958
	var v959 int64
	_ = v959
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v1005 int32
	_ = v1005
	var v1006 int64
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	v8 = int32(0)
	v41 = m.G0
	v43 = v41 - int32(1104)
	m.G0 = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 10300, 4)))
	if v46 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v76, v76__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(48), v76, v76__h)
	goto L11
L2:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 124, 1))) = uint8(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 4))) = int32(16762568)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 120, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4))) = v61
	if v61 == v57 {
		v75 = v57
		goto L1
	} else {
		goto L7
	}
L3:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	if v47 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 124, 1))) = uint8(v50)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 4))) = int32(16762568)
	v75 = v50
	goto L1
L6:
	;
	goto L5
L7:
	;
	v68 = F__ZN11Json_writer10add_memberEPKc(m, v61, int32(8482883))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	F__ZN11Json_writer11start_arrayEv(m, v61)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v75 = v61
	goto L1
L11:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v80 != int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v1005 = int32(m.ExcTag)
	v1006 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v43
	v1011 = F__ZN17Json_writer_arrayD2Ev(m, v43+int32(112))
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L8
	} else {
		goto L239
	}
L14:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v87 = F_alloc_root(m, v83, v84<<(uint(int32(2))%32))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	v90 = int32(0)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v90
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 111, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 110, 1))) = uint8(v94)
	v105 = v43 + int32(156)
	v107 = v43 + int32(4)
	v113 = l4
	v115 = l6
	v118 = v94
	v129 = v8
	v137 = v8
	v138 = int64(0)
	v147 = v8
	v148 = v8
	goto L18
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v87
	v90 = v87
	goto L16
L18:
	;
	goto L23
L20:
	;
	v113 = v938
	v115 = v939
	v118 = v118 + int32(1)
	v129 = v951
	v137 = v958
	v138 = v959
	v147 = v961
	v148 = v962
	goto L18
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16257352)
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v924 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L22:
	;
	v909 = v115
	v913 = v138
	v914 = v129
	v917 = v113
	v919 = v137
	v920 = v147
	v921 = v148
	goto L21
L23:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v118) < base.Ui32(v149) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v895 = int32(m.ExcTag)
	v896 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v43
	v899 = F__ZN18Json_writer_objectD2Ev(m, v43)
	mBase = m.M
	v900 = m.ExcPending
	if v900 != 0 {
		goto L13
	} else {
		goto L230
	}
L26:
	;
	if v510 != 0 {
		goto L209
	} else {
		goto L210
	}
L27:
	;
	v152 = v118 << (uint(int32(2)) % 32)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v153)), 0, 4)))
	if v155 == int32(0) {
		v938 = v113
		v939 = v115
		v951 = v129
		v958 = v137
		v959 = v138
		v961 = v147
		v962 = v148
		goto L20
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v129 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L30:
	;
	base.MemoryFill(m, v43+int32(24), int32(0), int32(80))
	v163 = v152 + (l0 - int32(-64))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 56, 4)))
	if v165 != int32(2) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if l2 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2, 1))))
	if v168 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8))) = v172 | int64(1)<<(uint(base.I64_extend_i32_u(v164))%64)
	goto L31
L35:
	;
	goto L34
L36:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 56, 8)))
	v189 = base.I32_wrap_i64(int64(base.Ui64(v183)>>(uint(base.I64_extend_i32_u(v164))%64))) & int32(1)
	goto L38
L37:
	;
	v189 = int32(1)
	goto L38
L38:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 10300, 4)))
	if v190 != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v233 = int32(0)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16762624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 144, 4))) = v235
	base.Simd_p_fx762(m, v43)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v246 = l0 + int32(592) + v243<<(uint(int32(3))%32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = int64(-1)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 56, 4)))
	switch v250 {
	case 0:
		v503 = v232
		v506 = int64(0)
		v510 = v233
		goto L54
	default:
		goto L56
	case 3:
		goto L57
	}
L40:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v232 = v229
	goto L39
L41:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16257352)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v204
	if v204 == v200 {
		goto L40
	} else {
		goto L46
	}
L42:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 36, 4)))
	if v191 == int32(0) {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v194 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 1))) = uint8(v194)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16257352)
	goto L40
L45:
	;
	goto L44
L46:
	;
	goto L47
L47:
	;
	F__ZN11Json_writer12start_objectEv(m, v204)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v212 == int32(0) {
		v232 = v211
		goto L39
	} else {
		goto L51
	}
L49:
	;
	goto L13
L50:
	;
	goto L48
L51:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 112, 4)))
	v217 = F__ZN11Json_writer10add_memberEPKc(m, v212, int32(8421124))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L25
	} else {
		goto L52
	}
L52:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	v222 = v215 + v164*int32(120)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 56, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v219, v223, v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L25
	} else {
		goto L53
	}
L53:
	;
	goto L40
L54:
	;
	v518 = v43 + int32(111)
	v521 = int32(0)
	if v164 == int32(64) {
		goto L122
	} else {
		goto L123
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 152, 4))) = v118
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+(l0+int32(336)))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 168, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 160, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 156, 4))) = v243
	v265 = v243 * int32(120)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 112, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v266)), 8, 4)))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = (v269<<(uint(int32(6))%32) | int32(12)) & int32(76)
	v279 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1101, 1))) = uint8(base.B2i32(v268&int32(128) == v279))
	if v189 == v279 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v503 = v232
	v506 = int64(-1)
	v510 = v233
	goto L54
L57:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 3, 1))))
	if v251 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 48, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4)))
	if v300 != 0 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 468, 4)))
	v288 = m.T0[v287].(func(*base.Module, int32, int32, int32, int32) int32)(m, v242, v243, int32(0), int32(1))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L25
	} else {
		goto L61
	}
L61:
	;
	if v288&int32(64) == int32(0) {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v294 | int32(16)
	goto L59
L63:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v301 | int32(64)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 2260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v305
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 144, 4)))
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 481, 1))))
	if v309&int32(8) != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 112, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 156, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v483*int32(120))), 64, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v487) {
		v503 = v470
		v506 = v473
		v510 = v233
		goto L54
	} else {
		goto L114
	}
L67:
	;
	v312 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v312
	v470 = v307
	v473 = v312
	goto L66
L68:
	;
	goto L69
L69:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 232, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int64, int32) int64)(m, v242, v243, v43+int32(128), v43+int32(152), int32(0), v43+int32(16), v43+int32(20), l5, v43+int32(24))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L25
	} else {
		goto L70
	}
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v328
	v331 = int64(-1)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v328 == v331 {
		v470 = v332
		v473 = v331
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 392, 8)))
	if base.Ui64(v328) <= base.Ui64(v335) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v352 = int64(1) << (uint(base.I64_extend_i32_u(v243)) % 64)
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 8))) = v352 | v353
	if l3 == int32(0) {
		v470 = v332
		v473 = v349
		goto L66
	} else {
		goto L79
	}
L73:
	;
	v349 = v328
	goto L72
L74:
	;
	goto L75
L75:
	;
	v337 = int64(1)
	if base.Ui64(v335) <= base.Ui64(v337) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v340 = v337
	goto L78
L77:
	;
	v340 = v335
	goto L78
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v340
	v342 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 8)))
	v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1224, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 8))) = base.F64_sub(v342, base.F64_mul(v343, base.F64_convert_i64_u(v328-v335)))
	v349 = v340
	goto L72
L79:
	;
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 400, 8))) = v358 | v352
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 408, 4)))
	v364 = v361 + v243<<(uint(int32(7))%32)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = v365
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4))) = v367
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 416, 8)))
	if base.Ui64(v349) < base.Ui64(v370) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 416, 8))) = v349
	goto L82
L81:
	;
	goto L82
L82:
	;
	if v349 == int64(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v380 = float64(1)
	goto L85
L84:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 416, 8)))
	v378 = base.I64_div_u_s(v377, v349)
	v380 = base.F64_convert_i64_u(v378)
	goto L85
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 8))) = v349
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 112, 8))) = v380
	base.MemoryCopy(m, v364+int32(32), v43+int32(24), int32(80))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 64, 4)))
	v392 = m.T0[v391].(func(*base.Module, int32, int32, int32, int64) int64)(m, v242, v243, v389, v349)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8))) = v392
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 60, 4)))
	v396 = m.T0[v395].(func(*base.Module, int32) int64)(m, v242)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L25
	} else {
		goto L86
	}
L86:
	;
	v398 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 240, 4))))
	v401 = int64(base.Ui64(v349*v398) >> (uint(int64(12)) % 64))
	if base.Ui64(v396) < base.Ui64(v401) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 60, 4)))
	v405 = m.T0[v404].(func(*base.Module, int32) int64)(m, v242)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L25
	} else {
		goto L90
	}
L88:
	;
	v407 = v401
	goto L89
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 24, 8))) = v407
	v409 = int32(0)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 28, 4)))
	if v410 != int32(18558896) {
		v461 = v409
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v407 = v405
	goto L89
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 120, 1))) = uint8(v461)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v470 = v469
	v473 = v349
	goto L66
L92:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 32, 4)))
	if v413 != int32(18558896) {
		v461 = v409
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 1))))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if (v416|v417)&int32(12) != 0 {
		v461 = v409
		goto L91
	} else {
		goto L94
	}
L94:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 56, 4)))
	if v421 != int32(3) {
		v461 = v409
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4)))
	if v424 == v425 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v461 = int32(1)
	goto L91
L97:
	;
	goto L98
L98:
	;
	v429 = v417 & int32(3)
	if v429 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v461 = base.B2i32(v429 == v416&int32(3))
	goto L91
L100:
	;
	goto L101
L101:
	;
	if v416&int32(3) != 0 {
		v461 = v409
		goto L91
	} else {
		goto L102
	}
L102:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 4)))
	if v436 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v454 = int32(12)
	v455 = v416 & v454
	v457 = v417 & v454
	if v457 != 0 {
		goto L111
	} else {
		goto L112
	}
L104:
	;
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	if v437 != v438 {
		v461 = v409
		goto L91
	} else {
		goto L107
	}
L105:
	;
	v444 = v424
	v445 = v425
	goto L106
L106:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 284, 4)))
	v449 = m.T0[v448].(func(*base.Module, int32, int32, int32) int32)(m, v435, v444, v445)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L25
	} else {
		goto L109
	}
L107:
	;
	if v437 != 0 {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v440 = int32(1)
	v444 = v424 + v440
	v445 = v425 + v440
	goto L106
L109:
	;
	if v449 != 0 {
		v461 = v409
		goto L91
	} else {
		goto L110
	}
L110:
	;
	goto L103
L111:
	;
	v461 = base.B2i32(v455 == v457)
	goto L91
L112:
	;
	goto L113
L113:
	;
	v461 = base.B2i32(v455 == int32(0))
	goto L91
L114:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 8, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 112, 4)))
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+v265)), 9, 1))))
	if v494&int32(2) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v503 = v470
	v506 = v473
	v510 = int32(1)
	goto L54
L116:
	;
	goto L117
L117:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1101, 1))))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
	v503 = v470
	v506 = v473
	v510 = v498 & base.B2i32(base.Ui32(v499) < base.Ui32(int32(2)))
	goto L54
L118:
	;
	if v506 == int64(-1) {
		goto L22
	} else {
		goto L155
	}
L119:
	;
	v603 = int32(1)
	if (v587^int32(-1)|v585)&v603 != 0 {
		goto L143
	} else {
		goto L144
	}
L120:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 18, 1))))
	if v594&int32(32) == int32(0) {
		goto L140
	} else {
		goto L141
	}
L121:
	;
	if v587 == int32(0) {
		goto L119
	} else {
		goto L138
	}
L122:
	;
	v585 = v521
	v586 = v521
	v587 = v521
	goto L121
L123:
	;
	goto L124
L124:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+int32(144))), 0, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+int32(1184))), 0, 4)))
	if v532 == int32(0) {
		v585 = v521
		v586 = v521
		v587 = v521
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 72, 4)))
	if v535 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 56, 8)))
	if v549 == int64(0) {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 68, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538+v164<<(uint(int32(2))%32))), 0, 4)))
	if v542 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 26, 1))))
	if v545&int32(32) != 0 {
		goto L120
	} else {
		goto L129
	}
L129:
	;
	goto L126
L130:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 18, 1))))
	v585 = int32(base.Ui32(v579&int32(32)) >> (uint(int32(5)) % 32))
	v586 = v578
	v587 = v577
	goto L121
L131:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 26, 1))))
	if v569&int32(32) == int32(0) {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 68, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+base.I32_wrap_i64(base.I64_ctz(v549))<<(uint(int32(2))%32))), 0, 4)))
	if v558 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 26, 1))))
	if v561&int32(32) == int32(0) {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v576 = v558
	v577 = int32(1)
	v578 = int32(0)
	goto L130
L135:
	;
	v585 = int32(0)
	v586 = v521
	v587 = v521
	goto L121
L136:
	;
	goto L137
L137:
	;
	v576 = v532
	v577 = v521
	v578 = int32(1)
	goto L130
L138:
	;
	if v585 == int32(0) {
		goto L119
	} else {
		goto L139
	}
L139:
	;
	v628 = int32(2)
	goto L118
L140:
	;
	v628 = int32(2)
	goto L118
L141:
	;
	goto L142
L142:
	;
	v600 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v600)
	v628 = v600
	goto L118
L143:
	;
	if v585&v586 != 0 {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	v622 = v603
	goto L145
L145:
	;
	v628 = v622
	goto L118
L146:
	;
	v610 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v610)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(110))), 0, 1))) = uint8(v610)
	v628 = int32(4)
	goto L118
L147:
	;
	goto L148
L148:
	;
	if v585&int32(1) != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v619 = int32(0)
	goto L151
L150:
	;
	v619 = int32(3)
	goto L151
L151:
	;
	if v586 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v621 = v619
	goto L154
L153:
	;
	v621 = int32(0)
	goto L154
L154:
	;
	v622 = v621
	goto L145
L155:
	;
	if v628 == int32(2) {
		goto L22
	} else {
		goto L156
	}
L156:
	;
	if (l3|v510)&int32(1) != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v645 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 8)))
	v646 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 88, 8)))
	v648 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
	v650 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 80, 8)))
	v652 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 8)))
	v654 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 8)))
	v656 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 8)))
	v658 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
	v660 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 8)))
	v661 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_add(v645, v646), v648), v650), v652), v654), v656), v658), v660)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v662 == int32(0) {
		goto L26
	} else {
		goto L161
	}
L158:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 1864, 1))))
	if v637&int32(4) != 0 {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 111, 1))))
	if v640&int32(1) == int32(0) {
		goto L22
	} else {
		goto L160
	}
L160:
	;
	goto L157
L161:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v667 = F_alloc_root(m, v665, int32(120))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L25
	} else {
		goto L162
	}
L162:
	;
	if v667 == int32(0) {
		goto L26
	} else {
		goto L163
	}
L163:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 10300, 4)))
	if v671 != 0 {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	v700 = v164 * int32(120)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 112, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+v702)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 4, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 4))) = v118
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 28, 4))) = v708 + v700
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 32, 4))) = v711
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 24, 4))) = v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 8))) = v506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4))) = v713
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v717 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 4))) = v667
	goto L173
L165:
	;
	v682 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 1))) = uint8(v682)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 152, 4))) = int32(16762568)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 160, 4))) = v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 156, 4))) = v686
	if v686 == v682 {
		v698 = v682
		goto L164
	} else {
		goto L170
	}
L166:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 36, 4)))
	if v672 == int32(0) {
		goto L165
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v675 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 1))) = uint8(v675)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 152, 4))) = int32(16762568)
	v698 = v675
	goto L164
L169:
	;
	goto L168
L170:
	;
	v693 = F__ZN11Json_writer10add_memberEPKc(m, v686, int32(8495410))
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L25
	} else {
		goto L171
	}
L171:
	;
	F__ZN11Json_writer11start_arrayEv(m, v686)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L25
	} else {
		goto L172
	}
L172:
	;
	v698 = v686
	goto L164
L173:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 10300, 4)))
	if v722 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v767 = int32(m.ExcTag)
	v768 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v43
	v773 = F__ZN17Json_writer_arrayD2Ev(m, v43+int32(152))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L25
	} else {
		goto L192
	}
L176:
	;
	if v698 != 0 {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 36, 4)))
	if v725 != 0 {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v43+int32(152), l0, v118, v155, v704)
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L175
	} else {
		goto L179
	}
L179:
	;
	goto L176
L180:
	;
	F__ZN11Json_writer9end_arrayEv(m, v698)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L175
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v732 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 1))) = uint8(v732)
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v734 == int32(0) {
		goto L26
	} else {
		goto L184
	}
L183:
	;
	goto L182
L184:
	;
	v738 = F__ZN18Json_writer_object3addEPKcb(m, v43, int32(8680638), v510)
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L175
	} else {
		goto L185
	}
L185:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v746 = F__ZN18Json_writer_object3addEPKcb(m, v738, int32(8519456), base.B2i32(v741&int32(64) == int32(0)))
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L175
	} else {
		goto L186
	}
L186:
	;
	v749 = F__ZN18Json_writer_object3addEPKcb(m, v746, int32(8414074), v189)
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L175
	} else {
		goto L187
	}
L187:
	;
	v752 = F__ZN18Json_writer_object3addEPKcy(m, v749, int32(8458825), v506)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L175
	} else {
		goto L188
	}
L188:
	;
	v755 = F__ZN18Json_writer_object3addEPKcd(m, v752, int32(8436255), v661)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L175
	} else {
		goto L189
	}
L189:
	;
	v757 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 8)))
	if v115&base.F64_ne(v757, float64(0)) == int32(0) {
		goto L26
	} else {
		goto L190
	}
L190:
	;
	v764 = F__ZN18Json_writer_object3addEPKcd(m, v43, int32(8450428), v757)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L175
	} else {
		goto L191
	}
L191:
	;
	goto L26
L192:
	;
	{
		m.ExcTag = uint32(v767)
		m.ExcVals[0] = uint64(v768)
		m.ExcPending = 1
	}
	goto L25
L193:
	;
	if v75 != 0 {
		goto L201
	} else {
		goto L202
	}
L194:
	;
	v800 = int32(0)
	goto L193
L195:
	;
	goto L196
L196:
	;
	goto L197
L197:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v781 = F_alloc_root(m, v779, int32(48))
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 36, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 32, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 28, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4))) = int32(16762136)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 16, 8))) = v138
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 111, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 4, 1))) = uint8(v789)
	v791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 8, 8))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 40, 4))) = v148
	v798 = base.I32_wrap_i64(int64(base.Ui64(v791)>>(uint(base.I64_extend_i32_u(v137))%64))) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 24, 1))) = uint8(v798)
	v800 = v781
	goto L193
L199:
	;
	goto L13
L200:
	;
	goto L198
L201:
	;
	goto L204
L202:
	;
	goto L203
L203:
	;
	m.G0 = v43 + int32(1104)
	return v800
L204:
	;
	F__ZN11Json_writer9end_arrayEv(m, v75)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	goto L203
L206:
	;
	m.ExcPending = 0
	m.G0 = v43
	F__ZSt9terminatev(m)
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L25
	} else {
		goto L208
	}
L207:
	;
	goto L205
L208:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L209:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v820 + int32(1)
	v824 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v824 | int64(1)<<(uint(base.I64_extend_i32_u(v118))%64)
	goto L211
L210:
	;
	goto L211
L211:
	;
	if base.F64_gt(v113, v661) != 0 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v862 == int32(0) {
		goto L22
	} else {
		goto L227
	}
L213:
	;
	v849 = int32(0)
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v852 == v849 {
		goto L222
	} else {
		goto L223
	}
L214:
	;
	v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 111, 1))))
	if v831 == int32(1) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 110, 1))))
	if v834 != int32(1) {
		goto L213
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v839 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 8)))
	if v115&base.F64_ne(v839, float64(0)) == int32(0) {
		goto L212
	} else {
		goto L220
	}
L218:
	;
	if v129 == int32(0) {
		goto L213
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	if base.F64_gt(v113, v839) == int32(0) {
		goto L212
	} else {
		goto L221
	}
L221:
	;
	goto L213
L222:
	;
	v909 = v849
	v913 = v506
	v914 = v155
	v917 = v661
	v919 = v118
	v920 = v851
	v921 = v850
	goto L21
L223:
	;
	goto L224
L224:
	;
	v856 = F__ZN11Json_writer10add_memberEPKc(m, v852, int32(8567979))
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L25
	} else {
		goto L225
	}
L225:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	F__ZN11Json_writer8add_boolEb(m, v858, int32(1))
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L25
	} else {
		goto L226
	}
L226:
	;
	v909 = v849
	v913 = v506
	v914 = v155
	v917 = v661
	v919 = v118
	v920 = v851
	v921 = v850
	goto L21
L227:
	;
	v867 = F__ZN18Json_writer_object3addEPKcb(m, v43, int32(8567979), int32(0))
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L25
	} else {
		goto L228
	}
L228:
	;
	v871 = F__ZN18Json_writer_object3addEPKcS1_(m, v43, int32(8624829), int32(8436255))
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L25
	} else {
		goto L229
	}
L229:
	;
	v909 = v115
	v913 = v138
	v914 = v129
	v917 = v113
	v919 = v137
	v920 = v147
	v921 = v148
	goto L21
L230:
	;
	{
		m.ExcTag = uint32(v895)
		m.ExcVals[0] = uint64(v896)
		m.ExcPending = 1
	}
	goto L13
L231:
	;
	v938 = v917
	v939 = v909
	v951 = v914
	v958 = v919
	v959 = v913
	v961 = v920
	v962 = v921
	goto L20
L232:
	;
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))))
	if v927&int32(1) != 0 {
		goto L231
	} else {
		goto L233
	}
L233:
	;
	goto L234
L234:
	;
	F__ZN11Json_writer10end_objectEv(m, v924)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L231
L236:
	;
	m.ExcPending = 0
	m.G0 = v43
	F__ZSt9terminatev(m)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L13
	} else {
		goto L238
	}
L237:
	;
	goto L235
L238:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L239:
	;
	{
		m.ExcTag = uint32(v1005)
		m.ExcVals[0] = uint64(v1006)
		m.ExcPending = 1
	}
	goto L8
}
func F__ZL20imerge_list_and_treeP15RANGE_OPT_PARAMP4ListI10SEL_IMERGEEP8SEL_TREEb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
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
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v23 + int32(4)
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4))) = v494
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v497
	if v494 != 0 {
		goto L102
	} else {
		goto L103
	}
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	v41 = l0
	v42 = l1
	v43 = l2
	v46 = v4
	v47 = v23
	v48 = v36
	v49 = v37
	v50 = l1
	v56 = v36 + int32(4)
	v58 = v40
	goto L6
L4:
	;
	v456 = l1
	v461 = v23
	v462 = v36
	goto L5
L5:
	;
	if v462 == int32(18584248) {
		goto L93
	} else {
		goto L94
	}
L6:
	;
	if v46 != 0 {
		v78 = v46
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v456 = v42
	v461 = v47
	v462 = v454
	goto L5
L8:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4)))
	if v79 == v80 {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	goto L10
L10:
	;
	v62 = F_alloc_root(m, v58, int32(56))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v62 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v47
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v78 = int32(0)
	goto L8
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4))) = v62 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 40, 4))) = v62
	v78 = v62
	goto L8
L19:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
	if v453 != 0 {
		v46 = v435
		v48 = v450
		v49 = v453
		v50 = v439
		v56 = v450 + int32(4)
		goto L6
	} else {
		goto L92
	}
L20:
	;
	v435 = v78
	v439 = v48
	goto L19
L21:
	;
	goto L22
L22:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
	v86 = v79
	goto L24
L23:
	;
	if v78 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(24))), 0, 8)))
	if v106&v82 != int64(0) {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v435 = v78
	v439 = v48
	goto L19
L26:
	;
	v111 = v86 + int32(4)
	if v111 != v80 {
		v86 = v111
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v113 = m.G0
	v115 = v113 - int32(16)
	m.G0 = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4)))
	if v117 != v118 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L30
L30:
	;
	v435 = int32(0)
	v439 = v48
	goto L19
L31:
	;
	m.G0 = v115 + int32(16)
	if v385 != 0 {
		goto L81
	} else {
		goto L82
	}
L32:
	;
	v133 = v117
	goto L35
L33:
	;
	goto L34
L34:
	;
	v385 = int32(0)
	goto L31
L35:
	;
	goto L37
L36:
	;
	goto L34
L37:
	;
	v140 = m.G1
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(372))), 0, 4)))
	goto L40
L38:
	;
	v153 = int32(-1)
	if v145 == int32(0) {
		v385 = v153
		goto L31
	} else {
		goto L43
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v115
	F__ZSt9terminatev(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L14
	} else {
		goto L42
	}
L40:
	;
	v145 = F_thd_alloc(m, v143, int32(80))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	goto L38
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 48, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(3)
	v160 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4))) = v160
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4))) = v160
	if v156 == v160 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v282 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = v282
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 36, 4))) = v145 + int32(32)
	goto L60
L45:
	;
	v171 = F_alloc_root(m, v157, v156<<(uint(int32(2))%32))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L14
	} else {
		goto L46
	}
L46:
	;
	if v171 == int32(0) {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if v175 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L56
L49:
	;
	v176 = int32(0)
	v181 = v176
	v189 = v176
	goto L52
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v171
	goto L48
L52:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v181)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v171)), 0, 4))) = v201
	v206 = v189 + int32(1)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if base.Ui32(v206) < base.Ui32(v207) {
		v181 = v181 + int32(4)
		v189 = v206
		goto L52
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v171
	if v156 == v207 {
		goto L44
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	goto L48
L56:
	;
	v258 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v145+int32(4), v115+int32(12))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L14
	} else {
		goto L58
	}
L57:
	;
	goto L44
L58:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if v156 != v260 {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v293 = m.G1
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+int32(372))), 0, 4)))
	goto L63
L61:
	;
	if v298 == int32(0) {
		v385 = v153
		goto L31
	} else {
		goto L66
	}
L62:
	;
	m.ExcPending = 0
	m.G0 = v115
	F__ZSt9terminatev(m)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L14
	} else {
		goto L65
	}
L63:
	;
	v298 = F_thd_alloc(m, v296, int32(80))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	goto L61
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v309 = F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m, v298, v43, int32(1), v41)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L14
	} else {
		goto L67
	}
L67:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v312 = F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_(m, v41, v311, v309, v145)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L14
	} else {
		goto L68
	}
L68:
	;
	if v312 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 48, 4)))
	if v316 == v317 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	v345 = v133 + int32(4)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4)))
	if v345 != v346 {
		v133 = v345
		goto L35
	} else {
		goto L80
	}
L72:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4)))
	v321 = v316 - v320
	v323 = v321 << (uint(int32(1)) % 32)
	v324 = F_alloc_root(m, v319, v323)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L14
	} else {
		goto L75
	}
L73:
	;
	v334 = v316
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4))) = v334 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v145
	goto L71
L75:
	;
	if v324 == int32(0) {
		v385 = v153
		goto L31
	} else {
		goto L76
	}
L76:
	;
	if v321 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4)))
	base.MemoryCopy(m, v324, v328, v321)
	goto L79
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 48, 4))) = v324 + v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4))) = v324
	v334 = v324 + v321
	goto L74
L80:
	;
	goto L36
L81:
	;
	v435 = v78
	v439 = v48
	goto L19
L82:
	;
	goto L83
L83:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 40, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4)))
	if v392 == v393 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v399 = v397 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v399
	if v399 != 0 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v78
	goto L30
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v396
	v435 = v78
	v439 = v50
	goto L19
L88:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v401 != v402 {
		goto L87
	} else {
		goto L91
	}
L89:
	;
	v404 = v42
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v404
	goto L87
L91:
	;
	v404 = v50
	goto L90
L92:
	;
	goto L7
L93:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4)))
	v494 = v477
	v495 = v478
	goto L2
L94:
	;
	goto L95
L95:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	if v479 == int32(18584248) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4))) = v462
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4)))
	if v486 != 0 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = v462
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4)))
	v494 = v490 + v491
	v495 = v493
	goto L2
L99:
	;
	v487 = v483
	goto L101
L100:
	;
	v487 = v461 + int32(4)
	goto L101
L101:
	;
	v494 = v486
	v495 = v487
	goto L2
L102:
	;
	v499 = v495
	goto L104
L103:
	;
	v499 = v456
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4))) = v499
	m.G0 = v461 + int32(16)
	return
}
func F__ZL20is_enum_or_set_fieldP16Binlog_type_infoP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 2))))
	v8 = l0 + v5*int32(24)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v9 != 0 {
		v13 = int32(1)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		v13 = base.B2i32(v10 != int32(0))
	}
	return v13
}
func F__ZL20loc_advanced_commandP8st_mysql19enum_server_commandPKhmS3_mcP13st_mysql_stmt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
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
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v252 int64
	_ = v252
	var v256 int64
	_ = v256
	var v260 int64
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v337 int64
	_ = v337
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v353 int64
	_ = v353
	var v360 int64
	_ = v360
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v363 int64
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int64
	_ = v374
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v418 int64
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int64
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int64
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int64
	_ = v449
	var v450 int32
	_ = v450
	var v451 int64
	_ = v451
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int64
	_ = v465
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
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
	var v487 int32
	_ = v487
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v515, v515__h uint64
	_, _ = v515, v515__h
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v553 int64
	_ = v553
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int64
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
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
	var v596 int32
	_ = v596
	var v600 int64
	_ = v600
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v689 int64
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int64
	_ = v712
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v759 int32
	_ = v759
	var v760 int64
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v798 int32
	_ = v798
	var v799 int64
	_ = v799
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int64
	_ = v814
	var v819 int32
	_ = v819
	var v820 int64
	_ = v820
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v846 int32
	_ = v846
	var v872 int32
	_ = v872
	v22 = m.G0
	v24 = v22 - int32(736)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	if v27 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(736)
	return v872
L2:
	;
	v40 = v26 + int32(412)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 412, 4)))
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10404, 4)))
	if v30 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10404, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v34) {
		v872 = int32(1)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10404, 4))) = int32(0)
	goto L2
L6:
	;
	v43 = v41
	goto L9
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 416, 4))) = v40
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4)))
	F_free_rows(m, v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L11
	} else {
		goto L14
	}
L9:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v64
	F_free_rows(m, v43)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v70 != 0 {
		v43 = v70
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = int32(0)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	if v98 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v99 = int32(2014)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if l0 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16248, 4)))
	v138 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 544, 8))) = v138
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 8))) = v138
	v142 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 17, 2))) = uint16(v142)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 564, 1))))
	if v144 == v142 {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	v872 = int32(1)
	goto L1
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v99
	goto L23
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v99
	goto L26
L23:
	;
	goto L24
L24:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
	v116 = F_strcpy(m, l0+int32(95), v115)
	mBase = m.M
	v119 = F_strcpy(m, l0+int32(607), v101)
	mBase = m.M
	goto L18
L26:
	;
	goto L27
L27:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
	v134 = F_strcpy(m, int32(27456960), v133)
	mBase = m.M
	goto L18
L28:
	;
	v161 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 10464, 1))) = uint8(v161)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 10404, 4)))
	if v163 == int32(2) {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 536, 8))) = int64(0)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 688, 4)))
	v152 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 80, 4))) = v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 1))) = uint8(v152)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 560, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 564, 1))))
	if v158 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v159 = v156
	goto L34
L33:
	;
	v159 = v152
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 556, 4))) = v159
	goto L28
L35:
	;
	F__ZN3THD12reset_killedEv(m, v136)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L11
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v168 = m.G1
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(368))), 0, 4)))
	goto L39
L38:
	;
	goto L37
L39:
	;
	v172 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v172
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
	v186 = F_strcpy(m, l0+int32(607), v185)
	mBase = m.M
	goto L40
L40:
	;
	F_free_old_query(m, l0)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L11
	} else {
		goto L41
	}
L41:
	;
	if l2 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v189 = l3
	goto L44
L43:
	;
	v189 = l5
	goto L44
L44:
	;
	if l2 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v190 = l2
	goto L47
L46:
	;
	v190 = l4
	goto L47
L47:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 432, 4)))
	if v191 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v846 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 408, 4))) = v846
	v872 = base.B2i32(l6 == v846) & v826
	goto L1
L49:
	;
	v192 = m.G1
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(372))), 0, 4)))
	goto L52
L50:
	;
	goto L51
L51:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 10192, 8)))
	v439 = F__ZN16Diagnostics_areaC2Eybb(m, v24+int32(8), v437, int32(1))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L11
	} else {
		goto L91
	}
L52:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v197 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(372))), 0, 4))) = v196
	goto L53
L53:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v202 = m.G0
	v203 = int32(16)
	v204 = v202 - v203
	m.G0 = v204
	v207 = v201 + int32(5428)
	v208 = int32(12)
	v209 = v204 + v208
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	v212 = int32(0)
	v220 = m.G0
	v221 = int32(48)
	v222 = v220 - v221
	m.G0 = v222
	v224 = F___pthread_self_internal(m)
	mBase = m.M
	v225 = m.G0
	v227 = v225 - v221
	v229 = v227 + v203
	v230 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v230
	v233 = v227 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8))) = v230
	v237 = v227 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8))) = v230
	v241 = v227 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v212
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 8))) = v230
	v247 = v222 + int32(4)
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 8))) = v248
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v208)), 0, 8))) = v252
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(20))), 0, 8))) = v256
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(28))), 0, 8))) = v260
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(36))), 0, 4))) = v264
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4))) = base.B2i32(int32(2) < v266)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4))) = v270
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 48, 4)))
	v275 = base.B2i32(v273 == v212)
	if v273 == v212 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	m.G0 = v204 + int32(16)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7424, 8)))
	if v333 != int64(0) {
		goto L70
	} else {
		goto L71
	}
L55:
	;
	m.G0 = v222 + int32(48)
	goto L54
L56:
	;
	v312 = v222 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v312
	v315 = v211 + int32(-8192)
	if base.Ui32(v315) <= base.Ui32(v211) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	if v273 == v212 {
		goto L56
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 4))) = v273
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = v277
	goto L57
L59:
	;
	v287 = v222 + int32(4)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4)))
	if v288 == int32(0) {
		v297 = int32(28)
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if v297 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(40))), 0, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(44))), 0, 4))) = v288 - v291
	v297 = int32(0)
	goto L60
L62:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 44, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v300 + v301
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v300
	if v300 == int32(0) {
		goto L56
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L56
L65:
	;
	goto L55
L66:
	;
	v318 = v315
	goto L68
L67:
	;
	v318 = int32(0)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v312 - v318
	goto L55
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7420, 4))) = v394
	v403 = m.G0
	v404 = int32(16)
	v405 = v403 - v404
	m.G0 = v405
	v408 = F___clock_gettime(m, int32(1), v405)
	mBase = m.M
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 8)))
	v410 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 8, 4))))
	m.G0 = v405 + v404
	goto L86
L70:
	;
	v336 = int64(1000000)
	v337 = base.I64_div_u_s(v333, v336)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7416, 4))) = uint32(v337)
	v394 = base.I32_wrap_i64(v333 - v337*v336)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v346 = m.G0
	v347 = int32(16)
	v348 = v346 - v347
	m.G0 = v348
	v351 = F___clock_gettime(m, int32(0), v348)
	mBase = m.M
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 8)))
	v353 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 8, 4))))
	m.G0 = v348 + v347
	v360 = base.I64_div_u_s(v353, int64(1000))
	v361 = v352*int64(1000000) + v360
	goto L73
L73:
	;
	v362 = int64(1000000)
	v363 = base.I64_div_u_s(v361, v362)
	v367 = base.I32_wrap_i64(v361 - v363*v362)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10664, 4)))
	v369 = base.I32_wrap_i64(v363)
	if v368 < v369 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7416, 4))) = v392
	v394 = v391
	goto L69
L75:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10668, 4)))
	if base.Ui32(v379) <= base.Ui32(int32(999998)) {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10668, 4))) = v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10664, 4))) = v369
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10656, 8))) = v361
	v391 = v367
	v392 = v369
	goto L74
L77:
	;
	if v368 == v369 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10668, 4)))
	if base.Ui32(v372) < base.Ui32(v367) {
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10656, 8)))
	if base.Ui64(v374) <= base.Ui64(v361) {
		goto L75
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	goto L76
L83:
	;
	v383 = v379 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10668, 4))) = v383
	v391 = v383
	v392 = v368
	goto L74
L84:
	;
	goto L85
L85:
	;
	v385 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10668, 4))) = v385
	v389 = v368 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 10664, 4))) = v389
	v391 = v385
	v392 = v389
	goto L74
L86:
	;
	v418 = base.I64_div_u_s(v410+v409*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7448, 8))) = v418
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 7456, 8))) = v418
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v422 = F__ZL19execute_server_codeP3THDPKcm(m, v421, v190, v189)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L11
	} else {
		goto L87
	}
L87:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	F__ZN3THD19cleanup_after_queryEv(m, v424)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L11
	} else {
		goto L88
	}
L88:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	F__ZN8Protocol13end_statementEv(m, v26)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L11
	} else {
		goto L89
	}
L89:
	;
	v430 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+int32(372))), 0, 4))) = v195
	goto L90
L90:
	;
	v826 = v422
	goto L48
L91:
	;
	v441 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 700, 8))) = v441
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4))) = v436
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2453, 1))))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2168, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2453, 1))) = uint8(v446)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 7160, 4)))
	v449 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 7192, 8)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 1904, 8)))
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 2453, 1))))
	if v456 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v457 = int64(262144)
	goto L94
L93:
	;
	v457 = v441
	goto L94
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 1904, 8))) = v451&int64(-262145) | v457
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 7160, 4))) = v26 + int32(440)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 7192, 8))) = v465
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 732, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 728, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 724, 4))) = int32(16826504)
	goto L95
L95:
	;
	v472 = v24 + int32(724)
	v473 = m.G0
	v475 = v473 - int32(944)
	m.G0 = v475
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	v480 = F__ZN18Prepared_statementC2EP3THD(m, v475+int32(8), v479)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 7192, 8))) = v449
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 7160, 4))) = v448
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 2453, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2168, 1))) = uint8(v810)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 2453, 1))) = uint8(v445)
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 1904, 8)))
	v819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 2453, 1))))
	if v819 != 0 {
		goto L159
	} else {
		goto L160
	}
L97:
	;
	v798 = int32(m.ExcTag)
	v799 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN13Ed_connectionD2Ev(m, v439)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L11
	} else {
		goto L158
	}
L98:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 16248, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1212, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 700, 4)))
	if v485 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v487 = v485
	goto L102
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 704, 4))) = int32(0)
	goto L110
L102:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 44, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 936, 4))) = v508
	base.Simd_p_fx765(m, v487, v475)
	goto L104
L103:
	;
	goto L101
L104:
	;
	F_free_root(m, v475+int32(904), int32(0))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 700, 4))) = v507
	if v507 != 0 {
		v487 = v507
		goto L102
	} else {
		goto L109
	}
L106:
	;
	m.ExcPending = 0
	m.G0 = v475
	F__ZSt9terminatev(m)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L97
	} else {
		goto L108
	}
L107:
	;
	goto L105
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	goto L103
L110:
	;
	v553 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 544, 8))) = v553
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 8))) = v553
	v557 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 17, 2))) = uint16(v557)
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 564, 1))))
	if v559 == v557 {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 1212, 4))) = v484
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16248, 4))) = v483
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 700, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 704, 4))) = v770
	v772 = F__ZN18Prepared_statementD2Ev(m, v480)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L97
	} else {
		goto L157
	}
L112:
	;
	v759 = int32(m.ExcTag)
	v760 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v475
	v763 = F__ZN18Prepared_statementD2Ev(m, v480)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L97
	} else {
		goto L156
	}
L113:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 688, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 10192, 8)))
	F__ZN12Warning_info5clearEy(m, v576, v578)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L112
	} else {
		goto L120
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 536, 8))) = int64(0)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 688, 4)))
	v567 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 80, 4))) = v567
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 16, 1))) = uint8(v567)
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 560, 4)))
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 564, 1))))
	if v573 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v574 = v571
	goto L119
L118:
	;
	v574 = v567
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 556, 4))) = v574
	goto L113
L120:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 1212, 4))) = v26
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 16248, 4))) = v439
	v585 = m.G0
	v587 = v585 - int32(208)
	m.G0 = v587
	v591 = F__ZN9StatementC2Ev(m, v587+int32(24))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L112
	} else {
		goto L121
	}
L121:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 204, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 9964, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 184, 4))) = v593 + int32(188)
	v600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 192, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 192, 4))) = v593 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 24, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 12, 4))) = int32(16008128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 8, 4))) = v596
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 8))) = v600
	goto L122
L122:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 20, 4)))
	v612 = F_alloc_root(m, v610, int32(4808))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	if v612 != 0 {
		goto L130
	} else {
		goto L131
	}
L124:
	;
	m.ExcPending = 0
	m.G0 = v587
	F__ZSt9terminatev(m)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L112
	} else {
		goto L126
	}
L125:
	;
	goto L123
L126:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L127:
	;
	if v732 != 0 {
		goto L151
	} else {
		goto L152
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4))) = v725
	v732 = v725
	v733 = v726
	goto L127
L129:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 9964, 4))) = v595
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 184, 4))) = v710
	v712 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 192, 8))) = v712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 8, 4))) = v587 + int32(12)
	v721 = v587 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4))) = v721
	v725 = base.I32_wrap_i64(int64(base.Ui64(v712) >> (uint(int64(32)) % 64)))
	v726 = v662
	v728 = v721
	goto L128
L130:
	;
	goto L133
L131:
	;
	goto L132
L132:
	;
	v700 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 48, 4))) = v700
	v702 = int32(1)
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 20, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	if v704 == v700 {
		v732 = v703
		v733 = v702
		goto L127
	} else {
		goto L150
	}
L133:
	;
	v620 = F__ZN3LEXC2Ev(m, v612)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v688 = int32(m.ExcTag)
	v689 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v587
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 20, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	if v693 != 0 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4800, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4))) = int32(16826896)
	v626 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4804, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4792, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4796, 4))) = v620 + int32(4792)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 48, 4))) = v620
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	F__ZN9Statement22set_n_backup_statementEPS_S0_(m, v634, v480, v591)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	v638 = int32(12)
	v639 = v480 + v638
	v641 = v591 + v638
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 8, 4))) = v642
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 4, 4))) = v644
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 12, 4))) = v646
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 20, 4))) = v648
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 16, 4))) = v650
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 24, 4))) = v652
	goto L138
L138:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 9964, 4))) = v639
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 204, 4))) = int32(0)
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4)))
	v662 = m.T0[v661].(func(*base.Module, int32, int32) int32)(m, v472, v659)
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L135
	} else {
		goto L139
	}
L139:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	F__ZN3THD19cleanup_after_queryEv(m, v664)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 204, 4))) = v594
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4))) = v670
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4))) = v672
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4))) = v674
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 20, 4))) = v676
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 16, 4))) = v678
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 24, 4))) = v680
	goto L141
L141:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 180, 4)))
	F__ZN9Statement24restore_backup_statementEPS_S0_(m, v682, v480, v591)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L135
	} else {
		goto L142
	}
L142:
	;
	goto L129
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4))) = v692
	goto L145
L144:
	;
	goto L145
L145:
	;
	if v692 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 4, 4))) = v695
	goto L148
L147:
	;
	goto L148
L148:
	;
	v697 = F__ZN9StatementD2Ev(m, v591)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L112
	} else {
		goto L149
	}
L149:
	;
	{
		m.ExcTag = uint32(v688)
		m.ExcVals[0] = uint64(v689)
		m.ExcPending = 1
	}
	goto L112
L150:
	;
	v725 = v703
	v726 = v702
	v728 = v704
	goto L128
L151:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 4, 4))) = v738
	goto L153
L152:
	;
	goto L153
L153:
	;
	v740 = F__ZN9StatementD2Ev(m, v591)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L112
	} else {
		goto L154
	}
L154:
	;
	m.G0 = v587 + int32(208)
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 696, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v746)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L112
	} else {
		goto L155
	}
L155:
	;
	goto L111
L156:
	;
	{
		m.ExcTag = uint32(v759)
		m.ExcVals[0] = uint64(v760)
		m.ExcPending = 1
	}
	goto L97
L157:
	;
	m.G0 = v475 + int32(944)
	goto L96
L158:
	;
	{
		m.ExcTag = uint32(v798)
		m.ExcVals[0] = uint64(v799)
		m.ExcPending = 1
	}
	goto L11
L159:
	;
	v820 = int64(262144)
	goto L161
L160:
	;
	v820 = int64(0)
	goto L161
L161:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 1904, 8))) = v814&int64(-262145) | v820
	F__ZN13Ed_connectionD2Ev(m, v439)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L11
	} else {
		goto L162
	}
L162:
	;
	v826 = v733
	goto L48
}
func F__ZL20pars_set_dfield_typeP8dfield_tP15pars_res_word_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l3 != 0 {
		v12 = int32(256)
	} else {
		v12 = int32(0)
	}
	if l1 == int32(18637480) {
		if l2 != 0 {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823496), int32(8702681), int32(1322))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v12
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v16<<(uint(int32(24))%32) | int32(2054)
			F__Z15dtype_get_mblenmmPjS_(m, int32(6), v12, v8+int32(12), v8+int32(8))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v29<<(uint(int32(27))%32)&int32(939524096) | (v34&int32(-1056964609) | v37<<(uint(int32(24))%32)&int32(117440512))
				m.G0 = v8 + int32(16)
				return
			}
		}
	} else {
		if l1 == int32(18637476) {
			if l2 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823496), int32(8702681), int32(1326))
				mBase = m.M
				v129 = m.ExcPending
				if v129 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v12
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v48<<(uint(int32(24))%32) | int32(1030)
				F__Z15dtype_get_mblenmmPjS_(m, int32(6), v12, v8+int32(12), v8+int32(8))
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v61<<(uint(int32(27))%32)&int32(939524096) | (v66&int32(-1056964609) | v69<<(uint(int32(24))%32)&int32(117440512))
					m.G0 = v8 + int32(16)
					return
				}
			}
		} else {
			if l1 != int32(18637484) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702681), int32(1336))
				mBase = m.M
				v134 = m.ExcPending
				if v134 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v80 = v12 | int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
				v82 = int32(8)
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
				v90 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2<<(uint(v82)%32)&int32(16776960) | v86<<(uint(int32(24))%32) | v90
				F__Z15dtype_get_mblenmmPjS_(m, v90, v80, v8+int32(12), v8+v82)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v100<<(uint(int32(27))%32)&int32(939524096) | (v105&int32(-1056964609) | v108<<(uint(int32(24))%32)&int32(117440512))
					m.G0 = v8 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZL20show_max_memory_usedP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int64
	_ = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(4)
	if l4 == int32(2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8760815)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(5)
		return int32(0)
	} else {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1120, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v17
		return int32(0)
	}
}
func F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l1
	v16 = l2 << (uint(int32(2)) % 32)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20*int32(20))), 6, 2))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v48 = int32(4)
	v51 = v16 - v48
	if v51 != 0 {
		v12 = v12 + v48
		v16 = v51
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 102, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v40 = v25
	goto L9
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 400, 4)))
	m.T0[v43].(func(*base.Module, int32, int32, int32))(m, v26, v40, v24)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v31 = v30 | v28
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v31)
	goto L6
L11:
	;
	goto L12
L12:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v36 = v33 & (v28 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v36)
	v40 = v25 + int32(1)
	goto L9
L13:
	;
	return
L14:
	;
	goto L6
L15:
	;
	goto L5
}
