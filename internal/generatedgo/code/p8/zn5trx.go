package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5trx_t10drop_tableERK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int64
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v255 int64
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739720, 0, 4)))
	if v15 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(144)
	return v275
L2:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 2))))
	if v33&int32(384) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 49, 1))))
	if v18&int32(8) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v21 = F__Z16pars_info_createv(m)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v21, int32(8668052), v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v30 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v21, int32(8941977), l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v30 != 0 {
		v275 = v30
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	F__ZN2ib5errorD2Ev(m, v45)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L5
	} else {
		goto L103
	}
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	if v74 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	v38 = F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m, l0, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v38 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	base.MemoryFill(m, v12, int32(0), int32(140))
	v45 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8918648)
	goto L16
L16:
	;
	v51 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v45, v12+int32(140))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	F__ZN2ib5errorD2Ev(m, v45)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L23
	}
L19:
	;
	v55 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v51, l1+int32(12))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8928244)
	v61 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v55, v12+int32(140))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v63 = F__ZN2ib6loggerlsE7dberr_t(m, v61, v38)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L10
L23:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L5
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 32, 8))) = int64(-9223372036854775807 - 1)
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	goto L96
L25:
	;
	v106 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L39
	}
L26:
	;
	v78 = l0 + int32(1756)
	v97 = v78
	v100 = v78
	goto L25
L27:
	;
	goto L28
L28:
	;
	v82 = v74
	goto L29
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4)))
	if base.Ui32(l1) < base.Ui32(v88) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v97 = v82
	v100 = v82 + int32(4)
	goto L25
L31:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if v90 != 0 {
		v82 = v90
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if base.Ui32(l1) <= base.Ui32(v88) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v97 = v82
	v100 = v82
	goto L25
L35:
	;
	v247 = v82
	goto L24
L36:
	;
	goto L37
L37:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	if v92 != 0 {
		v82 = v92
		goto L29
	} else {
		goto L38
	}
L38:
	;
	goto L30
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = l1
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1512, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 32, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 8))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v106
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v120 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1752))), 0, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v123 = v122
	goto L42
L41:
	;
	v123 = v106
	goto L42
L42:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	v128 = base.B2i32(v124 == v123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 1))) = uint8(v128)
	if v124 == v123 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4))) = v240 + int32(1)
	v247 = v106
	goto L24
L44:
	;
	goto L43
L45:
	;
	v131 = v123
	goto L46
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))))
	if v136 != 0 {
		goto L44
	} else {
		goto L48
	}
L47:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v196 != v131 {
		goto L79
	} else {
		goto L80
	}
L48:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v138 == v135 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L47
L50:
	;
	if v124 != v137 {
		v131 = v137
		goto L46
	} else {
		goto L77
	}
L51:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v140 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	if v138 == int32(0) {
		goto L49
	} else {
		goto L75
	}
L54:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v150 == v131 {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 1))))
	if v143 != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v144 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v144)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 1))) = uint8(base.B2i32(v124 == v137))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 1))) = uint8(v144)
	goto L50
L57:
	;
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 1))) = uint8(v169)
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v174
	if v174 != 0 {
		goto L68
	} else {
		goto L69
	}
L58:
	;
	v167 = v135
	v168 = v137
	goto L57
L59:
	;
	goto L60
L60:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v153
	if v153 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = v135
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v157 = v156
	goto L63
L62:
	;
	v157 = v137
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v159 == v135 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = v152
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	v167 = v152
	v168 = v165
	goto L57
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v152
	goto L64
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4))) = v152
	goto L64
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4))) = v168
	goto L70
L69:
	;
	goto L70
L70:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v179 == v168 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = v173
	goto L43
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v173
	goto L71
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v173
	goto L71
L75:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 1))))
	if v187 != 0 {
		goto L49
	} else {
		goto L76
	}
L76:
	;
	v188 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v188)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 1))) = uint8(base.B2i32(v124 == v137))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 1))) = uint8(v188)
	goto L50
L77:
	;
	goto L44
L78:
	;
	v214 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 1))) = uint8(v214)
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v216)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4))) = v219
	if v219 != 0 {
		goto L89
	} else {
		goto L90
	}
L79:
	;
	v212 = v135
	v213 = v137
	goto L78
L80:
	;
	goto L81
L81:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v198
	if v198 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4))) = v135
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v202 = v201
	goto L84
