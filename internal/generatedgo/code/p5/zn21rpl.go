package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21rpl_binlog_state_base11load_nolockEPS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v248 int32
	_ = v248
	v3 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v3
	goto L4
L2:
	;
	goto L3
L3:
	;
	F_my_hash_reset(m, l0)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L10
	} else {
		goto L13
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v20) < base.Ui32(v31) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	F_my_hash_free(m, v38+int32(4))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v20*int32(12))), 8, 4)))
	v38 = v37
	goto L9
L8:
	;
	v38 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	return
L11:
	;
	v44 = v20 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v44) < base.Ui32(v45) {
		v20 = v44
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v63 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	goto L16
L16:
	;
	v74 = v3
	goto L17
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v74) < base.Ui32(v81) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	return
L19:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4)))
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v74*int32(12))), 8, 4)))
	v88 = v87
	goto L22
L21:
	;
	v88 = int32(0)
	goto L22
L22:
	;
	goto L19
L23:
	;
	v91 = v88 + int32(4)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
	v99 = int32(0)
	goto L26
L24:
	;
	goto L25
L25:
	;
	v248 = v74 + int32(1)
	if v248 != v63 {
		v74 = v248
		goto L17
	} else {
		goto L78
	}
L26:
	;
	if base.Ui32(v99) < base.Ui32(v92) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L25
L28:
	;
	v231 = v99 + int32(1)
	if base.Ui32(v231) <= base.Ui32(v92) {
		v99 = v231
		goto L26
	} else {
		goto L77
	}
L29:
	;
	v122 = F_my_hash_search(m, l0, v120, int32(4))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L10
	} else {
		goto L40
	}
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	if base.Ui32(v99) < base.Ui32(v110) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4)))
	v120 = v119
	goto L29
L33:
	;
	if v117 != v89 {
		v120 = v117
		goto L29
	} else {
		goto L37
	}
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v99*int32(12))), 8, 4)))
	v117 = v116
	goto L36
L35:
	;
	v117 = int32(0)
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L28
L38:
	;
	return
L39:
	;
	F_my_free(m, v215)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L10
	} else {
		goto L76
	}
L40:
	;
	if v122 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 8)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 72, 8)))
	if base.Ui64(v125) < base.Ui64(v124) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v161 = F_my_malloc(m, int32(80), int32(0))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L10
	} else {
		goto L58
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 72, 8))) = v124
	goto L46
L45:
	;
	goto L46
L46:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 4)))
	if v128 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v136 = int32(4)
	v137 = v122 + v136
	v141 = F_my_hash_search(m, v137, v120+v136, v136)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L10
	} else {
		goto L50
	}
L48:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v131 != v132 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 8))) = v134
	goto L28
L50:
	;
	if v141 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 8))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 4))) = v141
	goto L28
L52:
	;
	goto L53
L53:
	;
	v146 = int32(16)
	v148 = F_my_malloc(m, v146, v146)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L10
	} else {
		goto L54
	}
L54:
	;
	if v148 == int32(0) {
		goto L38
	} else {
		goto L55
	}
L55:
	;
	v152 = int32(0)
	base.Simd_p_fx0(m, v120, v148)
	v156 = F_my_hash_insert(m, v137, v148)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L10
	} else {
		goto L56
	}
L56:
	;
	if v156 != 0 {
		v215 = v148
		goto L39
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 4))) = v148
	goto L28
L58:
	;
	v165 = F_my_malloc(m, int32(16), int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L10
	} else {
		goto L59
	}
L59:
	;
	if v161 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	if v211 == int32(0) {
		goto L38
	} else {
		goto L75
	}
L61:
	;
	F_my_free(m, v161)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L10
	} else {
		goto L74
	}
L62:
	;
	if v161 == int32(0) {
		v211 = v165
		goto L60
	} else {
		goto L73
	}
L63:
	;
	if v165 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v171
	v173 = int32(0)
	v174 = int32(4)
	v175 = v161 + v174
	v184 = F_my_hash_init2(m, v173, v175, v173, int32(18519724), int32(32), v174, v174, v173, int32(663), int32(1))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L10
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 68, 4))) = v165
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 72, 8))) = v187
	v189 = int32(0)
	base.Simd_p_fx0(m, v120, v165)
	v193 = F_my_hash_insert(m, v175, v165)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L10
	} else {
		goto L66
	}
L66:
	;
	if v193 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v197 = F_my_hash_insert(m, l0, v161)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L10
	} else {
		goto L70
	}
L68:
	;
	v202 = v165
	goto L69
L69:
	;
	F_my_hash_free(m, v175)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L10
	} else {
		goto L72
	}
L70:
	;
	if v197 == int32(0) {
		goto L28
	} else {
		goto L71
	}
L71:
	;
	v202 = int32(0)
	goto L69
L72:
	;
	v207 = v202
	goto L61
L73:
	;
	v207 = v165
	goto L61
L74:
	;
	v211 = v207
	goto L60
L75:
	;
	v215 = v211
	goto L39
L76:
	;
	goto L38
L77:
	;
	goto L27
L78:
	;
	goto L18
}
func F__ZN21rpl_binlog_state_base20get_gtid_list_nolockEP8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	v4 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = v4
	v19 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v19) < base.Ui32(v27) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 4)))
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v19*int32(12))), 8, 4)))
	v34 = v33
	goto L9
L8:
	;
	v34 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	v37 = v34 + int32(4)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v43 = v17
	v44 = int32(0)
	goto L13
L11:
	;
	v85 = v17
	goto L12
L12:
	;
	v95 = v19 + int32(1)
	if v95 != v13 {
		v17 = v85
		v19 = v95
		goto L4
	} else {
		goto L29
	}
L13:
	;
	if base.Ui32(v44) < base.Ui32(v38) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v85 = v77
	goto L12
L15:
	;
	v80 = v44 + int32(1)
	if base.Ui32(v80) <= base.Ui32(v38) {
		v43 = v77
		v44 = v80
		goto L13
	} else {
		goto L28
	}
L16:
	;
	if base.Ui32(l2) <= base.Ui32(v43) {
		goto L25
	} else {
		goto L26
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if base.Ui32(v44) < base.Ui32(v54) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 4)))
	v64 = v63
	goto L16
L20:
	;
	if v61 != v35 {
		v64 = v61
		goto L16
	} else {
		goto L24
	}
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v44*int32(12))), 8, 4)))
	v61 = v60
	goto L23
L22:
	;
	v61 = int32(0)
	goto L23
L23:
	;
	goto L20
L24:
	;
	v77 = v43
	goto L15
L25:
	;
	return int32(1)
L26:
	;
	goto L27
L27:
	;
	v71 = int32(0)
	base.Simd_p_fx462(m, v64, l1, v43)
	v77 = v43 + int32(1)
	goto L15
L28:
	;
	goto L14
L29:
	;
	goto L5
}
