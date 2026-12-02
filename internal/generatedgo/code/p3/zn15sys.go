package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Sys_var_charset19global_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v9
	v15 = F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m, v6+int32(8))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v15
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN15Sys_var_flagset8do_checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int64
	_ = v117
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int32
	_ = v170
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v196 int64
	_ = v196
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v277 int32
	_ = v277
	var v284 int64
	_ = v284
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(656)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 568, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 2))) = uint16(v4)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = v12 + int32(576)
	if v23 == int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8)))
	goto L7
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v40 = l0 + int32(56)
	v42 = v31 + int32(27400680)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v40 = v34 + int32(27400680)
	v42 = l1 + v34 + int32(1800)
	goto L1
L5:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 1))))
	if v302 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L6:
	;
	v298 = int32(0)
	goto L5
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v238 < int64(0) {
		goto L59
	} else {
		goto L60
	}
L9:
	;
	v246 = int32(m.ExcTag)
	v247 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 1))))
	if v250 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 52, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v52 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 148, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v54, v12+int32(552))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 132, 4)))
	v238 = m.T0[v237].(func(*base.Module, int32) int64)(m, v54)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L9
	} else {
		goto L49
	}
L15:
	;
	v63 = int32(1)
	if v61 == int32(0) {
		v298 = v63
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v67 = l0 + int32(128)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	v72 = v12 + int32(548)
	v75 = int32(0)
	v77 = int64(0)
	v81 = m.G0
	v83 = v81 - int32(16)
	m.G0 = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v75
	if v70 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v196
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
	if v212 == int32(0) {
		goto L6
	} else {
		goto L46
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v69
	v91 = v69 + v70
	v92 = F_find_type_eol(m, v83+int32(12), v67, int32(9), v91)
	mBase = m.M
	if v92 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v196 = v43
	goto L20
L20:
	;
	m.G0 = v83 + int32(16)
	goto L17
L21:
	;
	if v187 != 0 {
		goto L43
	} else {
		goto L44
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(544))), 0, 4))) = v91 - v162
	v185 = v168
	v186 = v169
	v187 = v170
	goto L21
L23:
	;
	v162 = v69
	v168 = v77
	v169 = v77
	v170 = v75
	goto L22
L24:
	;
	goto L25
L25:
	;
	v99 = v69
	v103 = v92
	v105 = v77
	v106 = v77
	v107 = v75
	goto L26
L26:
	;
	if v68 == v103 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v162 = v152
	v168 = v142
	v169 = v143
	v170 = v144
	goto L22
L28:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	if base.Ui32(v91) <= base.Ui32(v146) {
		v185 = v142
		v186 = v143
		v187 = v144
		goto L21
	} else {
		goto L40
	}
L29:
	;
	v110 = int32(1)
	if v107 == int32(0) {
		v142 = v105
		v143 = v106
		v144 = v110
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v117 = int64(1) << (uint(base.I64_extend_i32_u(v103-int32(1))) % 64)
	if v117&(v105|v106) != int64(0) {
		v162 = v99
		v168 = v105
		v169 = v106
		v170 = v107
		goto L22
	} else {
		goto L33
	}
L32:
	;
	v162 = v99
	v168 = v105
	v169 = v106
	v170 = v110
	goto L22
L33:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	if base.Ui32(v91) <= base.Ui32(v122) {
		v162 = v99
		v168 = v105
		v169 = v106
		v170 = v107
		goto L22
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v122 + int32(1)
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 != int32(61) {
		v162 = v99
		v168 = v105
		v169 = v106
		v170 = v107
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v134 = F_find_type_eol(m, v83+int32(12), int32(18539732), int32(9), v91)
	mBase = m.M
	switch v134 {
	case 0:
		v162 = v99
		v168 = v105
		v169 = v106
		v170 = v107
		goto L22
	case 1:
		goto L36
	case 2:
		goto L38
	default:
		goto L37
	}
L36:
	;
	v142 = v105
	v143 = v106 | v117
	v144 = v107
	goto L28
L37:
	;
	if v44&v117 == int64(0) {
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v142 = v105 | v117
	v143 = v106
	v144 = v107
	goto L28
L39:
	;
	v142 = v105 | v117
	v143 = v106
	v144 = v107
	goto L28
L40:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v148 != int32(44) {
		v162 = v99
		v168 = v142
		v169 = v143
		v170 = v144
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v152 = v146 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v152
	v157 = F_find_type_eol(m, v83+int32(12), v67, int32(9), v91)
	mBase = m.M
	if v157 != 0 {
		v99 = v152
		v103 = v157
		v105 = v142
		v106 = v143
		v107 = v144
		goto L26
	} else {
		goto L42
	}
L42:
	;
	goto L27
L43:
	;
	v189 = v44
	goto L45
L44:
	;
	v189 = v43
	goto L45
L45:
	;
	v196 = (v189 | v185) & (v186 ^ int64(-1))
	goto L20
L46:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
	v218 = v12 + int32(20)
	v220 = int32(512)
	base.MemoryFill(m, v218, int32(0), v220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16058220)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v229 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v218, v220, v212, v216, v215)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L9
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v227
	F_my_error(m, int32(1231), int32(0), v12)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L9
	} else {
		goto L48
	}
L48:
	;
	v298 = v63
	goto L5
L49:
	;
	goto L8
L50:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 1))) = uint8(v253)
	goto L53
L51:
	;
	goto L52
L52:
	;
	{
		m.ExcTag = uint32(v246)
		m.ExcVals[0] = uint64(v247)
		m.ExcPending = 1
	}
	goto L57
L53:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
	F_my_free(m, v255)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	return int32(0)
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v269 = int32(1)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 10, 1))))
	if v271 != v269 {
		v298 = v269
		goto L5
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v275 = int32(1)
	v276 = int64(-1)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v284 = int64(1)
	if base.Ui64((v276<<(uint(base.I64_extend_i32_u(v277-v275))%64)^v276)<<(uint(v284)%64)|v284) < base.Ui64(v238) {
		v298 = v275
		goto L5
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v238
	goto L6
L64:
	;
	v305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 1))) = uint8(v305)
	goto L67
L65:
	;
	goto L66
L66:
	;
	m.G0 = v12 + int32(656)
	return v298
L67:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
	F_my_free(m, v307)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L66
L69:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L57
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Sys_var_integerIyLm8EL20enum_mysql_show_type4EE14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 8))) = v8
	return int32(0)
}
func F__ZN15Sys_var_integerIyLm8EL20enum_mysql_show_type4EE20session_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(0))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v9
		return
	}
}