L83:
	;
	v202 = v137
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	if v204 == v135 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = v196
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	v212 = v196
	v213 = v210
	goto L78
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v196
	goto L85
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4))) = v196
	goto L85
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 4))) = v213
	goto L91
L90:
	;
	goto L91
L91:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v222
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v224 == v213 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v218
	goto L44
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v218
	goto L92
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v218
	goto L92
L96:
	;
	v256 = F__Z16pars_info_createv(m)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L5
	} else {
		goto L102
	}
L99:
	;
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v256, int32(8668052), v255)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v262 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v256, int32(8939157), l0)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L98
	} else {
		goto L101
	}
L101:
	;
	v275 = v262
	goto L1
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v275 = v38
	goto L1
}
func F__ZN5trx_t12rollback_lowEPKy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v142 int32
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
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v207 int64
	_ = v207
	var v211 int64
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v614 int64
	_ = v614
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v705 int32
	_ = v705
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v729 int64
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v744 int64
	_ = v744
	var v751 int32
	_ = v751
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v774 int64
	_ = v774
	var v776 int64
	_ = v776
	var v779 int64
	_ = v779
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v828 int32
	_ = v828
	var v850 int32
	_ = v850
	v14 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8582679)
	goto L2
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v17 = int32(0)
	v20 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v17, int32(512), v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L6
	}
L4:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L282
	} else {
		goto L283
	}
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4)))
	v39 = v37 + int32(56)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(24))), 0, 4)))
	if base.Ui32(v42) < base.Ui32(v39) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	if v20 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v34 = v25
	goto L5
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v20
	v34 = v20
	goto L5
L10:
	;
	v45 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v20, int32(56))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	v52 = v34
	v53 = v39
	v54 = v37
	goto L12
L12:
	;
	v55 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v55)), 0, 4))) = v53
	v58 = v52 + v54
	v59, v59__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v58, v55, v59, v59__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 52, 4))) = int32(0)
	base.Simd_p_v128_store(m, v58, int32(20), v59, v59__h)
	base.Simd_p_v128_store(m, v58, int32(4), v59, v59__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 36, 4))) = int32(1)
	if l1 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(36))), 0, 4)))
	v52 = v45
	v53 = v49 + int32(56)
	v54 = v49
	goto L12
L14:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v76 = v74
	goto L16
L15:
	;
	v76 = int64(0)
	goto L16
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 40, 8))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(0)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
	if v80|v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v84 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v58, l0, v20, int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if l1 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 44, 4))) = int32(1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4)))
	if v93 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v93 != v84 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 44, 4))) = int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 52, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 48, 4))) = v93
	goto L24
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891204), int32(8704020), int32(122))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	F__Z15que_run_threadsP9que_thr_t(m, v84)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L4
	} else {
		goto L29
	}
L28:
	;
	goto L1
L29:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
	F__Z15que_run_threadsP9que_thr_t(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	F__Z14que_graph_freeP10que_fork_t(m, v111)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	goto L19
L32:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v796 != 0 {
		goto L275
	} else {
		goto L276
	}
L33:
	;
	v117 = F__ZN5trx_t15rollback_finishEv(m, l0)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L4
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v137 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v120 = int32(0)
	v121 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567292), int32(0), 4)))))
	if v121&int32(2097152) == v120 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v126 = int32(27559720)
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559720, 0, 8)))
	v130 = v128 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559720, 0, 8))) = v130
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559728, 0, 8)))
	if v128 < v133 {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559728, 0, 8))) = v130
	goto L32
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733051), int32(8704020), int32(140))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1595, 1))) = uint8(v144)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v148 = l0 + int32(1756)
	if v146 != v148 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L1
L43:
	;
	v152 = v146
	goto L46
L44:
	;
	goto L45
L45:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
	if v643 != 0 {
		goto L226
	} else {
		goto L227
	}
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v163 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L45
L48:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 24, 8)))
	if base.Ui64(v207&int64(72057594037927935)) < base.Ui64(v143) {
		goto L59
	} else {
		goto L60
	}
L49:
	;
	v165 = v163
	goto L52
L50:
	;
	goto L51
L51:
	;
	v180 = v152
	goto L55
L52:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v177 != 0 {
		v165 = v177
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v196 = v165
	goto L48
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if v180 != v192 {
		v180 = v191
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v196 = v191
	goto L48
L57:
	;
	goto L56
L58:
	;
	if v196 != v148 {
		v152 = v196
		goto L46
	} else {
		goto L225
	}
L59:
	;
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 32, 8)))
	if base.Ui64(v211) < base.Ui64(v143) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 40, 4)))
	if v222 != 0 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 32, 8))) = int64(-1)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1595, 1))))
	if v215 != 0 {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 92, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 80, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1595, 1))) = uint8(base.B2i32(v218 != int32(0)))
	goto L58
L66:
	;
	v223 = F__ZN16row_merge_bulk_tD2Ev(m, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L69
	}
L67:
	;
	v238 = v163
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 40, 4))) = int32(0)
	if v238 != 0 {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	if v223 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v238 = v237
	goto L68
L71:
	;
	F_dlfree(m, v223)
	mBase = m.M
	goto L70
L72:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v228 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v232 = F_malloc_usable_size(m, v223)
	mBase = m.M
	v235 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v232))
	goto L71
L74:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	if v152 == v284 {
		goto L84
	} else {
		goto L85
	}
L75:
	;
	v245 = v238
	goto L78
L76:
	;
	goto L77
L77:
	;
	v256 = v152
	goto L81
L78:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	if v254 != 0 {
		v245 = v254
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v272 = v245
	goto L74
L81:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	if v256 != v269 {
		v256 = v268
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v272 = v268
	goto L74
L83:
	;
	goto L82
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4))) = v272
	goto L86
L85:
	;
	goto L86
L86:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4))) = v287 - int32(1)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v298 != 0 {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	if v152 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L88:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	if v343 == v336 {
		goto L99
	} else {
		goto L100
	}
L89:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4))) = v331
	v336 = v325
	v337 = v331
	v338 = v327
	v342 = int32(0)
	goto L88
L90:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v299 == int32(0) {
		v325 = v152
		v327 = v298
		goto L89
	} else {
		goto L93
	}
L91:
	;
	v313 = v152
	goto L92
L92:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	if v319 != 0 {
		v325 = v313
		v327 = v319
		goto L89
	} else {
		goto L97
	}
L93:
	;
	v305 = v299
	goto L94
L94:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v310 != 0 {
		v305 = v310
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v313 = v305
	goto L92
L96:
	;
	goto L95
L97:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4)))
	v336 = v313
	v337 = v320
	v338 = int32(0)
	v342 = int32(1)
	goto L88
L98:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 1))))
	if v152 != v336 {
		goto L105
	} else {
		goto L106
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = v338
	if v291 == v336 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4))) = v338
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	v353 = v291
	v354 = v352
	goto L98
L102:
	;
	v353 = v338
	v354 = int32(0)
	goto L98
L103:
	;
	goto L104
L104:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v353 = v291
	v354 = v349
	goto L98
L105:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))) = v357
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v359 == v152 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v373 = v353
	goto L107
L107:
	;
	if v373 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L108:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 8, 4))) = v336
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4))) = v366
	if v366 != 0 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v336
	goto L108
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4))) = v336
	goto L108
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v336
	goto L114
L113:
	;
	goto L114
L114:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 1))) = uint8(v369)
	if v353 == v152 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v372 = v336
	goto L117
L116:
	;
	v372 = v353
	goto L117
L117:
	;
	v373 = v372
	goto L107
L118:
	;
	goto L87
L119:
	;
	if v355&int32(1) == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	if v342 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v381 = v373
	v384 = v354
	goto L124
L122:
	;
	goto L123
L123:
	;
	v594 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 12, 1))) = uint8(v594)
	goto L118
L124:
	;
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 1))))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v391 != v384 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 8, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	if v584 == v589 {
		goto L218
	} else {
		goto L219
	}
L127:
	;
	if v389&int32(1) == int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	goto L129
L129:
	;
	if v389&int32(1) == int32(0) {
		goto L175
	} else {
		goto L176
	}
L130:
	;
	v397 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 1))) = uint8(v397)
	v399 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 1))) = uint8(v399)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4))) = v403
	if v403 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v418 = v381
	v421 = v384
	goto L132
L132:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	if v423 != 0 {
		goto L147
	} else {
		goto L148
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 8, 4))) = v401
	goto L135
L134:
	;
	goto L135
L135:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4))) = v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	if v408 == v401 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = v401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4))) = v402
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	if v381 == v414 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))) = v402
	goto L136
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4))) = v402
	goto L136
L140:
	;
	v416 = v384
	goto L142
L141:
	;
	v416 = v381
	goto L142
L142:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	v418 = v416
	v421 = v417
	goto L132
L143:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 8, 4)))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 12, 1))) = uint8(v466)
	v468 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 12, 1))) = uint8(v468)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 12, 1))) = uint8(v468)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 8, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4))) = v475
	if v475 != 0 {
		goto L168
	} else {
		goto L169
	}
L144:
	;
	v446 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 1))) = uint8(v446)
	v448 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 1))) = uint8(v448)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = v451
	if v451 != 0 {
		goto L161
	} else {
		goto L162
	}
L145:
	;
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 12, 1))))
	if v442 == int32(1) {
		goto L144
	} else {
		goto L160
	}
L146:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	if v438 == int32(0) {
		goto L144
	} else {
		goto L159
	}
L147:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 1))))
	if v424 != int32(1) {
		goto L146
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	if v427 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L149
L151:
	;
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 12, 1))))
	if v428 != int32(1) {
		v441 = v427
		goto L145
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v431 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 1))) = uint8(v431)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	if v418 != v433 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	goto L153
L155:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 12, 1))))
	if v435 != 0 {
		v581 = v418
		v584 = v433
		goto L126
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v436 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 12, 1))) = uint8(v436)
	goto L87
L158:
	;
	goto L157
L159:
	;
	v441 = v438
	goto L145
L160:
	;
	v464 = v421
	goto L143
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 4))) = v421
	goto L163
L162:
	;
	goto L163
L163:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 4))) = v454
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v456 == v421 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4))) = v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = v450
	v464 = v450
	goto L143
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v450
	goto L164
L166:
	;
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4))) = v450
	goto L164
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4))) = v473
	goto L170
L169:
	;
	goto L170
L170:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 4))) = v478
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	if v480 == v473 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 8, 4))) = v474
	goto L87
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v474
	goto L171
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4))) = v474
	goto L171
L175:
	;
	v490 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 1))) = uint8(v490)
	v492 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 1))) = uint8(v492)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = v496
	if v496 != 0 {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	v511 = v381
	v514 = v384
	goto L177
L177:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	if v516 == int32(0) {
		goto L189
	} else {
		goto L190
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4))) = v494
	goto L180
L179:
	;
	goto L180
L180:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 8, 4))) = v499
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	if v501 == v494 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4))) = v495
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	if v381 == v507 {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = v495
	goto L181
L183:
	;
	goto L184
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4))) = v495
	goto L181
L185:
	;
	v509 = v384
	goto L187
L186:
	;
	v509 = v381
	goto L187
L187:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v511 = v509
	v514 = v510
	goto L177
L188:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 8, 4)))
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 12, 1))) = uint8(v561)
	v563 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 12, 1))) = uint8(v563)
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 12, 1))) = uint8(v563)
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 8, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4))) = v570
	if v570 != 0 {
		goto L211
	} else {
		goto L212
	}
L189:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 4, 4)))
	if v522 != 0 {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 1))))
	if v519 == int32(1) {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v559 = v514
	goto L188
L192:
	;
	if v516 != 0 {
		goto L198
	} else {
		goto L199
	}
L193:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 12, 1))))
	if v523 != int32(1) {
		goto L192
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v526 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 12, 1))) = uint8(v526)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4)))
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 12, 1))))
	if base.B2i32(v529 == int32(1))&base.B2i32(v511 != v528) != 0 {
		v581 = v511
		v584 = v528
		goto L126
	} else {
		goto L197
	}
L196:
	;
	goto L195
L197:
	;
	v534 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 12, 1))) = uint8(v534)
	goto L87
L198:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 12, 1))))
	if v536 != int32(1) {
		goto L201
	} else {
		goto L202
	}
L199:
	;
	v540 = v522
	goto L200
L200:
	;
	v541 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 12, 1))) = uint8(v541)
	v543 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 12, 1))) = uint8(v543)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 4, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 4, 4))) = v546
	if v546 != 0 {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	v559 = v514
	goto L188
L202:
	;
	goto L203
L203:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 4, 4)))
	v540 = v539
	goto L200
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4))) = v514
	goto L206
L205:
	;
	goto L206
L206:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 8, 4))) = v549
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4)))
	if v551 == v514 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4))) = v545
	v559 = v545
	goto L188
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4))) = v545
	goto L207
L209:
	;
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 4))) = v545
	goto L207
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 8, 4))) = v568
	goto L213
L212:
	;
	goto L213
L213:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 8, 4))) = v573
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
	if v575 == v568 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 4, 4))) = v568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 8, 4))) = v569
	goto L87
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4))) = v569
	goto L214
L216:
	;
	goto L217
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 4, 4))) = v569
	goto L214
L218:
	;
	v591 = int32(4)
	goto L220
L219:
	;
	v591 = int32(0)
	goto L220
L220:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+v591)), 0, 4)))
	v381 = v581
	v384 = v593
	goto L124
L221:
	;
	goto L58
L222:
	;
	F_dlfree(m, v152)
	mBase = m.M
	goto L221
L223:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v607 == int32(0) {
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v611 = F_malloc_usable_size(m, v152)
	mBase = m.M
	v614 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v611))
	goto L222
L225:
	;
	goto L47
L226:
	;
	v644 = m.G0
	goto L230
L227:
	;
	goto L228
L228:
	;
	v766 = int32(0)
	v767 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567292), int32(0), 4)))))
	if v767&int32(4194304) == v766 {
		goto L32
	} else {
		goto L273
	}
L229:
	;
	goto L228
L230:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	v653 = int32(0)
	v654 = v651
	goto L234
L232:
	;
	m.ExcPending = 0
	m.G0 = v644
	F__ZSt9terminatev(m)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L4
	} else {
		goto L272
	}
L233:
	;
	v660 = v653
	goto L237
L234:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 4, 4)))
	if v657 != v650 {
		v653 = v657
		v654 = v657
		goto L234
	} else {
		goto L236
	}
L235:
	;
	goto L233
L236:
	;
	goto L235
L237:
	;
	if v660 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L229
L239:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 16, 4)))
	if v660 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L240:
	;
	goto L241
L241:
	;
	goto L238
L242:
	;
	goto L259
L243:
	;
	v705 = int32(0)
	goto L242
L244:
	;
	goto L245
L245:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 8, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	if v678 == v679 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v705 = v697
	goto L242
L247:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	v683 = v660
	goto L250
L248:
	;
	goto L249
L249:
	;
	v693 = v678
	goto L256
L250:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 4)))
	if v681 == v686 {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v697 = v686
	goto L246
L252:
	;
	v705 = int32(0)
	goto L242
L253:
	;
	goto L254
L254:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	if v683 == v689 {
		v683 = v686
		goto L250
	} else {
		goto L255
	}
L255:
	;
	goto L251
L256:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 4, 4)))
	if v695 != v679 {
		v693 = v695
		goto L256
	} else {
		goto L258
	}
L257:
	;
	v697 = v693
	goto L246
L258:
	;
	goto L257
L259:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4)))
	v721 = v719 + int32(8)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	if v722 != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v732 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v646, v660)
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L232
	} else {
		goto L267
	}
L261:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 16, 4)))
	v726 = v722 - int32(1)
	v729 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v724*v726)), 16, 8)))
	if base.Ui64(v729) <= base.Ui64(v143) {
		goto L264
	} else {
		goto L265
	}
L262:
	;
	goto L263
L263:
	;
	goto L260
L264:
	;
	v660 = v705
	goto L237
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4))) = v726
	goto L259
L267:
	;
	if v732 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v660 = v705
	goto L237
L269:
	;
	F_dlfree(m, v732)
	mBase = m.M
	goto L268
L270:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v737 == int32(0) {
		goto L269
	} else {
		goto L271
	}
L271:
	;
	v741 = F_malloc_usable_size(m, v732)
	mBase = m.M
	v744 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v741))
	goto L269
L272:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L273:
	;
	v772 = int32(27559816)
	v774 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559816, 0, 8)))
	v776 = v774 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559816, 0, 8))) = v776
	v779 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559824, 0, 8)))
	if v774 < v779 {
		goto L32
	} else {
		goto L274
	}
L274:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27559824, 0, 8))) = v776
	goto L32
L275:
	;
	v799 = v796
	goto L278
L276:
	;
	goto L277
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8951523)
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	return v828
L278:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v20, v799)
	mBase = m.M
	v812 = m.ExcPending
	if v812 != 0 {
		goto L4
	} else {
		goto L280
	}
L279:
	;
	goto L277
L280:
	;
	if v810 != 0 {
		v799 = v810
		goto L278
	} else {
		goto L281
	}
L281:
	;
	goto L279
L282:
	;
	return int32(0)
L283:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
